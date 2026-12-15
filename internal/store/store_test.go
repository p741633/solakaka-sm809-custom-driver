package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"solakaka-sm809/internal/holtek"
)

func newTestStore(t *testing.T) (*Store, string, string) {
	t.Helper()
	dir := t.TempDir()
	storePath := filepath.Join(dir, "config", "store.json")
	backupDir := filepath.Join(dir, "backups")
	s, err := Open(storePath, backupDir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return s, storePath, backupDir
}

func TestOpenCreatesDefaultProfile(t *testing.T) {
	s, path, _ := newTestStore(t)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("store file was not created: %v", err)
	}
	d := s.Snapshot()
	if d.SchemaVersion != SchemaVersion {
		t.Fatalf("schema = %d", d.SchemaVersion)
	}
	if len(d.Profiles) != 1 || d.Profiles[0].Name != "Default" || d.Settings.ActiveProfile != d.Profiles[0].ID {
		t.Fatalf("unexpected initial data: %+v", d)
	}
	if want := holtek.DefaultButtonTable(); !d.Profiles[0].Buttons.Equal(want) {
		t.Fatalf("default button table does not match the captured SM809 defaults")
	}
}

func TestOpenRejectsInvalidStoreWithoutOverwriting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "store.json")
	const original = `{"schemaVersion":999,"profiles":[]}`
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path, filepath.Join(dir, "backups")); err == nil {
		t.Fatal("unsupported schema version was accepted")
	}
	got, _ := os.ReadFile(path)
	if string(got) != original {
		t.Fatal("Open overwrote the invalid store")
	}
}

func TestCreateRenameDuplicateAndNameChecks(t *testing.T) {
	s, _, _ := newTestStore(t)
	if _, err := s.Create("Default"); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("duplicate create error = %v", err)
	}
	if _, err := s.Create("  "); err == nil {
		t.Fatal("empty name was accepted")
	}
	p, err := s.Create("Work")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Rename(p.ID, "default"); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("case-insensitive rename error = %v", err)
	}
	if _, err := s.Rename(p.ID, "Office"); err != nil {
		t.Fatal(err)
	}
	dup, err := s.Duplicate(p.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if dup.Name != "Office (2)" {
		t.Fatalf("duplicate name = %q, want Office (2)", dup.Name)
	}
	if dup.ID == p.ID {
		t.Fatal("duplicate reused the source ID")
	}
}

func TestDeleteProtectsLastAndFallsBackActive(t *testing.T) {
	s, _, _ := newTestStore(t)
	first := s.Snapshot().Profiles[0]
	if err := s.Delete(first.ID); !errors.Is(err, ErrLast) {
		t.Fatalf("deleting last profile error = %v", err)
	}
	second, err := s.Create("Second")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetActive(second.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(second.ID); err != nil {
		t.Fatal(err)
	}
	if got := s.Snapshot().Settings.ActiveProfile; got != first.ID {
		t.Fatalf("active profile = %q after deleting active", got)
	}
}

func TestSaveRejectsUnsafeTableAndAcceptsValidEdit(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Buttons = holtek.Table{}
	if _, err := s.SaveProfile(p); err == nil {
		t.Fatal("unsafe table was saved")
	}
	p = s.Snapshot().Profiles[0]
	p.Buttons[4] = holtek.Forward
	p.Name = "Renamed"
	saved, err := s.SaveProfile(p)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Name != "Renamed" || saved.Buttons[4] != holtek.Forward {
		t.Fatalf("edit was not saved: %+v", saved)
	}
	if saved.CreatedAt.IsZero() {
		t.Fatal("createdAt was lost")
	}
}

func TestResetUsesReferenceDefaultsAndCreatesBackup(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Buttons[4] = holtek.Forward
	if _, err := s.SaveProfile(p); err != nil {
		t.Fatal(err)
	}
	before, _ := s.Backups()
	if len(before) != 0 {
		t.Fatalf("unexpected backups before reset: %v", before)
	}
	reset, err := s.Reset(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if want := holtek.DefaultButtonTable(); !reset.Buttons.Equal(want) {
		t.Fatal("reset did not restore the captured SM809 button defaults")
	}
	after, _ := s.Backups()
	if len(after) == 0 {
		t.Fatal("reset did not create a backup")
	}
}

func TestExportImportRoundTripAndImportCollision(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Buttons[4] = holtek.Forward
	saved, err := s.SaveProfile(p)
	if err != nil {
		t.Fatal(err)
	}
	exp, err := s.Export(saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(exp)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := s.Import(raw)
	if err != nil {
		t.Fatal(err)
	}
	if imported.ID == saved.ID {
		t.Fatal("import reused the source ID")
	}
	if imported.Name == saved.Name || !strings.Contains(imported.Name, "(2)") {
		t.Fatalf("import collision name = %q", imported.Name)
	}
	if imported.Buttons[4] != holtek.Forward {
		t.Fatal("import did not preserve the button table")
	}
	if _, err := s.Import([]byte(`{"format":"wrong","schemaVersion":1}`)); err == nil {
		t.Fatal("invalid import format was accepted")
	}
	if _, err := s.Import([]byte(`{"format":"solakaka-sm809-profile","schemaVersion":1,"profile":{"id":"x","name":"Bad","layers":[[],[]]}}`)); err == nil {
		t.Fatal("import with malformed layers was accepted")
	}
}

func TestBackupAndRestore(t *testing.T) {
	s, _, backupDir := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Buttons[4] = holtek.Forward
	if _, err := s.SaveProfile(p); err != nil {
		t.Fatal(err)
	}
	backup, err := s.Backup("test-reason")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(backupDir, backup.Name)); err != nil {
		t.Fatalf("backup file missing: %v", err)
	}
	p.Buttons[4] = holtek.Back
	if _, err := s.SaveProfile(p); err != nil {
		t.Fatal(err)
	}
	restored, err := s.RestoreBackup(backup.Name)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Profiles[0].Buttons[4] != holtek.Forward {
		t.Fatal("restore did not recover the backup contents")
	}
	if _, err := s.RestoreBackup("../store.json"); err == nil {
		t.Fatal("path traversal backup name was accepted")
	}
	list, err := s.Backups()
	if err != nil || len(list) < 2 {
		t.Fatalf("expected restore safety backup, got %v, err %v", list, err)
	}
}

func TestStoreRemainsValidOnDiskAfterManyOperations(t *testing.T) {
	s, path, _ := newTestStore(t)
	for i := 0; i < 5; i++ {
		if _, err := s.Create(fmt.Sprintf("P%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var d Data
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	if err := validateData(&d); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("store file permissions are too broad: %o", info.Mode().Perm())
	}
}

func TestJournalRoundTripAndReplacement(t *testing.T) {
	dir := t.TempDir()
	j, err := OpenJournal(filepath.Join(dir, "last-written.json"))
	if err != nil {
		t.Fatal(err)
	}
	table := holtek.DefaultButtonTable()
	rec := WriteRecord{DeviceID: "usb-2-3.1", ProfileID: "p1", ProfileName: "Default", Layer: 1, Table: table}
	if err := j.Record(rec); err != nil {
		t.Fatal(err)
	}
	if err := j.Record(WriteRecord{DeviceID: "usb-2-3.1", ProfileID: "p2", ProfileName: "Other", Layer: 1, Table: table}); err != nil {
		t.Fatal(err)
	}
	got, ok := j.Lookup("usb-2-3.1", 1)
	if !ok || got.ProfileID != "p2" {
		t.Fatalf("latest record = %+v, %v", got, ok)
	}
	if len(j.Records()) != 1 {
		t.Fatalf("record replacement failed: %d records", len(j.Records()))
	}
	reopened, err := OpenJournal(filepath.Join(dir, "last-written.json"))
	if err != nil {
		t.Fatal(err)
	}
	again, ok := reopened.Lookup("usb-2-3.1", 1)
	if !ok || again.Outcome != OutcomeTransferComplete || again.Digest == "" {
		t.Fatalf("reopened journal record = %+v", again)
	}
	if err := j.Record(WriteRecord{DeviceID: "x", ProfileID: "p", Layer: 3}); err == nil {
		t.Fatal("invalid layer journal record accepted")
	}
}

func TestBackupReasonParsing(t *testing.T) {
	// Keep the list metadata useful; the timestamp itself is the stable part.
	now := time.Now().UTC()
	name := fmt.Sprintf("store-%s-test-reason.json", now.Format("20060102-150405.000000000"))
	parts := strings.SplitN(strings.TrimSuffix(name, ".json"), "-", 4)
	if len(parts) != 4 || parts[3] != "test-reason" {
		t.Fatalf("unexpected backup name layout: %v", parts)
	}
}

func TestThemePersistsAndValidates(t *testing.T) {
	s, path, _ := newTestStore(t)
	if got := s.Snapshot().Settings.Theme; got != "system" {
		t.Fatalf("default theme = %q", got)
	}
	if err := s.SetTheme("light"); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path, filepath.Join(filepath.Dir(path), "backups"))
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Snapshot().Settings.Theme; got != "light" {
		t.Fatalf("persisted theme = %q", got)
	}
	if err := reopened.SetTheme("sepia"); err == nil {
		t.Fatal("unsupported theme was accepted")
	}
}

func TestBackupReasonRoundTrip(t *testing.T) {
	s, _, _ := newTestStore(t)
	backup, err := s.Backup("pre-device-write")
	if err != nil {
		t.Fatal(err)
	}
	list, err := s.Backups()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, b := range list {
		if b.Name == backup.Name {
			found = true
			if b.Reason != "pre-device-write" {
				t.Fatalf("backup reason = %q", b.Reason)
			}
		}
	}
	if !found {
		t.Fatalf("backup %q missing from list", backup.Name)
	}
}

func TestLegacyMacroFieldsAreIgnored(t *testing.T) {
	s, path, backupDir := newTestStore(t)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	legacyMacros := []any{map[string]any{
		"id": "m1", "name": "Legacy macro",
		"steps":  []any{map[string]any{"kind": "key-down", "code": 30}},
		"repeat": map[string]any{"count": 1},
	}}
	profiles, _ := doc["profiles"].([]any)
	for _, rawProfile := range profiles {
		p, _ := rawProfile.(map[string]any)
		p["macros"] = legacyMacros
	}
	raw, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = s

	reopened, err := Open(path, backupDir)
	if err != nil {
		t.Fatalf("Open with legacy macro data: %v", err)
	}
	p := reopened.Snapshot().Profiles[0]
	if p.Name != "Default" {
		t.Fatalf("legacy profile name = %q", p.Name)
	}
	// Saving and exporting a legacy profile must still work and must not
	// write the removed macro field back.
	if _, err := reopened.SaveProfile(p); err != nil {
		t.Fatalf("SaveProfile with legacy macro data: %v", err)
	}
	exp, err := reopened.Export(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err = json.Marshal(exp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"macros"`) {
		t.Fatalf("export retained removed macro field: %s", raw)
	}
	// Importing a profile exported before the removal must ignore the unknown
	// legacy field instead of rejecting the file.
	var legacyExport map[string]any
	if err := json.Unmarshal(raw, &legacyExport); err != nil {
		t.Fatal(err)
	}
	importProfile, _ := legacyExport["profile"].(map[string]any)
	importProfile["macros"] = legacyMacros
	legacyRaw, err := json.Marshal(legacyExport)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.Import(legacyRaw); err != nil {
		t.Fatalf("Import with legacy macro data: %v", err)
	}
}

func TestOpenAddsCapturedFeatureDefaultsToOldProfiles(t *testing.T) {
	s, path, backupDir := newTestStore(t)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	profiles, _ := doc["profiles"].([]any)
	for _, rawProfile := range profiles {
		p, _ := rawProfile.(map[string]any)
		delete(p, "configVersion")
		delete(p, "performance")
		delete(p, "lighting")
	}
	raw, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = s
	reopened, err := Open(path, backupDir)
	if err != nil {
		t.Fatalf("Open with pre-feature profile: %v", err)
	}
	p := reopened.Snapshot().Profiles[0]
	if p.ConfigVersion != ProfileConfigVersion {
		t.Fatalf("config version = %d", p.ConfigVersion)
	}
	wantPerformance := holtek.DefaultPerformanceConfig()
	if p.Performance != wantPerformance {
		t.Fatalf("performance defaults = %+v, want %+v", p.Performance, wantPerformance)
	}
	wantLighting := holtek.DefaultLightingConfig()
	if p.Lighting != wantLighting {
		t.Fatalf("lighting defaults = %+v, want %+v", p.Lighting, wantLighting)
	}
}

func TestSavePreservesPerformanceAndLighting(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Performance.PollingRate = 500
	p.Performance.DPI.Stages[0] = 1200
	p.Performance.DPI.ActiveStage = 1
	p.Performance.DPI.Colors[0] = [3]int{1, 2, 3}
	p.Lighting.Mode = 9
	p.Lighting.Brightness = 128
	p.Lighting.Length = 4
	p.Lighting.LoopColor = false
	p.Lighting.FixedColor = [3]int{4, 5, 6}
	saved, err := s.SaveProfile(p)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Performance != p.Performance || saved.Lighting != p.Lighting {
		t.Fatalf("feature settings changed across save: %+v / %+v", saved.Performance, saved.Lighting)
	}
}

func TestSaveAllowsDPIRangeCrossing(t *testing.T) {
	// Captures 59-62 show the official driver moving a stage between the
	// standard and extended ranges. A local profile must be allowed to store
	// those same configurations.
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Performance.DPI.Stages[7] = 12000
	saved, err := s.SaveProfile(p)
	if err != nil {
		t.Fatalf("high-to-low DPI crossing rejected: %v", err)
	}
	if saved.Performance.DPI.Stages[7] != 12000 {
		t.Fatalf("saved DPI stage 8 = %d, want 12000", saved.Performance.DPI.Stages[7])
	}
	p = s.Snapshot().Profiles[0]
	p.Performance.DPI.Stages[6] = 15000
	saved, err = s.SaveProfile(p)
	if err != nil {
		t.Fatalf("low-to-high DPI crossing rejected: %v", err)
	}
	if saved.Performance.DPI.Stages[6] != 15000 {
		t.Fatalf("saved DPI stage 7 = %d, want 15000", saved.Performance.DPI.Stages[6])
	}
}

func TestResetRestoresCapturedFeatureDefaults(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Performance.PollingRate = 125
	p.Lighting.Mode = 0
	if _, err := s.SaveProfile(p); err != nil {
		t.Fatal(err)
	}
	reset, err := s.Reset(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reset.Performance != holtek.DefaultPerformanceConfig() || reset.Lighting != holtek.DefaultLightingConfig() {
		t.Fatalf("reset feature config = %+v / %+v", reset.Performance, reset.Lighting)
	}
}

func TestDuplicateAndExportPreserveFeatureFields(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Performance.PollingRate = 250
	p.Performance.DPI.Stages[1] = 1700
	p.Lighting.Mode = 1
	p.Lighting.FixedColor = [3]int{10, 20, 30}
	saved, err := s.SaveProfile(p)
	if err != nil {
		t.Fatal(err)
	}
	dup, err := s.Duplicate(saved.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if dup.Performance != saved.Performance || dup.Lighting != saved.Lighting || dup.ConfigVersion != saved.ConfigVersion {
		t.Fatalf("duplicate lost feature settings: %+v", dup)
	}
	exp, err := s.Export(saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(exp)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := s.Import(raw)
	if err != nil {
		t.Fatal(err)
	}
	if imported.Performance != saved.Performance || imported.Lighting != saved.Lighting {
		t.Fatalf("import lost feature settings: %+v / %+v", imported.Performance, imported.Lighting)
	}
}

func TestSaveRejectsProtectedButtonChanges(t *testing.T) {
	s, _, _ := newTestStore(t)
	for _, tc := range []struct {
		number int
		entry  holtek.Entry
	}{
		{holtek.ProtectedLeftButton, holtek.Forward},
		{holtek.ProtectedRightButton, holtek.Back},
	} {
		p := s.Snapshot().Profiles[0]
		slot, err := holtek.SlotForPhysicalButton(tc.number)
		if err != nil {
			t.Fatal(err)
		}
		p.Buttons[slot-1] = tc.entry
		if _, err := s.SaveProfile(p); err == nil {
			t.Fatalf("changing button %d was accepted", tc.number)
		} else if !strings.Contains(err.Error(), "locked") {
			t.Fatalf("button %d error = %v, want a locked-button explanation", tc.number, err)
		}
	}
	if got := s.Snapshot().Profiles[0].Buttons; !got.Equal(holtek.DefaultButtonTable()) {
		t.Fatal("rejected protected-button edit changed the stored table")
	}
}

func TestImportRejectsProtectedButtonChangesInCurrentFormat(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	slot, err := holtek.SlotForPhysicalButton(holtek.ProtectedLeftButton)
	if err != nil {
		t.Fatal(err)
	}
	p.Buttons[slot-1] = holtek.Forward
	raw, err := json.Marshal(ProfileExport{Format: ProfileExportFormat, SchemaVersion: ProfileExportSchema, Profile: p})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Import(raw); err == nil {
		t.Fatal("import with a changed Button 12 was accepted")
	}
	if len(s.Snapshot().Profiles) != 1 {
		t.Fatal("rejected import was added to the store")
	}
}

func TestImportLegacyLayersMigratesToCapturedDefaults(t *testing.T) {
	s, _, _ := newTestStore(t)
	doc := map[string]any{
		"format":        ProfileExportFormat,
		"schemaVersion": ProfileExportSchema,
		"profile": map[string]any{
			"id":            "legacy",
			"name":          "Legacy",
			"layers":        []any{holtek.LegacyArgusDefaultTable(), holtek.Table{}},
			"configVersion": 1,
			"performance":   holtek.DefaultPerformanceConfig(),
			"lighting":      holtek.DefaultLightingConfig(),
		},
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := s.Import(raw)
	if err != nil {
		t.Fatal(err)
	}
	if want := holtek.DefaultButtonTable(); !imported.Buttons.Equal(want) {
		t.Fatal("legacy reference defaults were not migrated to the captured SM809 defaults")
	}
	exp, err := s.Export(imported.ID)
	if err != nil {
		t.Fatal(err)
	}
	exported, err := json.Marshal(exp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(exported), `"layers"`) {
		t.Fatalf("new export still contains a layers field: %s", exported)
	}
	if !strings.Contains(string(exported), `"buttons"`) {
		t.Fatalf("new export has no buttons field: %s", exported)
	}
}

func TestOpenMigratesLegacyStoreProfile(t *testing.T) {
	_, path, backupDir := newTestStore(t)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, rawProfile := range doc["profiles"].([]any) {
		p := rawProfile.(map[string]any)
		delete(p, "buttons")
		p["layers"] = []any{holtek.LegacyArgusDefaultTable(), holtek.Table{}}
		p["configVersion"] = 1
	}
	raw, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path, backupDir)
	if err != nil {
		t.Fatal(err)
	}
	p := reopened.Snapshot().Profiles[0]
	if want := holtek.DefaultButtonTable(); !p.Buttons.Equal(want) {
		t.Fatal("legacy store was not migrated to the captured SM809 defaults")
	}
	if p.ConfigVersion != ProfileConfigVersion {
		t.Fatalf("migrated config version = %d, want %d", p.ConfigVersion, ProfileConfigVersion)
	}
}

func TestImportLegacyLayersRejectsProtectedButtonChange(t *testing.T) {
	s, _, _ := newTestStore(t)
	table := holtek.DefaultButtonTable()
	slot, err := holtek.SlotForPhysicalButton(holtek.ProtectedLeftButton)
	if err != nil {
		t.Fatal(err)
	}
	table[slot-1] = holtek.Forward
	doc := map[string]any{
		"format":        ProfileExportFormat,
		"schemaVersion": ProfileExportSchema,
		"profile": map[string]any{
			"id":            "legacy-bad",
			"name":          "Legacy bad",
			"layers":        []any{table, holtek.Table{}},
			"configVersion": 1,
			"performance":   holtek.DefaultPerformanceConfig(),
			"lighting":      holtek.DefaultLightingConfig(),
		},
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Import(raw); err == nil {
		t.Fatal("legacy import with a changed Button 12 was accepted")
	}
	if len(s.Snapshot().Profiles) != 1 {
		t.Fatal("rejected legacy import was added to the store")
	}
}
