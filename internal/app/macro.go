package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"solakaka-sm809/internal/macro"
)

// MacroStatus is the pollable state of the host-side software macro engine.
// None of these fields describes the mouse firmware.
type MacroStatus struct {
	Recording        bool                `json:"recording"`
	RecordingSteps   int                 `json:"recordingSteps"`
	Playing          bool                `json:"playing"`
	PlayingMacro     string              `json:"playingMacro,omitempty"`
	PlayingProfileID string              `json:"playingProfileId,omitempty"`
	UinputAvailable  bool                `json:"uinputAvailable"`
	UinputError      string              `json:"uinputError,omitempty"`
	InputAvailable   bool                `json:"inputAvailable"`
	InputErrors      []string            `json:"inputErrors,omitempty"`
	InputDevices     []macro.InputDevice `json:"inputDevices,omitempty"`
	LastError        string              `json:"lastError,omitempty"`
	LastStartedAt    time.Time           `json:"lastStartedAt,omitempty"`
}

// MacroCaptureResult is returned when a recording stops. The steps are not
// saved automatically; the UI must add them to a profile and save it.
type MacroCaptureResult struct {
	Status  MacroStatus   `json:"status"`
	Capture macro.Capture `json:"capture"`
}

// macroRecorder is the narrow recording surface used by the API. It is an
// interface so tests can supply deterministic recordings without evdev.
type macroRecorder interface {
	Start() error
	Stop() macro.Capture
	Active() bool
	Snapshot() macro.Capture
}

type macroRunner struct {
	mu           sync.Mutex
	recorder     macroRecorder
	openInjector func() (macro.Injector, error)
	checkUinput  func() error
	checkInput   func() ([]macro.InputDevice, int, []string)

	playCancel     context.CancelFunc
	playDone       chan struct{}
	playing        bool
	playingMacro   string
	playingProfile string
	lastErr        string
	lastStartedAt  time.Time
}

func newMacroRunner() *macroRunner {
	return &macroRunner{
		recorder:     macro.NewRecorder(),
		openInjector: func() (macro.Injector, error) { return macro.OpenUinput(macro.DefaultUinputName) },
		checkUinput:  macro.CheckUinputAccess,
		checkInput:   macro.CheckInputAccess,
	}
}

func (r *macroRunner) status() MacroStatus {
	r.mu.Lock()
	st := MacroStatus{
		Playing:          r.playing,
		PlayingMacro:     r.playingMacro,
		PlayingProfileID: r.playingProfile,
		LastError:        r.lastErr,
		LastStartedAt:    r.lastStartedAt,
	}
	rec := r.recorder
	checkUinput := r.checkUinput
	checkInput := r.checkInput
	r.mu.Unlock()

	if rec != nil {
		if rec.Active() {
			st.Recording = true
			st.RecordingSteps = len(rec.Snapshot().Steps)
		} else {
			st.RecordingSteps = len(rec.Snapshot().Steps)
		}
	}
	if checkUinput != nil {
		if err := checkUinput(); err != nil {
			st.UinputError = err.Error()
		} else {
			st.UinputAvailable = true
		}
	}
	if checkInput != nil {
		devices, readable, errs := checkInput()
		st.InputDevices = devices
		st.InputErrors = errs
		st.InputAvailable = readable > 0
	}
	return st
}

func (r *macroRunner) setError(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err == nil {
		r.lastErr = ""
		return
	}
	r.lastErr = err.Error()
}

func (r *macroRunner) startPlay(profileID string, m macro.Macro) (MacroStatus, error) {
	if err := macro.Validate(m); err != nil {
		return r.status(), newStatusError(http.StatusBadRequest, "macro-invalid", err)
	}
	r.mu.Lock()
	if r.playing {
		r.mu.Unlock()
		return r.status(), newStatusError(http.StatusConflict, "macro-busy", errors.New("a software macro is already playing"))
	}
	if r.recorder != nil && r.recorder.Active() {
		r.mu.Unlock()
		return r.status(), newStatusError(http.StatusConflict, "macro-recording", errors.New("stop recording before playing a macro"))
	}
	inj, err := r.openInjector()
	if err != nil {
		r.lastErr = err.Error()
		r.mu.Unlock()
		return r.status(), newStatusError(http.StatusConflict, "uinput-unavailable", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	r.playing = true
	r.playingMacro = m.Name
	r.playingProfile = profileID
	r.playCancel = cancel
	r.playDone = done
	r.lastStartedAt = time.Now().UTC()
	r.mu.Unlock()

	go func() {
		playErr := macro.Play(ctx, m, inj, nil)
		closeErr := inj.Close()
		r.mu.Lock()
		r.playing = false
		r.playCancel = nil
		r.playDone = nil
		if playErr != nil && !errors.Is(playErr, context.Canceled) {
			r.lastErr = playErr.Error()
		} else if closeErr != nil {
			r.lastErr = "closing the virtual input device: " + closeErr.Error()
		}
		r.mu.Unlock()
		close(done)
	}()
	return r.status(), nil
}

func (r *macroRunner) stopPlay() MacroStatus {
	r.mu.Lock()
	cancel := r.playCancel
	done := r.playDone
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
	}
	return r.status()
}

func (r *macroRunner) startRecord() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.playing {
		return newStatusError(http.StatusConflict, "macro-busy", errors.New("stop macro playback before recording"))
	}
	if r.recorder == nil {
		return errors.New("recorder is not configured")
	}
	if r.recorder.Active() {
		return newStatusError(http.StatusConflict, "macro-recording", errors.New("a recording is already running"))
	}
	if err := r.recorder.Start(); err != nil {
		r.lastErr = err.Error()
		return newStatusError(http.StatusConflict, "input-permission-denied", err)
	}
	return nil
}

func (r *macroRunner) stopRecord() macro.Capture {
	if r.recorder == nil {
		return macro.Capture{}
	}
	return r.recorder.Stop()
}

// handleMacro implements the macro API. It never writes to the mouse.
func (s *Server) handleMacro(r *http.Request, path string) (any, error) {
	switch path {
	case "macro/status":
		if err := method(r, "GET"); err != nil {
			return nil, err
		}
		return s.macros.status(), nil
	case "macro/play":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		if s.manager.IsMock() {
			return nil, newStatusError(http.StatusConflict, "mock-mode", errors.New("software macro playback is disabled in mock mode: it would act on the real desktop, not on the mock mouse"))
		}
		var req struct {
			ProfileID string `json:"profileId"`
			MacroID   string `json:"macroId"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		profile, ok := s.store.Profile(req.ProfileID)
		if !ok {
			return nil, newStatusError(http.StatusNotFound, "profile-not-found", errors.New("profile not found"))
		}
		var found *macro.Macro
		for i := range profile.Macros {
			if profile.Macros[i].ID == req.MacroID {
				m := profile.Macros[i].Clone()
				found = &m
				break
			}
		}
		if found == nil {
			return nil, newStatusError(http.StatusNotFound, "macro-not-found", errors.New("software macro not found in that profile"))
		}
		return s.macros.startPlay(profile.ID, *found)
	case "macro/stop":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		return s.macros.stopPlay(), nil
	case "macro/record/start":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		if s.manager.IsMock() {
			return nil, newStatusError(http.StatusConflict, "mock-mode", errors.New("software macro recording is disabled in mock mode: it would read the real desktop, not the mock mouse"))
		}
		if err := s.macros.startRecord(); err != nil {
			return nil, err
		}
		return s.macros.status(), nil
	case "macro/record/stop":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		cap := s.macros.stopRecord()
		return MacroCaptureResult{Status: s.macros.status(), Capture: cap}, nil
	default:
		return nil, newStatusError(http.StatusNotFound, "not-found", fmt.Errorf("unknown macro API path %q", path))
	}
}
