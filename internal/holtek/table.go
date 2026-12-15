package holtek

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// Entry is one 4-byte button assignment in the Holtek table.
type Entry [EntrySize]byte

// Table is the 64-byte button table: 16 entries of 4 bytes.
type Table [NumEntries]Entry

// Reference default assignments captured from the official Windows program
// by the Argus reference. They are defaults only: the device cannot be read
// back, so this package never treats them as the current device state.
var (
	LeftClick   = Entry{0x01, 0x00, 0xf0, 0x00}
	RightClick  = Entry{0x01, 0x00, 0xf1, 0x00}
	MiddleClick = Entry{0x01, 0x00, 0xf2, 0x00}
	// Forward and Back are deliberately swapped relative to the Argus
	// reference. The official SM809 Wired Windows driver captures label
	// physical button 4 ("forward") with the untouched table value 01 00 f4
	// and physical button 9 ("backward") with 01 00 f3; see
	// docs/PROTOCOL_CAPTURES.md, captures 04/05 and the layer-3 table.
	Forward      = Entry{0x01, 0x00, 0xf4, 0x00}
	Back         = Entry{0x01, 0x00, 0xf3, 0x00}
	ScrollUp     = Entry{0x04, 0x00, 0x01, 0x00}
	ScrollDown   = Entry{0x04, 0x00, 0x02, 0x00}
	DPICycle     = Entry{0x07, 0x00, 0x03, 0x00}
	PollingCycle = Entry{0x05, 0x00, 0x03, 0x00}
	LightingMode = Entry{0x0b, 0x00, 0x00, 0x00}
	Disabled     = Entry{0x00, 0x00, 0x00, 0x00}
)

// Layer defaults. Layer 2 starts with the undocumented 0x0c entry that the
// reference captured; it is preserved rather than guessed at.
var referenceDefaults = [NumLayers]Table{
	{
		LeftClick, RightClick, MiddleClick, Forward,
		Back, DPICycle, LightingMode, PollingCycle,
		{0x0a, 0xf0, 0x05, 0x00}, LightingMode, Disabled, Disabled,
		Disabled, Disabled, ScrollUp, ScrollDown,
	},
	{
		{0x0c, 0x00, 0x00, 0x00}, RightClick, MiddleClick, Forward,
		Back, DPICycle, LightingMode, PollingCycle,
		{0x0a, 0xf0, 0x05, 0x00}, Disabled, Disabled, Disabled,
		Disabled, Disabled, Disabled, Disabled,
	},
}

// ReferenceDefaultLayer returns the captured default table for layer 1 or 2.
// The returned value is a copy.
func ReferenceDefaultLayer(layer int) (Table, error) {
	if layer < 1 || layer > NumLayers {
		return Table{}, fmt.Errorf("holtek: layer %d is outside 1..%d", layer, NumLayers)
	}
	return referenceDefaults[layer-1], nil
}

// ValidateLayer checks that layer is 1 or 2.
func ValidateLayer(layer int) error {
	if layer < 1 || layer > NumLayers {
		return fmt.Errorf("holtek: layer %d is outside 1..%d", layer, NumLayers)
	}
	return nil
}

// Bytes returns the table in wire order.
func (t Table) Bytes() []byte {
	b := make([]byte, 0, TableSize)
	for _, e := range t {
		b = append(b, e[:]...)
	}
	return b
}

// TableFromBytes parses a 64-byte table.
func TableFromBytes(b []byte) (Table, error) {
	var t Table
	if len(b) != TableSize {
		return t, fmt.Errorf("holtek: button table is %d bytes, expected %d", len(b), TableSize)
	}
	for i := range t {
		copy(t[i][:], b[i*EntrySize:(i+1)*EntrySize])
	}
	return t, nil
}

// Equal reports byte equality.
func (t Table) Equal(other Table) bool {
	for i := range t {
		if t[i] != other[i] {
			return false
		}
	}
	return true
}

// DiffSlots returns the 1-based slot numbers whose 4-byte entries differ.
// It is a local comparison only; the device cannot be read back.
func DiffSlots(a, b Table) []int {
	var out []int
	for i := range a {
		if a[i] != b[i] {
			out = append(out, i+1)
		}
	}
	return out
}

// Digest is the lowercase SHA-256 of the 64 wire bytes. It is used for
// app-side comparisons, never as evidence about the device's actual state.
func (t Table) Digest() string {
	sum := sha256.Sum256(t.Bytes())
	return hex.EncodeToString(sum[:])
}

// IsClick reports whether e is one of the five documented mouse-button
// actions. The reference's official safety rule was broader (any entry whose
// first byte is 0x01); this port only accepts documented click entries.
func IsClick(e Entry) bool {
	if e[0] != 0x01 || e[3] != 0x00 {
		return false
	}
	return e[2] >= 0xf0 && e[2] <= 0xf4
}

// IsPrimaryClick reports whether e is left, right or middle click. These are
// the essential click functions protected by this port's write validation.
func IsPrimaryClick(e Entry) bool {
	return IsClick(e) && e[2] >= 0xf0 && e[2] <= 0xf2
}

// SafetyError describes why a table is not safe to write.
type SafetyError struct {
	Reason string
}

func (e *SafetyError) Error() string { return "holtek: unsafe button table: " + e.Reason }

// ValidateForWrite enforces the essential-click guard before any USB traffic.
// At least one documented primary click (left/right/middle) must remain, and
// at least one documented click action must remain. This is intentionally
// stricter than the reference's "any byte 0x01" check.
func ValidateForWrite(t Table) error {
	click := false
	primary := false
	for _, e := range t {
		if IsClick(e) {
			click = true
		}
		if IsPrimaryClick(e) {
			primary = true
		}
	}
	if !click {
		return &SafetyError{Reason: "no mouse click function would remain in the layer"}
	}
	if !primary {
		return &SafetyError{Reason: "no left, right or middle click function would remain in the layer"}
	}
	return nil
}

// ParseEntry parses a four-byte hex entry such as "0100f000". It is used by
// tests and import validation helpers.
func ParseEntry(s string) (Entry, error) {
	var e Entry
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "")
	if len(s) != EntrySize*2 {
		return e, fmt.Errorf("holtek: entry %q must be exactly 4 bytes of hex", s)
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return e, fmt.Errorf("holtek: entry %q: %w", s, err)
	}
	copy(e[:], b)
	return e, nil
}

// ErrUnknownEntry is reserved for callers that need to distinguish an
// unrecognised function from an invalid table. Unknown entries are preserved
// by this package; this error is not returned by table validation.
var ErrUnknownEntry = errors.New("holtek: unknown button function")

// targetPhysicalBySlot maps each 64-byte table slot (0-based) to the physical
// button number used by the official SM809 Wired driver. The mapping was
// recovered from the per-button captures in ./usbpcap on 2026-12-15:
//
//	slots 1-5   = buttons 12,13,14,15,16 (left, right, middle, DPI+, DPI-)
//	slots 6-11  = buttons 1,2,3,4,5,6
//	slot 12     = button 9
//	slots 13-14 = buttons 7,8
//	slots 15-16 = buttons 10,11
//
// Only the active block (0x12 index 1) was observed to change when the vendor
// driver edited a button. The other three blocks are preserved by this
// application and never rewritten as a side effect.
var targetPhysicalBySlot = [NumEntries]int{12, 13, 14, 15, 16, 1, 2, 3, 4, 5, 6, 9, 7, 8, 10, 11}

// PhysicalButton describes one physical button and the protocol slot that
// stores its assignment.
type PhysicalButton struct {
	Number int `json:"number"` // 1..16, as shown by the vendor driver/captures
	Slot   int `json:"slot"`   // 1..16, the 1-based position in the 64-byte table
}

// PhysicalButtons returns the capture-derived mapping in slot order.
func PhysicalButtons() []PhysicalButton {
	out := make([]PhysicalButton, 0, NumEntries)
	for i, number := range targetPhysicalBySlot {
		out = append(out, PhysicalButton{Number: number, Slot: i + 1})
	}
	return out
}

// SlotForPhysicalButton returns the 1-based table slot for a physical button.
func SlotForPhysicalButton(number int) (int, error) {
	for i, n := range targetPhysicalBySlot {
		if n == number {
			return i + 1, nil
		}
	}
	return 0, fmt.Errorf("holtek: physical button %d is outside 1..%d", number, NumEntries)
}

// PhysicalButtonForSlot returns the physical button number stored in a
// 1-based table slot.
func PhysicalButtonForSlot(slot int) (int, error) {
	if slot < 1 || slot > NumEntries {
		return 0, fmt.Errorf("holtek: slot %d is outside 1..%d", slot, NumEntries)
	}
	return targetPhysicalBySlot[slot-1], nil
}
