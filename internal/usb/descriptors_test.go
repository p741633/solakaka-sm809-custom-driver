package usb

import (
	"encoding/hex"
	"strings"
	"testing"
	"unsafe"
)

// configDescriptorHex is the raw /descriptors blob captured from the attached
// target (bus 2, device 7): 18-byte device descriptor + 84-byte configuration.
const configDescriptorHex = `
12 01 00 02 00 00 00 08 d9 04 9f a0 01 03 01 02 00 01
09 02 54 00 03 01 00 a0 32
09 04 00 00 01 03 01 02 00
09 21 10 01 00 01 22 47 00
07 05 81 03 10 00 01
09 04 01 00 01 03 00 00 00
09 21 10 01 00 01 22 75 00
07 05 82 03 20 00 02
09 04 02 00 01 03 00 00 00
09 21 10 01 00 01 22 1c 00
07 05 03 03 40 00 04`

func TestParseReferenceTargetDescriptors(t *testing.T) {
	raw, err := hex.DecodeString(strings.Join(strings.Fields(configDescriptorHex), ""))
	if err != nil {
		t.Fatal(err)
	}
	desc, err := ParseDescriptors(raw)
	if err != nil {
		t.Fatal(err)
	}
	if desc.Device.VID != 0x04d9 || desc.Device.PID != 0xa09f {
		t.Fatalf("VID:PID = %04x:%04x", desc.Device.VID, desc.Device.PID)
	}
	if desc.Device.BCDDevice != 0x0301 {
		t.Fatalf("bcdDevice = %04x", desc.Device.BCDDevice)
	}
	if len(desc.Configs) != 1 {
		t.Fatalf("configs = %d", len(desc.Configs))
	}
	cfg := desc.Configs[0]
	if cfg.NumInterfaces != 3 || len(cfg.Interfaces) != 3 {
		t.Fatalf("interfaces = %d/%d", cfg.NumInterfaces, len(cfg.Interfaces))
	}
	wantReports := []int{71, 117, 28}
	for i, in := range cfg.Interfaces {
		if in.Number != uint8(i) {
			t.Fatalf("interface %d number = %d", i, in.Number)
		}
		if in.Class != 3 {
			t.Fatalf("interface %d class = %d", i, in.Class)
		}
		if in.ReportLength() != wantReports[i] {
			t.Fatalf("interface %d report length = %d, want %d", i, in.ReportLength(), wantReports[i])
		}
		if len(in.Endpoints) != 1 {
			t.Fatalf("interface %d endpoints = %d", i, len(in.Endpoints))
		}
	}
	if cfg.Interfaces[0].Endpoints[0].Address != 0x81 || !cfg.Interfaces[0].HasEndpointIn() {
		t.Fatal("interface 0 endpoint is not the expected IN mouse endpoint")
	}
	if cfg.Interfaces[2].HasEndpointIn() {
		t.Fatal("configuration interface unexpectedly has an IN endpoint")
	}
	if !cfg.Interfaces[2].HasEndpointOut() || cfg.Interfaces[2].Endpoints[0].Address != 0x03 || cfg.Interfaces[2].Endpoints[0].MaxPacketSize != 64 {
		t.Fatal("configuration interface OUT endpoint does not match the target")
	}
}

func TestParseRejectsMalformedDescriptors(t *testing.T) {
	if _, err := ParseDescriptors([]byte{0x04, 0x01}); err == nil {
		t.Fatal("malformed short descriptor accepted")
	}
	if _, err := ParseDescriptors(nil); err == nil {
		t.Fatal("empty descriptor accepted")
	}
}

func TestUSBFSStructSizes(t *testing.T) {
	// The ioctl values are for the 64-bit Linux ABI. The C structs are 24
	// bytes; a Go layout mismatch would silently corrupt ioctl arguments.
	if unsafe.Sizeof(ctrlTransfer{}) != 24 {
		t.Fatalf("ctrlTransfer size = %d, want 24", unsafe.Sizeof(ctrlTransfer{}))
	}
	if unsafe.Sizeof(bulkTransfer{}) != 24 {
		t.Fatalf("bulkTransfer size = %d, want 24", unsafe.Sizeof(bulkTransfer{}))
	}
}

func TestInterfaceHelpers(t *testing.T) {
	i := Interface{Endpoints: []Endpoint{{Address: 0x03}, {Address: 0x81}}}
	if !i.HasEndpointOut() || !i.HasEndpointIn() {
		t.Fatal("endpoint direction helpers are wrong")
	}
	if (Interface{}).HasEndpointIn() || (Interface{}).HasEndpointOut() {
		t.Fatal("empty interface should have no endpoints")
	}
}
