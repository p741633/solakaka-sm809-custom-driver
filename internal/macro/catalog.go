package macro

// Linux input-event key/button codes used by the software macro catalog.
// These are ABI constants from include/uapi/linux/input-event-codes.h, not
// device-specific values.
const (
	EvSyn = 0x00
	EvKey = 0x01
	EvRel = 0x02

	RelWheel = 0x08

	BtnLeft    = 0x110
	BtnRight   = 0x111
	BtnMiddle  = 0x112
	BtnSide    = 0x113
	BtnExtra   = 0x114
	BtnForward = 0x115
	BtnBack    = 0x116
	BtnTask    = 0x117
)

// KeyItem is one selectable Linux key/button code.
type KeyItem struct {
	Code  uint16 `json:"code"`
	Label string `json:"label"`
}

// KeyGroup is a labelled group of selectable codes.
type KeyGroup struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Items []KeyItem `json:"items"`
}

func key(code uint16, label string) KeyItem { return KeyItem{Code: code, Label: label} }

// KeyCatalog returns the host-side macro key and mouse-button catalog. The
// codes are Linux evdev codes, not HID usages and not the mouse's 4-byte
// button-table assignments.
func KeyCatalog() []KeyGroup {
	letters := []KeyItem{
		key(30, "A"), key(48, "B"), key(46, "C"), key(32, "D"), key(18, "E"),
		key(33, "F"), key(34, "G"), key(35, "H"), key(23, "I"), key(36, "J"),
		key(37, "K"), key(38, "L"), key(50, "M"), key(49, "N"), key(24, "O"),
		key(25, "P"), key(16, "Q"), key(19, "R"), key(31, "S"), key(20, "T"),
		key(22, "U"), key(47, "V"), key(17, "W"), key(45, "X"), key(21, "Y"),
		key(44, "Z"),
	}
	digits := []KeyItem{
		key(2, "1"), key(3, "2"), key(4, "3"), key(5, "4"), key(6, "5"),
		key(7, "6"), key(8, "7"), key(9, "8"), key(10, "9"), key(11, "0"),
	}
	modifiers := []KeyItem{
		key(29, "Left Ctrl"), key(42, "Left Shift"), key(56, "Left Alt"), key(125, "Left Meta"),
		key(97, "Right Ctrl"), key(54, "Right Shift"), key(100, "Right Alt"), key(126, "Right Meta"),
	}
	nav := []KeyItem{
		key(1, "Esc"), key(14, "Backspace"), key(15, "Tab"), key(28, "Enter"), key(57, "Space"),
		key(58, "Caps Lock"), key(99, "Print Screen"), key(70, "Scroll Lock"), key(119, "Pause"),
		key(110, "Insert"), key(102, "Home"), key(104, "Page Up"), key(111, "Delete"),
		key(107, "End"), key(109, "Page Down"), key(103, "Up"), key(105, "Left"),
		key(108, "Down"), key(106, "Right"), key(127, "Menu"), key(139, "Menu"),
	}
	symbols := []KeyItem{
		key(12, "-"), key(13, "="), key(26, "["), key(27, "]"), key(43, "\\"),
		key(39, ";"), key(40, "'"), key(41, "`"), key(51, ","), key(52, "."), key(53, "/"),
	}
	function := []KeyItem{
		key(59, "F1"), key(60, "F2"), key(61, "F3"), key(62, "F4"), key(63, "F5"), key(64, "F6"),
		key(65, "F7"), key(66, "F8"), key(67, "F9"), key(68, "F10"), key(87, "F11"), key(88, "F12"),
		key(183, "F13"), key(184, "F14"), key(185, "F15"), key(186, "F16"), key(187, "F17"),
		key(188, "F18"), key(189, "F19"), key(190, "F20"), key(191, "F21"), key(192, "F22"),
		key(193, "F23"), key(194, "F24"),
	}
	numpad := []KeyItem{
		key(69, "Num Lock"), key(98, "Num /"), key(55, "Num *"), key(74, "Num -"),
		key(78, "Num +"), key(96, "Num Enter"), key(82, "Num 0"), key(79, "Num 1"),
		key(80, "Num 2"), key(81, "Num 3"), key(75, "Num 4"), key(76, "Num 5"),
		key(77, "Num 6"), key(71, "Num 7"), key(72, "Num 8"), key(73, "Num 9"),
		key(83, "Num ."),
	}
	multimedia := []KeyItem{
		key(113, "Mute"), key(114, "Volume -"), key(115, "Volume +"),
		key(163, "Previous track"), key(164, "Play / pause"), key(165, "Next track"),
		key(166, "Stop"), key(226, "Media player"),
	}
	mouse := []KeyItem{
		key(BtnLeft, "Left button"), key(BtnRight, "Right button"), key(BtnMiddle, "Middle button"),
		key(BtnSide, "Side button 1"), key(BtnExtra, "Side button 2"),
		key(BtnForward, "Forward button"), key(BtnBack, "Back button"), key(BtnTask, "Task button"),
	}
	return []KeyGroup{
		{ID: "letters", Label: "Letters", Items: letters},
		{ID: "digits", Label: "Digits", Items: digits},
		{ID: "modifiers", Label: "Modifiers", Items: modifiers},
		{ID: "navigation", Label: "Navigation & editing", Items: nav},
		{ID: "symbols", Label: "Symbols", Items: symbols},
		{ID: "function", Label: "Function keys", Items: function},
		{ID: "numpad", Label: "Numpad", Items: numpad},
		{ID: "multimedia", Label: "Multimedia keys", Items: multimedia},
		{ID: "mouse", Label: "Mouse buttons", Items: mouse},
	}
}

// KeyLabel returns the catalog label for a code, or "key/button N" when it is
// not in the catalog. It never guesses at a HID usage meaning.
func KeyLabel(code uint16) string {
	for _, g := range KeyCatalog() {
		for _, it := range g.Items {
			if it.Code == code {
				return it.Label
			}
		}
	}
	if code >= BtnLeft && code <= BtnTask {
		return "Mouse button " + itoa(int(code-BtnLeft+1))
	}
	return "key/button " + itoa(int(code))
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	if v < 0 {
		return "-" + itoa(-v)
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
