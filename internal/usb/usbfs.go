//go:build linux

package usb

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Linux USBFS ioctl values for 64-bit ABIs. They are ABI constants, not
// device-specific numbers; the structs below mirror the kernel's
// include/uapi/linux/usbdevice_fs.h.
const (
	usbdevfsControl          = 0xc0185500
	usbdevfsBulk             = 0xc0185502
	usbdevfsClaimInterface   = 0x8004550f
	usbdevfsReleaseInterface = 0x80045510
)

var (
	ErrPermission   = errors.New("insufficient permission to access the USB device")
	ErrNotFound     = errors.New("USB device is not present")
	ErrBusy         = errors.New("USB interface is already claimed")
	ErrDisconnected = errors.New("USB device disconnected")
)

// ctrlTransfer mirrors struct usbdevfs_ctrltransfer (24 bytes on 64-bit
// Linux). The uintptr field keeps the C pointer alignment.
type ctrlTransfer struct {
	RequestType uint8
	Request     uint8
	Value       uint16
	Index       uint16
	Length      uint16
	Timeout     uint32
	Data        uintptr
}

// bulkTransfer mirrors struct usbdevfs_bulktransfer (24 bytes on 64-bit
// Linux).
type bulkTransfer struct {
	Endpoint uint32
	Length   uint32
	Timeout  uint32
	Data     uintptr
}

// Handle is an open USBFS device. A handle may claim at most one interface;
// the application only needs interface 2.
type Handle struct {
	file    *os.File
	path    string
	claimed int
}

// OpenUSB opens /dev/bus/usb/BBB/DDD read-write. It does not claim any
// interface and does not detach a kernel driver.
func OpenUSB(path string) (*Handle, error) {
	f, err := os.OpenFile(path, os.O_RDWR|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, classify(err)
	}
	return &Handle{file: f, path: path, claimed: -1}, nil
}

// Close releases any claimed interface and closes the file.
func (h *Handle) Close() error {
	if h == nil || h.file == nil {
		return nil
	}
	var err error
	if h.claimed >= 0 {
		_ = h.ReleaseInterface(uint32(h.claimed))
	}
	err = h.file.Close()
	h.file = nil
	return err
}

// ClaimInterface claims one interface. The kernel must not have a driver
// bound to it. This package never detaches a driver.
func (h *Handle) ClaimInterface(iface uint32) error {
	if h == nil || h.file == nil {
		return ErrNotFound
	}
	n := iface
	if err := ioctlRet(h.file.Fd(), usbdevfsClaimInterface, unsafe.Pointer(&n)); err != nil {
		return classify(err)
	}
	h.claimed = int(iface)
	return nil
}

// ReleaseInterface releases a previously claimed interface.
func (h *Handle) ReleaseInterface(iface uint32) error {
	if h == nil || h.file == nil {
		return nil
	}
	n := iface
	err := ioctlRet(h.file.Fd(), usbdevfsReleaseInterface, unsafe.Pointer(&n))
	if h.claimed == int(iface) {
		h.claimed = -1
	}
	return classify(err)
}

// ControlOut performs a host-to-device control transfer.
func (h *Handle) ControlOut(requestType, request uint8, value, index uint16, data []byte, timeout time.Duration) error {
	if len(data) == 0 {
		return fmt.Errorf("usb: empty control-out payload")
	}
	_, err := h.control(requestType, request, value, index, data, timeout, false)
	return err
}

// ControlIn performs a device-to-host control transfer and returns the bytes
// actually transferred.
func (h *Handle) ControlIn(requestType, request uint8, value, index uint16, length int, timeout time.Duration) ([]byte, error) {
	if length <= 0 {
		return nil, fmt.Errorf("usb: invalid control-in length %d", length)
	}
	buf := make([]byte, length)
	n, err := h.control(requestType, request, value, index, buf, timeout, true)
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

func (h *Handle) control(requestType, request uint8, value, index uint16, data []byte, timeout time.Duration, in bool) (int, error) {
	if h == nil || h.file == nil {
		return 0, ErrNotFound
	}
	if len(data) > 0xffff {
		return 0, fmt.Errorf("usb: control payload too large")
	}
	ct := ctrlTransfer{
		RequestType: requestType,
		Request:     request,
		Value:       value,
		Index:       index,
		Length:      uint16(len(data)),
		Timeout:     timeoutMillis(timeout),
		Data:        uintptr(unsafe.Pointer(&data[0])),
	}
	r, _, errno := syscall.Syscall(syscall.SYS_IOCTL, h.file.Fd(), usbdevfsControl, uintptr(unsafe.Pointer(&ct)))
	runtime.KeepAlive(data)
	if errno != 0 {
		return 0, classify(errno)
	}
	_ = in
	return int(r), nil
}

// BulkOut writes one interrupt/bulk OUT transfer. The endpoint address is the
// raw USB endpoint (for example 0x03).
func (h *Handle) BulkOut(endpoint uint8, data []byte, timeout time.Duration) error {
	if h == nil || h.file == nil {
		return ErrNotFound
	}
	if len(data) == 0 {
		return fmt.Errorf("usb: empty bulk-out payload")
	}
	bt := bulkTransfer{
		Endpoint: uint32(endpoint),
		Length:   uint32(len(data)),
		Timeout:  timeoutMillis(timeout),
		Data:     uintptr(unsafe.Pointer(&data[0])),
	}
	r, _, errno := syscall.Syscall(syscall.SYS_IOCTL, h.file.Fd(), usbdevfsBulk, uintptr(unsafe.Pointer(&bt)))
	runtime.KeepAlive(data)
	if errno != 0 {
		return classify(errno)
	}
	if int(r) != len(data) {
		return fmt.Errorf("usb: short OUT transfer: sent %d of %d bytes", r, len(data))
	}
	return nil
}

// SetFeature sends a feature report. The payload is the report data without a
// report ID; wValue selects report number zero.
func (h *Handle) SetFeature(iface uint16, data []byte) error {
	return h.ControlOut(0x21, 0x09, 0x0300, iface, data, 2*time.Second)
}

// GetFeature reads a feature report.
func (h *Handle) GetFeature(iface uint16, length int) ([]byte, error) {
	return h.ControlIn(0xa1, 0x01, 0x0300, iface, length, 2*time.Second)
}

// GetHIDReportDescriptor reads the report descriptor for an interface.
func (h *Handle) GetHIDReportDescriptor(iface uint16, length int) ([]byte, error) {
	return h.ControlIn(0x81, 0x06, 0x2200, iface, length, 2*time.Second)
}

func timeoutMillis(d time.Duration) uint32 {
	if d <= 0 {
		return 2000
	}
	ms := d.Milliseconds()
	if ms <= 0 {
		ms = 1
	}
	if ms > int64(^uint32(0)) {
		ms = int64(^uint32(0))
	}
	return uint32(ms)
}

func ioctlRet(fd uintptr, request uintptr, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, request, uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

func classify(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, syscall.EACCES), errors.Is(err, syscall.EPERM):
		return fmt.Errorf("%w: %v", ErrPermission, err)
	case errors.Is(err, syscall.ENODEV), errors.Is(err, syscall.ENOENT), errors.Is(err, syscall.ESHUTDOWN):
		return fmt.Errorf("%w: %v", ErrDisconnected, err)
	case errors.Is(err, syscall.EBUSY):
		return fmt.Errorf("%w: %v", ErrBusy, err)
	default:
		return err
	}
}
