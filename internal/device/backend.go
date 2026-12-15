package device

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/usb"
)

// Backend is injectable for tests and for the explicit --mock mode.
type Backend interface {
	Scan() ([]usb.Device, error)
	Verify(ctx context.Context, d usb.Device) Compatibility
	WriteLayer(ctx context.Context, d usb.Device, layer int, table holtek.Table) error
	// ApplyPollingRate, ApplyDPI and ApplyLighting send only the commands
	// belonging to that feature and the captured 0x08 commit. They never
	// read back the result.
	ApplyPollingRate(ctx context.Context, d usb.Device, hz int) error
	ApplyDPI(ctx context.Context, d usb.Device, cfg holtek.DPIConfig) error
	ApplyLighting(ctx context.Context, d usb.Device, cfg holtek.LightingConfig) error
	// ReadFeature performs a read-only HID GET_REPORT on the configuration
	// interface. It never sends SET_REPORT or an OUT transfer.
	ReadFeature(ctx context.Context, d usb.Device) (FeatureProbe, error)
	// ProbeHandshake performs the observed 0x83 read request followed by
	// GET_REPORT. It identifies the firmware cipher key and token without
	// sending 0x03 or any configuration block.
	ProbeHandshake(ctx context.Context, d usb.Device) (FeatureProbe, error)
	IsMock() bool
}

// RealBackend uses Linux USBFS and sysfs.
type RealBackend struct {
	// Log receives structured USB transfer records. It may be nil for tests.
	Log *slog.Logger
}

func (RealBackend) IsMock() bool { return false }

func (b RealBackend) logger() *slog.Logger {
	if b.Log != nil {
		return b.Log
	}
	return slog.Default()
}

func (RealBackend) Scan() ([]usb.Device, error) {
	all, err := usb.NewEnumerator().Scan()
	if err != nil {
		return nil, err
	}
	out := make([]usb.Device, 0, len(all))
	for _, d := range all {
		if d.VID == holtek.VID && d.PID == holtek.PID {
			out = append(out, d)
		}
	}
	return out, nil
}

// Verify opens interface 2 read-only, reads the HID report descriptor and
// compares it with the documented descriptor. It never writes configuration.
func (b RealBackend) Verify(ctx context.Context, d usb.Device) Compatibility {
	checks := allDescriptorChecks(d)
	if !checksPass(checks) {
		return Compatibility{State: "incompatible", Detail: "USB interface layout does not match the documented Holtek configuration interface", Checks: checks, CheckedAt: time.Now().UTC()}
	}
	if err := ctx.Err(); err != nil {
		return Compatibility{State: "error", Detail: err.Error(), Checks: checks, CheckedAt: time.Now().UTC()}
	}
	h, err := usb.OpenUSB(d.Node)
	if err != nil {
		b.logger().Warn("[USB] report descriptor", "interface", holtek.ConfigurationInterface, "request", "GET_DESCRIPTOR", "result", "failed", "error", err)
		return failedCompatibility(checks, err)
	}
	defer h.Close()
	if err := h.ClaimInterface(holtek.ConfigurationInterface); err != nil {
		b.logger().Warn("[USB] claim interface", "interface", holtek.ConfigurationInterface, "result", "failed", "error", err)
		return failedCompatibility(checks, err)
	}
	raw, err := h.GetHIDReportDescriptor(holtek.ConfigurationInterface, 256)
	if err != nil {
		b.logger().Warn("[USB] report descriptor", "interface", holtek.ConfigurationInterface, "request", "GET_DESCRIPTOR", "result", "failed", "error", err)
		return failedCompatibility(checks, err)
	}
	descriptorHex := spacedHex(raw)
	b.logger().Info("[USB] report descriptor", "interface", holtek.ConfigurationInterface, "request", "GET_DESCRIPTOR", "length", len(raw), "result", "ok", "response", descriptorHex)
	match := len(raw) == len(holtek.ExpectedReportDescriptor) && string(raw) == string(holtek.ExpectedReportDescriptor[:])
	checks = append(checks, Check{
		Name: "Interface 2 HID report descriptor matches the documented 28-byte descriptor",
		OK:   match, Blocking: true,
		Detail: fmt.Sprintf("read %d bytes", len(raw)),
	})
	if !match {
		b.logger().Warn("[USB] report descriptor", "interface", holtek.ConfigurationInterface, "result", "mismatch", "length", len(raw))
		return Compatibility{State: "incompatible", Detail: "the configuration HID report descriptor is not the documented protocol", Checks: checks, ReportDescriptorHex: descriptorHex, CheckedAt: time.Now().UTC()}
	}
	return Compatibility{State: "verified", Detail: "configuration interface and 28-byte HID report descriptor verified (read-only); no configuration packet was sent", Checks: checks, ReportDescriptorHex: descriptorHex, CheckedAt: time.Now().UTC()}
}

func failedCompatibility(checks []Check, err error) Compatibility {
	state := "error"
	switch {
	case errors.Is(err, usb.ErrPermission):
		state = "permission-denied"
	case errors.Is(err, usb.ErrDisconnected), errors.Is(err, usb.ErrNotFound):
		state = "disconnected"
	case errors.Is(err, usb.ErrBusy):
		state = "incompatible"
	}
	checks = append(checks, Check{
		Name: "Access to configuration interface 2",
		OK:   false, Blocking: true,
		Detail: err.Error(),
	})
	return Compatibility{
		State:  state,
		Detail: err.Error(),
		Checks: checks, CheckedAt: time.Now().UTC(),
	}
}

type usbfsTransport struct {
	h       *usb.Handle
	log     *slog.Logger
	key     holtek.Key
	feature string
}

// SetCipherKey lets the writer update the key used for decoding log records.
func (t *usbfsTransport) SetCipherKey(key holtek.Key) { t.key = key }

func (t *usbfsTransport) featureName() string {
	if t.feature == "" {
		return "configuration"
	}
	return t.feature
}

func (t *usbfsTransport) cipherKey() holtek.Key {
	if t.key == (holtek.Key{}) {
		return holtek.DefaultKey
	}
	return t.key
}

func (t *usbfsTransport) SetFeature(packet holtek.Packet) error {
	plain := holtek.DecryptWithKey(packet, t.cipherKey())
	err := t.h.SetFeature(holtek.ConfigurationInterface, packet[:])
	if err != nil {
		t.logger().Warn("[USB] SET_REPORT", "feature", t.featureName(), "command", fmt.Sprintf("0x%02x", plain[0]), "interface", holtek.ConfigurationInterface, "reportId", holtek.FeatureReportID, "payloadLength", len(packet), "result", "failed", "error", err)
		return err
	}
	t.logger().Info("[USB] SET_REPORT", "feature", t.featureName(), "command", fmt.Sprintf("0x%02x", plain[0]), "interface", holtek.ConfigurationInterface, "reportId", holtek.FeatureReportID, "payloadLength", len(packet), "result", "ok")
	return nil
}

// GetFeature reads the 8-byte feature report that answers a preceding 0x83
// read request. The vendor capture shows SET_REPORT(0x83) followed by
// GET_REPORT(0xA1/0x01, wValue 0x0300, wIndex 2, wLength 8).
func (t *usbfsTransport) GetFeature() (holtek.Packet, error) {
	var packet holtek.Packet
	raw, err := t.h.GetFeature(holtek.ConfigurationInterface, holtek.FeatureSize)
	if err != nil {
		t.logger().Warn("[USB] GET_REPORT", "feature", "configuration", "interface", holtek.ConfigurationInterface, "result", "failed", "error", err)
		return packet, err
	}
	if len(raw) != holtek.FeatureSize {
		return packet, fmt.Errorf("device: GET_REPORT returned %d bytes, expected %d", len(raw), holtek.FeatureSize)
	}
	copy(packet[:], raw)
	t.logger().Info("[USB] GET_REPORT", "feature", "configuration", "interface", holtek.ConfigurationInterface, "reportId", holtek.FeatureReportID, "payloadLength", len(raw), "result", "ok")
	return packet, nil
}

func (t *usbfsTransport) WriteOutput(data []byte) error {
	if len(data) != holtek.OutputSize {
		return fmt.Errorf("device: wrong output report size %d", len(data))
	}
	// Linux's USBDEVFS_BULK ioctl is valid for a single-shot interrupt
	// endpoint: drivers/usb/core/devio.c converts the URB to an interrupt URB
	// when the endpoint descriptor says interrupt. Endpoint 0x03 on the target
	// is interrupt OUT, and the reference writes 32 bytes to it.
	err := t.h.BulkOut(holtek.OutputEndpoint, data, 2*time.Second)
	if err != nil {
		t.logger().Warn("[USB] interrupt OUT", "endpoint", fmt.Sprintf("0x%02x", holtek.OutputEndpoint), "transferType", "interrupt", "payloadLength", len(data), "result", "failed", "error", err)
		return err
	}
	t.logger().Info("[USB] interrupt OUT", "endpoint", fmt.Sprintf("0x%02x", holtek.OutputEndpoint), "transferType", "interrupt", "payloadLength", len(data), "result", "ok")
	return nil
}

func (t *usbfsTransport) logger() *slog.Logger {
	if t.log != nil {
		return t.log
	}
	return slog.Default()
}

// WriteLayer first proves the current topology and descriptor, then sends the
// documented four-transfer sequence. It has no retry. A failed transfer leaves
// the device state unknown and is reported as such.
func (b RealBackend) WriteLayer(ctx context.Context, d usb.Device, layer int, table holtek.Table) error {
	if err := holtek.ValidateLayer(layer); err != nil {
		return err
	}
	if err := holtek.ValidateForWrite(table); err != nil {
		return err
	}
	// Re-scan immediately before opening so a stale device list cannot point
	// the write at a different device that appeared at the same node.
	current, err := b.Scan()
	if err != nil {
		return fmt.Errorf("device: cannot re-scan USB before write: %w", err)
	}
	found := false
	for _, c := range current {
		if c.Fingerprint() == d.Fingerprint() {
			found = true
			break
		}
	}
	if !found {
		return errors.New("device: the selected mouse is no longer present; write cancelled before any packet was sent")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	h, err := usb.OpenUSB(d.Node)
	if err != nil {
		return err
	}
	defer h.Close()
	if err := h.ClaimInterface(holtek.ConfigurationInterface); err != nil {
		return err
	}
	// Verify the descriptor on the same handle that will perform the write.
	raw, err := h.GetHIDReportDescriptor(holtek.ConfigurationInterface, 256)
	if err != nil {
		return err
	}
	if len(raw) != len(holtek.ExpectedReportDescriptor) || string(raw) != string(holtek.ExpectedReportDescriptor[:]) {
		return errors.New("device: configuration HID report descriptor changed; write cancelled before any packet was sent")
	}
	if err := holtek.WriteLayer(ctx, &usbfsTransport{h: h, log: b.logger(), key: holtek.DefaultKey, feature: "button-table"}, layer, table, 30*time.Millisecond); err != nil {
		b.logger().Warn("[USB] button-table sequence", "layer", layer, "result", "failed", "error", err)
		return err
	}
	b.logger().Info("[USB] button-table sequence", "layer", layer, "result", "transfers-complete", "verification", "read-back-unavailable")
	return nil
}

// applyFeature opens the configuration interface, re-checks the live device
// identity and report descriptor, then performs the supplied feature
// transfer sequence. Like WriteLayer it never retries automatically.
func (b RealBackend) applyFeature(ctx context.Context, d usb.Device, feature string, fn func(*usbfsTransport) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	current, err := b.Scan()
	if err != nil {
		return fmt.Errorf("device: cannot re-scan USB before write: %w", err)
	}
	found := false
	for _, c := range current {
		if c.Fingerprint() == d.Fingerprint() {
			found = true
			break
		}
	}
	if !found {
		return errors.New("device: the selected mouse is no longer present; write cancelled before any packet was sent")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	h, err := usb.OpenUSB(d.Node)
	if err != nil {
		return err
	}
	defer h.Close()
	if err := h.ClaimInterface(holtek.ConfigurationInterface); err != nil {
		return err
	}
	raw, err := h.GetHIDReportDescriptor(holtek.ConfigurationInterface, 256)
	if err != nil {
		return err
	}
	if len(raw) != len(holtek.ExpectedReportDescriptor) || string(raw) != string(holtek.ExpectedReportDescriptor[:]) {
		return errors.New("device: configuration HID report descriptor changed; write cancelled before any packet was sent")
	}
	transport := &usbfsTransport{h: h, log: b.logger(), key: holtek.DefaultKey, feature: feature}
	if err := fn(transport); err != nil {
		b.logger().Warn("[USB] feature sequence", "feature", feature, "result", "failed", "error", err)
		return err
	}
	b.logger().Info("[USB] feature sequence", "feature", feature, "result", "transfers-complete", "verification", "read-back-unavailable")
	return nil
}

// ApplyPollingRate sends the 0x01 polling-rate command and the 0x08 commit.
func (b RealBackend) ApplyPollingRate(ctx context.Context, d usb.Device, hz int) error {
	return b.applyFeature(ctx, d, "polling-rate", func(t *usbfsTransport) error {
		return holtek.WritePollingRate(ctx, t, hz, 30*time.Millisecond)
	})
}

// ApplyDPI sends the active-stage, DPI-colour and DPI-table blocks and the
// 0x08 commit. It does not touch button, polling or lighting blocks.
func (b RealBackend) ApplyDPI(ctx context.Context, d usb.Device, cfg holtek.DPIConfig) error {
	return b.applyFeature(ctx, d, "dpi", func(t *usbfsTransport) error {
		return holtek.WriteDPIConfig(ctx, t, cfg, 30*time.Millisecond)
	})
}

// ApplyLighting sends the 0x0c fixed-colour and 0x0d lighting commands and
// the 0x08 commit. The cycle palette (0x10 index 0) is not rewritten.
func (b RealBackend) ApplyLighting(ctx context.Context, d usb.Device, cfg holtek.LightingConfig) error {
	return b.applyFeature(ctx, d, "lighting", func(t *usbfsTransport) error {
		return holtek.WriteLighting(ctx, t, cfg, 30*time.Millisecond)
	})
}

// ReadFeature opens the configuration interface, verifies its HID report
// descriptor on the same handle, then performs exactly one GET_REPORT request
// for the 8-byte feature report. It is read-only: no SET_REPORT and no OUT
// transfer is made. The response is decrypted and checksum-checked for
// diagnostics, but never interpreted as configuration.
func (b RealBackend) ReadFeature(ctx context.Context, d usb.Device) (FeatureProbe, error) {
	log := b.logger()
	if err := ctx.Err(); err != nil {
		return FeatureProbe{}, err
	}
	current, err := b.Scan()
	if err != nil {
		return FeatureProbe{}, fmt.Errorf("device: cannot re-scan USB before the read-only feature request: %w", err)
	}
	found := false
	for _, c := range current {
		if c.Fingerprint() == d.Fingerprint() {
			found = true
			break
		}
	}
	if !found {
		return FeatureProbe{}, errors.New("device: the selected mouse is no longer present; no request was sent")
	}
	h, err := usb.OpenUSB(d.Node)
	if err != nil {
		log.Warn("[USB] GET_REPORT", "feature", "configuration", "interface", holtek.ConfigurationInterface, "reportId", holtek.FeatureReportID, "result", "failed", "error", err)
		return FeatureProbe{}, err
	}
	defer h.Close()
	if err := h.ClaimInterface(holtek.ConfigurationInterface); err != nil {
		log.Warn("[USB] claim interface", "interface", holtek.ConfigurationInterface, "result", "failed", "error", err)
		return FeatureProbe{}, err
	}
	raw, err := h.GetHIDReportDescriptor(holtek.ConfigurationInterface, 256)
	if err != nil {
		log.Warn("[USB] report descriptor", "interface", holtek.ConfigurationInterface, "request", "GET_DESCRIPTOR", "result", "failed", "error", err)
		return FeatureProbe{}, err
	}
	if len(raw) != len(holtek.ExpectedReportDescriptor) || string(raw) != string(holtek.ExpectedReportDescriptor[:]) {
		return FeatureProbe{}, errors.New("device: configuration HID report descriptor does not match; feature request cancelled")
	}

	probe := newFeatureProbe(d)
	wire, err := h.GetFeature(holtek.ConfigurationInterface, holtek.FeatureSize)
	if err != nil {
		probe.CompletedAt = time.Now().UTC()
		log.Warn("[USB] GET_REPORT", "feature", "configuration", "interface", holtek.ConfigurationInterface, "reportId", holtek.FeatureReportID, "payloadLength", holtek.FeatureSize, "result", "failed", "error", err)
		probe.State = "failed"
		probe.Note = "GET_REPORT failed: " + err.Error()
		return probe, err
	}
	applyFeatureWire(&probe, wire)
	log.Info("[USB] GET_REPORT", "feature", "configuration", "interface", holtek.ConfigurationInterface, "reportId", holtek.FeatureReportID, "payloadLength", holtek.FeatureSize, "result", "ok", "responseLength", len(wire), "response", probe.WireHex)
	if probe.Length != holtek.FeatureSize {
		log.Warn("[USB] GET_REPORT", "interface", holtek.ConfigurationInterface, "result", "short-response", "responseLength", len(wire))
		return probe, nil
	}
	if !probe.ChecksumValid {
		log.Warn("[USB] GET_REPORT", "interface", holtek.ConfigurationInterface, "result", "invalid-checksum", "response", probe.WireHex)
	}
	return probe, nil
}

func newFeatureProbe(d usb.Device) FeatureProbe {
	return FeatureProbe{
		DeviceID:  d.Fingerprint(),
		SysfsName: d.SysfsName,
		Interface: holtek.ConfigurationInterface,
		ReportID:  holtek.FeatureReportID,
		ProbeMode: "get-report",
		Request:   "GET_REPORT bmRequestType=0xA1 bRequest=0x01 wValue=0x0300 wIndex=2 wLength=8",
		State:     "unverified",
		Note:      "Read-only diagnostic response. These bytes are not interpreted as a button table or as configuration; this firmware has no documented read-back meaning for them.",
	}
}

// newHandshakeProbe describes the observed read handshake. It is separate
// from the legacy GET_REPORT-only diagnostic because the reply only carries
// the cipher token when the 0x83 read request precedes it.
func newHandshakeProbe(d usb.Device) FeatureProbe {
	return FeatureProbe{
		DeviceID:  d.Fingerprint(),
		SysfsName: d.SysfsName,
		Interface: holtek.ConfigurationInterface,
		ReportID:  holtek.FeatureReportID,
		ProbeMode: "handshake",
		Request:   "SET_REPORT 0x83 00 00 00 00 00 00 then GET_REPORT bmRequestType=0xA1 bRequest=0x01 wValue=0x0300 wIndex=2 wLength=8",
		State:     "unverified",
		Note:      "Read handshake only. It identifies the firmware cipher key and token; no 0x03 token echo, configuration block or commit is sent by this diagnostic.",
	}
}

// applyHandshakeProbe records a successful key/token probe. The response is
// not a config block; its checksum is expected to be invalid, exactly as in
// the vendor capture (plain 83 02 0f f2 40 00 00 00).
func applyHandshakeProbe(probe *FeatureProbe, p holtek.KeyProbe) {
	probe.TransferDone = true
	probe.Length = len(p.Wire)
	probe.WireHex = hex.EncodeToString(p.Wire[:])
	probe.PlainHex = hex.EncodeToString(p.Plain[:])
	probe.ChecksumValid = p.Plain.ChecksumOK()
	probe.KeyConfirmed = true
	probe.CipherKey = holtek.KeyName(p.Key)
	probe.TokenHex = hex.EncodeToString(p.Token[:])
	probe.State = "key-confirmed"
	probe.CompletedAt = time.Now().UTC()
	probe.Note = "0x83/GET_REPORT handshake decrypted with the named key. The token is the value the vendor driver echoes with 0x03 before a configuration write. This diagnostic did not send 0x03."
}

// ProbeHandshake opens the configuration interface, verifies its HID report
// descriptor on the same handle, then performs the observed 0x83 read request
// and GET_REPORT. It does not send the 0x03 token echo, any 0x12/0x08 block
// write, or any other configuration command.
func (b RealBackend) ProbeHandshake(ctx context.Context, d usb.Device) (FeatureProbe, error) {
	log := b.logger()
	if err := ctx.Err(); err != nil {
		return FeatureProbe{}, err
	}
	current, err := b.Scan()
	if err != nil {
		return FeatureProbe{}, fmt.Errorf("device: cannot re-scan USB before the handshake probe: %w", err)
	}
	found := false
	for _, c := range current {
		if c.Fingerprint() == d.Fingerprint() {
			found = true
			break
		}
	}
	if !found {
		return FeatureProbe{}, errors.New("device: the selected mouse is no longer present; no request was sent")
	}
	h, err := usb.OpenUSB(d.Node)
	if err != nil {
		log.Warn("[USB] handshake", "interface", holtek.ConfigurationInterface, "result", "failed", "error", err)
		return FeatureProbe{}, err
	}
	defer h.Close()
	if err := h.ClaimInterface(holtek.ConfigurationInterface); err != nil {
		log.Warn("[USB] claim interface", "interface", holtek.ConfigurationInterface, "result", "failed", "error", err)
		return FeatureProbe{}, err
	}
	raw, err := h.GetHIDReportDescriptor(holtek.ConfigurationInterface, 256)
	if err != nil {
		log.Warn("[USB] report descriptor", "interface", holtek.ConfigurationInterface, "request", "GET_DESCRIPTOR", "result", "failed", "error", err)
		return FeatureProbe{}, err
	}
	if len(raw) != len(holtek.ExpectedReportDescriptor) || string(raw) != string(holtek.ExpectedReportDescriptor[:]) {
		return FeatureProbe{}, errors.New("device: configuration HID report descriptor does not match; handshake cancelled before any packet was sent")
	}

	probe := newHandshakeProbe(d)
	transport := &usbfsTransport{h: h, log: log, key: holtek.DefaultKey}
	kp, err := holtek.ProbeKeyDetailed(transport, holtek.KeyCandidates())
	if err != nil {
		probe.CompletedAt = time.Now().UTC()
		probe.TransferDone = true
		probe.State = "failed"
		probe.Note = "The 0x83 read request produced no recognised handshake reply with the known keys. No configuration packet was sent."
		log.Warn("[USB] handshake", "interface", holtek.ConfigurationInterface, "result", "failed", "error", err)
		return probe, err
	}
	applyHandshakeProbe(&probe, kp)
	log.Info("[USB] handshake", "interface", holtek.ConfigurationInterface, "result", "key-confirmed", "cipherKey", probe.CipherKey, "tokenLength", len(kp.Token))
	return probe, nil
}

// applyFeatureWire records the raw reply uniformly for the real backend and
// tests. A short reply is retained as invalid-response evidence; an 8-byte
// reply is decrypted and checksum-checked but retains its unknown meaning.
func applyFeatureWire(probe *FeatureProbe, wire []byte) {
	probe.TransferDone = true
	probe.WireHex = hex.EncodeToString(wire)
	probe.Length = len(wire)
	probe.CompletedAt = time.Now().UTC()
	if len(wire) != holtek.FeatureSize {
		probe.State = "invalid-response"
		probe.Note = fmt.Sprintf("GET_REPORT returned %d bytes, expected %d; the bytes are retained as evidence and are not interpreted.", len(wire), holtek.FeatureSize)
		return
	}
	var w holtek.Packet
	copy(w[:], wire)
	plain := holtek.Decrypt(w)
	probe.PlainHex = hex.EncodeToString(plain[:])
	probe.ChecksumValid = plain.ChecksumOK()
	if !probe.ChecksumValid {
		probe.Note += " The decrypted reply does not carry a valid protocol checksum; this is reported, not treated as success."
	}
}
