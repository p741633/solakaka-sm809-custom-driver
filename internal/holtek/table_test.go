package holtek

import "testing"

func TestUnknownEntryIsPreserved(t *testing.T) {
	layer2, err := ReferenceDefaultLayer(2)
	if err != nil {
		t.Fatal(err)
	}
	if layer2[0] != (Entry{0x0c, 0x00, 0x00, 0x00}) {
		t.Fatalf("layer 2 entry 1 = %x, want preserved 0x0c entry", layer2[0])
	}
	if got := CodeLabel(layer2[0]); got != "Unknown function (0c000000)" {
		t.Fatalf("CodeLabel = %q", got)
	}
}

func TestSafetyRequiresPrimaryClick(t *testing.T) {
	table, _ := ReferenceDefaultLayer(1)
	// Remove the left click but keep another click: allowed by the reference's
	// broader rule; this port still requires a primary click.
	table[0] = Disabled
	if err := ValidateForWrite(table); err != nil {
		t.Fatalf("right/middle clicks should satisfy the primary-click guard: %v", err)
	}
	// Remove all primary clicks, leaving only forward/back.
	table[1] = Forward
	table[2] = Back
	if err := ValidateForWrite(table); err == nil {
		t.Fatal("table with no primary click was accepted")
	}
	// Remove all clicks entirely.
	empty := Table{}
	if err := ValidateForWrite(empty); err == nil {
		t.Fatal("empty table was accepted")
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
	layer, err := ReferenceDefaultLayer(1)
	if err != nil {
		t.Fatal(err)
	}
	// The Argus reference default bytes are preserved even though the target
	// capture labels assign f4 to forward and f3 to back.
	if layer[3] != (Entry{0x01, 0x00, 0xf4, 0x00}) || layer[4] != (Entry{0x01, 0x00, 0xf3, 0x00}) {
		t.Fatalf("reference default slots 4/5 = %x/%x, want f4/f3", layer[3], layer[4])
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
