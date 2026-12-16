package holtek

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// This file parses the actual USBPcap files in ./usbpcap. It deliberately
// does not use a fixture that was extracted by hand: the tests decrypt the
// SET_REPORT packets from the captures and compare the wire payloads with the
// protocol implementation.

const (
	usbTransferInterrupt = 1
	usbTransferControl   = 2
)

type usbPacket struct {
	bus      uint16
	device   uint16
	endpoint uint8
	transfer uint8
	payload  []byte
}

type usbTargetKey struct {
	bus    uint16
	device uint16
}

func le16(b []byte) uint16 { return binary.LittleEndian.Uint16(b) }
func le32(b []byte) uint32 { return binary.LittleEndian.Uint32(b) }

// readUSBPcap reads Enhanced Packet Blocks from a pcapng file with the
// USBPcap link type and decodes the 28-byte USBPcap pseudo-header. The fields
// used here were verified against TShark's USB dissection of the same files.
func readUSBPcap(t *testing.T, name string) []usbPacket {
	t.Helper()
	path := filepath.Join("..", "..", "usbpcap", name)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			t.Skipf("capture %s is not present in this checkout", path)
		}
		t.Fatalf("read %s: %v", path, err)
	}
	var out []usbPacket
	for off := 0; off+12 <= len(data); {
		blockType := le32(data[off:])
		blockLen := int(le32(data[off+4:]))
		if blockLen < 12 || off+blockLen > len(data) {
			t.Fatalf("%s: invalid pcapng block at offset %d", name, off)
		}
		body := data[off+8 : off+blockLen-4]
		if blockType == 6 && len(body) >= 20 { // Enhanced Packet Block
			capLen := int(le32(body[12:]))
			if capLen <= len(body)-20 {
				pkt := body[20 : 20+capLen]
				if len(pkt) >= 28 {
					headerLen := int(le16(pkt[0:]))
					dataLen := int(le32(pkt[23:]))
					if headerLen >= 27 && headerLen <= len(pkt) && headerLen+dataLen <= len(pkt) {
						out = append(out, usbPacket{
							bus:      le16(pkt[17:]),
							device:   le16(pkt[19:]),
							endpoint: pkt[21],
							transfer: pkt[22],
							payload:  pkt[headerLen : headerLen+dataLen],
						})
					}
				}
			}
		}
		off += blockLen
	}
	if len(out) == 0 {
		t.Fatalf("%s: no USB packets decoded", name)
	}
	return out
}

// allCaptureFiles lists every USBPcap file in the checkout. Tests iterate this
// list rather than a hard-coded subset so a new capture cannot be ignored.
func allCaptureFiles(t *testing.T) []string {
	t.Helper()
	dir := filepath.Join("..", "..", "usbpcap")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read capture directory %s: %v", dir, err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".pcapng") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	if len(names) == 0 {
		t.Fatalf("%s contains no USBPcap files", dir)
	}
	return names
}

// featureCommand returns the decrypted 8-byte configuration feature report for
// a SET_REPORT of report 0 to interface 2. GET_REPORT completions and the
// interrupt OUT blocks are deliberately not returned here.
func featureCommand(p usbPacket) (Packet, bool) {
	if p.transfer != usbTransferControl || len(p.payload) < 16 {
		return Packet{}, false
	}
	if p.payload[0] != 0x21 || p.payload[1] != 0x09 {
		return Packet{}, false
	}
	if le16(p.payload[2:]) != 0x0300 || le16(p.payload[4:]) != 2 {
		return Packet{}, false
	}
	var wire Packet
	copy(wire[:], p.payload[8:16])
	plain := DecryptWithKey(wire, TargetKey)
	if !plain.ChecksumOK() {
		return Packet{}, false
	}
	return plain, true
}

// captureTarget returns the packets for the 04d9:a09f configuration device. It
// identifies the device by its unique 0x83 handshake rather than assuming a
// fixed USB address, because the address changes between captures.
func captureTarget(t *testing.T, name string, packets []usbPacket) []usbPacket {
	t.Helper()
	groups := make(map[usbTargetKey][]usbPacket)
	var order []usbTargetKey
	for _, p := range packets {
		k := usbTargetKey{bus: p.bus, device: p.device}
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], p)
	}
	var found []usbTargetKey
	for _, k := range order {
		for _, p := range groups[k] {
			cmd, ok := featureCommand(p)
			if ok && cmd[0] == CmdReadHandshake {
				found = append(found, k)
				break
			}
		}
	}
	if len(found) == 0 {
		t.Fatalf("%s: no device with a valid 0x83 configuration handshake", name)
	}
	if len(found) > 1 {
		t.Fatalf("%s: more than one device has a valid 0x83 handshake", name)
	}
	return groups[found[0]]
}

// captureTx is one ordered set of decrypted feature commands and the OUT
// blocks that followed each command.
type captureTx struct {
	commands []Packet
	blocks   [][][]byte // blocks[i] are the OUT blocks sent after commands[i]
}

// splitTransactions splits the decoded stream at each 0x83 read request.
// Almost every action capture contains one transaction; captures 19 and 80
// contain two. Keeping the unit explicit lets the tests prove that both
// transactions are individually the documented vendor sequence.
func splitTransactions(tx captureTx) []captureTx {
	var out []captureTx
	for i, cmd := range tx.commands {
		if cmd[0] == CmdReadHandshake {
			out = append(out, captureTx{})
		}
		if len(out) == 0 {
			continue
		}
		last := len(out) - 1
		out[last].commands = append(out[last].commands, cmd)
		out[last].blocks = append(out[last].blocks, tx.blocks[i])
	}
	return out
}

func loadCaptureTx(t *testing.T, name string) captureTx {
	t.Helper()
	packets := captureTarget(t, name, readUSBPcap(t, name))
	var tx captureTx
	for _, p := range packets {
		if cmd, ok := featureCommand(p); ok {
			tx.commands = append(tx.commands, cmd)
			tx.blocks = append(tx.blocks, nil)
			continue
		}
		if p.transfer == usbTransferInterrupt && p.endpoint == OutputEndpoint && len(tx.blocks) > 0 {
			last := len(tx.blocks) - 1
			tx.blocks[last] = append(tx.blocks[last], append([]byte(nil), p.payload...))
		}
	}
	return tx
}

// vendorTransaction is the command order the official driver sends in every
// action capture. Captures 59-75 have the same order as captures 19-58.
var vendorTransaction = []byte{
	0x83, 0x03, 0x02, 0x01, 0x0b, 0x0c, 0x0d, 0x10, 0x10, 0x11,
	0x12, 0x12, 0x12, 0x12, 0x08,
}

func checkVendorTransaction(t *testing.T, tx captureTx) {
	t.Helper()
	if len(tx.commands) != len(vendorTransaction) {
		t.Fatalf("got %d feature commands, want %d", len(tx.commands), len(vendorTransaction))
	}
	var got []byte
	for _, cmd := range tx.commands {
		got = append(got, cmd[0])
	}
	if !bytes.Equal(got, vendorTransaction) {
		t.Fatalf("command order = %x, want %x", got, vendorTransaction)
	}
	blockCount := 0
	for i, cmd := range tx.commands {
		for _, block := range tx.blocks[i] {
			if len(block) != OutputSize {
				t.Fatalf("command %#02x OUT block length = %d, want %d", cmd[0], len(block), OutputSize)
			}
			blockCount++
		}
	}
	if blockCount != 11 {
		t.Fatalf("got %d OUT blocks, want 11", blockCount)
	}
}

func firstCommandIndex(t *testing.T, tx captureTx, cmd byte) int {
	t.Helper()
	for i, p := range tx.commands {
		if p[0] == cmd {
			return i
		}
	}
	t.Fatalf("command %#02x is absent", cmd)
	return -1
}

// TestCaptures59To75UseOnlyTheCapturedCommandSet verifies that the new
// captures introduce no hidden high-range or profile-selector command.
func TestCaptures59To75UseOnlyTheCapturedCommandSet(t *testing.T) {
	captures := []string{
		"59-dpi[2]-1500-to-24000[max].pcapng",
		"60-dpi[2]-24000[max]-to-16000.pcapng",
		"61-dpi[2]-16000-to-12000.pcapng",
		"62-dpi[2]-16000-to-1600.pcapng",
		"63-change-profile-1-to-2-dpi-1600-to-6400.pcapng",
		"64-change-profile-2-to-3-dpi-6400-to-22800.pcapng",
		"65-lighting-wave-to-yoyo.pcapng",
		"66-lighting-yoyo-intensity[low]-pulsation[slow]-fixcolor[red].pcapng",
		"67-lighting-yoyo-intensity[high]-pulsation[slow]-fixcolor[red].pcapng",
		"68-lighting-yoyo-intensity[low]-pulsation[fast]-fixcolor[red].pcapng",
		"69-lighting-yoyo-intensity[high]-pulsation[fast]-loopcolor.pcapng",
		"70-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[red].pcapng",
		"71-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[green].pcapng",
		"72-lighting-yoyo-to-marbles-intensity[high]-pulsation[fast].pcapng",
		"73-lighting-yoyo-intensity[low]-pulsation[fast].pcapng",
		"74-lighting-yoyo-intensity[low]-pulsation[slow].pcapng",
		"75-lighting-yoyo-intensity[high]-pulsation[slow].pcapng",
	}
	for _, name := range captures {
		t.Run(name[:2], func(t *testing.T) {
			tx := loadCaptureTx(t, name)
			checkVendorTransaction(t, tx)
			for _, cmd := range tx.commands {
				if cmd[0] == 0x07 || cmd[0] == 0x04 {
					t.Fatalf("%s: capture contains vendor-only command %#02x", name, cmd[0])
				}
			}
			if data := tx.commands[firstCommandIndex(t, tx, 0x02)][1:7]; data[0] != 1 {
				t.Fatalf("%s: 0x02 data = %x, want leading 01", name, data)
			}
		})
	}
}

// TestCaptures59To62HighDPIEncoding checks the captured 0x11 tables against
// the implementation. The vendor writes no high-range command in these files,
// including when a stage crosses the 12,000 DPI boundary.
func TestCaptures59To62HighDPIEncoding(t *testing.T) {
	cases := []struct {
		file  string
		dpi   int
		code  byte
		table []byte
	}{
		{"59-dpi[2]-1500-to-24000[max].pcapng", 24000, 0x8f, []byte{0x0b, 0x8f, 0x1b, 0x26, 0x39, 0x4c, 0x8f, 0x88}},
		{"60-dpi[2]-24000[max]-to-16000.pcapng", 16000, 0x5f, []byte{0x0b, 0x5f, 0x1b, 0x26, 0x39, 0x4c, 0x8f, 0x88}},
		{"61-dpi[2]-16000-to-12000.pcapng", 12000, 0x8f, []byte{0x0b, 0x8f, 0x1b, 0x26, 0x39, 0x4c, 0x8f, 0x88}},
		{"62-dpi[2]-16000-to-1600.pcapng", 1600, 0x12, []byte{0x0b, 0x12, 0x1b, 0x26, 0x39, 0x4c, 0x8f, 0x88}},
	}
	for _, tc := range cases {
		t.Run(tc.file[:2], func(t *testing.T) {
			tx := loadCaptureTx(t, tc.file)
			idx := firstCommandIndex(t, tx, 0x11)
			if got := tx.blocks[idx]; len(got) != 1 {
				t.Fatalf("0x11 OUT blocks = %d, want 1", len(got))
			} else if !bytes.Equal(got[0][:8], tc.table) {
				t.Fatalf("0x11 table = %x, want %x", got[0][:8], tc.table)
			}
			code, err := DPIValueCode(tc.dpi)
			if err != nil {
				t.Fatal(err)
			}
			if code != tc.code || tc.table[1] != code {
				t.Fatalf("DPIValueCode(%d) = %#02x, capture table byte = %#02x, want %#02x", tc.dpi, code, tc.table[1], tc.code)
			}
			if active := tx.commands[firstCommandIndex(t, tx, 0x0b)][1]; active != 2 {
				t.Fatalf("active DPI stage = %d, want 2", active)
			}
			if stageCount := tx.commands[idx][1]; stageCount != 8 {
				t.Fatalf("stage count = %d, want 8", stageCount)
			}
		})
	}
}

// TestCaptures63To64ProfileSwitchHasNoSelectorCommand checks that switching
// the vendor application's profile changes only the active DPI stage byte and
// still sends 0x02 01. It therefore provides no evidence for an onboard
// profile-selector command.
func TestCaptures63To64ProfileSwitchHasNoSelectorCommand(t *testing.T) {
	cases := []struct {
		file   string
		active byte
	}{
		{"63-change-profile-1-to-2-dpi-1600-to-6400.pcapng", 0x06},
		{"64-change-profile-2-to-3-dpi-6400-to-22800.pcapng", 0x08},
	}
	for _, tc := range cases {
		t.Run(tc.file[:2], func(t *testing.T) {
			tx := loadCaptureTx(t, tc.file)
			checkVendorTransaction(t, tx)
			if got := tx.commands[firstCommandIndex(t, tx, 0x0b)][1]; got != tc.active {
				t.Fatalf("active DPI stage = %#02x, want %#02x", got, tc.active)
			}
			if got := tx.commands[firstCommandIndex(t, tx, 0x02)][1]; got != 0x01 {
				t.Fatalf("0x02 data = %#02x, want 01 despite the profile switch", got)
			}
			idx := firstCommandIndex(t, tx, 0x11)
			want := []byte{0x0b, 0x12, 0x1b, 0x26, 0x39, 0x4c, 0x8f, 0x88}
			if got := tx.blocks[idx]; len(got) != 1 || !bytes.Equal(got[0][:8], want) {
				t.Fatalf("0x11 table changed on profile switch: %x", got)
			}
		})
	}
}

// TestCaptures65To75YoyoAndMarbles compares the captured 0x0d payloads with
// LightingPayload. Captures 66-75 change only the pulsation/speed control, so
// modes 9 and 10 encode the frequency field (inverted), not the length field.
func TestCaptures65To75YoyoAndMarbles(t *testing.T) {
	red := [3]byte{0xff, 0x00, 0x00}
	green := [3]byte{0x00, 0xff, 0x00}
	cases := []struct {
		file    string
		mode    int
		bright  int
		freq    int
		loop    bool
		color   [3]byte
		payload [3]byte
	}{
		{"65-lighting-wave-to-yoyo.pcapng", 9, 255, 3, true, red, [3]byte{0x09, 0xff, 0x12}},
		{"66-lighting-yoyo-intensity[low]-pulsation[slow]-fixcolor[red].pcapng", 9, 0, 0, false, red, [3]byte{0x09, 0x00, 0x40}},
		{"67-lighting-yoyo-intensity[high]-pulsation[slow]-fixcolor[red].pcapng", 9, 255, 0, false, red, [3]byte{0x09, 0xff, 0x40}},
		{"68-lighting-yoyo-intensity[low]-pulsation[fast]-fixcolor[red].pcapng", 9, 0, 4, false, red, [3]byte{0x09, 0x00, 0x00}},
		{"69-lighting-yoyo-intensity[high]-pulsation[fast]-loopcolor.pcapng", 9, 255, 4, true, red, [3]byte{0x09, 0xff, 0x02}},
		{"70-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[red].pcapng", 9, 255, 4, false, red, [3]byte{0x09, 0xff, 0x00}},
		{"71-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[green].pcapng", 9, 255, 4, false, green, [3]byte{0x09, 0xff, 0x00}},
		{"72-lighting-yoyo-to-marbles-intensity[high]-pulsation[fast].pcapng", 10, 255, 4, false, green, [3]byte{0x0a, 0xff, 0x00}},
		{"73-lighting-yoyo-intensity[low]-pulsation[fast].pcapng", 10, 0, 4, false, green, [3]byte{0x0a, 0x00, 0x00}},
		{"74-lighting-yoyo-intensity[low]-pulsation[slow].pcapng", 10, 0, 0, false, green, [3]byte{0x0a, 0x00, 0x04}},
		{"75-lighting-yoyo-intensity[high]-pulsation[slow].pcapng", 10, 255, 0, false, green, [3]byte{0x0a, 0xff, 0x04}},
	}
	for _, tc := range cases {
		t.Run(tc.file[:2], func(t *testing.T) {
			tx := loadCaptureTx(t, tc.file)
			lightingIdx := firstCommandIndex(t, tx, 0x0d)
			got := tx.commands[lightingIdx][1:4]
			if !bytes.Equal(got, tc.payload[:]) {
				t.Fatalf("0x0d data = %x, want %x", got, tc.payload)
			}
			fixedIdx := firstCommandIndex(t, tx, 0x0c)
			if got := tx.commands[fixedIdx][1:4]; !bytes.Equal(got, tc.color[:]) {
				t.Fatalf("0x0c data = %x, want %x", got, tc.color)
			}
			cfg := DefaultLightingConfig()
			cfg.Mode = tc.mode
			cfg.Brightness = tc.bright
			cfg.Frequency = tc.freq
			cfg.Length = 2 // not transmitted by modes 9/10
			cfg.LoopColor = tc.loop
			cfg.FixedColor = [3]int{int(tc.color[0]), int(tc.color[1]), int(tc.color[2])}
			if err := ValidateLightingConfig(cfg); err != nil {
				t.Fatal(err)
			}
			if encoded := LightingPayload(cfg); !bytes.Equal(encoded[:], tc.payload[:]) {
				t.Fatalf("LightingPayload = %x, want captured %x", encoded, tc.payload)
			}
			info, ok := LightingModeInfoFor(tc.mode)
			if !ok || !info.UsesFrequency || info.UsesLength {
				t.Fatalf("mode %d capability = %+v; captures 66-75 show the frequency control", tc.mode, info)
			}
		})
	}
}

// TestCapture00IsEnumerationOnly proves that the first capture contains the
// target's device descriptor but no configuration SET_REPORT. It is therefore
// not a configuration capture and cannot reveal a read-back command.
func TestCapture00IsEnumerationOnly(t *testing.T) {
	const name = "00-initial-config.pcapng"
	packets := readUSBPcap(t, name)
	foundTarget := false
	for _, p := range packets {
		if p.transfer != usbTransferControl {
			continue
		}
		// A HID SET_REPORT for report 0 on interface 2 is configuration
		// traffic. Capture 00 should contain none, even undecryptable ones.
		if len(p.payload) >= 8 && p.payload[0] == 0x21 && p.payload[1] == 0x09 &&
			le16(p.payload[2:]) == 0x0300 && le16(p.payload[4:]) == 2 {
			t.Fatalf("%s contains a configuration SET_REPORT", name)
		}
		// Device descriptor (bLength 18, bDescriptorType 1) completion.
		if len(p.payload) >= 18 && p.payload[0] == 0x12 && p.payload[1] == 0x01 {
			vid := le16(p.payload[8:])
			pid := le16(p.payload[10:])
			bcd := le16(p.payload[12:])
			if vid == VID && pid == PID {
				foundTarget = true
				if bcd != 0x0301 {
					t.Fatalf("target bcdDevice = %#04x, want 0x0301", bcd)
				}
			}
		}
	}
	if !foundTarget {
		t.Fatalf("%s does not enumerate the %04x:%04x target", name, VID, PID)
	}
}

// TestAllCaptureTransactionsUseOnlyCapturedCommands iterates every supplied
// USBPcap file. Every action capture must contain only the 15-command vendor
// transaction, with the known two-transaction exceptions (19 and 80), and no
// command identifier outside the captured allow-list. This is the automated
// replacement for searching captures by hand for 0x04, 0x07 and 0x8b.
func TestAllCaptureTransactionsUseOnlyCapturedCommands(t *testing.T) {
	files := allCaptureFiles(t)
	actionFiles := 0
	transactions := 0
	for _, name := range files {
		if strings.HasPrefix(name, "00-") {
			continue
		}
		actionFiles++
		tx := loadCaptureTx(t, name)
		txs := splitTransactions(tx)
		want := 1
		if strings.HasPrefix(name, "19-") || strings.HasPrefix(name, "80-") {
			want = 2
		}
		if len(txs) != want {
			t.Fatalf("%s: got %d transactions, want %d", name, len(txs), want)
		}
		for i, sub := range txs {
			checkVendorTransaction(t, sub)
			transactions++
			for _, cmd := range sub.commands {
				if !IsCapturedCommand(cmd[0]) {
					t.Fatalf("%s transaction %d: command %#02x is not in the capture allow-list", name, i+1, cmd[0])
				}
				switch cmd[0] {
				case CmdVendorUncaptured04, CmdVendorUncaptured07, CmdVendorUncaptured8B:
					t.Fatalf("%s transaction %d: unconfirmed vendor command %#02x is present", name, i+1, cmd[0])
				}
			}
		}
	}
	if actionFiles != 94 || transactions != 96 {
		t.Fatalf("audited %d action files and %d transactions, want 94 and 96", actionFiles, transactions)
	}
}

// TestCaptures76To92DoNotChangeTheConfigurationPayload compares all vendor
// Mouse-page captures with capture 76. Captures 76-92 cover move speed,
// enhance-pointer-precision, reset/apply, scroll speed, scroll-one-page,
// double-click speed and key response. None changes any feature report or
// interrupt OUT byte: the vendor utility simply rewrites the full profile
// configuration. These settings are therefore host/OS-level in the captured
// utility, not firmware values, and no new vendor command is justified.
func TestCaptures76To92DoNotChangeTheConfigurationPayload(t *testing.T) {
	const baselineName = "76-mouse-move-speed-6-to-1[low].pcapng"
	baselineTxs := splitTransactions(loadCaptureTx(t, baselineName))
	if len(baselineTxs) != 1 {
		t.Fatalf("%s: got %d baseline transactions, want 1", baselineName, len(baselineTxs))
	}
	baseline := baselineTxs[0]
	checked := 0
	for _, name := range allCaptureFiles(t) {
		if name[:2] < "76" || name[:2] > "92" {
			continue
		}
		checked++
		for i, tx := range splitTransactions(loadCaptureTx(t, name)) {
			if !reflect.DeepEqual(tx, baseline) {
				t.Fatalf("%s transaction %d differs from the capture-76 baseline; a Mouse-page setting reached the USB configuration channel", name, i+1)
			}
		}
	}
	if checked != 18 {
		t.Fatalf("checked %d captures in the 76-92 range, want 18 (79 is missing and 78 appears three times)", checked)
	}
}
