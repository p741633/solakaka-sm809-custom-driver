package device

import (
	"context"
	"fmt"
	"sync"
	"time"

	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/usb"
)

// MockBackend is selected only by the explicit --mock flag or SM809_MOCK=1.
// It never claims to be hardware and the UI marks every operation as mock.
type MockBackend struct {
	mu     sync.Mutex
	Writes []MockWrite
}

// MockWrite is one simulated transfer.
type MockWrite struct {
	Layer int
	Table holtek.Table
	At    time.Time
}

func (m *MockBackend) IsMock() bool { return true }

func (m *MockBackend) Scan() ([]usb.Device, error) {
	return []usb.Device{mockDevice()}, nil
}

func (m *MockBackend) Verify(ctx context.Context, d usb.Device) Compatibility {
	checks := []Check{
		{Name: "Mock device", OK: true, Detail: "simulated USB interface; no hardware is being accessed", Blocking: true},
	}
	return Compatibility{
		State: "mock", Detail: "mock device verified by the explicit development mode; no hardware communication occurred",
		Checks: checks, CheckedAt: time.Now().UTC(),
	}
}

func (m *MockBackend) WriteLayer(ctx context.Context, d usb.Device, layer int, table holtek.Table) error {
	if err := holtek.ValidateLayer(layer); err != nil {
		return err
	}
	if err := holtek.ValidateForWrite(table); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Exercise the real protocol encoder in memory, but do not expose a
	// transport that could reach hardware.
	packet, err := holtek.Command(holtek.CmdWriteTableHeader, []byte{byte(layer), holtek.TableSize})
	if err != nil {
		return err
	}
	if got := holtek.Decrypt(packet); got[0] != holtek.CmdWriteTableHeader {
		return fmt.Errorf("device: mock header self-check failed")
	}
	m.mu.Lock()
	m.Writes = append(m.Writes, MockWrite{Layer: layer, Table: table, At: time.Now().UTC()})
	m.mu.Unlock()
	return nil
}

// ReadFeature deliberately returns no simulated bytes. The mock mode is for
// UI and API development, and inventing a feature-report payload would look
// like hardware evidence. The result says only that no USB request was made.
func (m *MockBackend) ReadFeature(ctx context.Context, d usb.Device) (FeatureProbe, error) {
	if err := ctx.Err(); err != nil {
		return FeatureProbe{}, err
	}
	return FeatureProbe{
		DeviceID:    d.Fingerprint(),
		SysfsName:   d.SysfsName,
		Interface:   holtek.ConfigurationInterface,
		ReportID:    holtek.FeatureReportID,
		Request:     "GET_REPORT bmRequestType=0xA1 bRequest=0x01 wValue=0x0300 wIndex=2 wLength=8",
		State:       "mock",
		Note:        "Mock backend: no USB request was made and no response was invented.",
		Mock:        true,
		CompletedAt: time.Now().UTC(),
	}, nil
}

// ProbeHandshake never invents a cipher key or token. Mock mode reports only
// that no USB request was made.
func (m *MockBackend) ProbeHandshake(ctx context.Context, d usb.Device) (FeatureProbe, error) {
	if err := ctx.Err(); err != nil {
		return FeatureProbe{}, err
	}
	return FeatureProbe{
		DeviceID:    d.Fingerprint(),
		SysfsName:   d.SysfsName,
		Interface:   holtek.ConfigurationInterface,
		ReportID:    holtek.FeatureReportID,
		ProbeMode:   "handshake",
		Request:     "SET_REPORT 0x83 00 00 00 00 00 00 then GET_REPORT (not sent in mock mode)",
		State:       "mock",
		Note:        "Mock backend: no handshake request was made and no key, token or response was invented.",
		Mock:        true,
		CompletedAt: time.Now().UTC(),
	}, nil
}

func mockDevice() usb.Device {
	rep := usb.HIDDescriptor{BCD: 0x0110, NumDescriptors: 1, ReportType: 0x22, ReportLength: uint16(len(holtek.ExpectedReportDescriptor))}
	return usb.Device{
		SysfsName:    "mock-0",
		Bus:          0,
		Dev:          0,
		Node:         "mock",
		VID:          holtek.VID,
		PID:          holtek.PID,
		BCDDevice:    0x0301,
		USBVersion:   "2.00",
		Manufacturer: "MOCK — no hardware",
		Product:      "SM809 Wired mock device",
		Speed:        "mock",
		MaxPowerMA:   100,
		ConfigValue:  1,
		Interfaces: []usb.Interface{
			{Number: 0, Class: 3, SubClass: 1, Protocol: 2, Driver: "mock"},
			{Number: 1, Class: 3, Driver: "mock"},
			{Number: 2, Class: 3, Driver: "", HID: &rep, Endpoints: []usb.Endpoint{{Address: 0x03, Attributes: 3, MaxPacketSize: 64, Interval: 4}}},
		},
	}
}
