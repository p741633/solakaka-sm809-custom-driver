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

// Button assignment entries recovered from the official SM809 Wired Windows
// driver captures (2026-12-15). The names follow the function labels the
// driver uses for the target; the byte values are from the captures, not from
// the Argus reference firmware.
var (
	LeftClick   = Entry{0x01, 0x00, 0xf0, 0x00}
	RightClick  = Entry{0x01, 0x00, 0xf1, 0x00}
	MiddleClick = Entry{0x01, 0x00, 0xf2, 0x00}
	// Forward and Back are deliberately swapped relative to the Argus
	// reference. The official SM809 Wired Windows driver captures label
	// physical button 4 ("forward") with the untouched table value 01 00 f4
	// and physical button 9 ("backward") with 01 00 f3; see
	// docs/usb-protocol/captures.md, captures 04/05 and the untouched block.
	Forward      = Entry{0x01, 0x00, 0xf4, 0x00}
	Back         = Entry{0x01, 0x00, 0xf3, 0x00}
	ScrollUp     = Entry{0x04, 0x00, 0x01, 0x00}
	ScrollDown   = Entry{0x04, 0x00, 0x02, 0x00}
	DPICycle     = Entry{0x07, 0x00, 0x03, 0x00}
	DPIPlus      = Entry{0x07, 0x00, 0x01, 0x00}
	DPIMinus     = Entry{0x07, 0x00, 0x02, 0x00}
	ShowDesktop  = Entry{0x00, 0x08, 0x07, 0x00}
	FireClick    = Entry{0x0a, 0xf0, 0x02, 0x00}
	MyComputer   = Entry{0x03, 0x00, 0x94, 0x01}
	Button2Key   = Entry{0x00, 0x00, 0x1f, 0x00}
	Button3Key   = Entry{0x00, 0x00, 0x20, 0x00}
	Button5Key   = Entry{0x00, 0x00, 0x22, 0x00}
	Button6Key   = Entry{0x00, 0x00, 0x23, 0x00}
	Button7Key   = Entry{0x00, 0x00, 0x24, 0x00}
	Button8Key   = Entry{0x00, 0x00, 0x25, 0x00}
	PollingCycle = Entry{0x05, 0x00, 0x03, 0x00}
	LightingMode = Entry{0x0b, 0x00, 0x00, 0x00}
	Disabled     = Entry{0x00, 0x00, 0x00, 0x00}
)

// Physical buttons whose assignment is an essential mouse function. The
// application keeps their table entries fixed and rejects any configuration
// that tries to change them.
const (
	ProtectedLeftButton  = 12
	ProtectedRightButton = 13
)

// LockedButtonAction returns the fixed assignment for a protected physical
// button. Other physical buttons are freely configurable.
func LockedButtonAction(number int) (Entry, bool) {
	switch number {
	case ProtectedLeftButton:
		return LeftClick, true
	case ProtectedRightButton:
		return RightClick, true
	default:
		return Entry{}, false
	}
}

// sm809FactoryDefault is the block-1 button table the official SM809 Wired
// driver writes for a fresh/reset profile. It was read from capture 19
// ("reset profile"), whose two transactions both contain this table; the
// untouched block-3 table confirms the forward/back entries. Slot order is the
// capture-derived targetPhysicalBySlot order below. The mouse cannot be read
// back, so this is the application-side factory default, not device state.
var sm809FactoryDefault = Table{
	LeftClick, RightClick, MiddleClick, DPIPlus, DPIMinus, ShowDesktop,
	Button2Key, Button3Key, Forward, Button5Key, Button6Key, Back,
	Button7Key, Button8Key, FireClick, MyComputer,
}

// DefaultButtonTable returns the captured factory button table for the
// active block. The returned value is a copy.
func DefaultButtonTable() Table { return sm809FactoryDefault }

// legacyArgusDefault is the former two-layer reference default (Argus
// firmware) that earlier builds of this application stored in profiles. It is
// kept only to recognise and migrate those untouched profiles; it is never
// offered as a target default.
var legacyArgusDefault = Table{
	LeftClick, RightClick, MiddleClick, Forward,
	Back, DPICycle, LightingMode, PollingCycle,
	{0x0a, 0xf0, 0x05, 0x00}, LightingMode, Disabled, Disabled,
	Disabled, Disabled, ScrollUp, ScrollDown,
}

// LegacyArgusDefaultTable returns the former reference default so the store
// can migrate profiles created by an older build. The value is a copy.
func LegacyArgusDefaultTable() Table { return legacyArgusDefault }

// ReferenceDefaultLayer is kept for older callers. The application no longer
// exposes or selects button layers: it edits only the active block, for which
// the captured SM809 factory default is available.
func ReferenceDefaultLayer(layer int) (Table, error) {
	if layer != 1 {
		return Table{}, fmt.Errorf("holtek: only the active button block (1) has defaults; got layer %d", layer)
	}
	return DefaultButtonTable(), nil
}

// ValidateLayer checks the protocol block index accepted by the low-level
// writer. The application always writes the active block (1); this validation
// remains for the protocol layer and its compatibility tests.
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

// ValidateProtectedButtons rejects a table that changes the essential Left
// Click (button 12) or Right Click (button 13) assignments. It is enforced at
// the configuration-validation boundary, not only in the GUI.
func ValidateProtectedButtons(t Table) error {
	for _, number := range []int{ProtectedLeftButton, ProtectedRightButton} {
		want, _ := LockedButtonAction(number)
		slot, err := SlotForPhysicalButton(number)
		if err != nil {
			return err
		}
		if t[slot-1] != want {
			return &SafetyError{Reason: fmt.Sprintf("button %d is locked to %s", number, CodeLabel(want))}
		}
	}
	return nil
}

// ValidateForWrite enforces the essential-click guard before any USB traffic.
// At least one documented primary click (left/right/middle) must remain, and
// at least one documented click action must remain. This is intentionally
// stricter than the reference's "any byte 0x01" check.
func ValidateForWrite(t Table) error {
	if err := ValidateProtectedButtons(t); err != nil {
		return err
	}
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
		return &SafetyError{Reason: "no mouse click function would remain in the table"}
	}
	if !primary {
		return &SafetyError{Reason: "no left, right or middle click function would remain in the table"}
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
	Number   int    `json:"number"`   // 1..16, as shown by the vendor driver/captures
	Slot     int    `json:"slot"`     // 1..16, the 1-based position in the 64-byte table
	Locked   bool   `json:"locked"`   // true for the essential left/right clicks
	LockedTo string `json:"lockedTo"` // function label for a locked button
}

// PhysicalButtons returns the capture-derived mapping in slot order.
func PhysicalButtons() []PhysicalButton {
	out := make([]PhysicalButton, 0, NumEntries)
	for i, number := range targetPhysicalBySlot {
		pb := PhysicalButton{Number: number, Slot: i + 1}
		if entry, ok := LockedButtonAction(number); ok {
			pb.Locked = true
			pb.LockedTo = CodeLabel(entry)
		}
		out = append(out, pb)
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
