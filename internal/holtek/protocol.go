// Package holtek implements the 04d9:a09f Holtek button-configuration
// protocol. It is intentionally independent of the SM809 Pro/Beken protocol.
package holtek

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// VID and PID are the USB identifiers of the target family. The
	// identifiers alone are not sufficient for compatibility; see the
	// descriptor checks in internal/usb and internal/device.
	VID = 0x04d9
	PID = 0xa09f

	// ConfigurationInterface is the HID interface with the 8-byte feature
	// report and 32-byte output report. It has no input endpoint.
	ConfigurationInterface = 2

	// FeatureReportID is the report number used by SET_REPORT/GET_REPORT
	// (wValue 0x0300).
	FeatureReportID = 0

	// FeatureSize and OutputSize are the report sizes declared by the
	// interface-2 report descriptor.
	FeatureSize = 8
	OutputSize  = 32

	// OutputEndpoint is the interrupt OUT endpoint used for the two
	// 32-byte halves of the button table.
	OutputEndpoint = 0x03

	// TableSize is 16 entries of 4 bytes.
	TableSize  = 64
	EntrySize  = 4
	NumEntries = 16
	// ActiveButtonBlock is the 0x12 block index the vendor driver edits when
	// a button is reassigned. The application writes this block only.
	ActiveButtonBlock = 1
	// NumLayers is the legacy two-block limit of the low-level writer. The
	// application no longer exposes layer selection and edits only the
	// active block.
	NumLayers = 2

	// Control transfer timeout used by the reference implementation.
	TransferTimeoutMillis = 2000

	// Configuration commands observed in the official Windows driver captures
	// of the SOLAKAKA SM809 Wired (2026-12-15). Only the commands actually
	// used by this package are sent; the others are documented so the
	// protocol evidence is centralised.
	CmdReadHandshake = 0x83 // 0x83 + zeros; reply token is read with GET_REPORT
	CmdWriteToken    = 0x03 // echoes the six token bytes read by 0x83
)

// ExpectedReportDescriptor is the 28-byte interface-2 HID report descriptor
// from the Argus reference. The attached target declares the same descriptor
// length; the content is read and compared before any write is enabled.
var ExpectedReportDescriptor = [28]byte{
	0x06, 0x00, 0xff, 0x0a, 0x00, 0xff, 0xa1, 0x01,
	0x15, 0x00, 0x26, 0xff, 0x00, 0x75, 0x08, 0x95,
	0x20, 0x09, 0x21, 0x91, 0x02, 0x09, 0x22, 0x95,
	0x08, 0xb1, 0x02, 0xc0,
}

// Commands used by the reference configuration protocol and the target
// captures.
const (
	CmdWriteTableHeader = 0x12
	CmdCommitTable      = 0x08
)

// Configuration block commands additionally observed in the captures. They
// are declared for protocol documentation and tests, not exposed as writes.
const (
	CmdBeginConfig    = 0x02 // capture: 02 <profile index+1>; the vendor sends 01 in every capture
	CmdPollingRate    = 0x01 // capture 22-25: 08=125, 04=250, 02=500, 01=1000 Hz
	CmdUnknown0B      = 0x0b // retained alias; see CmdActiveDPIStage
	CmdUnknown0C      = 0x0c // retained alias; see CmdFixedColor
	CmdActiveDPIStage = 0x0b // capture 26-32: 01-based active DPI stage
	CmdFixedColor     = 0x0c // capture 47-49: fixed lighting colour R,G,B
	CmdLighting       = 0x0d // capture 33-58: mode, parameter 1, parameter 2
	CmdWriteBlock0    = 0x10 // capture: 10 index length 18 + 24-byte colour block
	CmdWriteDPITable  = 0x11 // capture: 11 stage-count 08 + 8-byte DPI table
)

// Vendor command identifiers that appear in the installed Windows application
// but in none of the supplied USBPcap files 00-92. They are recorded for the
// protocol documentation only and are deliberately rejected by the command
// builders. The hypotheses often attached to them are unestablished:
//
//   - 0x04 is built by a vendor routine gated by the profile "Distance"
//     setting, which was 0 in the captured installation.
//   - 0x07 is built by a vendor routine that masks DPI stages above 12000,
//     but captures 59-62 write 12000, 16000 and 24000 DPI without it.
//   - 0x8b appears in a vendor handshake routine and in no capture.
//
// A capture that changes the corresponding setting is required before any of
// them may be treated as a command. In particular, captures 76-92 change the
// vendor Mouse-page settings and still contain none of these identifiers.
const (
	CmdVendorUncaptured04 = 0x04
	CmdVendorUncaptured07 = 0x07
	CmdVendorUncaptured8B = 0x8b
)

// ErrUnconfirmedCommand is returned by Command/CommandWithKey for a command
// identifier that never appears in captures 00-92. The low-level packet and
// cipher helpers remain usable for tests and for decoding captures; only the
// high-level command builders enforce the capture allow-list.
var ErrUnconfirmedCommand = errors.New("holtek: command identifier has no evidence in captures 00-92")

// capturedCommandIDs is the complete set of feature-report command bytes
// observed in the target's captured configuration transactions. The 0x02
// begin/profile prefix is included because it is captured, although this
// application deliberately does not send it.
var capturedCommandIDs = map[byte]struct{}{
	CmdReadHandshake:    {},
	CmdWriteToken:       {},
	CmdBeginConfig:      {},
	CmdPollingRate:      {},
	CmdActiveDPIStage:   {},
	CmdFixedColor:       {},
	CmdLighting:         {},
	CmdWriteBlock0:      {},
	CmdWriteDPITable:    {},
	CmdWriteTableHeader: {},
	CmdCommitTable:      {},
}

// IsCapturedCommand reports whether cmd is a feature-report command that was
// observed in the target captures. Command and CommandWithKey refuse any
// other identifier so a future feature cannot silently send a speculative
// command.
func IsCapturedCommand(cmd byte) bool {
	_, ok := capturedCommandIDs[cmd]
	return ok
}

// Key is the six-byte cipher key. The password is part of the firmware
// handshake, and it is not the same for every device that shares the
// 04d9:a09f USB ID.
type Key [6]byte

var (
	// ReferenceKey is the key published by the pcyes-argus-mouse-linux
	// research for a different 04d9:a09f firmware build. It is retained for
	// interoperability and explicit key probes only.
	ReferenceKey = Key{'F', 'B', '1', '3', '1', '3'}
	// TargetKey is the key recovered from the official Windows driver
	// captures of the attached SOLAKAKA SM809 Wired (bcdDevice 03.01) on
	// 2026-12-15. Every 15-packet feature-report sequence in the captures
	// decrypts with a valid checksum using this key, including the 0x83/0x03
	// handshake and the 0x12/0x08 button-table writes.
	TargetKey = Key{'F', 'B', '1', '5', '7', '0'}
	// DefaultKey is used by Encrypt/Decrypt/Command. It is the key of the
	// target device rather than the Argus sibling firmware.
	DefaultKey = TargetKey
)

var (
	cipherAdd = [8]byte{0x25, 0xf6, 0xe4, 0x76, 0x47, 0x54, 0xe6, 0x76}
)

// KeyName returns the printable form of a key, or "unknown" if it contains
// non-printable bytes. The key is not a secret in the security sense (it ships
// in the vendor driver), but it is only shown in diagnostics.
func KeyName(k Key) string {
	for _, b := range k {
		if b < 0x20 || b > 0x7e {
			return "unknown"
		}
	}
	return string(k[:])
}

// ErrChecksum is returned when a decoded packet does not carry a valid
// protocol checksum. Some GET_REPORT replies captured by the reference do not
// carry one; callers must not build configuration decisions on those replies.
var ErrChecksum = errors.New("holtek: packet checksum mismatch")

// Packet is the 8-byte unencrypted protocol packet:
//
//	[cmd] [6 data bytes] [checksum]
type Packet [8]byte

// BuildPacket assembles a plaintext packet and pads data with zero bytes. It
// rejects payloads longer than six bytes.
func BuildPacket(cmd byte, data []byte) (Packet, error) {
	if len(data) > 6 {
		return Packet{}, fmt.Errorf("holtek: command payload is %d bytes, maximum is 6", len(data))
	}
	var p Packet
	p[0] = cmd
	copy(p[1:7], data)
	p[7] = Checksum(p)
	return p, nil
}

// BuildPacket6 is BuildPacket for the fixed six-byte payload used by the
// protocol's commands.
func BuildPacket6(cmd byte, data [6]byte) Packet {
	p, _ := BuildPacket(cmd, data[:])
	return p
}

// Checksum returns the protocol checksum of the first seven bytes.
func Checksum(p Packet) byte {
	sum := 0
	for _, b := range p[:7] {
		sum += int(b)
	}
	return byte(0xff - (sum & 0xff))
}

// ChecksumOK reports whether p[7] is the checksum of p[0:7].
func (p Packet) ChecksumOK() bool {
	return p[7] == Checksum(p)
}

// Command builds and encrypts a command with a variable-length payload.
func Command(cmd byte, data []byte) (Packet, error) {
	return CommandWithKey(cmd, data, DefaultKey)
}

// CommandWithKey builds and encrypts a command with an explicit cipher key.
func CommandWithKey(cmd byte, data []byte, key Key) (Packet, error) {
	if !IsCapturedCommand(cmd) {
		return Packet{}, fmt.Errorf("%w: 0x%02x", ErrUnconfirmedCommand, cmd)
	}
	plain, err := BuildPacket(cmd, data)
	if err != nil {
		return Packet{}, err
	}
	return EncryptWithKey(plain, key), nil
}

// Encrypt applies the default (target) cipher to a plaintext packet.
func Encrypt(p Packet) Packet {
	return EncryptWithKey(p, DefaultKey)
}

// EncryptWithKey applies the cipher with an explicit six-byte key.
func EncryptWithKey(p Packet, key Key) Packet {
	var n [8]byte
	// 1. permutation [b5,b4,b7,b6,b1,b0,b3,b2]
	n[0], n[1], n[2], n[3] = p[5], p[4], p[7], p[6]
	n[4], n[5], n[6], n[7] = p[1], p[0], p[3], p[2]
	// 2. XOR bytes 1..6 with the key
	for i := 1; i < 7; i++ {
		n[i] ^= key[i-1]
	}
	// 3. rotate the big-endian 64-bit value left by three bits
	v := binary.BigEndian.Uint64(n[:])
	v = (v << 3) | (v >> 61)
	binary.BigEndian.PutUint64(n[:], v)
	// 4. add the constant vector mod 256
	var out Packet
	for i := 0; i < 8; i++ {
		out[i] = n[i] + cipherAdd[i]
	}
	return out
}

// Decrypt reverses Encrypt with the default (target) key.
func Decrypt(w Packet) Packet {
	return DecryptWithKey(w, DefaultKey)
}

// DecryptWithKey reverses EncryptWithKey.
func DecryptWithKey(w Packet, key Key) Packet {
	var n [8]byte
	for i := 0; i < 8; i++ {
		n[i] = w[i] - cipherAdd[i]
	}
	v := binary.BigEndian.Uint64(n[:])
	v = (v >> 3) | (v << 61)
	binary.BigEndian.PutUint64(n[:], v)
	for i := 1; i < 7; i++ {
		n[i] ^= key[i-1]
	}
	var p Packet
	p[5], p[4], p[7], p[6] = n[0], n[1], n[2], n[3]
	p[1], p[0], p[3], p[2] = n[4], n[5], n[6], n[7]
	return p
}

// DecryptChecked decrypts a wire packet and requires a valid checksum.
func DecryptChecked(w Packet) (Packet, error) {
	return DecryptCheckedWithKey(w, DefaultKey)
}

// DecryptCheckedWithKey is DecryptChecked with an explicit key.
func DecryptCheckedWithKey(w Packet, key Key) (Packet, error) {
	p := DecryptWithKey(w, key)
	if !p.ChecksumOK() {
		return Packet{}, ErrChecksum
	}
	return p, nil
}
