// Package store manages the versioned local profile database, exports,
// backups and the app-side last-written journal. It never talks to hardware.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"solakaka-sm809/internal/holtek"
)

const (
	SchemaVersion       = 1
	ProfileExportFormat = "solakaka-sm809-profile"
	ProfileExportSchema = 1
	MaxBackups          = 30
	MaxNameRunes        = 80

	// ProfileConfigVersion marks profiles that carry the single button table
	// plus the DPI, polling-rate and lighting configuration. Profiles written
	// before it was added have version 0 or 1; they are migrated on load.
	ProfileConfigVersion = 2
)

var (
	ErrNotFound  = errors.New("profile not found")
	ErrNameTaken = errors.New("profile name is already in use")
	ErrLast      = errors.New("the last profile cannot be deleted")
)

// Profile is one local configuration. Buttons is the active block-1 button
// table; the application no longer exposes selectable button layers. It is
// not an onboard profile and cannot select a device profile.
type Profile struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Buttons       holtek.Table `json:"buttons"`
	ConfigVersion int          `json:"configVersion,omitempty"`
	// Performance holds the polling rate and DPI table. Lighting holds the
	// 0x0c/0x0d lighting state. Both are local profile values, not a
	// read-back from the mouse.
	Performance holtek.PerformanceConfig `json:"performance"`
	Lighting    holtek.LightingConfig    `json:"lighting"`
	CreatedAt   time.Time                `json:"createdAt"`
	UpdatedAt   time.Time                `json:"updatedAt"`
}

// Settings holds selections. The theme is deliberately client-side (KDE/WebKit
// color-scheme detection and a local preference); no secret is stored here.
type Settings struct {
	ActiveProfile  string `json:"activeProfile"`
	SelectedDevice string `json:"selectedDevice,omitempty"`
	Theme          string `json:"theme,omitempty"`
}

// Data is the entire versioned store file.
type Data struct {
	SchemaVersion int       `json:"schemaVersion"`
	Profiles      []Profile `json:"profiles"`
	Settings      Settings  `json:"settings"`
}

// ProfileExport is the portable single-profile format.
type ProfileExport struct {
	Format        string  `json:"format"`
	SchemaVersion int     `json:"schemaVersion"`
	Profile       Profile `json:"profile"`
}

// BackupInfo describes one full-store backup.
type BackupInfo struct {
	Name     string    `json:"name"`
	Reason   string    `json:"reason,omitempty"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

// Store is a concurrency-safe, atomically saved profile database.
type Store struct {
	mu        sync.RWMutex
	path      string
	backupDir string
	data      Data
}

// Open loads the store, creating it with one reference-default profile if it
// does not exist. A malformed or unsupported file is left untouched and an
// error is returned.
func Open(path, backupDir string) (*Store, error) {
	if path == "" || backupDir == "" {
		return nil, errors.New("store: path and backup directory are required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("store: cannot create config directory: %w", err)
	}
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return nil, fmt.Errorf("store: cannot create backup directory: %w", err)
	}
	s := &Store{path: path, backupDir: backupDir}
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &s.data); err != nil {
			return nil, fmt.Errorf("store: %s is not valid JSON: %w", path, err)
		}
		// Earlier builds allowed the essential left/right clicks to be
		// reassigned. Repair that local legacy data on load; imports and
		// saves of current profiles still reject such a table instead.
		for i := range s.data.Profiles {
			if s.data.Profiles[i].ConfigVersion < ProfileConfigVersion {
				s.data.Profiles[i].Buttons = repairLegacyProtectedButtons(s.data.Profiles[i].Buttons)
			}
		}
		if err := validateData(&s.data); err != nil {
			return nil, fmt.Errorf("store: %s: %w", path, err)
		}
	case os.IsNotExist(err):
		if err := s.initialize(); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("store: cannot read %s: %w", path, err)
	}
	return s, nil
}

func (s *Store) initialize() error {
	now := time.Now().UTC()
	profile, err := referenceProfile("default", "Default", now)
	if err != nil {
		return err
	}
	s.data = Data{
		SchemaVersion: SchemaVersion,
		Profiles:      []Profile{profile},
		Settings:      Settings{ActiveProfile: profile.ID, Theme: "system"},
	}
	return s.writeLocked()
}

func referenceProfile(id, name string, now time.Time) (Profile, error) {
	return Profile{
		ID:            id,
		Name:          name,
		Buttons:       holtek.DefaultButtonTable(),
		ConfigVersion: ProfileConfigVersion,
		Performance:   holtek.DefaultPerformanceConfig(),
		Lighting:      holtek.DefaultLightingConfig(),
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

// UnmarshalJSON accepts profiles written by earlier builds. Those files
// carried a "layers" array of two button tables; the first table was the
// active block the official driver edits. The second table was never edited
// by the vendor and is dropped. New profiles use the single "buttons" field.
func (p *Profile) UnmarshalJSON(data []byte) error {
	type profileAlias Profile
	aux := struct {
		*profileAlias
		LegacyLayers json.RawMessage `json:"layers"`
	}{profileAlias: (*profileAlias)(p)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.LegacyLayers) == 0 || string(aux.LegacyLayers) == "null" {
		return nil
	}
	// Validate the legacy table shape explicitly: decoding into [16]Entry
	// would silently zero-pad malformed arrays.
	var layers [][]holtek.Entry
	if err := json.Unmarshal(aux.LegacyLayers, &layers); err != nil {
		return fmt.Errorf("store: legacy layers are malformed: %w", err)
	}
	if len(layers) == 0 {
		return errors.New("store: legacy layers contain no button table")
	}
	for i, layer := range layers {
		if len(layer) != holtek.NumEntries {
			return fmt.Errorf("store: legacy layer %d has %d entries, want %d", i+1, len(layer), holtek.NumEntries)
		}
	}
	if p.Buttons == (holtek.Table{}) {
		for i, entry := range layers[0] {
			p.Buttons[i] = entry
		}
	}
	return nil
}

// migrateLegacyButtons converts a button table from an older profile. The
// former app default was the Argus reference layout, not the SM809 factory
// layout; an untouched old default is upgraded to the captured SM809 table.
// User-modified tables are preserved. Protected-button violations are handled
// separately: local legacy data is repaired on open, while imports and saves
// of the current format are rejected by ValidateForWrite.
func migrateLegacyButtons(t holtek.Table) holtek.Table {
	if t.Equal(holtek.LegacyArgusDefaultTable()) {
		return holtek.DefaultButtonTable()
	}
	return t
}

// repairLegacyProtectedButtons restores the essential clicks in older local
// profiles, which could have stored a reassignment before the lock existed.
func repairLegacyProtectedButtons(t holtek.Table) holtek.Table {
	left, _ := holtek.LockedButtonAction(holtek.ProtectedLeftButton)
	right, _ := holtek.LockedButtonAction(holtek.ProtectedRightButton)
	leftSlot, _ := holtek.SlotForPhysicalButton(holtek.ProtectedLeftButton)
	rightSlot, _ := holtek.SlotForPhysicalButton(holtek.ProtectedRightButton)
	out := t
	out[leftSlot-1] = left
	out[rightSlot-1] = right
	return out
}

func validateData(d *Data) error {
	if d.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported schema version %d (this build supports %d)", d.SchemaVersion, SchemaVersion)
	}
	if len(d.Profiles) == 0 {
		return errors.New("store contains no profiles")
	}
	ids := map[string]bool{}
	names := map[string]bool{}
	for i := range d.Profiles {
		p := &d.Profiles[i]
		if err := validateProfile(p); err != nil {
			return fmt.Errorf("profile %q: %w", p.Name, err)
		}
		if ids[p.ID] {
			return fmt.Errorf("duplicate profile id %q", p.ID)
		}
		if names[strings.ToLower(p.Name)] {
			return fmt.Errorf("duplicate profile name %q", p.Name)
		}
		ids[p.ID] = true
		names[strings.ToLower(p.Name)] = true
	}
	if d.Settings.ActiveProfile == "" || !ids[d.Settings.ActiveProfile] {
		return errors.New("active profile does not exist")
	}
	switch d.Settings.Theme {
	case "":
		d.Settings.Theme = "system"
	case "system", "dark", "light":
	default:
		return fmt.Errorf("unsupported theme %q", d.Settings.Theme)
	}
	return nil
}

func validateProfile(p *Profile) error {
	if p == nil {
		return errors.New("empty profile")
	}
	if strings.TrimSpace(p.ID) == "" {
		return errors.New("profile ID is empty")
	}
	if err := validateName(p.Name); err != nil {
		return err
	}
	switch p.ConfigVersion {
	case 0:
		// Older profiles predate the performance/lighting fields and the
		// single active button table. Fill in the captured defaults and
		// migrate the first legacy layer table.
		p.ConfigVersion = ProfileConfigVersion
		p.Performance = holtek.DefaultPerformanceConfig()
		p.Lighting = holtek.DefaultLightingConfig()
		p.Buttons = migrateLegacyButtons(p.Buttons)
	case 1:
		// Version 1 had two layers and the former Argus reference defaults.
		// Keep the active (first) table and migrate it.
		p.ConfigVersion = ProfileConfigVersion
		p.Buttons = migrateLegacyButtons(p.Buttons)
	case ProfileConfigVersion:
	default:
		return fmt.Errorf("unsupported profile config version %d (this build supports %d)", p.ConfigVersion, ProfileConfigVersion)
	}
	if err := holtek.ValidatePerformanceConfig(p.Performance); err != nil {
		return fmt.Errorf("performance: %w", err)
	}
	if err := holtek.ValidateLightingConfig(p.Lighting); err != nil {
		return fmt.Errorf("lighting: %w", err)
	}
	if err := holtek.ValidateForWrite(p.Buttons); err != nil {
		return err
	}
	return nil
}

func validateName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("profile name is empty")
	}
	if utf8.RuneCountInString(name) > MaxNameRunes {
		return fmt.Errorf("profile name is longer than %d characters", MaxNameRunes)
	}
	if strings.ContainsAny(name, "\r\n\t\x00") {
		return errors.New("profile name contains control characters")
	}
	return nil
}

// Snapshot returns a deep copy of the store data.
func (s *Store) Snapshot() Data {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneData(s.data)
}

func cloneData(d Data) Data {
	out := d
	out.Profiles = make([]Profile, len(d.Profiles))
	for i := range d.Profiles {
		out.Profiles[i] = cloneProfile(d.Profiles[i])
	}
	return out
}

func cloneProfile(p Profile) Profile {
	out := p
	return out
}

// Profile returns a copy of one profile.
func (s *Store) Profile(id string) (Profile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.data.Profiles {
		if p.ID == id {
			return cloneProfile(p), true
		}
	}
	return Profile{}, false
}

// ActiveProfile returns the selected software profile.
func (s *Store) ActiveProfile() (Profile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.data.Profiles {
		if p.ID == s.data.Settings.ActiveProfile {
			return cloneProfile(p), true
		}
	}
	return Profile{}, false
}

// Create adds a profile with the captured SM809 factory button table.
func (s *Store) Create(name string) (Profile, error) {
	name = strings.TrimSpace(name)
	if err := validateName(name); err != nil {
		return Profile{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nameTakenLocked(name, "") {
		return Profile{}, ErrNameTaken
	}
	now := time.Now().UTC()
	p, err := referenceProfile(newID(), name, now)
	if err != nil {
		return Profile{}, err
	}
	s.data.Profiles = append(s.data.Profiles, p)
	if s.data.Settings.ActiveProfile == "" {
		s.data.Settings.ActiveProfile = p.ID
	}
	return p, s.writeLocked()
}

// SaveProfile replaces the editable fields of an existing profile.
func (s *Store) SaveProfile(p Profile) (Profile, error) {
	if err := validateProfile(&p); err != nil {
		return Profile{}, err
	}
	p.Name = strings.TrimSpace(p.Name)
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Profiles {
		existing := &s.data.Profiles[i]
		if existing.ID != p.ID {
			continue
		}
		if s.nameTakenLocked(p.Name, p.ID) {
			return Profile{}, ErrNameTaken
		}
		p.CreatedAt = existing.CreatedAt
		p.UpdatedAt = time.Now().UTC()
		*existing = p
		return cloneProfile(p), s.writeLocked()
	}
	return Profile{}, ErrNotFound
}

// Rename changes only a profile's name.
func (s *Store) Rename(id, name string) (Profile, error) {
	name = strings.TrimSpace(name)
	if err := validateName(name); err != nil {
		return Profile{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Profiles {
		p := &s.data.Profiles[i]
		if p.ID != id {
			continue
		}
		if s.nameTakenLocked(name, id) {
			return Profile{}, ErrNameTaken
		}
		p.Name = name
		p.UpdatedAt = time.Now().UTC()
		return cloneProfile(*p), s.writeLocked()
	}
	return Profile{}, ErrNotFound
}

// Duplicate copies a profile under a new unique-looking name and ID.
func (s *Store) Duplicate(id, name string) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	src, ok := s.profileLocked(id)
	if !ok {
		return Profile{}, ErrNotFound
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = s.uniqueNameLocked(src.Name)
	}
	if err := validateName(name); err != nil {
		return Profile{}, err
	}
	if s.nameTakenLocked(name, "") {
		return Profile{}, ErrNameTaken
	}
	now := time.Now().UTC()
	p := Profile{ID: newID(), Name: name, Buttons: src.Buttons, ConfigVersion: src.ConfigVersion, Performance: src.Performance, Lighting: src.Lighting, CreatedAt: now, UpdatedAt: now}
	s.data.Profiles = append(s.data.Profiles, p)
	return cloneProfile(p), s.writeLocked()
}

// Delete removes a profile unless it is the last one. A backup is made first.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i := range s.data.Profiles {
		if s.data.Profiles[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ErrNotFound
	}
	if len(s.data.Profiles) == 1 {
		return ErrLast
	}
	if _, err := s.backupLocked("pre-delete"); err != nil {
		return err
	}
	s.data.Profiles = append(s.data.Profiles[:idx], s.data.Profiles[idx+1:]...)
	if s.data.Settings.ActiveProfile == id {
		s.data.Settings.ActiveProfile = s.data.Profiles[0].ID
	}
	return s.writeLocked()
}

// Reset restores a profile's button table to the captured SM809 factory
// defaults and its feature settings to their captured defaults after making a
// backup. It is a local-profile operation, not a hardware factory reset, and
// it is not applied until the user chooses to write.
func (s *Store) Reset(id string) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Profiles {
		p := &s.data.Profiles[i]
		if p.ID != id {
			continue
		}
		if _, err := s.backupLocked("pre-reset"); err != nil {
			return Profile{}, err
		}
		p.Buttons = holtek.DefaultButtonTable()
		p.ConfigVersion = ProfileConfigVersion
		p.Performance = holtek.DefaultPerformanceConfig()
		p.Lighting = holtek.DefaultLightingConfig()
		p.UpdatedAt = time.Now().UTC()
		return cloneProfile(*p), s.writeLocked()
	}
	return Profile{}, ErrNotFound
}

// SetActive selects the profile edited/applied by the UI. It does not write
// the device.
func (s *Store) SetActive(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.profileLocked(id); !ok {
		return ErrNotFound
	}
	s.data.Settings.ActiveProfile = id
	return s.writeLocked()
}

// SetSelectedDevice remembers which USB device is selected.
func (s *Store) SetSelectedDevice(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Settings.SelectedDevice = id
	return s.writeLocked()
}

// SetTheme persists the UI theme preference. The values are system, dark and
// light; the client is responsible for resolving system.
func (s *Store) SetTheme(theme string) error {
	switch theme {
	case "system", "dark", "light":
	default:
		return fmt.Errorf("store: unsupported theme %q", theme)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Settings.Theme = theme
	return s.writeLocked()
}

// Export returns a portable single-profile object.
func (s *Store) Export(id string) (ProfileExport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.profileLocked(id)
	if !ok {
		return ProfileExport{}, ErrNotFound
	}
	return ProfileExport{Format: ProfileExportFormat, SchemaVersion: ProfileExportSchema, Profile: cloneProfile(p)}, nil
}

// Import adds a profile from a portable export. A new ID is always assigned;
// a colliding name gets a numeric suffix so no existing profile is replaced.
func (s *Store) Import(raw []byte) (Profile, error) {
	var in ProfileExport
	if err := json.Unmarshal(raw, &in); err != nil {
		return Profile{}, fmt.Errorf("store: import is not valid JSON: %w", err)
	}
	if in.Format != ProfileExportFormat {
		return Profile{}, fmt.Errorf("store: unsupported import format %q", in.Format)
	}
	if in.SchemaVersion != ProfileExportSchema {
		return Profile{}, fmt.Errorf("store: unsupported import schema version %d", in.SchemaVersion)
	}
	if err := validateProfile(&in.Profile); err != nil {
		return Profile{}, fmt.Errorf("store: imported profile: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	name := strings.TrimSpace(in.Profile.Name)
	if s.nameTakenLocked(name, "") {
		name = s.uniqueNameLocked(name)
	}
	now := time.Now().UTC()
	p := Profile{
		ID:            newID(),
		Name:          name,
		Buttons:       in.Profile.Buttons,
		ConfigVersion: in.Profile.ConfigVersion,
		Performance:   in.Profile.Performance,
		Lighting:      in.Profile.Lighting,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	s.data.Profiles = append(s.data.Profiles, p)
	return cloneProfile(p), s.writeLocked()
}

func (s *Store) profileLocked(id string) (Profile, bool) {
	for _, p := range s.data.Profiles {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}

func (s *Store) nameTakenLocked(name, ignoreID string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, p := range s.data.Profiles {
		if p.ID != ignoreID && strings.ToLower(strings.TrimSpace(p.Name)) == name {
			return true
		}
	}
	return false
}

func (s *Store) uniqueNameLocked(base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "Profile"
	}
	if !s.nameTakenLocked(base, "") {
		return base
	}
	for n := 2; ; n++ {
		candidate := fmt.Sprintf("%s (%d)", base, n)
		if !s.nameTakenLocked(candidate, "") {
			return candidate
		}
	}
}

func newID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand failing is not expected; time-based fallback still keeps
		// IDs unique within one process enough for profile bookkeeping.
		return fmt.Sprintf("profile-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func (s *Store) writeLocked() error {
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("store: encode: %w", err)
	}
	raw = append(raw, '\n')
	if err := writeFileAtomic(s.path, raw, 0o600); err != nil {
		return fmt.Errorf("store: save: %w", err)
	}
	return nil
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// Backup writes a timestamped copy of the current store and prunes old
// backups. The reason appears only in the filename.
func (s *Store) Backup(reason string) (BackupInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.backupLocked(reason)
}

func sanitizeReason(reason string) string {
	reason = strings.ToLower(strings.TrimSpace(reason))
	var b strings.Builder
	for _, r := range reason {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
			continue
		}
		if r == ' ' || r == '_' {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "backup"
	}
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

func (s *Store) backupLocked(reason string) (BackupInfo, error) {
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return BackupInfo{}, err
	}
	raw = append(raw, '\n')
	now := time.Now().UTC()
	name := fmt.Sprintf("store-%s-%s.json", now.Format("20060102-150405.000000000"), sanitizeReason(reason))
	path := filepath.Join(s.backupDir, name)
	if err := writeFileAtomic(path, raw, 0o600); err != nil {
		return BackupInfo{}, err
	}
	_ = s.pruneBackupsLocked()
	info, _ := os.Stat(path)
	bi := BackupInfo{Name: name, Reason: sanitizeReason(reason), Modified: now}
	if info != nil {
		bi.Size = info.Size()
	}
	return bi, nil
}

func (s *Store) pruneBackupsLocked() error {
	entries, err := os.ReadDir(s.backupDir)
	if err != nil {
		return err
	}
	var files []BackupInfo
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "store-") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, BackupInfo{Name: e.Name(), Size: info.Size(), Modified: info.ModTime()})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Modified.After(files[j].Modified) })
	for i := MaxBackups; i < len(files); i++ {
		_ = os.Remove(filepath.Join(s.backupDir, files[i].Name))
	}
	return nil
}

// Backups lists full-store backups, newest first.
func (s *Store) Backups() ([]BackupInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entries, err := os.ReadDir(s.backupDir)
	if err != nil {
		return nil, err
	}
	out := make([]BackupInfo, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "store-") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		reason := ""
		// store-YYYYMMDD-HHMMSS.nnnnnnnnn-reason.json
		if parts := strings.SplitN(strings.TrimSuffix(e.Name(), ".json"), "-", 4); len(parts) == 4 {
			reason = parts[3]
		}
		out = append(out, BackupInfo{Name: e.Name(), Reason: reason, Size: info.Size(), Modified: info.ModTime()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Modified.After(out[j].Modified) })
	return out, nil
}

// RestoreBackup replaces the store with a validated backup. The current store
// is backed up first so the restore itself can be undone.
func (s *Store) RestoreBackup(name string) (Data, error) {
	if name != filepath.Base(name) || name == "." || name == ".." {
		return Data{}, errors.New("store: invalid backup name")
	}
	raw, err := os.ReadFile(filepath.Join(s.backupDir, name))
	if err != nil {
		return Data{}, err
	}
	var d Data
	if err := json.Unmarshal(raw, &d); err != nil {
		return Data{}, fmt.Errorf("store: backup is not valid JSON: %w", err)
	}
	if err := validateData(&d); err != nil {
		return Data{}, fmt.Errorf("store: backup: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.backupLocked("pre-restore"); err != nil {
		return Data{}, err
	}
	s.data = d
	if err := s.writeLocked(); err != nil {
		return Data{}, err
	}
	return cloneData(s.data), nil
}
