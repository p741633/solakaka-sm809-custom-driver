//go:build linux

package macro

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Linux uinput ioctls from include/uapi/linux/uinput.h. These are ABI
// constants, not device-specific numbers.
const (
	uiDevCreate  = 0x5501
	uiDevDestroy = 0x5502
	uiDevSetup   = 0x405c5503
	uiSetEvBit   = 0x40045564
	uiSetKeyBit  = 0x40045565
	uiSetRelBit  = 0x40045566

	busVirtual = 0x06
)

type inputID struct {
	BusType uint16
	Vendor  uint16
	Product uint16
	Version uint16
}

type uinputSetup struct {
	ID           inputID
	Name         [80]byte
	FFEffectsMax uint32
}

// inputEvent mirrors struct input_event. Embedding syscall.Timeval keeps the
// correct size on the host ABI.
type inputEvent struct {
	Time  syscall.Timeval
	Type  uint16
	Code  uint16
	Value int32
}

// UinputInjector creates a virtual keyboard/mouse through /dev/uinput and
// emits real Linux input events. It is the Wayland-compatible playback
// mechanism: KWin/libinput receives the events like any other input device,
// with no X11 dependency and no xdotool.
type UinputInjector struct {
	f    *os.File
	path string
	name string
}

// DefaultUinputName is deliberately distinct so the recorder can ignore the
// application's own playback device.
const DefaultUinputName = "SM809 Software Macro (Host-side)"

// CheckUinputAccess reports whether the current user can open /dev/uinput for
// writing. It is a diagnostic only; it does not create a device.
func CheckUinputAccess() error {
	f, err := os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return errors.New("/dev/uinput is not writable by this user; grant access with a udev rule and an input/uinput group (see docs/KDE_WAYLAND.md)")
		}
		return err
	}
	return f.Close()
}

// OpenUinput creates a virtual input device that supports the full macro key
// range and the mouse buttons/wheel. The caller must Close it.
func OpenUinput(name string) (*UinputInjector, error) {
	if name == "" {
		name = DefaultUinputName
	}
	f, err := os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return nil, errors.New("cannot open /dev/uinput: permission denied; install the uinput udev rule and add your user to the input/uinput group (never run the GUI as root)")
		}
		return nil, fmt.Errorf("cannot open /dev/uinput: %w", err)
	}
	u := &UinputInjector{f: f, path: "/dev/uinput", name: name}
	cleanup := func(err error) (*UinputInjector, error) {
		_ = f.Close()
		return nil, err
	}
	if err := u.ioctl(uiSetEvBit, EvKey); err != nil {
		return cleanup(fmt.Errorf("uinput: enable key events: %w", err))
	}
	if err := u.ioctl(uiSetEvBit, EvRel); err != nil {
		return cleanup(fmt.Errorf("uinput: enable relative events: %w", err))
	}
	// Enable every Linux key code in the range used by the macro catalog.
	for code := 1; code <= 0x2ff; code++ {
		if err := u.ioctl(uiSetKeyBit, uintptr(code)); err != nil {
			return cleanup(fmt.Errorf("uinput: enable key %d: %w", code, err))
		}
	}
	if err := u.ioctl(uiSetRelBit, RelWheel); err != nil {
		return cleanup(fmt.Errorf("uinput: enable wheel: %w", err))
	}
	var setup uinputSetup
	setup.ID.BusType = busVirtual
	setup.ID.Vendor = 0x1234
	setup.ID.Product = 0x8091
	setup.ID.Version = 1
	copy(setup.Name[:], name)
	if err := u.ioctlPtr(uiDevSetup, unsafe.Pointer(&setup)); err != nil {
		return cleanup(fmt.Errorf("uinput: device setup: %w", err))
	}
	if err := u.ioctl(uiDevCreate, 0); err != nil {
		return cleanup(fmt.Errorf("uinput: create device: %w", err))
	}
	// Give userspace (libinput/KWin) a moment to notice the new device before
	// the first event is emitted.
	time.Sleep(120 * time.Millisecond)
	return u, nil
}

func (u *UinputInjector) ioctl(request uintptr, arg uintptr) error {
	if u == nil || u.f == nil {
		return ErrUnsupported
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, u.f.Fd(), request, arg)
	if errno != 0 {
		return errno
	}
	return nil
}

func (u *UinputInjector) ioctlPtr(request uintptr, arg unsafe.Pointer) error {
	return u.ioctl(request, uintptr(arg))
}

// emit writes one input_event followed by EV_SYN/SYN_REPORT.
func (u *UinputInjector) emit(typ, code uint16, value int32) error {
	if u == nil || u.f == nil {
		return ErrUnsupported
	}
	ev := inputEvent{Type: typ, Code: code, Value: value}
	buf := unsafe.Slice((*byte)(unsafe.Pointer(&ev)), int(unsafe.Sizeof(ev)))
	if _, err := u.f.Write(buf); err != nil {
		runtime.KeepAlive(&ev)
		return err
	}
	runtime.KeepAlive(&ev)
	syn := inputEvent{Type: EvSyn, Code: 0, Value: 0}
	buf = unsafe.Slice((*byte)(unsafe.Pointer(&syn)), int(unsafe.Sizeof(syn)))
	if _, err := u.f.Write(buf); err != nil {
		runtime.KeepAlive(&syn)
		return err
	}
	runtime.KeepAlive(&syn)
	return nil
}

// Key emits a Linux key event.
func (u *UinputInjector) Key(code uint16, down bool) error {
	v := int32(0)
	if down {
		v = 1
	}
	return u.emit(EvKey, code, v)
}

// Button emits a mouse button event. The code is a BTN_* evdev code.
func (u *UinputInjector) Button(code uint16, down bool) error {
	v := int32(0)
	if down {
		v = 1
	}
	return u.emit(EvKey, code, v)
}

// Wheel emits a vertical wheel event (positive = up).
func (u *UinputInjector) Wheel(delta int32) error {
	return u.emit(EvRel, RelWheel, delta)
}

// Close destroys the virtual device.
func (u *UinputInjector) Close() error {
	if u == nil || u.f == nil {
		return nil
	}
	err := u.ioctl(uiDevDestroy, 0)
	cerr := u.f.Close()
	u.f = nil
	if err != nil {
		return err
	}
	return cerr
}
