// Package device combines Linux discovery, a compatibility gate and the
// Holtek write path behind a single, testable abstraction.
package device

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/usb"
)

// DeviceSummary is the safe, display-oriented view of one USB device.
type DeviceSummary struct {
	ID              string             `json:"id"`
	Fingerprint     string             `json:"fingerprint"`
	Bus             int                `json:"bus"`
	Dev             int                `json:"dev"`
	Node            string             `json:"node"`
	VID             uint16             `json:"vid"`
	PID             uint16             `json:"pid"`
	BCDDevice       uint16             `json:"bcdDevice"`
	BCDDeviceText   string             `json:"bcdDeviceText"`
	USBVersion      string             `json:"usbVersion"`
	Manufacturer    string             `json:"manufacturer"`
	Product         string             `json:"product"`
	Serial          string             `json:"serial"`
	Speed           string             `json:"speed"`
	MaxPowerMA      int                `json:"maxPowerMA"`
	ConfigValue     int                `json:"configValue"`
	Interfaces      []InterfaceSummary `json:"interfaces"`
	DescriptorError string             `json:"descriptorError,omitempty"`
}

// InterfaceSummary is a display-oriented HID interface description.
type InterfaceSummary struct {
	Number          int    `json:"number"`
	Alternate       int    `json:"alternate"`
	Class           int    `json:"class"`
	SubClass        int    `json:"subClass"`
	Protocol        int    `json:"protocol"`
	Driver          string `json:"driver"`
	HIDReportLength int    `json:"hidReportLength"`
	HIDBCD          string `json:"hidBCD,omitempty"`
	HIDReportType   int    `json:"hidReportType,omitempty"`
	// HIDReportDescriptorHex is the descriptor read from the kernel's HID
	// device in sysfs. It is empty for interface 2 because that interface has
	// no bound HID driver (and therefore no hidraw/sysfs report descriptor).
	HIDReportDescriptorHex   string            `json:"hidReportDescriptorHex,omitempty"`
	HIDReportDescriptorBytes int               `json:"hidReportDescriptorBytes,omitempty"`
	Endpoints                []EndpointSummary `json:"endpoints"`
}

// EndpointSummary is a display-oriented endpoint description.
type EndpointSummary struct {
	Address   string `json:"address"`
	Direction string `json:"direction"`
	Type      string `json:"type"`
	MaxPacket int    `json:"maxPacket"`
	Interval  int    `json:"interval"`
}

// AccessInfo reports whether the current user can open the USB device node.
type AccessInfo struct {
	DeviceNode string `json:"deviceNode"`
	Exists     bool   `json:"exists"`
	Readable   bool   `json:"readable"`
	Writable   bool   `json:"writable"`
	Error      string `json:"error,omitempty"`
}

// Check is one compatibility-gate check.
type Check struct {
	Name     string `json:"name"`
	OK       bool   `json:"ok"`
	Detail   string `json:"detail"`
	Blocking bool   `json:"blocking"`
}

// Compatibility is the result of the interface/descriptor verification. A
// "verified" state means the protocol layout was proven; it is not evidence
// that any write succeeded or that any button function was exercised.
type Compatibility struct {
	State               string    `json:"state"`
	Detail              string    `json:"detail"`
	Checks              []Check   `json:"checks"`
	ReportDescriptorHex string    `json:"reportDescriptorHex,omitempty"`
	CheckedAt           time.Time `json:"checkedAt"`
}

// View is the device section of the application state.
type View struct {
	Present           bool            `json:"present"`
	Multiple          bool            `json:"multiple"`
	SelectedID        string          `json:"selectedId"`
	Selected          *DeviceSummary  `json:"selected"`
	Devices           []DeviceSummary `json:"devices"`
	Access            AccessInfo      `json:"access"`
	Compatibility     Compatibility   `json:"compatibility"`
	LastScan          time.Time       `json:"lastScan"`
	LastError         string          `json:"lastError,omitempty"`
	Mock              bool            `json:"mock"`
	ReadbackSupported bool            `json:"readbackSupported"`
	WriteGate         string          `json:"writeGate"`
	WriteGateDetail   string          `json:"writeGateDetail"`
	IdentityNote      string          `json:"identityNote"`
}

// FeatureProbe is the result of a read-only HID GET_REPORT against the
// configuration interface. The reference protocol documents the transfer but
// not a read-back meaning for the reply, so the bytes are reported and never
// interpreted as a button table or other configuration. A short or
// checksum-invalid reply is retained as evidence, not silently discarded.
type FeatureProbe struct {
	DeviceID  string `json:"deviceId"`
	SysfsName string `json:"sysfsName"`
	Interface int    `json:"interface"`
	ReportID  int    `json:"reportId"`
	Request   string `json:"request"`
	// ProbeMode is "get-report" for the legacy single GET_REPORT diagnostic
	// and "handshake" for the observed 0x83 read request followed by
	// GET_REPORT. Only the handshake mode can identify the cipher key.
	ProbeMode     string    `json:"probeMode,omitempty"`
	WireHex       string    `json:"wireHex,omitempty"`
	PlainHex      string    `json:"plainHex,omitempty"`
	Length        int       `json:"length"`
	ChecksumValid bool      `json:"checksumValid"`
	Interpreted   bool      `json:"interpreted"`
	TransferDone  bool      `json:"transferCompleted"`
	State         string    `json:"state"`
	Note          string    `json:"note"`
	Mock          bool      `json:"mock"`
	CompletedAt   time.Time `json:"completedAt"`
	// KeyConfirmed is true only when the 0x83/GET_REPORT handshake decrypted
	// with a known key. CipherKey is that key's printable name; TokenHex is
	// the six-byte token the vendor driver would echo with 0x03.
	KeyConfirmed bool   `json:"keyConfirmed"`
	CipherKey    string `json:"cipherKey,omitempty"`
	TokenHex     string `json:"tokenHex,omitempty"`
}

func summarize(d usb.Device) DeviceSummary {
	s := DeviceSummary{
		ID:              d.SysfsName,
		Fingerprint:     d.Fingerprint(),
		Bus:             d.Bus,
		Dev:             d.Dev,
		Node:            d.Node,
		VID:             d.VID,
		PID:             d.PID,
		BCDDevice:       d.BCDDevice,
		BCDDeviceText:   bcdText(d.BCDDevice),
		USBVersion:      d.USBVersion,
		Manufacturer:    d.Manufacturer,
		Product:         d.Product,
		Serial:          d.Serial,
		Speed:           d.Speed,
		MaxPowerMA:      d.MaxPowerMA,
		ConfigValue:     d.ConfigValue,
		DescriptorError: d.DescriptorError,
	}
	for _, in := range d.Interfaces {
		si := InterfaceSummary{
			Number:    int(in.Number),
			Alternate: int(in.Alternate),
			Class:     int(in.Class),
			SubClass:  int(in.SubClass),
			Protocol:  int(in.Protocol),
			Driver:    in.Driver,
		}
		if in.HID != nil {
			si.HIDReportLength = int(in.HID.ReportLength)
			si.HIDBCD = bcdText(in.HID.BCD)
			si.HIDReportType = int(in.HID.ReportType)
		}
		if len(in.ReportDescriptor) > 0 {
			si.HIDReportDescriptorHex = spacedHex(in.ReportDescriptor)
			si.HIDReportDescriptorBytes = len(in.ReportDescriptor)
		}
		for _, ep := range in.Endpoints {
			dir := "OUT"
			if ep.Address&0x80 != 0 {
				dir = "IN"
			}
			si.Endpoints = append(si.Endpoints, EndpointSummary{
				Address:   fmt.Sprintf("0x%02x", ep.Address),
				Direction: dir,
				Type:      endpointType(ep.Attributes),
				MaxPacket: int(ep.MaxPacketSize),
				Interval:  int(ep.Interval),
			})
		}
		s.Interfaces = append(s.Interfaces, si)
	}
	return s
}

func spacedHex(raw []byte) string {
	out := make([]byte, 0, len(raw)*3)
	for i, b := range raw {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, hex.EncodeToString([]byte{b})...)
	}
	return string(out)
}

func bcdText(v uint16) string {
	return fmt.Sprintf("%x.%02x", (v>>8)&0xff, v&0xff)
}

func endpointType(attributes uint8) string {
	switch attributes & 0x03 {
	case 0:
		return "control"
	case 1:
		return "isochronous"
	case 2:
		return "bulk"
	default:
		return "interrupt"
	}
}

func identityNote() string {
	return "The USB ID 04d9:a09f and the product string are shared by several OEM Holtek mice. This application opens the write gate only after the interface layout and the 28-byte configuration HID report descriptor match the documented Holtek button-table protocol. The Beken 04f3 SM809/SM809 Pro protocol is different and is not used here."
}

func allDescriptorChecks(d usb.Device) []Check {
	var checks []Check
	add := func(name string, ok bool, detail string) {
		checks = append(checks, Check{Name: name, OK: ok, Detail: detail, Blocking: true})
	}
	add("USB VID:PID is 04d9:a09f", d.VID == holtek.VID && d.PID == holtek.PID,
		fmt.Sprintf("found %04x:%04x", d.VID, d.PID))
	if d.DescriptorError != "" {
		add("USB configuration descriptors are readable", false, d.DescriptorError)
		return checks
	}
	add("USB configuration descriptors are readable", true, "parsed from sysfs")
	hidCount := 0
	seen := map[uint8]bool{}
	for _, in := range d.Interfaces {
		if in.Class != 3 || seen[in.Number] {
			continue
		}
		seen[in.Number] = true
		hidCount++
	}
	add("Device exposes three HID interfaces", hidCount == 3, fmt.Sprintf("found %d", hidCount))
	iface, ok := d.Interface(uint8(holtek.ConfigurationInterface))
	add("Configuration interface 2 exists", ok, "interface 2 lookup")
	if !ok {
		return checks
	}
	add("Configuration interface 2 is HID", iface.Class == 3, fmt.Sprintf("class 0x%02x", iface.Class))
	add("Configuration interface 2 has no input endpoint", !iface.HasEndpointIn(), "no IN endpoint means no hidraw node")
	add("Configuration interface 2 is not claimed by a kernel driver", strings.TrimSpace(iface.Driver) == "",
		"driver: "+driverText(iface.Driver))
	add("Configuration interface 2 declares the 28-byte report descriptor",
		iface.ReportLength() == len(holtek.ExpectedReportDescriptor),
		fmt.Sprintf("declared length %d", iface.ReportLength()))
	outOK := false
	outDetail := "endpoint 0x03 not found"
	for _, ep := range iface.Endpoints {
		if ep.Address == holtek.OutputEndpoint {
			outOK = ep.MaxPacketSize >= holtek.OutputSize
			outDetail = fmt.Sprintf("endpoint 0x03, max packet %d", ep.MaxPacketSize)
			break
		}
	}
	add("Configuration interface 2 has a 32-byte-compatible OUT endpoint 0x03", outOK, outDetail)
	return checks
}

func driverText(driver string) string {
	if driver == "" {
		return "none"
	}
	return driver
}

func checksPass(checks []Check) bool {
	for _, c := range checks {
		if c.Blocking && !c.OK {
			return false
		}
	}
	return true
}
