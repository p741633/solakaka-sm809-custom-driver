package device

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/usb"
)

type fakeBackend struct {
	mu             sync.Mutex
	devices        []usb.Device
	verifyState    string
	verifyCalls    int
	writes         int
	readCalls      int
	handshakeCalls int
	featureCalls   int
	writeErr       error
}

func (f *fakeBackend) IsMock() bool { return false }

func (f *fakeBackend) Scan() ([]usb.Device, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]usb.Device, len(f.devices))
	copy(out, f.devices)
	return out, nil
}

func (f *fakeBackend) Verify(ctx context.Context, d usb.Device) Compatibility {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.verifyCalls++
	state := f.verifyState
	if state == "" {
		state = "verified"
	}
	return Compatibility{State: state, Detail: "fake verification", CheckedAt: time.Now().UTC()}
}

func (f *fakeBackend) WriteLayer(ctx context.Context, d usb.Device, layer int, table holtek.Table) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writes++
	return f.writeErr
}

func (f *fakeBackend) ApplyPollingRate(ctx context.Context, d usb.Device, hz int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.featureCalls++
	return f.writeErr
}

func (f *fakeBackend) ApplyDPI(ctx context.Context, d usb.Device, cfg holtek.DPIConfig) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.featureCalls++
	return f.writeErr
}

func (f *fakeBackend) ApplyLighting(ctx context.Context, d usb.Device, cfg holtek.LightingConfig) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.featureCalls++
	return f.writeErr
}

func (f *fakeBackend) ReadFeature(ctx context.Context, d usb.Device) (FeatureProbe, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.readCalls++
	return FeatureProbe{
		DeviceID: d.Fingerprint(), SysfsName: d.SysfsName,
		Interface: 2, ReportID: 0, State: "unverified",
		Note: "fake backend", CompletedAt: time.Now().UTC(),
	}, nil
}

func (f *fakeBackend) ProbeHandshake(ctx context.Context, d usb.Device) (FeatureProbe, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handshakeCalls++
	return FeatureProbe{
		DeviceID: d.Fingerprint(), SysfsName: d.SysfsName,
		Interface: 2, ReportID: 0, ProbeMode: "handshake", State: "key-confirmed",
		KeyConfirmed: true, CipherKey: "FB1570", TokenHex: "020ff2400000",
		Note: "fake backend", CompletedAt: time.Now().UTC(),
	}, nil
}

func TestReadFeatureRequiresVerifiedGate(t *testing.T) {
	f := &fakeBackend{verifyState: "permission-denied"}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ReadFeature(context.Background()); err == nil {
		t.Fatal("read-only feature request was allowed with a closed compatibility gate")
	}
	if f.readCalls != 0 {
		t.Fatalf("backend read calls = %d after a blocked request", f.readCalls)
	}
}

func TestReadFeatureSucceedsAfterVerification(t *testing.T) {
	f := &fakeBackend{}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	p, err := m.ReadFeature(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if f.readCalls != 1 || p.SysfsName != "one" {
		t.Fatalf("read calls = %d, probe = %+v", f.readCalls, p)
	}
}

func (f *fakeBackend) setDevices(devs ...usb.Device) {
	f.mu.Lock()
	f.devices = devs
	f.mu.Unlock()
}

func newTestManager(f *fakeBackend) *Manager {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewManager(f, log, "")
}

func devWithName(name string) usb.Device {
	d := mockDevice()
	d.SysfsName = name
	return d
}

func TestRescanAutoSelectsAndVerifiesWithoutWriting(t *testing.T) {
	f := &fakeBackend{}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	v := m.View()
	if v.SelectedID != "one" {
		t.Fatalf("selected = %q", v.SelectedID)
	}
	if v.WriteGate != "ready" {
		t.Fatalf("write gate = %q (%s)", v.WriteGate, v.WriteGateDetail)
	}
	if f.writes != 0 {
		t.Fatalf("scan performed %d writes", f.writes)
	}
	if f.verifyCalls != 1 {
		t.Fatalf("verify calls = %d", f.verifyCalls)
	}
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.verifyCalls != 1 {
		t.Fatal("cached verification was repeated unnecessarily")
	}
}

func TestMultipleDevicesAreNeverAutoSelected(t *testing.T) {
	f := &fakeBackend{}
	f.setDevices(devWithName("one"), devWithName("two"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	v := m.View()
	if !v.Multiple || v.Selected != nil || v.WriteGate != "no-selection" {
		t.Fatalf("unexpected view: multiple=%v selected=%v gate=%s", v.Multiple, v.Selected, v.WriteGate)
	}
	if f.verifyCalls != 0 {
		t.Fatal("manager verified a device it had not selected")
	}
	if err := m.Select(context.Background(), "two"); err != nil {
		t.Fatal(err)
	}
	if v := m.View(); v.SelectedID != "two" || v.WriteGate != "ready" {
		t.Fatalf("selection failed: %+v", v)
	}
	if err := m.Select(context.Background(), "missing"); err == nil {
		t.Fatal("selected a device that was not present")
	}
}

func TestDisconnectAndReconnectInvalidateVerification(t *testing.T) {
	f := &fakeBackend{}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.verifyCalls != 1 {
		t.Fatal("initial verification missing")
	}
	f.setDevices()
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	if v := m.View(); v.Present || v.Selected != nil {
		t.Fatalf("device still shown after disconnect: %+v", v)
	}
	f.setDevices(devWithName("one"))
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	v := m.View()
	if v.SelectedID != "one" || v.WriteGate != "ready" {
		t.Fatalf("reconnect did not restore a verified selection: %+v", v)
	}
	if f.verifyCalls != 2 {
		t.Fatalf("verify calls after reconnect = %d, want 2", f.verifyCalls)
	}
}

func TestApplyRequiresVerifiedCompatibility(t *testing.T) {
	f := &fakeBackend{verifyState: "permission-denied"}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	table, _ := holtek.ReferenceDefaultLayer(1)
	_, err := m.ApplyLayer(context.Background(), 1, table)
	if err == nil {
		t.Fatal("write was attempted without a verified compatibility gate")
	}
	if f.writes != 0 {
		t.Fatalf("writes = %d after blocked apply", f.writes)
	}
}

func TestApplyWritesOnlyAfterVerificationAndPropagatesFailure(t *testing.T) {
	f := &fakeBackend{}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	table, _ := holtek.ReferenceDefaultLayer(1)
	meta, err := m.ApplyLayer(context.Background(), 1, table)
	if err != nil {
		t.Fatal(err)
	}
	if f.writes != 1 {
		t.Fatalf("writes = %d", f.writes)
	}
	if meta.SysfsName != "one" || meta.DeviceID == "" {
		t.Fatalf("meta = %+v", meta)
	}
	f.writeErr = &holtek.StepError{Step: "button-table commit", Err: errors.New("timeout")}
	if _, err := m.ApplyLayer(context.Background(), 1, table); err == nil {
		t.Fatal("write error was swallowed")
	}
	if f.writes != 2 {
		t.Fatalf("writes after failure = %d", f.writes)
	}
}

func TestApplyRejectsInvalidLayerBeforeBackend(t *testing.T) {
	f := &fakeBackend{}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	table, _ := holtek.ReferenceDefaultLayer(1)
	if _, err := m.ApplyLayer(context.Background(), 3, table); err == nil {
		t.Fatal("invalid layer reached backend")
	}
	if f.writes != 0 {
		t.Fatal("invalid layer caused a write")
	}
}

func TestRunStopsWhenContextIsCancelled(t *testing.T) {
	f := &fakeBackend{}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		m.Run(ctx, 5*time.Millisecond)
		close(done)
	}()
	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not stop after context cancellation")
	}
}

func TestProbeHandshakeRequiresVerifiedGate(t *testing.T) {
	f := &fakeBackend{verifyState: "permission-denied"}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ProbeHandshake(context.Background()); err == nil {
		t.Fatal("handshake probe was allowed with a closed compatibility gate")
	}
	if f.handshakeCalls != 0 {
		t.Fatalf("backend handshake calls = %d after a blocked request", f.handshakeCalls)
	}
}

func TestProbeHandshakeSucceedsAfterVerification(t *testing.T) {
	f := &fakeBackend{}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	p, err := m.ProbeHandshake(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !p.KeyConfirmed || p.CipherKey != "FB1570" || p.ProbeMode != "handshake" {
		t.Fatalf("probe = %+v", p)
	}
}

func TestApplyHandshakeProbeRecordsTargetCapture(t *testing.T) {
	p := newHandshakeProbe(mockDevice())
	wire := holtek.Encrypt(holtek.Packet{0x83, 0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00, 0x00})
	kp := holtek.KeyProbe{Key: holtek.TargetKey, Token: [6]byte{0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00}, Wire: wire, Plain: holtek.Packet{0x83, 0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00, 0x00}}
	applyHandshakeProbe(&p, kp)
	if !p.KeyConfirmed || p.CipherKey != "FB1570" || p.TokenHex != "020ff2400000" {
		t.Fatalf("probe = %+v", p)
	}
	if p.PlainHex != "83020ff240000000" || p.WireHex != "2528f5ff04faf6ee" {
		t.Fatalf("wire/plain = %q/%q", p.WireHex, p.PlainHex)
	}
	if p.ChecksumValid {
		t.Fatal("captured handshake response unexpectedly marked checksum-valid")
	}
}

func TestFeatureWritesRequireVerifiedGate(t *testing.T) {
	f := &fakeBackend{verifyState: "permission-denied"}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ApplyPollingRate(context.Background(), 500); err == nil {
		t.Fatal("polling write was allowed with a closed compatibility gate")
	}
	if _, err := m.ApplyDPI(context.Background(), holtek.DefaultPerformanceConfig().DPI); err == nil {
		t.Fatal("DPI write was allowed with a closed compatibility gate")
	}
	if _, err := m.ApplyLighting(context.Background(), holtek.DefaultLightingConfig()); err == nil {
		t.Fatal("lighting write was allowed with a closed compatibility gate")
	}
	if f.featureCalls != 0 {
		t.Fatalf("backend feature calls = %d after blocked writes", f.featureCalls)
	}
}

func TestFeatureWritesReachBackendWhenVerifiedAndValidateFirst(t *testing.T) {
	f := &fakeBackend{}
	f.setDevices(devWithName("one"))
	m := newTestManager(f)
	if err := m.Rescan(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ApplyPollingRate(context.Background(), 2000); err == nil {
		t.Fatal("unsupported polling rate accepted")
	}
	cfg := holtek.DefaultPerformanceConfig().DPI
	cfg.Stages[0] = 1234
	if _, err := m.ApplyDPI(context.Background(), cfg); err == nil {
		t.Fatal("invalid DPI accepted")
	}
	lighting := holtek.DefaultLightingConfig()
	lighting.Mode = 99
	if _, err := m.ApplyLighting(context.Background(), lighting); err == nil {
		t.Fatal("invalid lighting mode accepted")
	}
	if f.featureCalls != 0 {
		t.Fatalf("invalid feature configurations reached backend: %d", f.featureCalls)
	}
	if _, err := m.ApplyPollingRate(context.Background(), 500); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ApplyDPI(context.Background(), holtek.DefaultPerformanceConfig().DPI); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ApplyLighting(context.Background(), holtek.DefaultLightingConfig()); err != nil {
		t.Fatal(err)
	}
	if f.featureCalls != 3 {
		t.Fatalf("backend feature calls = %d, want 3", f.featureCalls)
	}
}
