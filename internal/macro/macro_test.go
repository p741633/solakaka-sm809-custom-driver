package macro

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

type fakeInjector struct {
	events []string
	errAt  string
}

func (f *fakeInjector) record(ev string) error {
	if f.errAt == ev {
		f.events = append(f.events, ev+"!fail")
		return errors.New("inject failed")
	}
	f.events = append(f.events, ev)
	return nil
}
func (f *fakeInjector) Key(code uint16, down bool) error {
	state := "up"
	if down {
		state = "down"
	}
	return f.record(fmt.Sprintf("key:%d:%s", code, state))
}
func (f *fakeInjector) Button(code uint16, down bool) error {
	state := "up"
	if down {
		state = "down"
	}
	return f.record(fmt.Sprintf("btn:%d:%s", code, state))
}
func (f *fakeInjector) Wheel(delta int32) error {
	return f.record(fmt.Sprintf("wheel:%d", delta))
}
func (f *fakeInjector) Close() error { return nil }

func testMacro(steps ...Step) Macro {
	return Macro{ID: "m1", Name: "Test", Steps: steps, Repeat: Repeat{Count: 1}}
}

func TestPlayExecutesStepsAndReleasesHeldKeys(t *testing.T) {
	m := testMacro(
		Step{Kind: KeyDown, Code: 30, DelayMs: 10},
		Step{Kind: Delay, Value: 20},
		Step{Kind: KeyUp, Code: 30, DelayMs: 5},
		Step{Kind: Wheel, Value: 2},
		Step{Kind: MouseDown, Code: BtnLeft, DelayMs: 100},
		Step{Kind: MouseUp, Code: BtnLeft},
		Step{Kind: KeyDown, Code: 48}, // intentionally left down at the end
	)
	inj := &fakeInjector{}
	var sleeps []time.Duration
	err := Play(context.Background(), m, inj, func(_ context.Context, d time.Duration) error {
		sleeps = append(sleeps, d)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"key:30:down", "key:30:up", "wheel:2",
		"btn:272:down", "btn:272:up", "key:48:down", "key:48:up",
	}
	if strings.Join(inj.events, ",") != strings.Join(want, ",") {
		t.Fatalf("events = %v, want %v", inj.events, want)
	}
	wantSleeps := []time.Duration{10 * time.Millisecond, 20 * time.Millisecond, 5 * time.Millisecond, 100 * time.Millisecond}
	if len(sleeps) != len(wantSleeps) {
		t.Fatalf("sleeps = %v, want %v", sleeps, wantSleeps)
	}
	for i := range wantSleeps {
		if sleeps[i] != wantSleeps[i] {
			t.Fatalf("sleep[%d] = %v, want %v", i, sleeps[i], wantSleeps[i])
		}
	}
}

func TestPlayReleasesKeysInReverseOrderOnError(t *testing.T) {
	m := testMacro(
		Step{Kind: KeyDown, Code: 30},
		Step{Kind: KeyDown, Code: 48},
		Step{Kind: MouseDown, Code: BtnRight},
		Step{Kind: Wheel, Value: 1},
	)
	inj := &fakeInjector{errAt: "wheel:1"}
	err := Play(context.Background(), m, inj, func(context.Context, time.Duration) error { return nil })
	if err == nil {
		t.Fatal("injection error was not reported")
	}
	want := []string{
		"key:30:down", "key:48:down", "btn:273:down", "wheel:1!fail",
		"btn:273:up", "key:48:up", "key:30:up",
	}
	if strings.Join(inj.events, ",") != strings.Join(want, ",") {
		t.Fatalf("events = %v, want %v", inj.events, want)
	}
}

func TestPlayStopsAndReleasesOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	m := testMacro(Step{Kind: KeyDown, Code: 30}, Step{Kind: KeyUp, Code: 30, DelayMs: 500})
	inj := &fakeInjector{}
	sleeps := 0
	err := Play(ctx, m, inj, func(ctx context.Context, d time.Duration) error {
		sleeps++
		if d > 0 {
			cancel()
			return ctx.Err()
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if sleeps == 0 {
		t.Fatal("the delay was not reached")
	}
	want := []string{"key:30:down", "key:30:up"}
	if strings.Join(inj.events, ",") != strings.Join(want, ",") {
		t.Fatalf("events = %v, want held key released", inj.events)
	}
}

func TestPlayRepeatCountAndInterval(t *testing.T) {
	m := Macro{
		ID: "m1", Name: "Repeat", Repeat: Repeat{Count: 2, IntervalMs: 50},
		Steps: []Step{{Kind: KeyDown, Code: 30}, {Kind: KeyUp, Code: 30}},
	}
	inj := &fakeInjector{}
	var sleeps []time.Duration
	if err := Play(context.Background(), m, inj, func(_ context.Context, d time.Duration) error {
		sleeps = append(sleeps, d)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	want := []string{"key:30:down", "key:30:up", "key:30:down", "key:30:up"}
	if strings.Join(inj.events, ",") != strings.Join(want, ",") {
		t.Fatalf("events = %v, want %v", inj.events, want)
	}
	foundInterval := false
	for _, d := range sleeps {
		if d == 50*time.Millisecond {
			foundInterval = true
		}
	}
	if !foundInterval {
		t.Fatalf("repeat interval was not slept: %v", sleeps)
	}
}

func TestValidateRejectsUnsafeDefinitions(t *testing.T) {
	cases := []Macro{
		{ID: "", Name: "x", Steps: []Step{{Kind: KeyDown, Code: 30}}},
		{ID: "x", Name: "", Steps: []Step{{Kind: KeyDown, Code: 30}}},
		{ID: "x", Name: "x"},
		{ID: "x", Name: "x", Steps: []Step{{Kind: KeyDown}}},
		{ID: "x", Name: "x", Steps: []Step{{Kind: KeyDown, Code: 0x3ff}}},
		{ID: "x", Name: "x", Steps: []Step{{Kind: MouseDown, Code: 30}}},
		{ID: "x", Name: "x", Steps: []Step{{Kind: Wheel, Value: 0}}},
		{ID: "x", Name: "x", Steps: []Step{{Kind: Delay, Value: 0}}},
		{ID: "x", Name: "x", Steps: []Step{{Kind: "bogus", Code: 30}}},
		{ID: "x", Name: "x", Steps: []Step{{Kind: KeyDown, Code: 30}}, Repeat: Repeat{Count: MaxRepeat + 1}},
		{ID: "x", Name: "x", Steps: []Step{{Kind: KeyDown, Code: 30, DelayMs: MaxDelayMs + 1}}},
	}
	for i, m := range cases {
		if err := Validate(m); err == nil {
			t.Fatalf("case %d was accepted: %+v", i, m)
		}
	}
	valid := testMacro(Step{Kind: KeyDown, Code: 30}, Step{Kind: KeyUp, Code: 30})
	if err := Validate(valid); err != nil {
		t.Fatalf("valid macro rejected: %v", err)
	}
}

func TestValidateDurationLimit(t *testing.T) {
	m := testMacro(Step{Kind: Delay, Value: MaxDelayMs})
	m.Repeat.Count = 40
	if err := Validate(m); err == nil {
		t.Fatal("macro longer than the maximum duration was accepted")
	}
}

func TestKeyCatalogHasUniqueCodes(t *testing.T) {
	seen := map[uint16]string{}
	for _, g := range KeyCatalog() {
		if g.ID == "" || g.Label == "" || len(g.Items) == 0 {
			t.Fatalf("empty key group: %+v", g)
		}
		for _, it := range g.Items {
			if it.Label == "" {
				t.Fatalf("empty label for code %d", it.Code)
			}
			if prev, ok := seen[it.Code]; ok {
				t.Fatalf("code %d appears in %q and %q", it.Code, prev, g.Label)
			}
			seen[it.Code] = g.Label
		}
	}
	if KeyLabel(BtnLeft) != "Left button" {
		t.Fatalf("KeyLabel(BtnLeft) = %q", KeyLabel(BtnLeft))
	}
	if !strings.HasPrefix(KeyLabel(999), "key/button") {
		t.Fatalf("unknown label = %q", KeyLabel(999))
	}
}

func TestRecorderFinalizeSortsAndComputesDelays(t *testing.T) {
	r := NewRecorder()
	t0 := time.Now()
	r.started = t0
	// Deliberately out of order, as two device goroutines can append.
	r.events = []recordedEvent{
		{kind: KeyUp, code: 30, at: t0.Add(200 * time.Millisecond)},
		{kind: KeyDown, code: 30, at: t0},
		{kind: Wheel, value: 1, at: t0.Add(100 * time.Millisecond)},
	}
	cap := r.Stop()
	if len(cap.Steps) != 3 {
		t.Fatalf("steps = %d", len(cap.Steps))
	}
	if cap.Steps[0].Kind != KeyDown || cap.Steps[1].Kind != Wheel || cap.Steps[2].Kind != KeyUp {
		t.Fatalf("steps not sorted: %+v", cap.Steps)
	}
	wantDelays := []int{0, 100, 100}
	for i, want := range wantDelays {
		if cap.Steps[i].DelayMs != want {
			t.Fatalf("step %d delay = %d, want %d", i, cap.Steps[i].DelayMs, want)
		}
	}
}
