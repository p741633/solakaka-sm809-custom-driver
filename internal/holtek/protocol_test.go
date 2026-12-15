package holtek

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestChecksumReferenceVectors(t *testing.T) {
	cases := []struct {
		packet Packet
		valid  bool
	}{
		{Packet{0x83, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x7c}, true},
		{Packet{0x83, 0x00, 0x0f, 0xf2, 0x08, 0x00, 0x00, 0x00}, false},
		{Packet{0x03, 0xe7, 0x00, 0x72, 0x40, 0x08, 0x5c, 0xff}, true},
		{Packet{0x00, 0xaa, 0xdd, 0x3b, 0x62, 0x00, 0x00, 0xdb}, true},
	}
	for _, tc := range cases {
		if got := tc.packet.ChecksumOK(); got != tc.valid {
			t.Errorf("%x: ChecksumOK=%v, want %v", tc.packet, got, tc.valid)
		}
	}
}

func TestEncryptMatchesCapturedWirePackets(t *testing.T) {
	cases := []struct {
		plain Packet
		wire  Packet
	}{
		{Packet{0x83, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x7c}, Packet{0x27, 0x27, 0xd5, 0xff, 0xe4, 0xe5, 0x7e, 0x76}},
		{Packet{0x03, 0xe7, 0x00, 0x72, 0x40, 0x08, 0x5c, 0xff}, Packet{0x65, 0x2b, 0xcf, 0xe4, 0xe8, 0xe6, 0xee, 0x76}},
		{Packet{0x00, 0xaa, 0xdd, 0x3b, 0x62, 0x00, 0x00, 0xdb}, Packet{0x26, 0x1a, 0xad, 0x02, 0x10, 0xdc, 0x2c, 0x5e}},
	}
	for _, tc := range cases {
		if got := EncryptWithKey(tc.plain, ReferenceKey); got != tc.wire {
			t.Errorf("EncryptWithKey(reference, %x) = %x, want %x", tc.plain, got, tc.wire)
		}
		if got := DecryptWithKey(tc.wire, ReferenceKey); got != tc.plain {
			t.Errorf("DecryptWithKey(reference, %x) = %x, want %x", tc.wire, got, tc.plain)
		}
	}
}

// Target vectors recovered from the official Windows driver captures of the
// attached SOLAKAKA SM809 Wired (2026-12-15). The key is FB1570, not the
// Argus reference's FB1313. Every feature-report sequence in all 19 action
// captures decrypts with valid checksums using this key.
func TestEncryptMatchesTargetCapturePackets(t *testing.T) {
	cases := []struct {
		what  string
		plain Packet
		wire  Packet
	}{
		{"0x83 read handshake (capture 01 frame 37)", Packet{0x83, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x7c}, Packet{0x27, 0x27, 0xd5, 0xff, 0xf4, 0xf5, 0x66, 0x76}},
		{"0x03 token echo (capture 01 frame 41)", Packet{0x03, 0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00, 0xb9}, Packet{0x25, 0x2d, 0xbd, 0xff, 0x00, 0xfa, 0xf6, 0xee}},
		{"0x12 button-table header (capture 01 frame 65)", Packet{0x12, 0x01, 0x40, 0x00, 0x00, 0x00, 0x00, 0xac}, Packet{0x27, 0x2d, 0x55, 0xff, 0xe8, 0x7d, 0x68, 0x76}},
		{"0x08 commit (capture 01 frame 89)", Packet{0x08, 0xaa, 0xcc, 0xee, 0x00, 0x00, 0x00, 0x93}, Packet{0x27, 0x2c, 0x6d, 0x02, 0x40, 0x52, 0xdc, 0xd6}},
		{"0x0d lighting (capture 03 frame 59)", Packet{0x0d, 0x01, 0xff, 0x02, 0x00, 0x00, 0x00, 0xf0}, Packet{0x27, 0x2b, 0x75, 0xff, 0xe8, 0x25, 0x7d, 0x6e}},
	}
	for _, tc := range cases {
		if got := Encrypt(tc.plain); got != tc.wire {
			t.Errorf("%s: Encrypt(%x) = %x, want %x", tc.what, tc.plain, got, tc.wire)
		}
		if got := Decrypt(tc.wire); got != tc.plain {
			t.Errorf("%s: Decrypt(%x) = %x, want %x", tc.what, tc.wire, got, tc.plain)
		}
	}
}

func TestTargetHandshakeResponseDecrypts(t *testing.T) {
	wire := Packet{0x25, 0x28, 0xf5, 0xff, 0x04, 0xfa, 0xf6, 0xee}
	plain := Decrypt(wire)
	want := Packet{0x83, 0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00, 0x00}
	if plain != want {
		t.Fatalf("Decrypt = %x, want %x", plain, want)
	}
	if plain.ChecksumOK() {
		t.Fatal("captured handshake response unexpectedly has a valid checksum")
	}
	if got := DecryptWithKey(wire, ReferenceKey); got == want {
		t.Fatal("reference key produced the target handshake response")
	}
}

func TestDecryptReferenceGetReportResponse(t *testing.T) {
	wire := Packet{0x27, 0x68, 0xf5, 0xff, 0xe4, 0xea, 0xee, 0xee}
	plain := DecryptWithKey(wire, ReferenceKey)
	want := Packet{0x83, 0x00, 0x0f, 0xf2, 0x08, 0x00, 0x00, 0x00}
	if plain != want {
		t.Fatalf("Decrypt = %x, want %x", plain, want)
	}
	if plain.ChecksumOK() {
		t.Fatal("reference GET_REPORT response unexpectedly has a valid checksum")
	}
	if _, err := DecryptCheckedWithKey(wire, ReferenceKey); !errors.Is(err, ErrChecksum) {
		t.Fatalf("DecryptChecked error = %v, want ErrChecksum", err)
	}
}

// Captured from the physically attached 04d9:a09f target on 2026-12-15 with
// the read-only GET_REPORT diagnostic (interface 2, report 0, 8 bytes). The
// reply decrypts cleanly but has no valid protocol checksum, exactly like the
// Argus reference's captured GET_REPORT reply. No configuration meaning is
// assigned to these bytes.
func TestDecryptHardwareCapturedGetReportResponse(t *testing.T) {
	wire := Packet{0x27, 0x28, 0xf5, 0xff, 0xf0, 0x0d, 0x66, 0x76}
	// With the target key the reply captured by a GET_REPORT-only diagnostic
	// without the preceding 0x83 read request is all zeros.
	plain := Decrypt(wire)
	wantTarget := Packet{}
	if plain != wantTarget {
		t.Fatalf("Decrypt(target) = %x, want %x", plain, wantTarget)
	}
	// The same wire reply serialises to 06 06 00 03 ... under the Argus key,
	// because that key is for a different firmware. It must not be treated as
	// target evidence.
	wantArgus := Packet{0x06, 0x06, 0x00, 0x03, 0x00, 0x00, 0x00, 0x00}
	if got := DecryptWithKey(wire, ReferenceKey); got != wantArgus {
		t.Fatalf("Decrypt(reference) = %x, want %x", got, wantArgus)
	}
	if plain.ChecksumOK() {
		t.Fatal("hardware GET_REPORT response unexpectedly has a valid checksum")
	}
}

func TestBuildPacket(t *testing.T) {
	p, err := BuildPacket(CmdCommitTable, []byte{0xaa, 0xcc, 0xee})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := p, (Packet{0x08, 0xaa, 0xcc, 0xee, 0x00, 0x00, 0x00, 0x93}); got != want {
		// The expected checksum is (0xff - (8+aa+cc+ee)) & 0xff.
		t.Fatalf("BuildPacket = %x, want %x", got, want)
	}
	if _, err := BuildPacket(0x00, make([]byte, 7)); err == nil {
		t.Fatal("BuildPacket accepted a seven-byte payload")
	}
}

func TestCommandHeaderAndCommit(t *testing.T) {
	header, err := Command(CmdWriteTableHeader, []byte{1, TableSize})
	if err != nil {
		t.Fatal(err)
	}
	if got := Decrypt(header); !got.ChecksumOK() || got[0] != CmdWriteTableHeader || got[1] != 1 || got[2] != TableSize {
		t.Fatalf("header decrypts to %x", got)
	}
	commit, err := Command(CmdCommitTable, []byte{0xaa, 0xcc, 0xee})
	if err != nil {
		t.Fatal(err)
	}
	if got := Decrypt(commit); !got.ChecksumOK() || got[0] != CmdCommitTable || !bytes.Equal(got[1:4], []byte{0xaa, 0xcc, 0xee}) {
		t.Fatalf("commit decrypts to %x", got)
	}
}

// TestUncapturedVendorCommandsAreBlocked enforces the protocol allow-list.
// Captures 00-92 contain no 0x04, 0x07 or 0x8b command identifier. The vendor
// application uses those identifiers in code paths that the captured
// installation never exercised, so they must not be constructible here.
func TestUncapturedVendorCommandsAreBlocked(t *testing.T) {
	for _, cmd := range []byte{CmdVendorUncaptured04, CmdVendorUncaptured07, CmdVendorUncaptured8B, 0x00, 0x05, 0x99} {
		if IsCapturedCommand(cmd) {
			t.Errorf("IsCapturedCommand(%#02x) = true, want false", cmd)
		}
		if _, err := Command(cmd, nil); !errors.Is(err, ErrUnconfirmedCommand) {
			t.Errorf("Command(%#02x) error = %v, want ErrUnconfirmedCommand", cmd, err)
		}
		if _, err := CommandWithKey(cmd, nil, TargetKey); !errors.Is(err, ErrUnconfirmedCommand) {
			t.Errorf("CommandWithKey(%#02x) error = %v, want ErrUnconfirmedCommand", cmd, err)
		}
	}
	// Every captured identifier remains constructible. BuildPacket/Encrypt
	// stay general for capturing and testing wire bytes.
	for cmd := range capturedCommandIDs {
		if !IsCapturedCommand(cmd) {
			t.Errorf("captured command %#02x is not allowed", cmd)
		}
		if _, err := Command(cmd, nil); err != nil {
			t.Errorf("Command(%#02x): %v", cmd, err)
		}
	}
}

type recordingTransport struct {
	calls  []string
	data   [][]byte
	failAt string
	err    error
	// handshakeWire is returned by GetFeature. Nil means the canonical target
	// token response encrypted with DefaultKey.
	handshakeWire *Packet
}

func (r *recordingTransport) SetFeature(p Packet) error {
	stage := "feature"
	plain := Decrypt(p)
	switch plain[0] {
	case CmdReadHandshake:
		stage = "handshake-read"
	case CmdWriteToken:
		stage = "handshake-ack"
	case CmdWriteTableHeader:
		stage = "header"
	case CmdCommitTable:
		stage = "commit"
	}
	label := stage + ":" + string(rune('0'))
	_ = label
	if r.failAt == stage {
		r.calls = append(r.calls, stage+":fail")
		return r.err
	}
	if !plain.ChecksumOK() && stage == "header" {
		return errors.New("header packet has an invalid checksum")
	}
	r.calls = append(r.calls, stage)
	r.data = append(r.data, plain[:])
	return nil
}

func (r *recordingTransport) GetFeature() (Packet, error) {
	if r.handshakeWire != nil {
		return *r.handshakeWire, nil
	}
	return Encrypt(Packet{0x83, 0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00, 0x00}), nil
}

func (r *recordingTransport) WriteOutput(data []byte) error {
	stage := "out1"
	if len(r.calls) > 0 && strings.HasPrefix(r.calls[len(r.calls)-1], "out1") {
		stage = "out2"
	}
	if r.failAt == stage {
		r.calls = append(r.calls, stage+":fail")
		return r.err
	}
	r.calls = append(r.calls, stage)
	r.data = append(r.data, append([]byte(nil), data...))
	return nil
}

func TestWriteLayerSequence(t *testing.T) {
	table, err := ReferenceDefaultLayer(1)
	if err != nil {
		t.Fatal(err)
	}
	tr := &recordingTransport{}
	if err := WriteLayer(t.Context(), tr, 1, table, 0); err != nil {
		t.Fatal(err)
	}
	wantCalls := []string{"handshake-read", "handshake-ack", "header", "out1", "out2", "commit"}
	if strings.Join(tr.calls, ",") != strings.Join(wantCalls, ",") {
		t.Fatalf("calls = %v, want %v", tr.calls, wantCalls)
	}
	if len(tr.data) != 6 {
		t.Fatalf("got %d transfers, want 6", len(tr.data))
	}
	if len(tr.data[3]) != OutputSize || len(tr.data[4]) != OutputSize {
		t.Fatalf("output sizes = %d,%d, want %d,%d", len(tr.data[3]), len(tr.data[4]), OutputSize, OutputSize)
	}
	if got := append(append([]byte(nil), tr.data[3]...), tr.data[4]...); !bytes.Equal(got, table.Bytes()) {
		t.Fatal("written table bytes differ from the requested table")
	}
	// The handshake must echo the exact six token bytes with 0x03.
	if got := tr.data[1]; !bytes.Equal(got[:7], []byte{0x03, 0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00}) {
		t.Fatalf("token echo = %x", got)
	}
}

func TestWriteLayerRejectsUnsafeAndDoesNotTouchDevice(t *testing.T) {
	table := Table{}
	tr := &recordingTransport{}
	err := WriteLayer(t.Context(), tr, 1, table, 0)
	if err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Fatalf("error = %v, want unsafe table error", err)
	}
	if len(tr.calls) != 0 {
		t.Fatalf("unsafe table reached transport: %v", tr.calls)
	}
}

func TestWriteLayerRejectsBadLayer(t *testing.T) {
	table, _ := ReferenceDefaultLayer(1)
	tr := &recordingTransport{}
	if err := WriteLayer(t.Context(), tr, 3, table, 0); err == nil {
		t.Fatal("layer 3 was accepted")
	}
	if len(tr.calls) != 0 {
		t.Fatal("invalid layer reached transport")
	}
}

func TestWriteLayerReportsFailingStep(t *testing.T) {
	table, _ := ReferenceDefaultLayer(1)
	for _, stage := range []string{"header", "out1", "out2", "commit"} {
		tr := &recordingTransport{failAt: stage, err: errors.New("usb timeout")}
		err := WriteLayer(t.Context(), tr, 1, table, 0)
		if err == nil {
			t.Fatalf("stage %s: expected error", stage)
		}
		var step *StepError
		if !errors.As(err, &step) {
			t.Fatalf("stage %s: error %v is not a StepError", stage, err)
		}
		if !strings.Contains(err.Error(), "usb timeout") {
			t.Fatalf("stage %s: error does not retain cause: %v", stage, err)
		}
	}
}

func TestWriteLayerContextCancelledBeforeTransfer(t *testing.T) {
	table, _ := ReferenceDefaultLayer(1)
	tr := &recordingTransport{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := WriteLayer(ctx, tr, 1, table, 0); err == nil {
		t.Fatal("cancelled context was accepted")
	}
	if len(tr.calls) != 0 {
		t.Fatal("cancelled write reached transport")
	}
}

func TestReferenceDefaultsAreSafe(t *testing.T) {
	for layer := 1; layer <= NumLayers; layer++ {
		table, err := ReferenceDefaultLayer(layer)
		if err != nil {
			t.Fatal(err)
		}
		if err := ValidateForWrite(table); err != nil {
			t.Fatalf("reference default layer %d is unsafe: %v", layer, err)
		}
	}
}

func TestTableRoundTripAndDigest(t *testing.T) {
	table, _ := ReferenceDefaultLayer(1)
	b := table.Bytes()
	if len(b) != TableSize {
		t.Fatalf("bytes length = %d", len(b))
	}
	back, err := TableFromBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	if !back.Equal(table) {
		t.Fatal("table round trip differs")
	}
	if table.Digest() == "" || table.Digest() == (Table{}).Digest() {
		t.Fatal("digest is empty or collides with a zero table")
	}
	if _, err := TableFromBytes(b[:63]); err == nil {
		t.Fatal("short table accepted")
	}
}

func TestParseEntry(t *testing.T) {
	got, err := ParseEntry("01 00 f0 00")
	if err != nil {
		t.Fatal(err)
	}
	if got != LeftClick {
		t.Fatalf("ParseEntry = %x, want %x", got, LeftClick)
	}
	if _, err := ParseEntry("0100f0"); err == nil {
		t.Fatal("short entry accepted")
	}
}

func TestWriteLayerHonoursDelay(t *testing.T) {
	table, _ := ReferenceDefaultLayer(1)
	tr := &recordingTransport{}
	start := time.Now()
	if err := WriteLayer(t.Context(), tr, 1, table, 2*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) < 6*time.Millisecond {
		t.Fatalf("three 2ms delays were not observed")
	}
}

type cancelTransport struct {
	cancel context.CancelFunc
}

func (c *cancelTransport) SetFeature(p Packet) error {
	plain := Decrypt(p)
	if plain[0] == CmdWriteTableHeader && c.cancel != nil {
		c.cancel()
	}
	return nil
}
func (c *cancelTransport) GetFeature() (Packet, error) {
	return Encrypt(Packet{0x83, 0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00, 0x00}), nil
}
func (c *cancelTransport) WriteOutput(data []byte) error { return nil }

func TestCancellationAfterFirstTransferIsReportedAsPartialSequence(t *testing.T) {
	table, _ := ReferenceDefaultLayer(1)
	ctx, cancel := context.WithCancel(t.Context())
	tr := &cancelTransport{cancel: cancel}
	err := WriteLayer(ctx, tr, 1, table, time.Millisecond)
	if err == nil {
		t.Fatal("cancelled mid-sequence write was reported as complete")
	}
	var step *StepError
	if !errors.As(err, &step) {
		t.Fatalf("cancellation after a transfer is not a StepError: %v", err)
	}
	if !strings.Contains(step.Step, "header") {
		t.Fatalf("unexpected partial-sequence step %q", step.Step)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation cause was not retained: %v", err)
	}
}

type noHandshakeTransport struct {
	setCalls []byte
	outCalls int
}

func (n *noHandshakeTransport) SetFeature(p Packet) error {
	plain := Decrypt(p)
	n.setCalls = append(n.setCalls, plain[0])
	return nil
}
func (n *noHandshakeTransport) GetFeature() (Packet, error) { return Packet{}, nil }
func (n *noHandshakeTransport) WriteOutput([]byte) error {
	n.outCalls++
	return nil
}

func TestWriteLayerStopsBeforeConfigurationWhenHandshakeFails(t *testing.T) {
	table, _ := ReferenceDefaultLayer(1)
	tr := &noHandshakeTransport{}
	err := WriteLayer(t.Context(), tr, 1, table, 0)
	if err == nil {
		t.Fatal("write without a handshake was reported as complete")
	}
	if !errors.Is(err, ErrHandshake) {
		t.Fatalf("error = %v, want ErrHandshake", err)
	}
	for _, cmd := range tr.setCalls {
		if cmd == CmdWriteTableHeader || cmd == CmdCommitTable || cmd == CmdWriteToken {
			t.Fatalf("configuration command 0x%02x was sent after a failed handshake", cmd)
		}
	}
	if tr.outCalls != 0 {
		t.Fatalf("%d output transfers were sent after a failed handshake", tr.outCalls)
	}
}

type fixedResponseTransport struct{ response Packet }

func (f fixedResponseTransport) SetFeature(Packet) error     { return nil }
func (f fixedResponseTransport) GetFeature() (Packet, error) { return f.response, nil }
func (f fixedResponseTransport) WriteOutput([]byte) error    { return nil }

func TestProbeKeyFallsBackToReferenceKey(t *testing.T) {
	resp := EncryptWithKey(Packet{0x83, 0x00, 0x0f, 0xf2, 0x08, 0x00, 0x00, 0x00}, ReferenceKey)
	tr := fixedResponseTransport{response: resp}
	key, token, err := ProbeKey(tr, KeyCandidates())
	if err != nil {
		t.Fatal(err)
	}
	if key != ReferenceKey {
		t.Fatalf("probe key = %q, want reference key", KeyName(key))
	}
	if token != [6]byte{0x00, 0x0f, 0xf2, 0x08, 0x00, 0x00} {
		t.Fatalf("token = %x", token)
	}
}

func TestProbeKeyAcceptsTargetKeyFirst(t *testing.T) {
	resp := Encrypt(Packet{0x83, 0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00, 0x00})
	tr := fixedResponseTransport{response: resp}
	kp, err := ProbeKeyDetailed(tr, KeyCandidates())
	if err != nil {
		t.Fatal(err)
	}
	if kp.Key != TargetKey {
		t.Fatalf("probe key = %q, want target key", KeyName(kp.Key))
	}
	if !bytes.Equal(kp.Wire[:], resp[:]) {
		t.Fatal("probe did not retain the wire reply")
	}
	if !bytes.Equal(kp.Plain[:], []byte{0x83, 0x02, 0x0f, 0xf2, 0x40, 0x00, 0x00, 0x00}) {
		t.Fatalf("plain = %x", kp.Plain)
	}
}

type keyedDeviceTransport struct {
	key        Key
	setDecoded []string
	outs       int
}

func (k *keyedDeviceTransport) SetFeature(p Packet) error {
	plain := DecryptWithKey(p, k.key)
	if plain.ChecksumOK() {
		k.setDecoded = append(k.setDecoded, fmt.Sprintf("%02x", plain[0]))
	} else {
		k.setDecoded = append(k.setDecoded, "wrong-key")
	}
	return nil
}
func (k *keyedDeviceTransport) GetFeature() (Packet, error) {
	return EncryptWithKey(Packet{0x83, 0x02, 0x0f, 0xf2, 0x00, 0x00, 0x00, 0x00}, k.key), nil
}
func (k *keyedDeviceTransport) WriteOutput([]byte) error {
	k.outs++
	return nil
}

func TestWriteLayerUsesDetectedTargetOrReferenceKey(t *testing.T) {
	table, err := ReferenceDefaultLayer(1)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		key     Key
		wantSet []string
	}{
		{"target", TargetKey, []string{"83", "03", "12", "08"}},
		{"reference fallback", ReferenceKey, []string{"wrong-key", "83", "03", "12", "08"}},
	}
	for _, tc := range cases {
		tr := &keyedDeviceTransport{key: tc.key}
		if err := WriteLayer(t.Context(), tr, 1, table, 0); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if strings.Join(tr.setDecoded, ",") != strings.Join(tc.wantSet, ",") {
			t.Fatalf("%s: set commands = %v, want %v", tc.name, tr.setDecoded, tc.wantSet)
		}
		if tr.outs != 2 {
			t.Fatalf("%s: output transfers = %d, want 2", tc.name, tr.outs)
		}
	}
}
