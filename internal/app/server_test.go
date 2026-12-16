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
	rec := env.post("profile/apply", map[string]any{"id": profile.ID, "acknowledge": false})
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
	rec := env.post("profile/apply", map[string]any{"id": profile.ID, "acknowledge": true})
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
	if !state.ButtonTable.HasRecord || !state.ButtonTable.Matches {
		t.Fatalf("button table state after mock write = %+v", state.ButtonTable)
	}
	if len(state.ButtonTable.ChangedSlots) != 0 {
		t.Fatalf("unchanged table reports changed slots: %v", state.ButtonTable.ChangedSlots)
	}
}

func TestApplyRequiresActiveProfile(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	created, err := env.st.Create("Second")
	if err != nil {
		t.Fatal(err)
	}
	rec := env.post("profile/apply", map[string]any{"id": created.ID, "acknowledge": true})
	if rec.Code != http.StatusConflict {
		t.Fatalf("inactive profile apply status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := decode[errorResponse](t, rec); got.Code != "not-active-profile" {
		t.Fatalf("error code = %q", got.Code)
	}
	if len(mock.Writes) != 0 {
		t.Fatal("inactive profile reached the backend")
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

func (f *failingBackend) ApplyPollingRate(ctx context.Context, d usb.Device, hz int) error {
	f.writeCalls++
	return f.err
}
func (f *failingBackend) ApplyDPI(ctx context.Context, d usb.Device, cfg holtek.DPIConfig) error {
	f.writeCalls++
	return f.err
}
func (f *failingBackend) ApplyLighting(ctx context.Context, d usb.Device, cfg holtek.LightingConfig) error {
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
	rec := env.post("profile/apply", map[string]any{"id": profile.ID, "acknowledge": true})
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
	created.Buttons[4] = holtek.Forward
	rec = env.post("profile/save", map[string]any{"profile": created})
	if rec.Code != http.StatusOK {
		t.Fatalf("save status = %d: %s", rec.Code, rec.Body.String())
	}
	saved, _ := env.st.Profile(created.ID)
	if saved.Buttons[4] != holtek.Forward {
		t.Fatal("profile edit was not saved through the API")
	}
	// An unsafe edit is rejected before it can be stored or written.
	saved.Buttons = holtek.Table{}
	rec = env.post("profile/save", map[string]any{"profile": saved})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unsafe save status = %d", rec.Code)
	}
}

// Switching the active profile is a local store operation. The global header
// selector calls profile/activate, so that endpoint must never touch the
// device and must leave every profile's saved settings intact.
func TestProfileSwitchDoesNotWriteOrOverwriteProfiles(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	first := env.st.Snapshot().Profiles[0]

	rec := env.post("profile/create", map[string]string{"name": "Work"})
	if rec.Code != http.StatusOK {
		t.Fatalf("create status = %d: %s", rec.Code, rec.Body.String())
	}
	work := decode[struct {
		Profile store.Profile `json:"profile"`
	}](t, rec).Profile
	work.Buttons[4] = holtek.Forward
	rec = env.post("profile/save", map[string]any{"profile": work})
	if rec.Code != http.StatusOK {
		t.Fatalf("save status = %d: %s", rec.Code, rec.Body.String())
	}

	for _, id := range []string{work.ID, first.ID, work.ID} {
		rec = env.post("profile/activate", map[string]string{"id": id})
		if rec.Code != http.StatusOK {
			t.Fatalf("activate %q status = %d: %s", id, rec.Code, rec.Body.String())
		}
	}
	all := decode[AllView](t, env.get("all"))
	if all.ActiveProfile != work.ID {
		t.Fatalf("active profile = %q, want %q", all.ActiveProfile, work.ID)
	}
	for _, p := range all.Profiles {
		switch p.ID {
		case work.ID:
			if p.Buttons[4] != holtek.Forward {
				t.Fatal("switching profiles overwrote the Work button table")
			}
		case first.ID:
			if !p.Buttons.Equal(holtek.DefaultButtonTable()) {
				t.Fatal("switching profiles overwrote the first profile's button table")
			}
		}
	}
	if len(mock.Writes)+len(mock.PollingWrites)+len(mock.DPIWrites)+len(mock.LightingWrites) != 0 {
		t.Fatal("switching the active profile sent data to the mouse")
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

func TestAllViewExposesCapturedFeatureDefaults(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	all := decode[AllView](t, env.get("all"))
	if all.PerformanceDefaults.PollingRate != 1000 || all.PerformanceDefaults.DPI.ActiveStage != 2 || all.PerformanceDefaults.DPI.StageCount != 8 {
		t.Fatalf("performance defaults = %+v", all.PerformanceDefaults)
	}
	if all.PerformanceDefaults.DPI.Stages != holtek.DefaultDPIStageValues {
		t.Fatalf("DPI stage defaults = %v", all.PerformanceDefaults.DPI.Stages)
	}
	if all.LightingDefaults.Mode != 4 || all.LightingDefaults.Brightness != 255 || all.LightingDefaults.Frequency != 3 {
		t.Fatalf("lighting defaults = %+v", all.LightingDefaults)
	}
	if len(all.PollingRates) != 4 || len(all.LightingModes) != 12 {
		t.Fatalf("polling rates = %v, lighting modes = %d", all.PollingRates, len(all.LightingModes))
	}
	if all.PollingRates[0] != 125 || all.PollingRates[3] != 1000 {
		t.Fatalf("polling rates = %v", all.PollingRates)
	}
	if all.LightingModes[8].Name != "Slide" || !all.LightingModes[8].UsesBrightness || !all.LightingModes[8].UsesColorMode {
		t.Fatalf("lighting mode 8 = %+v", all.LightingModes[8])
	}
	if !all.LightingModes[9].UsesFrequency || all.LightingModes[9].UsesLength || !all.LightingModes[9].UsesColorMode {
		t.Fatalf("YO-YO mode capability = %+v", all.LightingModes[9])
	}
	if !all.LightingModes[10].UsesFrequency || all.LightingModes[10].UsesLength || all.LightingModes[10].UsesColorMode {
		t.Fatalf("Marbles mode capability = %+v", all.LightingModes[10])
	}
}

func TestMockFeatureApplyEndpointsRequireAcknowledgement(t *testing.T) {
	for _, endpoint := range []string{"profile/apply-polling", "profile/apply-dpi", "profile/apply-lighting"} {
		mock := &device.MockBackend{}
		env := newAppTestEnv(t, mock, mock)
		profile := env.st.Snapshot().Profiles[0]
		rec := env.post(endpoint, map[string]any{"id": profile.ID, "acknowledge": false})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s status = %d: %s", endpoint, rec.Code, rec.Body.String())
		}
		if len(mock.PollingWrites)+len(mock.DPIWrites)+len(mock.LightingWrites) != 0 {
			t.Fatalf("%s sent an unconfirmed feature write", endpoint)
		}
	}
}

func TestMockFeatureApplyEndpointsSendOnlyTheirCommand(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	profile := env.st.Snapshot().Profiles[0]

	rec := env.post("profile/apply-polling", map[string]any{"id": profile.ID, "acknowledge": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("polling status = %d: %s", rec.Code, rec.Body.String())
	}
	res := decode[FeatureApplyResult](t, rec)
	if res.Feature != "polling-rate" || res.Outcome != "mock-transfer-simulated" || res.State != OpMock || !res.Mock {
		t.Fatalf("polling result = %+v", res)
	}
	if len(mock.PollingWrites) != 1 || mock.PollingWrites[0] != 1000 || len(mock.DPIWrites) != 0 || len(mock.LightingWrites) != 0 {
		t.Fatalf("polling wrote wrong features: polling=%v dpi=%v lighting=%v", mock.PollingWrites, mock.DPIWrites, mock.LightingWrites)
	}

	rec = env.post("profile/apply-dpi", map[string]any{"id": profile.ID, "acknowledge": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("DPI status = %d: %s", rec.Code, rec.Body.String())
	}
	if len(mock.DPIWrites) != 1 || mock.DPIWrites[0].ActiveStage != 2 || mock.DPIWrites[0].StageCount != 8 || len(mock.PollingWrites) != 1 || len(mock.LightingWrites) != 0 {
		t.Fatalf("DPI wrote wrong features: %+v", mock.DPIWrites)
	}
	if mock.DPIWrites[0].Stages != holtek.DefaultDPIStageValues {
		t.Fatalf("DPI stages written = %v", mock.DPIWrites[0].Stages)
	}

	rec = env.post("profile/apply-lighting", map[string]any{"id": profile.ID, "acknowledge": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("lighting status = %d: %s", rec.Code, rec.Body.String())
	}
	if len(mock.LightingWrites) != 1 || mock.LightingWrites[0].Mode != 4 || mock.LightingWrites[0].Frequency != 3 || mock.LightingWrites[0].Brightness != 255 {
		t.Fatalf("lighting wrote wrong value: %+v", mock.LightingWrites)
	}
	if len(mock.PollingWrites) != 1 || len(mock.DPIWrites) != 1 {
		t.Fatalf("lighting touched other feature writes: polling=%v dpi=%v", mock.PollingWrites, mock.DPIWrites)
	}
}

func TestFeatureApplyRequiresActiveProfile(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	created, err := env.st.Create("Second")
	if err != nil {
		t.Fatal(err)
	}
	rec := env.post("profile/apply-dpi", map[string]any{"id": created.ID, "acknowledge": true})
	if rec.Code != http.StatusConflict {
		t.Fatalf("inactive profile status = %d: %s", rec.Code, rec.Body.String())
	}
	if len(mock.DPIWrites) != 0 {
		t.Fatal("inactive profile reached the backend")
	}
}

func TestFeatureFailureDuringTransferIsReportedAsUnknownState(t *testing.T) {
	backend := &failingBackend{err: &holtek.StepError{Step: "lighting command (0x0d)", Err: errors.New("usb timeout")}}
	env := newAppTestEnv(t, backend, nil)
	profile := env.st.Snapshot().Profiles[0]
	rec := env.post("profile/apply-lighting", map[string]any{"id": profile.ID, "acknowledge": true})
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	got := decode[errorResponse](t, rec)
	if got.Code != "write-failed-device-state-unknown" {
		t.Fatalf("error code = %q, detail %q", got.Code, got.Error)
	}
	if !strings.Contains(got.Error, "lighting command (0x0d)") || !strings.Contains(got.Error, "lighting configuration") {
		t.Fatalf("error detail = %q", got.Error)
	}
}

func TestMacroFeatureIsNotExposed(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "macro/status"},
		{http.MethodPost, "macro/play"},
		{http.MethodPost, "macro/stop"},
		{http.MethodPost, "macro/record/start"},
		{http.MethodPost, "macro/record/stop"},
	} {
		rec := env.request(tc.method, tc.path, map[string]any{}, env.srv.token)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s status = %d: %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
	all := env.get("all")
	if all.Code != http.StatusOK {
		t.Fatalf("all status = %d: %s", all.Code, all.Body.String())
	}
	if strings.Contains(strings.ToLower(all.Body.String()), "macro") {
		t.Fatalf("all view still exposes macro data: %s", all.Body.String())
	}
	diag := env.get("diagnostics")
	if diag.Code != http.StatusOK {
		t.Fatalf("diagnostics status = %d: %s", diag.Code, diag.Body.String())
	}
	if strings.Contains(strings.ToLower(diag.Body.String()), "macro") {
		t.Fatalf("diagnostics still exposes macro data: %s", diag.Body.String())
	}
}

func TestAllViewExposesFactoryButtonDefaultsAndLocks(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	all := decode[AllView](t, env.get("all"))
	if want := holtek.DefaultButtonTable(); !all.DefaultButtons.Equal(want) {
		t.Fatal("all view does not expose the captured SM809 button defaults")
	}
	if len(all.Profiles) != 1 || !all.Profiles[0].Buttons.Equal(holtek.DefaultButtonTable()) {
		t.Fatal("initial profile does not use the captured SM809 button defaults")
	}
	locked := map[int]string{}
	for _, pb := range all.PhysicalButtons {
		if pb.Locked {
			locked[pb.Number] = pb.LockedTo
		}
	}
	if len(locked) != 2 || locked[12] != "Left Click" || locked[13] != "Right Click" {
		t.Fatalf("locked physical buttons = %+v", locked)
	}
}

func TestProfileSaveRejectsProtectedButtonChanges(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	p := env.st.Snapshot().Profiles[0]
	slot, err := holtek.SlotForPhysicalButton(holtek.ProtectedRightButton)
	if err != nil {
		t.Fatal(err)
	}
	p.Buttons[slot-1] = holtek.Back
	rec := env.post("profile/save", map[string]any{"profile": p})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("protected edit status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := decode[errorResponse](t, rec); got.Code != "unsafe-table" {
		t.Fatalf("error code = %q", got.Code)
	}
	if !env.st.Snapshot().Profiles[0].Buttons.Equal(holtek.DefaultButtonTable()) {
		t.Fatal("rejected API edit changed the stored table")
	}
}
