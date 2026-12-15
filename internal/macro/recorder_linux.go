//go:build linux

package macro

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// InputDevice describes one /dev/input/event node for diagnostics.
type InputDevice struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Virtual bool   `json:"virtual"`
}

// RecordedEvent is an internal timestamped event.
type recordedEvent struct {
	kind  StepKind
	code  uint16
	value int32
	at    time.Time
}

// Capture is the result of one recording. Steps are ordered by event time and
// carry the delay before each event.
type Capture struct {
	Steps     []Step        `json:"steps"`
	Devices   []InputDevice `json:"devices"`
	Errors    []string      `json:"errors,omitempty"`
	Truncated bool          `json:"truncated,omitempty"`
	StartedAt time.Time     `json:"startedAt"`
	StoppedAt time.Time     `json:"stoppedAt"`
}

// Recorder captures host input from evdev. It never reads the mouse's 4-byte
// button table and never injects input while recording.
type Recorder struct {
	mu        sync.Mutex
	active    bool
	events    []recordedEvent
	devices   []InputDevice
	errors    []string
	truncated bool
	started   time.Time
	ctx       context.Context
	cancel    context.CancelFunc
	done      chan struct{}
}

// NewRecorder returns an idle recorder.
func NewRecorder() *Recorder { return &Recorder{} }

// Active reports whether a recording is running.
func (r *Recorder) Active() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active
}

// EnumerateInputDevices lists /dev/input/event* devices and their names. It
// does not open them.
func EnumerateInputDevices() []InputDevice {
	paths, _ := filepath.Glob("/dev/input/event*")
	sort.Strings(paths)
	out := make([]InputDevice, 0, len(paths))
	for _, p := range paths {
		dev := InputDevice{Path: p}
		base := filepath.Base(p)
		sysdev := "/sys/class/input/" + base + "/device"
		if resolved, err := filepath.EvalSymlinks(sysdev); err == nil {
			dev.Virtual = strings.Contains(filepath.ToSlash(resolved), "/virtual/")
		}
		if raw, err := os.ReadFile(sysdev + "/name"); err == nil {
			dev.Name = strings.TrimSpace(string(raw))
		}
		out = append(out, dev)
	}
	return out
}

// CheckInputAccess tests read access to the non-virtual event devices. It is
// a diagnostic only and performs no capture. The second result is the number
// of devices that could actually be opened read-only.
func CheckInputAccess() ([]InputDevice, int, []string) {
	devices := EnumerateInputDevices()
	var errs []string
	readable := 0
	for i := range devices {
		if devices[i].Virtual {
			continue
		}
		f, err := os.OpenFile(devices[i].Path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if err != nil {
			if errors.Is(err, os.ErrPermission) {
				errs = append(errs, devices[i].Path+": permission denied (add your user to the input group or an ACL)")
			} else {
				errs = append(errs, devices[i].Path+": "+err.Error())
			}
			continue
		}
		readable++
		_ = f.Close()
	}
	return devices, readable, errs
}

// Start begins recording. It returns an error if no non-virtual event device
// can be opened; permission guidance is included in that error.
func (r *Recorder) Start() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active {
		return errors.New("a software-macro recording is already running")
	}
	devices := EnumerateInputDevices()
	ctx, cancel := context.WithCancel(context.Background())
	r.active = true
	r.events = nil
	r.devices = devices
	r.errors = nil
	r.truncated = false
	r.started = time.Now()
	r.ctx, r.cancel = ctx, cancel

	var opened []*os.File
	for _, d := range devices {
		if d.Virtual {
			continue
		}
		if strings.Contains(d.Name, "SM809 Software Macro") {
			continue
		}
		f, err := os.OpenFile(d.Path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if err != nil {
			if errors.Is(err, os.ErrPermission) {
				r.errors = append(r.errors, d.Path+": permission denied (add your user to the input group or an ACL)")
			} else {
				r.errors = append(r.errors, d.Path+": "+err.Error())
			}
			continue
		}
		opened = append(opened, f)
	}
	if len(opened) == 0 {
		r.active = false
		r.errors = append(r.errors, "no readable physical input device was found")
		cancel()
		return errors.New("cannot record: no readable /dev/input/event* device; add your user to the input group (or a udev ACL) and retry")
	}

	done := make(chan struct{})
	r.done = done
	var wg sync.WaitGroup
	for _, f := range opened {
		wg.Add(1)
		go func(file *os.File) {
			defer wg.Done()
			if err := r.readDevice(ctx, file); err != nil && !errors.Is(err, context.Canceled) {
				r.addError(file.Name() + ": " + err.Error())
			}
			_ = file.Close()
		}(f)
	}
	go func() {
		wg.Wait()
		close(done)
	}()
	return nil
}

// Stop ends the recording and returns the captured steps.
func (r *Recorder) Stop() Capture {
	r.mu.Lock()
	if !r.active {
		cap := r.finalizeLocked()
		r.mu.Unlock()
		return cap
	}
	cancel := r.cancel
	done := r.done
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active = false
	return r.finalizeLocked()
}

// finalizeLocked converts timestamped events into steps with delays. The
// caller holds r.mu.
func (r *Recorder) finalizeLocked() Capture {
	events := append([]recordedEvent(nil), r.events...)
	sort.SliceStable(events, func(i, j int) bool { return events[i].at.Before(events[j].at) })
	steps := make([]Step, 0, len(events))
	var prev time.Time
	for _, ev := range events {
		delay := 0
		if !prev.IsZero() {
			d := ev.at.Sub(prev)
			if d > 0 {
				delay = int(d / time.Millisecond)
				if delay > MaxDelayMs {
					delay = MaxDelayMs
				}
			}
		}
		steps = append(steps, Step{Kind: ev.kind, Code: ev.code, Value: ev.value, DelayMs: delay})
		prev = ev.at
	}
	return Capture{
		Steps:     steps,
		Devices:   append([]InputDevice(nil), r.devices...),
		Errors:    append([]string(nil), r.errors...),
		Truncated: r.truncated,
		StartedAt: r.started,
		StoppedAt: time.Now(),
	}
}

func (r *Recorder) addError(msg string) {
	r.mu.Lock()
	r.errors = append(r.errors, msg)
	r.mu.Unlock()
}

func (r *Recorder) addEvent(ev recordedEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.events) >= MaxSteps {
		r.truncated = true
		return
	}
	r.events = append(r.events, ev)
}

func (r *Recorder) readDevice(ctx context.Context, f *os.File) error {
	evSize := int(unsafe.Sizeof(inputEvent{}))
	count := 64
	buf := make([]inputEvent, count)
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), count*evSize)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := f.Read(raw)
		if err != nil {
			if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK) {
				time.Sleep(5 * time.Millisecond)
				continue
			}
			return err
		}
		if n < evSize {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		// A read normally returns whole events. Only process whole records.
		for i := 0; i+evSize <= n; i += evSize {
			e := buf[i/evSize]
			at := time.Unix(int64(e.Time.Sec), int64(e.Time.Usec)*1000)
			if at.Year() < 2000 {
				at = time.Now()
			}
			switch e.Type {
			case EvKey:
				if e.Value == 2 {
					continue // keyboard autorepeat is not a new macro step
				}
				down := e.Value != 0
				if e.Code >= BtnLeft && e.Code <= BtnTask {
					kind := MouseUp
					if down {
						kind = MouseDown
					}
					r.addEvent(recordedEvent{kind: kind, code: e.Code, at: at})
				} else {
					kind := KeyUp
					if down {
						kind = KeyDown
					}
					r.addEvent(recordedEvent{kind: kind, code: e.Code, at: at})
				}
			case EvRel:
				if e.Code == RelWheel && e.Value != 0 {
					r.addEvent(recordedEvent{kind: Wheel, value: e.Value, at: at})
				}
			}
		}
	}
}

// Snapshot returns a copy of the in-progress capture.
func (r *Recorder) Snapshot() Capture {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.finalizeLocked()
}
