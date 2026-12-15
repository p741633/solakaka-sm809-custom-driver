package holtek

import "testing"

func TestUnknownEntryIsPreserved(t *testing.T) {
	unknown := Entry{0x0c, 0x00, 0x00, 0x00}
	table := DefaultButtonTable()
	table[7] = unknown
	b, err := TableFromBytes(table.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if b[7] != unknown {
		t.Fatalf("unknown entry = %x, want the preserved 0x0c entry", b[7])
	}
	if got := CodeLabel(unknown); got != "Unknown function (0c000000)" {
		t.Fatalf("CodeLabel = %q", got)
	}
}

func TestProtectedButtonsAreEnforced(t *testing.T) {
	table := DefaultButtonTable()
	leftSlot, _ := SlotForPhysicalButton(ProtectedLeftButton)
	rightSlot, _ := SlotForPhysicalButton(ProtectedRightButton)

	changedLeft := table
	changedLeft[leftSlot-1] = Forward
	if err := ValidateForWrite(changedLeft); err == nil {
		t.Fatal("a changed Button 12 (Left Click) was accepted")
	}
	changedRight := table
	changedRight[rightSlot-1] = Back
	if err := ValidateForWrite(changedRight); err == nil {
		t.Fatal("a changed Button 13 (Right Click) was accepted")
	}
	if err := ValidateProtectedButtons(table); err != nil {
		t.Fatalf("factory defaults must satisfy the protected-button guard: %v", err)
	}
	// Other buttons remain configurable.
	edited := table
	edited[4] = Forward
	if err := ValidateForWrite(edited); err != nil {
		t.Fatalf("editing a configurable button was rejected: %v", err)
	}
	// Remove all clicks entirely.
	empty := Table{}
	if err := ValidateForWrite(empty); err == nil {
		t.Fatal("empty table was accepted")
	}
}

func TestFactoryDefaultMapping(t *testing.T) {
	// Expected factory function for every physical button, from the task's
	// verified SM809 mapping and the capture-19 reset table.
	want := map[int]Entry{
		1:  ShowDesktop,
		2:  Button2Key,
		3:  Button3Key,
		4:  Forward,
		5:  Button5Key,
		6:  Button6Key,
		7:  Button7Key,
		8:  Button8Key,
		9:  Back,
		10: FireClick,
		11: MyComputer,
		12: LeftClick,
		13: RightClick,
		14: MiddleClick,
		15: DPIPlus,
		16: DPIMinus,
	}
	table := DefaultButtonTable()
	for number, entry := range want {
		slot, err := SlotForPhysicalButton(number)
		if err != nil {
			t.Fatal(err)
		}
		if table[slot-1] != entry {
			t.Errorf("physical button %d (slot %d) = %x, want %x", number, slot, table[slot-1], entry)
		}
	}
	if got := CodeLabel(table[0]); got != "Left Click" {
		t.Errorf("CodeLabel(left click) = %q", got)
	}
	locked := 0
	for _, pb := range PhysicalButtons() {
		if pb.Locked {
			locked++
			if pb.Number != ProtectedLeftButton && pb.Number != ProtectedRightButton {
				t.Errorf("unexpected locked button %d", pb.Number)
			}
		}
	}
	if locked != 2 {
		t.Fatalf("locked physical buttons = %d, want 2", locked)
	}
}

func TestActionCatalogHasNoUnsafeNewAssignments(t *testing.T) {
	seen := map[string]bool{}
	for _, group := range ActionGroups() {
		if group.ID == "" || group.Label == "" {
			t.Fatal("action group is missing id/label")
		}
		for _, action := range group.Items {
			if action.ID == "" || action.Label == "" {
				t.Fatalf("action in %s is missing id/label", group.ID)
			}
			if seen[action.ID] {
				t.Fatalf("duplicate action id %q", action.ID)
			}
			seen[action.ID] = true
			if action.Kind == ActionKindRapidFire && action.ID != "rapid-fire-custom" {
				t.Fatalf("unexpected rapidfire action %q", action.ID)
			}
			if action.Kind == ActionKindKeyboard && action.ID != "key-combination" {
				t.Fatalf("unexpected keyboard action %q", action.ID)
			}
		}
	}
}

func TestDiffSlots(t *testing.T) {
	a, _ := ReferenceDefaultLayer(1)
	b := a
	b[0] = Disabled
	b[5] = Disabled
	if got := DiffSlots(a, b); len(got) != 2 || got[0] != 1 || got[1] != 6 {
		t.Fatalf("DiffSlots = %v, want [1 6]", got)
	}
	if got := DiffSlots(a, a); len(got) != 0 {
		t.Fatalf("identical tables diff = %v", got)
	}
}

func TestForwardBackTargetSemanticsPreserveReferenceBytes(t *testing.T) {
	if Forward != (Entry{0x01, 0x00, 0xf4, 0x00}) {
		t.Fatalf("Forward = %x, want the target-captured 01 00 f4", Forward)
	}
	if Back != (Entry{0x01, 0x00, 0xf3, 0x00}) {
		t.Fatalf("Back = %x, want the target-captured 01 00 f3", Back)
	}
	table := DefaultButtonTable()
	forwardSlot, _ := SlotForPhysicalButton(4)
	backSlot, _ := SlotForPhysicalButton(9)
	if table[forwardSlot-1] != Forward || table[backSlot-1] != Back {
		t.Fatalf("default forward/back = %x/%x, want f4/f3", table[forwardSlot-1], table[backSlot-1])
	}
}

func TestPhysicalButtonMapping(t *testing.T) {
	buttons := PhysicalButtons()
	if len(buttons) != NumEntries {
		t.Fatalf("PhysicalButtons length = %d", len(buttons))
	}
	seenNumbers := map[int]bool{}
	seenSlots := map[int]bool{}
	for _, b := range buttons {
		if b.Number < 1 || b.Number > NumEntries || b.Slot < 1 || b.Slot > NumEntries {
			t.Fatalf("invalid mapping entry %+v", b)
		}
		if seenNumbers[b.Number] || seenSlots[b.Slot] {
			t.Fatalf("duplicate mapping entry %+v", b)
		}
		seenNumbers[b.Number] = true
		seenSlots[b.Slot] = true
	}
	want := map[int]int{1: 6, 2: 7, 3: 8, 4: 9, 5: 10, 6: 11, 7: 13, 8: 14, 9: 12, 10: 15, 11: 16, 12: 1, 13: 2, 14: 3, 15: 4, 16: 5}
	for number, slot := range want {
		got, err := SlotForPhysicalButton(number)
		if err != nil {
			t.Fatal(err)
		}
		if got != slot {
			t.Errorf("button %d -> slot %d, want %d", number, got, slot)
		}
		back, err := PhysicalButtonForSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		if back != number {
			t.Errorf("slot %d -> button %d, want %d", slot, back, number)
		}
	}
	if _, err := SlotForPhysicalButton(0); err == nil {
		t.Fatal("button 0 was accepted")
	}
	if _, err := PhysicalButtonForSlot(17); err == nil {
		t.Fatal("slot 17 was accepted")
	}
}
