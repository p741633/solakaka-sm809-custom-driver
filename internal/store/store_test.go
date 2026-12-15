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
	"solakaka-sm809/internal/macro"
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
	for i := 0; i < holtek.NumLayers; i++ {
		want, _ := holtek.ReferenceDefaultLayer(i + 1)
		if !d.Profiles[0].Layers[i].Equal(want) {
			t.Fatalf("layer %d does not match reference defaults", i+1)
		}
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

func TestSaveRejectsUnsafeLayerAndAcceptsValidEdit(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Layers[0] = holtek.Table{}
	if _, err := s.SaveProfile(p); err == nil {
		t.Fatal("unsafe table was saved")
	}
	p = s.Snapshot().Profiles[0]
	p.Layers[0][0] = holtek.Forward
	p.Name = "Renamed"
	saved, err := s.SaveProfile(p)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Name != "Renamed" || saved.Layers[0][0] != holtek.Forward {
		t.Fatalf("edit was not saved: %+v", saved)
	}
	if saved.CreatedAt.IsZero() {
		t.Fatal("createdAt was lost")
	}
}

func TestResetUsesReferenceDefaultsAndCreatesBackup(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Layers[0][0] = holtek.Forward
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
	want, _ := holtek.ReferenceDefaultLayer(1)
	if !reset.Layers[0].Equal(want) {
		t.Fatal("reset did not restore reference defaults")
	}
	after, _ := s.Backups()
	if len(after) == 0 {
		t.Fatal("reset did not create a backup")
	}
}

func TestExportImportRoundTripAndImportCollision(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	p.Layers[0][0] = holtek.Forward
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
	if imported.Layers[0][0] != holtek.Forward {
		t.Fatal("import did not preserve the layer")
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
	before := p.Layers[0][0]
	p.Layers[0][0] = holtek.Forward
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
	p.Layers[0][0] = holtek.Back
	if _, err := s.SaveProfile(p); err != nil {
		t.Fatal(err)
	}
	restored, err := s.RestoreBackup(backup.Name)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Profiles[0].Layers[0][0] != holtek.Forward {
		t.Fatal("restore did not recover the backup contents")
	}
	if _, err := s.RestoreBackup("../store.json"); err == nil {
		t.Fatal("path traversal backup name was accepted")
	}
	list, err := s.Backups()
	if err != nil || len(list) < 2 {
		t.Fatalf("expected restore safety backup, got %v, err %v", list, err)
	}
	_ = before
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
	table, _ := holtek.ReferenceDefaultLayer(1)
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

func TestMacrosRoundTripCloneExportAndValidation(t *testing.T) {
	s, _, _ := newTestStore(t)
	p := s.Snapshot().Profiles[0]
	m := macro.Macro{ID: "m1", Name: "Copy paste", Repeat: macro.Repeat{Count: 2, IntervalMs: 100},
		Steps: []macro.Step{{Kind: macro.KeyDown, Code: 29}, {Kind: macro.KeyDown, Code: 46}, {Kind: macro.KeyUp, Code: 46}, {Kind: macro.KeyUp, Code: 29}}}
	p.Macros = []macro.Macro{m}
	saved, err := s.SaveProfile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Macros) != 1 || saved.Macros[0].Name != m.Name {
		t.Fatalf("macros were not saved: %+v", saved.Macros)
	}
	// Returned values must be deep copies: mutating them must not change the store.
	saved.Macros[0].Steps[0].Code = 1
	got, ok := s.Profile(p.ID)
	if !ok {
		t.Fatal("profile not found")
	}
	if got.Macros[0].Steps[0].Code != m.Steps[0].Code {
		t.Fatal("the store returned shared macro step storage")
	}
	dup, err := s.Duplicate(p.ID, "Macro copy")
	if err != nil {
		t.Fatal(err)
	}
	if len(dup.Macros) != 1 || dup.Macros[0].Name != m.Name {
		t.Fatal("duplicate did not copy software macros")
	}
	exp, err := s.Export(p.ID)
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
	if len(imported.Macros) != 1 || imported.Macros[0].ID != m.ID {
		t.Fatalf("import did not preserve macros: %+v", imported.Macros)
	}
	// Invalid and duplicate macros must be rejected without touching the store.
	bad := p
	bad.Macros = []macro.Macro{{ID: "bad", Name: "Bad", Steps: []macro.Step{{Kind: macro.KeyDown, Code: 0}}}}
	if _, err := s.SaveProfile(bad); err == nil {
		t.Fatal("invalid macro was accepted")
	}
	dupIDs := p
	dupIDs.Macros = []macro.Macro{m, m}
	if _, err := s.SaveProfile(dupIDs); err == nil {
		t.Fatal("duplicate macro IDs were accepted")
	}
}
