package device

import (
	"context"
	"testing"

	"solakaka-sm809/internal/holtek"
)

func TestMockReadFeatureDoesNotInventAResponse(t *testing.T) {
	m := &MockBackend{}
	p, err := m.ReadFeature(context.Background(), mockDevice())
	if err != nil {
		t.Fatal(err)
	}
	if !p.Mock || p.WireHex != "" || p.PlainHex != "" || p.Length != 0 {
		t.Fatalf("mock feature probe invented bytes: %+v", p)
	}
	if p.State != "mock" || p.TransferDone {
		t.Fatalf("mock feature probe state = %+v", p)
	}
}

func TestFeatureProbeDecodesHardwareCapture(t *testing.T) {
	p := newFeatureProbe(mockDevice())
	applyFeatureWire(&p, []byte{0x27, 0x28, 0xf5, 0xff, 0xf0, 0x0d, 0x66, 0x76})
	if !p.TransferDone || p.State != "unverified" || p.Length != 8 || p.ChecksumValid {
		t.Fatalf("probe = %+v", p)
	}
	// With the target key (FB1570) the GET_REPORT-only reply is all zeros.
	// The same wire bytes decode to 06 06 00 03 ... under the Argus key,
	// which belongs to a different firmware build.
	if p.WireHex != "2728f5fff00d6676" || p.PlainHex != "0000000000000000" {
		t.Fatalf("wire/plain = %q/%q", p.WireHex, p.PlainHex)
	}
	if p.CompletedAt.IsZero() {
		t.Fatal("probe completion time was not recorded")
	}
}

func TestFeatureProbeShortResponseIsRetainedAsInvalid(t *testing.T) {
	p := newFeatureProbe(mockDevice())
	applyFeatureWire(&p, []byte{0x27, 0x28, 0xf5})
	if p.State != "invalid-response" || !p.TransferDone || p.Length != 3 || p.ChecksumValid {
		t.Fatalf("probe = %+v", p)
	}
	if p.WireHex != "2728f5" || p.PlainHex != "" {
		t.Fatalf("short response bytes = %q/%q", p.WireHex, p.PlainHex)
	}
}

func TestFeatureProbeValidChecksumIsStillUninterpreted(t *testing.T) {
	wire := holtek.Encrypt(holtek.Packet{0x83, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x7c})
	p := newFeatureProbe(mockDevice())
	applyFeatureWire(&p, wire[:])
	if !p.ChecksumValid || p.State != "unverified" || p.Interpreted {
		t.Fatalf("probe = %+v", p)
	}
}
