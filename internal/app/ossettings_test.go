package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"solakaka-sm809/internal/device"
	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/platform"
	"solakaka-sm809/internal/usb"
)

type appFakeKWin struct {
	props       map[string]string
	doubleClick string
	emits       int
	writes      []string
}

func newAppFakeKWin() *appFakeKWin {
	f := &appFakeKWin{props: map[string]string{}}
	for k, v := range map[string]string{
		"vendor":                      "u 1241",
		"product":                     "u 41119",
		"pointer":                     "b true",
		"supportsPointerAcceleration": "b true",
		"name":                        `s "E-Signal USB Gaming Mouse"`,
		"supportsPointerAccelerationProfileAdaptive": "b true",
		"supportsPointerAccelerationProfileFlat":     "b true",
		"pointerAcceleration":                        "d 0",
		"pointerAccelerationProfileAdaptive":         "b true",
		"pointerAccelerationProfileFlat":             "b false",
		"scrollFactor":                               "d 1",
		"supportsNaturalScroll":                      "b true",
		"naturalScroll":                              "b false",
	} {
		f.props[k] = v
	}
	return f
}

func (f *appFakeKWin) run(_ context.Context, name string, args ...string) ([]byte, error) {
	switch name {
	case "kreadconfig6":
		if f.doubleClick == "" {
			return []byte("\n"), nil
		}
		return []byte(f.doubleClick + "\n"), nil
	case "kwriteconfig6":
		f.doubleClick = args[len(args)-1]
		f.writes = append(f.writes, "kwriteconfig6 "+strings.Join(args, " "))
		return nil, nil
	case "busctl":
		if len(args) >= 3 && args[0] == "--user" {
			switch args[1] {
			case "call":
				return []byte(`as 1 "event10"` + "\n"), nil
			case "get-property":
				if v, ok := f.props[args[5]]; ok {
					return []byte(v + "\n"), nil
				}
				return nil, errors.New("no such property")
			case "set-property":
				f.props[args[5]] = args[6] + " " + args[7]
				f.writes = append(f.writes, "set-property "+args[5])
				return nil, nil
			case "emit":
				f.emits++
				return nil, nil
			}
		}
	}
	return nil, errors.New("unexpected command " + name)
}

func newAppTestKWin(f *appFakeKWin) *platform.KWin {
	return &platform.KWin{
		Run:      f.run,
		LookPath: func(string) (string, error) { return "/usr/bin/fake", nil },
	}
}

// osTestBackend is a non-mock backend so the OS-settings endpoint is allowed
// to run. It exposes a simulated target device but never touches hardware.
type osTestBackend struct{}

func (osTestBackend) IsMock() bool { return false }
func (osTestBackend) Scan() ([]usb.Device, error) {
	return (&device.MockBackend{}).Scan()
}
func (osTestBackend) Verify(ctx context.Context, d usb.Device) device.Compatibility {
	return device.Compatibility{State: "verified", Detail: "test backend"}
}
func (osTestBackend) WriteLayer(ctx context.Context, d usb.Device, layer int, table holtek.Table) error {
	return nil
}
func (osTestBackend) ApplyPollingRate(ctx context.Context, d usb.Device, hz int) error {
	return nil
}
func (osTestBackend) ApplyDPI(ctx context.Context, d usb.Device, cfg holtek.DPIConfig) error {
	return nil
}
func (osTestBackend) ApplyLighting(ctx context.Context, d usb.Device, cfg holtek.LightingConfig) error {
	return nil
}
func (osTestBackend) ReadFeature(ctx context.Context, d usb.Device) (device.FeatureProbe, error) {
	return device.FeatureProbe{
		DeviceID: d.Fingerprint(), SysfsName: d.SysfsName,
		Interface: 2, ReportID: 0,
		WireHex: "2728f5fff00d6676", PlainHex: "0606000300000000", Length: 8,
		State: "unverified", TransferDone: true,
		Note: "test fixture, not a live USB read", CompletedAt: time.Now().UTC(),
	}, nil
}

func (osTestBackend) ProbeHandshake(ctx context.Context, d usb.Device) (device.FeatureProbe, error) {
	return device.FeatureProbe{
		DeviceID: d.Fingerprint(), SysfsName: d.SysfsName,
		Interface: 2, ProbeMode: "handshake", State: "key-confirmed",
		KeyConfirmed: true, CipherKey: "FB1570",
		Note: "test fixture, not a live USB read", CompletedAt: time.Now().UTC(),
	}, nil
}

func TestOSSettingsEndpointReadsTargetPointer(t *testing.T) {
	f := newAppFakeKWin()
	env := newAppTestEnvWithKWin(t, osTestBackend{}, nil, newAppTestKWin(f))
	rec := env.get("os-settings")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var info platform.KWinInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.Device == nil || info.Device.SysName != "event10" {
		t.Fatalf("info = %+v", info)
	}
	if info.Device.PointerAcceleration != 0 || info.Device.ScrollFactor != 1 {
		t.Fatalf("unexpected settings: %+v", info.Device)
	}
	if info.DoubleClick.IntervalMS != platform.KWinDoubleClickDefault {
		t.Fatalf("double-click = %+v", info.DoubleClick)
	}
}

func TestOSSettingsEndpointAppliesAndReadsBack(t *testing.T) {
	f := newAppFakeKWin()
	env := newAppTestEnvWithKWin(t, osTestBackend{}, nil, newAppTestKWin(f))
	rec := env.post("os-settings", map[string]any{
		"pointerAcceleration":   0.2,
		"doubleClickIntervalMs": 450,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var res struct {
		State    string            `json:"state"`
		Applied  []string          `json:"applied"`
		Settings platform.KWinInfo `json:"settings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.State != OpSuccess {
		t.Fatalf("state = %q", res.State)
	}
	if res.Settings.Device == nil || res.Settings.Device.PointerAcceleration != 0.2 {
		t.Fatalf("read-back = %+v", res.Settings.Device)
	}
	if res.Settings.DoubleClick.IntervalMS != 450 {
		t.Fatalf("double-click read-back = %+v", res.Settings.DoubleClick)
	}
	if f.emits != 1 {
		t.Fatalf("KGlobalSettings emitted %d times for a single double-click change", f.emits)
	}
	if len(res.Applied) != 2 {
		t.Fatalf("applied = %v", res.Applied)
	}
	for _, w := range res.Applied {
		if w != "pointerAcceleration" && w != "DoubleClickInterval" {
			t.Fatalf("unexpected applied property %q", w)
		}
	}
}

func TestOSSettingsEndpointRejectsInvalidValue(t *testing.T) {
	f := newAppFakeKWin()
	env := newAppTestEnvWithKWin(t, osTestBackend{}, nil, newAppTestKWin(f))
	rec := env.post("os-settings", map[string]any{"pointerAcceleration": 2})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := decode[errorResponse](t, rec); got.Code != "invalid-os-setting" {
		t.Fatalf("code = %q", got.Code)
	}
	if len(f.writes) != 0 {
		t.Fatalf("invalid request wrote: %v", f.writes)
	}
}

func TestOSSettingsDisabledInMockMode(t *testing.T) {
	mock := &device.MockBackend{}
	env := newAppTestEnv(t, mock, mock)
	rec := env.get("os-settings")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d: %s", rec.Code, rec.Body.String())
	}
	var info platform.KWinInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if info.Available {
		t.Fatalf("mock mode advertised available OS settings: %+v", info)
	}
	rec = env.post("os-settings", map[string]any{"pointerAcceleration": 0.1})
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST status = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCapabilityMatrixSeparatesOSAndFirmware(t *testing.T) {
	byFeature := map[string]Capability{}
	for _, c := range Capabilities() {
		byFeature[c.Feature] = c
	}
	for _, name := range []string{"DPI", "DPI stages", "Lighting On/Off", "RGB", "Lighting effects", "Polling Rate"} {
		c, ok := byFeature[name]
		if !ok {
			t.Fatalf("capability %q is missing", name)
		}
		if !c.Implemented || !c.ProtocolIdentified || c.HardwareVerified || c.Status != CapImplementedNotVerified {
			t.Fatalf("%s must be implemented but not hardware verified: %+v", name, c)
		}
	}
	for _, name := range []string{"Debounce / Key Response"} {
		c, ok := byFeature[name]
		if !ok {
			t.Fatalf("capability %q is missing", name)
		}
		if c.Implemented || c.HardwareVerified || (c.Status != CapUnknown && c.Status != CapEvidenceOnly) {
			t.Fatalf("%s must not claim implementation or hardware verification: %+v", name, c)
		}
	}
	for _, name := range []string{"Physical button-to-slot mapping"} {
		c, ok := byFeature[name]
		if !ok {
			t.Fatalf("capability %q is missing", name)
		}
		if !c.Implemented || c.HardwareVerified {
			t.Fatalf("%s must be implemented but not hardware verified: %+v", name, c)
		}
	}
	for _, name := range []string{"Mouse Speed", "Scroll Speed", "Double Click Speed"} {
		c := byFeature[name]
		if !c.Implemented || c.HardwareVerified || c.Status != CapImplementedNotVerified {
			t.Fatalf("%s must be an OS implementation, not hardware verified: %+v", name, c)
		}
	}
	if c := byFeature["Enhance pointer precision"]; !c.Implemented || c.ProtocolIdentified || c.HardwareVerified || c.Status != CapImplementedNotVerified {
		t.Fatalf("Enhance pointer precision must be a host-only implementation: %+v", c)
	}
	if c := byFeature["Scroll one page"]; c.Implemented || c.ProtocolIdentified || c.Status != CapHostSettingUnavailable {
		t.Fatalf("Scroll one page must be recorded as an unavailable host setting: %+v", c)
	}
	for _, name := range []string{"Distance / Lift-off", "32,000 DPI"} {
		c := byFeature[name]
		if c.Implemented || c.ProtocolIdentified || c.HardwareVerified || c.Status != CapUnknown {
			t.Fatalf("%s must remain unimplemented and unverified: %+v", name, c)
		}
	}
}

func TestFeatureProbeIsIncludedInDiagnostics(t *testing.T) {
	f := newAppFakeKWin()
	env := newAppTestEnvWithKWin(t, osTestBackend{}, nil, newAppTestKWin(f))
	rec := env.post("device/read-feature", map[string]any{})
	if rec.Code != http.StatusOK {
		t.Fatalf("probe status = %d: %s", rec.Code, rec.Body.String())
	}
	probe := decode[device.FeatureProbe](t, rec)
	if probe.WireHex != "2728f5fff00d6676" || probe.TransferDone == false {
		t.Fatalf("probe = %+v", probe)
	}
	diag := decode[Diagnostics](t, env.get("diagnostics"))
	if diag.LastFeatureProbe == nil || diag.LastFeatureProbe.WireHex != probe.WireHex {
		t.Fatalf("diagnostics lastFeatureProbe = %+v", diag.LastFeatureProbe)
	}
	if diag.LastFeatureProbe.Interpreted {
		t.Fatal("diagnostics claimed the feature reply was interpreted")
	}
}

func TestHandshakeProbeEndpointAndDiagnostics(t *testing.T) {
	f := newAppFakeKWin()
	env := newAppTestEnvWithKWin(t, osTestBackend{}, nil, newAppTestKWin(f))
	rec := env.post("device/probe-handshake", map[string]any{})
	if rec.Code != http.StatusOK {
		t.Fatalf("probe status = %d: %s", rec.Code, rec.Body.String())
	}
	probe := decode[device.FeatureProbe](t, rec)
	if probe.ProbeMode != "handshake" || !probe.KeyConfirmed || probe.CipherKey != "FB1570" {
		t.Fatalf("probe = %+v", probe)
	}
	diag := decode[Diagnostics](t, env.get("diagnostics"))
	if diag.LastFeatureProbe == nil || diag.LastFeatureProbe.ProbeMode != "handshake" {
		t.Fatalf("diagnostics lastFeatureProbe = %+v", diag.LastFeatureProbe)
	}
}
