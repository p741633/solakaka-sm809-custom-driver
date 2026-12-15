// Package macro implements host-side software macros for the SM809 control
// application. It never talks to the mouse: macro definitions live in the
// application's profile store and playback is injected as Linux input events
// (uinput), which works under KDE Plasma Wayland without X11 tools.
//
// The package is deliberately independent of the Holtek USB protocol. Onboard
// macro storage has not been demonstrated for this firmware (the official
// driver produced no macro USB traffic in the available captures), so this is
// labelled "Software Macro (Host-side)" everywhere it is exposed.
package macro

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// StepKind is the kind of one macro step.
type StepKind string

const (
	KeyDown   StepKind = "key-down"
	KeyUp     StepKind = "key-up"
	MouseDown StepKind = "mouse-down"
	MouseUp   StepKind = "mouse-up"
	Wheel     StepKind = "wheel"
	// Delay is an explicit standalone delay in milliseconds. Every step also
	// has DelayMs, which is the wait before that step.
	Delay StepKind = "delay"
)

// Limits keep a malicious or accidental profile from producing an unbounded
// input-injection run. They are validated on save, import and playback.
const (
	MaxSteps         = 500
	MaxRepeat        = 100
	MaxDelayMs       = 60000
	MaxMacroDuration = 30 * time.Minute
	MaxNameRunes     = 80
	MaxIDLen         = 64
)

// Step is one host-side input action.
type Step struct {
	Kind StepKind `json:"kind"`
	// Code is a Linux input-event key/button code for key-* and mouse-*.
	// It is ignored for delay and wheel.
	Code uint16 `json:"code,omitempty"`
	// Value is the wheel delta for wheel and the milliseconds for delay.
	Value int32 `json:"value,omitempty"`
	// DelayMs is the wait before this step is executed.
	DelayMs int `json:"delayMs,omitempty"`
}

// Repeat controls how many times a macro runs and the pause between runs.
type Repeat struct {
	Count      int `json:"count"`
	IntervalMs int `json:"intervalMs,omitempty"`
}

// Macro is a named sequence of host-side input steps. It is stored in the
// application profile, not on the mouse.
type Macro struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Steps  []Step `json:"steps"`
	Repeat Repeat `json:"repeat"`
	// StartDelayMs gives the user time to move focus to the target window
	// after pressing Play, because Wayland does not let an application focus
	// another window itself.
	StartDelayMs int `json:"startDelayMs,omitempty"`
}

// Injector is the platform input-injection surface. The Linux implementation
// uses /dev/uinput. Tests use an in-memory fake.
type Injector interface {
	Key(code uint16, down bool) error
	Button(code uint16, down bool) error
	Wheel(delta int32) error
	Close() error
}

// ErrInvalid is wrapped by validation errors.
var ErrInvalid = errors.New("software macro is invalid")

// ValidationError is a user-presentable reason a macro cannot be saved/played.
type ValidationError struct{ Reason string }

func (e *ValidationError) Error() string { return "software macro: " + e.Reason }
func (e *ValidationError) Unwrap() error { return ErrInvalid }

func invalid(format string, args ...any) error {
	return &ValidationError{Reason: fmt.Sprintf(format, args...)}
}

// Validate checks a macro definition. It never performs input injection.
func Validate(m Macro) error {
	if strings.TrimSpace(m.ID) == "" {
		return invalid("ID is empty")
	}
	if len(m.ID) > MaxIDLen {
		return invalid("ID is longer than %d characters", MaxIDLen)
	}
	if strings.TrimSpace(m.Name) == "" {
		return invalid("name is empty")
	}
	if len([]rune(m.Name)) > MaxNameRunes {
		return invalid("name is longer than %d characters", MaxNameRunes)
	}
	if strings.ContainsAny(m.Name, "\r\n\t\x00") {
		return invalid("name contains control characters")
	}
	if len(m.Steps) == 0 {
		return invalid("it has no steps")
	}
	if len(m.Steps) > MaxSteps {
		return invalid("it has %d steps; the maximum is %d", len(m.Steps), MaxSteps)
	}
	count := m.Repeat.Count
	if count == 0 {
		count = 1
	}
	if count < 1 || count > MaxRepeat {
		return invalid("repeat count must be between 1 and %d", MaxRepeat)
	}
	if m.Repeat.IntervalMs < 0 || m.Repeat.IntervalMs > MaxDelayMs {
		return invalid("repeat interval must be between 0 and %d ms", MaxDelayMs)
	}
	if m.StartDelayMs < 0 || m.StartDelayMs > MaxDelayMs {
		return invalid("start delay must be between 0 and %d ms", MaxDelayMs)
	}
	var once time.Duration
	for i, s := range m.Steps {
		if err := validateStep(i, s); err != nil {
			return err
		}
		once += stepDuration(s)
	}
	total := time.Duration(m.StartDelayMs)*time.Millisecond + once*time.Duration(count) + time.Duration(count-1)*time.Duration(m.Repeat.IntervalMs)*time.Millisecond
	if total > MaxMacroDuration {
		return invalid("total duration is %s; the maximum is %s", total.Round(time.Millisecond), MaxMacroDuration)
	}
	return nil
}

func validateStep(i int, s Step) error {
	if s.DelayMs < 0 || s.DelayMs > MaxDelayMs {
		return invalid("step %d: delay must be between 0 and %d ms", i+1, MaxDelayMs)
	}
	switch s.Kind {
	case KeyDown, KeyUp:
		if s.Code == 0 {
			return invalid("step %d: key code is missing", i+1)
		}
		if s.Code > 0x2ff {
			return invalid("step %d: key code %d is outside the Linux input key range", i+1, s.Code)
		}
	case MouseDown, MouseUp:
		if s.Code < 0x110 || s.Code > 0x117 {
			return invalid("step %d: mouse button code %d is outside BTN_MOUSE..", i+1, s.Code)
		}
	case Wheel:
		if s.Value < -100 || s.Value > 100 || s.Value == 0 {
			return invalid("step %d: wheel delta must be between -100 and 100 and not zero", i+1)
		}
	case Delay:
		if s.Value < 1 || s.Value > MaxDelayMs {
			return invalid("step %d: delay must be between 1 and %d ms", i+1, MaxDelayMs)
		}
	default:
		return invalid("step %d: unknown kind %q", i+1, s.Kind)
	}
	return nil
}

// stepDuration is the planned time a step takes, used for validation only.
func stepDuration(s Step) time.Duration {
	d := time.Duration(s.DelayMs) * time.Millisecond
	if s.Kind == Delay {
		d += time.Duration(s.Value) * time.Millisecond
	}
	return d
}

// EffectiveRepeat returns the repeat count with the zero value interpreted as
// one, matching Validate and Play.
func (m Macro) EffectiveRepeat() int {
	if m.Repeat.Count == 0 {
		return 1
	}
	return m.Repeat.Count
}

// TotalDuration returns the planned duration for display. It is not a
// guarantee: USB/scheduler timing is not exact.
func (m Macro) TotalDuration() time.Duration {
	var once time.Duration
	for _, s := range m.Steps {
		once += stepDuration(s)
	}
	count := m.EffectiveRepeat()
	return time.Duration(m.StartDelayMs)*time.Millisecond + once*time.Duration(count) + time.Duration(count-1)*time.Duration(m.Repeat.IntervalMs)*time.Millisecond
}

// Clone returns a deep copy.
func (m Macro) Clone() Macro {
	out := m
	out.Steps = append([]Step(nil), m.Steps...)
	return out
}

// CloneAll returns deep copies of all macros.
func CloneAll(in []Macro) []Macro {
	out := make([]Macro, len(in))
	for i := range in {
		out[i] = in[i].Clone()
	}
	return out
}

// Sleeper is injectable for tests. Production uses time-based sleeps that
// respect the context.
type Sleeper func(ctx context.Context, d time.Duration) error

// DefaultSleep waits for d or until ctx is cancelled.
func DefaultSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// Play executes a macro through an Injector. Keys and buttons are tracked so
// anything still pressed at the end (or on error/cancel) is released before
// returning. The caller owns closing the injector.
func Play(ctx context.Context, m Macro, inj Injector, sleep Sleeper) error {
	if inj == nil {
		return errors.New("software macro: nil injector")
	}
	if err := Validate(m); err != nil {
		return err
	}
	if sleep == nil {
		sleep = DefaultSleep
	}
	count := m.EffectiveRepeat()
	if m.StartDelayMs > 0 {
		if err := sleep(ctx, time.Duration(m.StartDelayMs)*time.Millisecond); err != nil {
			return err
		}
	}
	// state tracks pressed keys/buttons so they can be released.
	var stack []pressedKey
	release := func() {
		for i := len(stack) - 1; i >= 0; i-- {
			p := stack[i]
			if p.mouse {
				_ = inj.Button(p.code, false)
			} else {
				_ = inj.Key(p.code, false)
			}
		}
		stack = nil
	}
	defer release()

	for rep := 0; rep < count; rep++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		for i, s := range m.Steps {
			if s.DelayMs > 0 {
				if err := sleep(ctx, time.Duration(s.DelayMs)*time.Millisecond); err != nil {
					return err
				}
			}
			switch s.Kind {
			case KeyDown:
				if err := inj.Key(s.Code, true); err != nil {
					return fmt.Errorf("step %d key-down: %w", i+1, err)
				}
				stack = append(stack, pressedKey{code: s.Code})
			case KeyUp:
				if err := inj.Key(s.Code, false); err != nil {
					return fmt.Errorf("step %d key-up: %w", i+1, err)
				}
				stack = dropPressed(stack, s.Code, false)
			case MouseDown:
				if err := inj.Button(s.Code, true); err != nil {
					return fmt.Errorf("step %d mouse-down: %w", i+1, err)
				}
				stack = append(stack, pressedKey{code: s.Code, mouse: true})
			case MouseUp:
				if err := inj.Button(s.Code, false); err != nil {
					return fmt.Errorf("step %d mouse-up: %w", i+1, err)
				}
				stack = dropPressed(stack, s.Code, true)
			case Wheel:
				if err := inj.Wheel(s.Value); err != nil {
					return fmt.Errorf("step %d wheel: %w", i+1, err)
				}
			case Delay:
				if err := sleep(ctx, time.Duration(s.Value)*time.Millisecond); err != nil {
					return err
				}
			}
		}
		if rep < count-1 && m.Repeat.IntervalMs > 0 {
			if err := sleep(ctx, time.Duration(m.Repeat.IntervalMs)*time.Millisecond); err != nil {
				return err
			}
		}
	}
	return nil
}

type pressedKey struct {
	code  uint16
	mouse bool
}

func dropPressed(stack []pressedKey, code uint16, mouse bool) []pressedKey {
	for i := len(stack) - 1; i >= 0; i-- {
		if stack[i].code == code && stack[i].mouse == mouse {
			return append(stack[:i], stack[i+1:]...)
		}
	}
	return stack
}

// ErrUnsupported is returned by platforms without input injection.
var ErrUnsupported = errors.New("software macro input injection is not available on this platform")
