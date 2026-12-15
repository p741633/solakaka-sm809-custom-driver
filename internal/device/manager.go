package device

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"syscall"
	"time"

	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/usb"
)

// Manager tracks present target devices, one selection and the last
// verification result. It does not persist profiles or device selections.
type Manager struct {
	backend Backend
	log     *slog.Logger

	mu       sync.RWMutex
	devices  []usb.Device
	compat   map[string]Compatibility
	selected string
	lastScan time.Time
	lastErr  string

	scanMu sync.Mutex
}

// NewManager creates a manager. selected may be empty.
func NewManager(backend Backend, log *slog.Logger, selected string) *Manager {
	if log == nil {
		log = slog.Default()
	}
	return &Manager{backend: backend, log: log, compat: map[string]Compatibility{}, selected: selected}
}

// IsMock reports whether the manager's backend is the explicit mock.
func (m *Manager) IsMock() bool { return m.backend.IsMock() }

// Run periodically rescans sysfs. It is the hotplug mechanism; it avoids a
// libudev runtime dependency. The first scan is performed immediately.
func (m *Manager) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	_ = m.Rescan(ctx)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = m.Rescan(ctx)
		}
	}
}

// Rescan updates the device list, selection and cache, then performs a
// read-only compatibility check if the selected device has no cached result.
func (m *Manager) Rescan(ctx context.Context) error {
	m.scanMu.Lock()
	defer m.scanMu.Unlock()

	list, err := m.backend.Scan()
	if err != nil {
		m.mu.Lock()
		m.lastErr = err.Error()
		m.lastScan = time.Now().UTC()
		m.mu.Unlock()
		m.log.Error("USB scan failed", "error", err)
		return err
	}

	m.mu.Lock()
	old := make(map[string]usb.Device, len(m.devices))
	for _, d := range m.devices {
		old[d.Fingerprint()] = d
	}
	now := make(map[string]usb.Device, len(list))
	for _, d := range list {
		now[d.Fingerprint()] = d
	}
	for fp, d := range now {
		if _, ok := old[fp]; !ok {
			m.log.Info("target USB device connected", "device", d.SysfsName, "node", d.Node, "vid", fmt.Sprintf("%04x", d.VID), "pid", fmt.Sprintf("%04x", d.PID))
		}
	}
	for fp, d := range old {
		if _, ok := now[fp]; !ok {
			m.log.Warn("target USB device disconnected", "device", d.SysfsName, "node", d.Node)
			delete(m.compat, fp)
		}
	}
	m.devices = list
	m.lastScan = time.Now().UTC()
	m.lastErr = ""

	selectedPresent := false
	for _, d := range list {
		if d.SysfsName == m.selected {
			selectedPresent = true
			break
		}
	}
	if !selectedPresent {
		if len(list) == 1 {
			previous := m.selected
			m.selected = list[0].SysfsName
			if previous != "" {
				m.log.Info("selected the only present target device", "device", m.selected)
			}
		} else if len(list) > 1 {
			// Multiple identical IDs are present. Never guess. Keep the old
			// selection only if it still exists; here it does not.
			m.selected = ""
		} else {
			m.selected = ""
		}
	}
	// Verify the selected device if the current scan has no cached result.
	var need []usb.Device
	if m.selected != "" {
		for _, d := range list {
			if d.SysfsName == m.selected {
				if _, ok := m.compat[d.Fingerprint()]; !ok {
					need = append(need, d)
				}
				break
			}
		}
	}
	m.mu.Unlock()

	for _, d := range need {
		m.verifyAndCache(ctx, d)
	}
	return nil
}

func (m *Manager) verifyAndCache(ctx context.Context, d usb.Device) Compatibility {
	compat := m.backend.Verify(ctx, d)
	m.mu.Lock()
	old, had := m.compat[d.Fingerprint()]
	m.compat[d.Fingerprint()] = compat
	m.mu.Unlock()
	if !had || old.State != compat.State {
		attrs := []any{"device", d.SysfsName, "state", compat.State}
		if compat.Detail != "" {
			attrs = append(attrs, "detail", compat.Detail)
		}
		if compat.State == "verified" || compat.State == "mock" {
			m.log.Info("device compatibility verification", attrs...)
		} else {
			m.log.Warn("device compatibility verification", attrs...)
		}
	}
	return compat
}

// Select chooses one present device and performs a read-only verification if
// it does not already have a cached result.
func (m *Manager) Select(ctx context.Context, id string) error {
	m.mu.RLock()
	var target *usb.Device
	for i := range m.devices {
		if m.devices[i].SysfsName == id {
			d := m.devices[i]
			target = &d
			break
		}
	}
	m.mu.RUnlock()
	if target == nil {
		return fmt.Errorf("device %q is not present", id)
	}
	m.mu.Lock()
	m.selected = id
	_, cached := m.compat[target.Fingerprint()]
	m.mu.Unlock()
	if !cached {
		m.verifyAndCache(ctx, *target)
	}
	return nil
}

// VerifySelected forces a read-only re-check of the selected device.
func (m *Manager) VerifySelected(ctx context.Context) (Compatibility, error) {
	m.mu.RLock()
	var target *usb.Device
	for i := range m.devices {
		if m.devices[i].SysfsName == m.selected {
			d := m.devices[i]
			target = &d
			break
		}
	}
	m.mu.RUnlock()
	if target == nil {
		return Compatibility{}, errors.New("no selected target device")
	}
	return m.verifyAndCache(ctx, *target), nil
}

// SelectedFingerprint returns the selected device's app-side identity.
func (m *Manager) SelectedFingerprint() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, d := range m.devices {
		if d.SysfsName == m.selected {
			return d.Fingerprint()
		}
	}
	return ""
}

// ApplyTable sends the active button table to the selected device. The
// backend re-verifies the descriptor immediately before the first
// configuration packet. This method returns an error unless both the cached
// gate and the live check pass.
func (m *Manager) ApplyTable(ctx context.Context, table holtek.Table) (WriteRecordMeta, error) {
	return m.apply(ctx, holtek.ActiveButtonBlock, table)
}

// ApplyLayer is retained for older callers and tests. The application UI no
// longer selects layers; production writes use ApplyTable.
func (m *Manager) ApplyLayer(ctx context.Context, layer int, table holtek.Table) (WriteRecordMeta, error) {
	return m.apply(ctx, layer, table)
}

func (m *Manager) apply(ctx context.Context, layer int, table holtek.Table) (WriteRecordMeta, error) {
	if err := holtek.ValidateLayer(layer); err != nil {
		return WriteRecordMeta{}, err
	}
	if err := holtek.ValidateForWrite(table); err != nil {
		return WriteRecordMeta{}, err
	}
	m.mu.RLock()
	var target *usb.Device
	for i := range m.devices {
		if m.devices[i].SysfsName == m.selected {
			d := m.devices[i]
			target = &d
			break
		}
	}
	var compat Compatibility
	if target != nil {
		compat = m.compat[target.Fingerprint()]
	}
	m.mu.RUnlock()
	if target == nil {
		return WriteRecordMeta{}, errors.New("no selected mouse is connected; no packet was sent")
	}
	if compat.State != "verified" && compat.State != "mock" {
		return WriteRecordMeta{}, fmt.Errorf("compatibility gate is not open (%s); press Verify communication and resolve the reported issue before writing", compat.State)
	}
	if err := ctx.Err(); err != nil {
		return WriteRecordMeta{}, err
	}
	if err := m.backend.WriteLayer(ctx, *target, layer, table); err != nil {
		return WriteRecordMeta{}, err
	}
	return WriteRecordMeta{DeviceID: target.Fingerprint(), SysfsName: target.SysfsName}, nil
}

// featureTarget returns the selected device and its cached compatibility
// result. It is shared by the feature write methods.
func (m *Manager) featureTarget() (usb.Device, Compatibility, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, d := range m.devices {
		if d.SysfsName == m.selected {
			return d, m.compat[d.Fingerprint()], nil
		}
	}
	return usb.Device{}, Compatibility{}, errors.New("no selected mouse is connected; no packet was sent")
}

func requireWriteGate(target usb.Device, compat Compatibility) error {
	if target.Node == "" {
		return errors.New("no selected mouse is connected; no packet was sent")
	}
	if compat.State != "verified" && compat.State != "mock" {
		return fmt.Errorf("compatibility gate is not open (%s); press Verify communication and resolve the reported issue before writing", compat.State)
	}
	return nil
}

// ApplyPollingRate sends the polling-rate command to the selected device.
func (m *Manager) ApplyPollingRate(ctx context.Context, hz int) (WriteRecordMeta, error) {
	if _, err := holtek.PollingRateCode(hz); err != nil {
		return WriteRecordMeta{}, err
	}
	target, compat, err := m.featureTarget()
	if err != nil {
		return WriteRecordMeta{}, err
	}
	if err := requireWriteGate(target, compat); err != nil {
		return WriteRecordMeta{}, err
	}
	if err := ctx.Err(); err != nil {
		return WriteRecordMeta{}, err
	}
	if err := m.backend.ApplyPollingRate(ctx, target, hz); err != nil {
		return WriteRecordMeta{}, err
	}
	return WriteRecordMeta{DeviceID: target.Fingerprint(), SysfsName: target.SysfsName}, nil
}

// ApplyDPI sends the DPI configuration to the selected device.
func (m *Manager) ApplyDPI(ctx context.Context, cfg holtek.DPIConfig) (WriteRecordMeta, error) {
	if err := holtek.ValidateDPIConfig(cfg); err != nil {
		return WriteRecordMeta{}, err
	}
	target, compat, err := m.featureTarget()
	if err != nil {
		return WriteRecordMeta{}, err
	}
	if err := requireWriteGate(target, compat); err != nil {
		return WriteRecordMeta{}, err
	}
	if err := ctx.Err(); err != nil {
		return WriteRecordMeta{}, err
	}
	if err := m.backend.ApplyDPI(ctx, target, cfg); err != nil {
		return WriteRecordMeta{}, err
	}
	return WriteRecordMeta{DeviceID: target.Fingerprint(), SysfsName: target.SysfsName}, nil
}

// ApplyLighting sends the lighting configuration to the selected device.
func (m *Manager) ApplyLighting(ctx context.Context, cfg holtek.LightingConfig) (WriteRecordMeta, error) {
	if err := holtek.ValidateLightingConfig(cfg); err != nil {
		return WriteRecordMeta{}, err
	}
	target, compat, err := m.featureTarget()
	if err != nil {
		return WriteRecordMeta{}, err
	}
	if err := requireWriteGate(target, compat); err != nil {
		return WriteRecordMeta{}, err
	}
	if err := ctx.Err(); err != nil {
		return WriteRecordMeta{}, err
	}
	if err := m.backend.ApplyLighting(ctx, target, cfg); err != nil {
		return WriteRecordMeta{}, err
	}
	return WriteRecordMeta{DeviceID: target.Fingerprint(), SysfsName: target.SysfsName}, nil
}

// ReadFeature performs a read-only diagnostic GET_REPORT on the selected
// device. Like ApplyLayer it requires the live compatibility gate, so the
// request cannot be sent to a device whose interface layout or descriptor was
// not proven. It does not send SET_REPORT or an OUT transfer.
func (m *Manager) ReadFeature(ctx context.Context) (FeatureProbe, error) {
	m.mu.RLock()
	var target *usb.Device
	for i := range m.devices {
		if m.devices[i].SysfsName == m.selected {
			d := m.devices[i]
			target = &d
			break
		}
	}
	var compat Compatibility
	if target != nil {
		compat = m.compat[target.Fingerprint()]
	}
	m.mu.RUnlock()
	if target == nil {
		return FeatureProbe{}, errors.New("no selected mouse is connected; no request was sent")
	}
	if compat.State != "verified" && compat.State != "mock" {
		return FeatureProbe{}, fmt.Errorf("compatibility gate is not open (%s); verify communication and resolve the reported issue before requesting a feature report", compat.State)
	}
	if err := ctx.Err(); err != nil {
		return FeatureProbe{}, err
	}
	probe, err := m.backend.ReadFeature(ctx, *target)
	if err == nil {
		m.log.Info("read-only feature report request", "device", target.SysfsName, "state", probe.State, "mock", probe.Mock)
	}
	return probe, err
}

// ProbeHandshake performs the observed 0x83/GET_REPORT read handshake on the
// selected device. Like ReadFeature it requires the live compatibility gate
// and sends no configuration block, token echo or commit.
func (m *Manager) ProbeHandshake(ctx context.Context) (FeatureProbe, error) {
	m.mu.RLock()
	var target *usb.Device
	for i := range m.devices {
		if m.devices[i].SysfsName == m.selected {
			d := m.devices[i]
			target = &d
			break
		}
	}
	var compat Compatibility
	if target != nil {
		compat = m.compat[target.Fingerprint()]
	}
	m.mu.RUnlock()
	if target == nil {
		return FeatureProbe{}, errors.New("no selected mouse is connected; no request was sent")
	}
	if compat.State != "verified" && compat.State != "mock" {
		return FeatureProbe{}, fmt.Errorf("compatibility gate is not open (%s); verify communication and resolve the reported issue before probing the handshake", compat.State)
	}
	if err := ctx.Err(); err != nil {
		return FeatureProbe{}, err
	}
	probe, err := m.backend.ProbeHandshake(ctx, *target)
	if err == nil {
		m.log.Info("read handshake probe", "device", target.SysfsName, "state", probe.State, "keyConfirmed", probe.KeyConfirmed, "mock", probe.Mock)
	}
	return probe, err
}

// WriteRecordMeta identifies the device for an app-side journal record.
type WriteRecordMeta struct {
	DeviceID  string
	SysfsName string
}

// AccessStatus checks the device node as the current user. It does not open or
// claim the device.
func AccessStatus(d *usb.Device) AccessInfo {
	if d == nil {
		return AccessInfo{}
	}
	a := AccessInfo{DeviceNode: d.Node}
	if d.Node == "" || d.Node == "mock" {
		if d.Node == "mock" {
			a.Exists = true
			a.Readable = true
			a.Writable = true
			return a
		}
		a.Error = "no USB device node is known"
		return a
	}
	if _, err := os.Stat(d.Node); err != nil {
		if os.IsNotExist(err) {
			a.Error = "device node does not exist (is /dev/bus/usb available?)"
		} else {
			a.Error = err.Error()
		}
		return a
	}
	a.Exists = true
	// A mode check plus an access(2) check respects ACLs such as udev's
	// uaccess tag, which a raw stat() check would miss.
	if err := syscall.Access(d.Node, 4); err == nil {
		a.Readable = true
	}
	if err := syscall.Access(d.Node, 2); err == nil {
		a.Writable = true
	}
	if !a.Readable || !a.Writable {
		a.Error = "this user cannot read and write the USB device node"
	}
	return a
}

// View returns a consistent snapshot for the UI.
func (m *Manager) View() View {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v := View{
		Multiple:          len(m.devices) > 1,
		SelectedID:        m.selected,
		Devices:           make([]DeviceSummary, 0, len(m.devices)),
		LastScan:          m.lastScan,
		LastError:         m.lastErr,
		Mock:              m.backend.IsMock(),
		ReadbackSupported: false,
		IdentityNote:      identityNote(),
	}
	var selectedDevice *usb.Device
	for i := range m.devices {
		d := m.devices[i]
		v.Devices = append(v.Devices, summarize(d))
		if d.SysfsName == m.selected {
			selectedDevice = &d
		}
	}
	if len(m.devices) > 0 {
		v.Present = true
	}
	if selectedDevice != nil {
		s := summarize(*selectedDevice)
		v.Selected = &s
		v.Access = AccessStatus(selectedDevice)
		v.Compatibility = m.compat[selectedDevice.Fingerprint()]
		if v.Compatibility.State == "" {
			v.Compatibility.State = "unchecked"
			v.Compatibility.Detail = "the configuration interface has not been verified"
		}
	} else {
		v.Compatibility.State = "unchecked"
		v.Compatibility.Detail = "no target device is selected"
	}
	v.WriteGate, v.WriteGateDetail = writeGate(v)
	return v
}

func writeGate(v View) (string, string) {
	if v.Mock {
		return "mock", "development mode: no hardware is addressed"
	}
	if v.Selected == nil {
		if v.Present {
			return "no-selection", "multiple target devices are present; select one explicitly"
		}
		return "device-disconnected", "no 04d9:a09f target device is present"
	}
	if !v.Access.Exists {
		return "node-missing", v.Access.Error
	}
	if !v.Access.Readable || !v.Access.Writable {
		return "permission-denied", v.Access.Error
	}
	switch v.Compatibility.State {
	case "verified":
		return "ready", "interface layout and report descriptor verified; future writes still require confirmation"
	case "incompatible":
		return "incompatible", "the interface layout or HID report descriptor does not match; writes are disabled"
	case "permission-denied":
		return "permission-denied", "the configuration interface could not be claimed; install the udev rule and reconnect"
	case "disconnected":
		return "device-disconnected", "the device disappeared during verification"
	case "error":
		return "verification-failed", v.Compatibility.Detail
	default:
		return "not-verified", "press Verify communication before writing"
	}
}
