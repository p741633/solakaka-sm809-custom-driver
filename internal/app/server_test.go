package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"solakaka-sm809/internal/device"
	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/platform"
	"solakaka-sm809/internal/store"
	"solakaka-sm809/internal/usb"
)

type appTestEnv struct {
	srv     *Server
	st      *store.Store
	journal *store.Journal
	mock    *device.MockBackend
	manager *device.Manager
}

func newAppTestEnv(t *testing.T, backend device.Backend, mock *device.MockBackend) *appTestEnv {
	return newAppTestEnvWithKWin(t, backend, mock, nil)
}

func newAppTestEnvWithKWin(t *testing.T, backend device.Backend, mock *device.MockBackend, kwin *platform.KWin) *appTestEnv {
	t.Helper()
	dir := t.TempDir()
	backupDir := filepath.Join(dir, "backups")
	st, err := store.Open(filepath.Join(dir, "config", "store.json"), backupDir)
	if err != nil {
		t.Fatal(err)
	}
	journal, err := store.OpenJournal(filepath.Join(dir, "state", "last-written.json"))
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	manager := device.NewManager(backend, log, "")
	if err := manager.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	srv, err := NewServer(Options{
		Store: st, Journal: journal, Manager: manager,
		Paths:   platform.Paths{BackupDir: backupDir, ConfigDir: filepath.Join(dir, "config"), StateDir: filepath.Join(dir, "state")},
		Version: "test-version", Log: log,
		System: &platform.SystemInfo{AppVersion: "test-version", SessionType: "test"},
		KWin:   kwin,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Close(context.Background()) })
	return &appTestEnv{srv: srv, st: st, journal: journal, mock: mock, manager: manager}
}

func (e *appTestEnv) request(method, path string, body any, token string) *httptest.ResponseRecorder {
	var r io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		r = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, "/api/"+path, r)
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	rec := httptest.NewRecorder()
	e.srv.handleAPI(rec, req)
	return rec
}

func (e *appTestEnv) post(path string, body any) *httptest.ResponseRecorder {
	return e.request(http.MethodPost, path, body, e.srv.token)
}

func (e *appTestEnv) get(path string) *httptest.ResponseRecorder {
	return e.request(http.MethodGet, path, nil, e.srv.token)
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("cannot decode %q: %v", rec.Body.String(), err)
	}
	return out
}

func TestStartupServesStateWithoutWriting(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	rec := env.get("all")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	all := decode[AllView](t, rec)
	if all.Version != "test-version" {
		t.Fatalf("version = %q", all.Version)
	}
	if all.State.Theme != "system" {
		t.Fatalf("default theme = %q", all.State.Theme)
	}
	if all.State.Device.WriteGate != "mock" || !all.State.Mock {
		t.Fatalf("unexpected device state: gate=%q mock=%v", all.State.Device.WriteGate, all.State.Mock)
	}
	if len(all.Profiles) != 1 || all.ActiveProfile != all.Profiles[0].ID {
		t.Fatalf("unexpected profiles: %+v", all.Profiles)
	}
	if len(all.Actions) == 0 || len(all.State.Capabilities) == 0 {
		t.Fatal("action catalog or capability matrix is empty")
	}
	if len(mock.Writes) != 0 {
		t.Fatalf("startup performed %d mock writes", len(mock.Writes))
	}
}

func TestAPIRequiresToken(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	rec := env.request(http.MethodGet, "state", nil, "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status without token = %d", rec.Code)
	}
	rec = env.request(http.MethodGet, "state", nil, "wrong")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status with wrong token = %d", rec.Code)
	}
}

func TestApplyRequiresExplicitAcknowledgement(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	profile := env.st.Snapshot().Profiles[0]
	rec := env.post("profile/apply", map[string]any{"id": profile.ID, "layer": 1, "acknowledge": false})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if len(mock.Writes) != 0 {
		t.Fatal("unconfirmed write reached the device backend")
	}
	got := decode[errorResponse](t, rec)
	if got.Code != "not-acknowledged" {
		t.Fatalf("error code = %q", got.Code)
	}
}

func TestMockApplyIsClearlySimulatedAndRecorded(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	profile := env.st.Snapshot().Profiles[0]
	rec := env.post("profile/apply", map[string]any{"id": profile.ID, "layer": 1, "acknowledge": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	res := decode[ApplyResult](t, rec)
	if res.Outcome != "mock-transfer-simulated" || !res.Mock {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.State != OpMock {
		t.Fatalf("mock result state = %q, want %q", res.State, OpMock)
	}
	if strings.Contains(strings.ToLower(res.Message), "success") {
		t.Fatalf("mock result uses a success claim: %q", res.Message)
	}
	if len(mock.Writes) != 1 {
		t.Fatalf("mock writes = %d", len(mock.Writes))
	}
	fingerprint := env.manager.SelectedFingerprint()
	record, ok := env.journal.Lookup(fingerprint, 1)
	if !ok {
		t.Fatal("app-side write record was not saved")
	}
	if record.Outcome != "mock-transfer-simulated" || record.ProfileID != profile.ID {
		t.Fatalf("journal record = %+v", record)
	}
	state := decode[StateView](t, env.get("state"))
	if len(state.Layers) != 2 || !state.Layers[0].HasRecord || !state.Layers[0].Matches {
		t.Fatalf("state layers after mock write = %+v", state.Layers)
	}
	if len(state.Layers[0].ChangedSlots) != 0 {
		t.Fatalf("unchanged layer reports changed slots: %v", state.Layers[0].ChangedSlots)
	}
}

func TestApplyRequiresActiveProfileAndValidLayer(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	created, err := env.st.Create("Second")
	if err != nil {
		t.Fatal(err)
	}
	rec := env.post("profile/apply", map[string]any{"id": created.ID, "layer": 1, "acknowledge": true})
	if rec.Code != http.StatusConflict {
		t.Fatalf("inactive profile apply status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := decode[errorResponse](t, rec); got.Code != "not-active-profile" {
		t.Fatalf("error code = %q", got.Code)
	}
	active := env.st.Snapshot().Settings.ActiveProfile
	rec = env.post("profile/apply", map[string]any{"id": active, "layer": 9, "acknowledge": true})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid layer status = %d", rec.Code)
	}
	if len(mock.Writes) != 0 {
		t.Fatal("invalid apply reached the backend")
	}
}

type failingBackend struct {
	mock       *device.MockBackend
	err        error
	writeCalls int
}

func (f *failingBackend) IsMock() bool { return true }
func (f *failingBackend) Scan() ([]usb.Device, error) {
	return (&device.MockBackend{}).Scan()
}

func (f *failingBackend) Verify(ctx context.Context, d usb.Device) device.Compatibility {
	return device.Compatibility{State: "mock", Detail: "failing test backend"}
}
func (f *failingBackend) WriteLayer(ctx context.Context, d usb.Device, layer int, table holtek.Table) error {
	f.writeCalls++
	return f.err
}

func (f *failingBackend) ReadFeature(ctx context.Context, d usb.Device) (device.FeatureProbe, error) {
	return device.FeatureProbe{}, errors.New("not used in this test")
}

func (f *failingBackend) ProbeHandshake(ctx context.Context, d usb.Device) (device.FeatureProbe, error) {
	return device.FeatureProbe{}, errors.New("not used in this test")
}

func TestWriteFailureDuringTransferIsReportedAsUnknownState(t *testing.T) {
	backend := &failingBackend{err: &holtek.StepError{Step: "button-table commit", Err: errors.New("usb timeout")}}
	env := newAppTestEnv(t, backend, nil)
	profile := env.st.Snapshot().Profiles[0]
	rec := env.post("profile/apply", map[string]any{"id": profile.ID, "layer": 1, "acknowledge": true})
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	got := decode[errorResponse](t, rec)
	if got.Code != "write-failed-device-state-unknown" {
		t.Fatalf("error code = %q, detail %q", got.Code, got.Error)
	}
	if !strings.Contains(got.Error, "state is unknown") {
		t.Fatalf("error does not explain unknown state: %q", got.Error)
	}
	if backend.writeCalls != 1 {
		t.Fatalf("write calls = %d", backend.writeCalls)
	}
	if _, ok := env.journal.Lookup(env.manager.SelectedFingerprint(), 1); ok {
		t.Fatal("failed transfer was recorded as written")
	}
}

func TestThemePersistsInStore(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	rec := env.post("settings/theme", map[string]string{"theme": "light"})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := env.st.Snapshot().Settings.Theme; got != "light" {
		t.Fatalf("stored theme = %q", got)
	}
	rec = env.post("settings/theme", map[string]string{"theme": "sepia"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid theme status = %d", rec.Code)
	}
}

func TestProfileLifecycleThroughAPI(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	rec := env.post("profile/create", map[string]string{"name": "Work"})
	if rec.Code != http.StatusOK {
		t.Fatalf("create status = %d: %s", rec.Code, rec.Body.String())
	}
	created := decode[struct {
		Profile store.Profile `json:"profile"`
	}](t, rec).Profile
	if created.Name != "Work" {
		t.Fatalf("created profile = %+v", created)
	}
	rec = env.post("profile/activate", map[string]string{"id": created.ID})
	if rec.Code != http.StatusOK {
		t.Fatalf("activate status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := env.st.Snapshot().Settings.ActiveProfile; got != created.ID {
		t.Fatalf("active profile = %q", got)
	}
	created.Layers[0][0] = holtek.Forward
	rec = env.post("profile/save", map[string]any{"profile": created})
	if rec.Code != http.StatusOK {
		t.Fatalf("save status = %d: %s", rec.Code, rec.Body.String())
	}
	saved, _ := env.st.Profile(created.ID)
	if saved.Layers[0][0] != holtek.Forward {
		t.Fatal("profile edit was not saved through the API")
	}
	// An unsafe edit is rejected before it can be stored or written.
	saved.Layers[0] = holtek.Table{}
	rec = env.post("profile/save", map[string]any{"profile": saved})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unsafe save status = %d", rec.Code)
	}
}

func TestExportAndImportThroughAPI(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	profile := env.st.Snapshot().Profiles[0]
	rec := env.post("profile/export", map[string]string{"id": profile.ID})
	if rec.Code != http.StatusOK {
		t.Fatalf("export status = %d: %s", rec.Code, rec.Body.String())
	}
	exp := decode[struct {
		Filename string `json:"filename"`
		Content  string `json:"content"`
	}](t, rec)
	if !strings.HasSuffix(exp.Filename, ".json") || !strings.Contains(exp.Content, "solakaka-sm809-profile") {
		t.Fatalf("unexpected export: %+v", exp)
	}
	rec = env.post("profile/import", map[string]string{"text": exp.Content})
	if rec.Code != http.StatusOK {
		t.Fatalf("import status = %d: %s", rec.Code, rec.Body.String())
	}
	imported := decode[struct {
		Profile store.Profile `json:"profile"`
	}](t, rec).Profile
	if imported.ID == profile.ID || !strings.HasPrefix(imported.Name, profile.Name) {
		t.Fatalf("imported profile = %+v", imported)
	}
}
