package app

import (
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"solakaka-sm809/internal/device"
	"solakaka-sm809/internal/macro"
)

type fakeMacroInjector struct {
	mu     sync.Mutex
	events []string
	closed chan struct{}
	once   sync.Once
}

func newFakeMacroInjector() *fakeMacroInjector {
	return &fakeMacroInjector{closed: make(chan struct{})}
}

func (f *fakeMacroInjector) add(ev string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, ev)
	return nil
}
func (f *fakeMacroInjector) Key(code uint16, down bool) error {
	if down {
		return f.add("keydown:" + itoaTest(int(code)))
	}
	return f.add("keyup:" + itoaTest(int(code)))
}
func (f *fakeMacroInjector) Button(code uint16, down bool) error {
	if down {
		return f.add("btndown:" + itoaTest(int(code)))
	}
	return f.add("btnup:" + itoaTest(int(code)))
}
func (f *fakeMacroInjector) Wheel(delta int32) error {
	return f.add("wheel:" + itoaTest(int(delta)))
}
func (f *fakeMacroInjector) Close() error {
	f.once.Do(func() { close(f.closed) })
	return nil
}
func (f *fakeMacroInjector) Events() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.events...)
}

func itoaTest(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

type fakeRecorder struct {
	mu      sync.Mutex
	active  bool
	capture macro.Capture
	err     error
}

func (f *fakeRecorder) Start() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.active = true
	return nil
}
func (f *fakeRecorder) Stop() macro.Capture {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.active = false
	return f.capture
}
func (f *fakeRecorder) Active() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.active
}
func (f *fakeRecorder) Snapshot() macro.Capture {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.capture
}

func installFakeMacroEnv(t *testing.T, backend device.Backend, mock *device.MockBackend) (*appTestEnv, *fakeMacroInjector) {
	t.Helper()
	env := newAppTestEnv(t, backend, mock)
	inj := newFakeMacroInjector()
	env.srv.macros.openInjector = func() (macro.Injector, error) { return inj, nil }
	env.srv.macros.checkUinput = func() error { return nil }
	env.srv.macros.checkInput = func() ([]macro.InputDevice, int, []string) {
		return []macro.InputDevice{{Path: "/dev/input/event0", Name: "Test keyboard"}}, 1, nil
	}
	return env, inj
}

func saveTestMacro(t *testing.T, env *appTestEnv, m macro.Macro) string {
	t.Helper()
	p := env.st.Snapshot().Profiles[0]
	p.Macros = []macro.Macro{m}
	saved, err := env.st.SaveProfile(p)
	if err != nil {
		t.Fatal(err)
	}
	return saved.ID
}

func TestMacroAPIPlaysSavedHostMacro(t *testing.T) {
	env, inj := installFakeMacroEnv(t, osTestBackend{}, nil)
	m := macro.Macro{
		ID: "m1", Name: "Test", Repeat: macro.Repeat{Count: 1},
		Steps: []macro.Step{{Kind: macro.KeyDown, Code: 30}, {Kind: macro.KeyUp, Code: 30}},
	}
	profileID := saveTestMacro(t, env, m)
	rec := env.post("macro/play", map[string]any{"profileId": profileID, "macroId": "m1"})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	select {
	case <-inj.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("macro playback did not finish")
	}
	waitFor(t, func() bool { return len(inj.Events()) >= 2 })
	got := inj.Events()
	if len(got) != 2 || got[0] != "keydown:30" || got[1] != "keyup:30" {
		t.Fatalf("injected events = %v", got)
	}
}

func TestMacroAPIRefusesUnknownMacro(t *testing.T) {
	env, inj := installFakeMacroEnv(t, osTestBackend{}, nil)
	profileID := saveTestMacro(t, env, macro.Macro{ID: "m1", Name: "Test", Steps: []macro.Step{{Kind: macro.KeyDown, Code: 30}}})
	calls := 0
	env.srv.macros.openInjector = func() (macro.Injector, error) {
		calls++
		return inj, nil
	}
	rec := env.post("macro/play", map[string]any{"profileId": profileID, "macroId": "missing"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if calls != 0 {
		t.Fatalf("injector opened for a missing macro: %d calls", calls)
	}
}

func TestMacroAPIRecordingLifecycle(t *testing.T) {
	env, _ := installFakeMacroEnv(t, osTestBackend{}, nil)
	fr := &fakeRecorder{capture: macro.Capture{Steps: []macro.Step{{Kind: macro.KeyDown, Code: 30, DelayMs: 0}, {Kind: macro.KeyUp, Code: 30, DelayMs: 50}}}}
	env.srv.macros.recorder = fr

	rec := env.post("macro/record/start", map[string]any{})
	if rec.Code != http.StatusOK {
		t.Fatalf("start status = %d: %s", rec.Code, rec.Body.String())
	}
	st := decode[MacroStatus](t, rec)
	if !st.Recording {
		t.Fatal("recording status was not reported")
	}
	// A saved macro exists so play should be rejected only because recording is active.
	profileID := saveTestMacro(t, env, macro.Macro{ID: "m1", Name: "Test", Steps: []macro.Step{{Kind: macro.KeyDown, Code: 30}}})
	rec = env.post("macro/play", map[string]any{"profileId": profileID, "macroId": "m1"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("play during recording status = %d: %s", rec.Code, rec.Body.String())
	}
	rec = env.post("macro/record/stop", map[string]any{})
	if rec.Code != http.StatusOK {
		t.Fatalf("stop status = %d: %s", rec.Code, rec.Body.String())
	}
	res := decode[MacroCaptureResult](t, rec)
	if res.Status.Recording {
		t.Fatalf("status after stop = %+v", res.Status)
	}
	if len(res.Capture.Steps) != 2 || res.Capture.Steps[1].DelayMs != 50 {
		t.Fatalf("capture = %+v", res.Capture)
	}
}

func TestMacroAPIStatusReportsHostPermissions(t *testing.T) {
	env := newAppTestEnv(t, &device.MockBackend{}, nil)
	env.srv.macros.checkUinput = func() error { return errors.New("no uinput ACL") }
	env.srv.macros.checkInput = func() ([]macro.InputDevice, int, []string) {
		return []macro.InputDevice{{Path: "/dev/input/event0", Name: "Keyboard"}}, 0, []string{"/dev/input/event0: permission denied"}
	}
	rec := env.get("macro/status")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	st := decode[MacroStatus](t, rec)
	if st.UinputAvailable || st.InputAvailable {
		t.Fatalf("availability reported without permission: %+v", st)
	}
	if st.UinputError != "no uinput ACL" || len(st.InputErrors) != 1 {
		t.Fatalf("permission errors = %+v", st)
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition was not met before the deadline")
}

func TestMacroAPIRefusesPlayWhilePlaying(t *testing.T) {
	env, inj := installFakeMacroEnv(t, osTestBackend{}, nil)
	// A long delay keeps the first playback active while the second request is made.
	m := macro.Macro{ID: "m1", Name: "Slow", StartDelayMs: 5000, Steps: []macro.Step{{Kind: macro.KeyDown, Code: 30}}}
	profileID := saveTestMacro(t, env, m)
	rec := env.post("macro/play", map[string]any{"profileId": profileID, "macroId": "m1"})
	if rec.Code != http.StatusOK {
		t.Fatalf("first play status = %d: %s", rec.Code, rec.Body.String())
	}
	rec = env.post("macro/play", map[string]any{"profileId": profileID, "macroId": "m1"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("second play status = %d: %s", rec.Code, rec.Body.String())
	}
	rec = env.post("macro/stop", map[string]any{})
	if rec.Code != http.StatusOK {
		t.Fatalf("stop status = %d: %s", rec.Code, rec.Body.String())
	}
	select {
	case <-inj.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("stopped macro did not close its injector")
	}
}

func TestMacroPlayAndRecordDisabledInMockMode(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	for _, path := range []string{"macro/record/start", "macro/play"} {
		rec := env.post(path, map[string]any{})
		if rec.Code != http.StatusConflict {
			t.Fatalf("%s status = %d: %s", path, rec.Code, rec.Body.String())
		}
		if got := decode[errorResponse](t, rec); got.Code != "mock-mode" {
			t.Fatalf("%s error code = %q", path, got.Code)
		}
	}
}
