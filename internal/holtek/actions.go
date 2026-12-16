package holtek

// ActionGroup is a labelled group of assignments shown by the UI.
type ActionGroup struct {
	ID    string   `json:"id"`
	Label string   `json:"label"`
	Items []Action `json:"items"`
}

// Action is one button function known from the reference function table.
// "Kind" tells the UI whether the code is fixed, built from a keyboard
// combination, or built from rapid-fire parameters.
type Action struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Code     Entry  `json:"code"`
	Kind     string `json:"kind"`
	Evidence string `json:"evidence"`
}

const (
	ActionKindFixed     = "fixed"
	ActionKindKeyboard  = "keyboard"
	ActionKindRapidFire = "rapidfire"
	ActionKindDisabled  = "disabled"
)

const (
	evidenceReference   = "reference function table; not verified on the target"
	evidenceTested      = "reference hardware report (basic click/shortcut); not verified on this target"
	evidenceTargetLabel = "captured action label from the official SM809 Wired driver (2026-12-15)"
	evidenceTargetTable = "encoding observed in the target's captured button tables (2026-12-15); effect not exercised"
)

// targetVerifiedCodes records assignments whose label/effect was linked to a
// concrete USB capture of the SM809 Wired. The per-button captures are in
// ./usbpcap and the frame references are in docs/usb-protocol/captures.md.
var targetVerifiedCodes = map[Entry]string{
	LeftClick:                evidenceTargetTable,
	RightClick:               evidenceTargetTable,
	MiddleClick:              evidenceTargetLabel,
	Forward:                  evidenceTargetLabel,
	Back:                     evidenceTargetLabel,
	{0x00, 0x08, 0x07, 0x00}: evidenceTargetLabel, // Win+D ("show desktop")
	{0x00, 0x01, 0x06, 0x00}: evidenceTargetLabel, // Ctrl+C ("copy")
	{0x00, 0x01, 0x19, 0x00}: evidenceTargetLabel, // Ctrl+V ("paste")
	{0x00, 0x01, 0x04, 0x00}: evidenceTargetLabel, // Ctrl+A ("select all")
	{0x03, 0x00, 0x94, 0x01}: evidenceTargetLabel, // My Computer / file manager
	{0x03, 0x00, 0x8a, 0x01}: evidenceTargetLabel, // e-mail
	{0x03, 0x00, 0xe2, 0x00}: evidenceTargetLabel, // mute
	{0x03, 0x00, 0x23, 0x02}: evidenceTargetLabel, // browser home
	{0x03, 0x00, 0x21, 0x02}: evidenceTargetLabel, // browser search
	{0x03, 0x00, 0x24, 0x02}: evidenceTargetLabel, // browser back
	{0x03, 0x00, 0x25, 0x02}: evidenceTargetLabel, // browser forward
	{0x03, 0x00, 0x26, 0x02}: evidenceTargetLabel, // browser stop
	{0x03, 0x00, 0x27, 0x02}: evidenceTargetLabel, // browser refresh
	{0x03, 0x00, 0x2a, 0x02}: evidenceTargetLabel, // browser favourites
	{0x07, 0x00, 0x01, 0x00}: evidenceTargetLabel, // DPI +
	{0x07, 0x00, 0x02, 0x00}: evidenceTargetLabel, // DPI -
	{0x00, 0x00, 0x1f, 0x00}: evidenceTargetTable, // "Button 2" default (keyboard usage 2)
	{0x00, 0x00, 0x20, 0x00}: evidenceTargetTable, // "Button 3" default (keyboard usage 3)
	{0x00, 0x00, 0x22, 0x00}: evidenceTargetTable, // "Button 5" default (keyboard usage 5)
	{0x00, 0x00, 0x23, 0x00}: evidenceTargetTable, // "Button 6" default (keyboard usage 6)
	{0x00, 0x00, 0x24, 0x00}: evidenceTargetTable, // "Button 7" default (keyboard usage 7)
	{0x00, 0x00, 0x25, 0x00}: evidenceTargetTable, // "Button 8" default (keyboard usage 8)
	{0x0a, 0xf0, 0x02, 0x00}: evidenceTargetLabel, // "Fire Click" default rapid-fire form
}

// ActionGroups returns the selectable assignments. Unknown codes are
// intentionally not offered as new assignments; the UI preserves them when
// they already exist in a profile. The labels for the factory defaults use
// the names shown by the official SM809 Wired driver.
func ActionGroups() []ActionGroup {
	item := func(id, label string, code Entry, kind, evidence string) Action {
		if verified, ok := targetVerifiedCodes[code]; ok {
			evidence = verified
		}
		return Action{ID: id, Label: label, Code: code, Kind: kind, Evidence: evidence}
	}
	return []ActionGroup{
		{
			ID: "mouse", Label: "Mouse click",
			Items: []Action{
				item("left-click", "Left Click", LeftClick, ActionKindFixed, evidenceTested),
				item("right-click", "Right Click", RightClick, ActionKindFixed, evidenceTested),
				item("middle-click", "Middle Button", MiddleClick, ActionKindFixed, evidenceTested),
				item("forward", "Forward", Forward, ActionKindFixed, evidenceTested),
				item("back", "Backward", Back, ActionKindFixed, evidenceTested),
				item("button-2", "Button 2", Button2Key, ActionKindFixed, evidenceTargetTable),
				item("button-3", "Button 3", Button3Key, ActionKindFixed, evidenceTargetTable),
				item("button-5", "Button 5", Button5Key, ActionKindFixed, evidenceTargetTable),
				item("button-6", "Button 6", Button6Key, ActionKindFixed, evidenceTargetTable),
				item("button-7", "Button 7", Button7Key, ActionKindFixed, evidenceTargetTable),
				item("button-8", "Button 8", Button8Key, ActionKindFixed, evidenceTargetTable),
			},
		},
		{
			ID: "keyboard", Label: "Keyboard",
			Items: []Action{
				item("key-combination", "Key or key combination…", Entry{0x00, 0x00, 0x00, 0x00}, ActionKindKeyboard, evidenceReference),
				item("copy", "Copy (Ctrl+C)", Entry{0x00, 0x01, 0x06, 0x00}, ActionKindFixed, evidenceTested),
				item("paste", "Paste (Ctrl+V)", Entry{0x00, 0x01, 0x19, 0x00}, ActionKindFixed, evidenceTested),
				item("cut", "Cut (Ctrl+X)", Entry{0x00, 0x01, 0x1b, 0x00}, ActionKindFixed, evidenceReference),
				item("select-all", "Select all (Ctrl+A)", Entry{0x00, 0x01, 0x04, 0x00}, ActionKindFixed, evidenceReference),
				item("new", "New (Ctrl+N)", Entry{0x00, 0x01, 0x11, 0x00}, ActionKindFixed, evidenceReference),
				item("open", "Open (Ctrl+O)", Entry{0x00, 0x01, 0x12, 0x00}, ActionKindFixed, evidenceReference),
				item("save", "Save (Ctrl+S)", Entry{0x00, 0x01, 0x16, 0x00}, ActionKindFixed, evidenceReference),
				item("print", "Print (Ctrl+P)", Entry{0x00, 0x01, 0x13, 0x00}, ActionKindFixed, evidenceReference),
				item("find", "Find (Ctrl+F)", Entry{0x00, 0x01, 0x09, 0x00}, ActionKindFixed, evidenceReference),
				item("undo", "Undo (Ctrl+Z)", Entry{0x00, 0x01, 0x1d, 0x00}, ActionKindFixed, evidenceReference),
				item("redo", "Redo (Ctrl+Y)", Entry{0x00, 0x01, 0x1c, 0x00}, ActionKindFixed, evidenceReference),
				item("alt-tab", "Switch window (Alt+Tab)", Entry{0x00, 0x04, 0x2b, 0x00}, ActionKindFixed, evidenceReference),
				item("alt-f4", "Close window (Alt+F4)", Entry{0x00, 0x04, 0x3d, 0x00}, ActionKindFixed, evidenceReference),
				item("show-desktop", "Show Desktop", ShowDesktop, ActionKindFixed, evidenceReference),
				item("run", "Run (Win+R)", Entry{0x00, 0x08, 0x15, 0x00}, ActionKindFixed, evidenceReference),
				item("lock", "Lock computer (Win+L)", Entry{0x00, 0x08, 0x0f, 0x00}, ActionKindFixed, evidenceReference),
			},
		},
		{
			ID: "media", Label: "Media",
			Items: []Action{
				item("media-player", "Open media player", Entry{0x03, 0x00, 0x83, 0x01}, ActionKindFixed, evidenceReference),
				item("previous-track", "Previous track", Entry{0x03, 0x00, 0xb6, 0x00}, ActionKindFixed, evidenceReference),
				item("next-track", "Next track", Entry{0x03, 0x00, 0xb5, 0x00}, ActionKindFixed, evidenceReference),
				item("stop", "Stop media", Entry{0x03, 0x00, 0xb7, 0x00}, ActionKindFixed, evidenceReference),
				item("play-pause", "Play / pause", Entry{0x03, 0x00, 0xcd, 0x00}, ActionKindFixed, evidenceReference),
				item("mute", "Mute", Entry{0x03, 0x00, 0xe2, 0x00}, ActionKindFixed, evidenceReference),
				item("volume-up", "Volume +", Entry{0x03, 0x00, 0xe9, 0x00}, ActionKindFixed, evidenceReference),
				item("volume-down", "Volume −", Entry{0x03, 0x00, 0xea, 0x00}, ActionKindFixed, evidenceReference),
				item("mail", "Open e-mail", Entry{0x03, 0x00, 0x8a, 0x01}, ActionKindFixed, evidenceReference),
				item("calculator", "Open calculator", Entry{0x03, 0x00, 0x92, 0x01}, ActionKindFixed, evidenceReference),
				item("this-pc", "My Computer", MyComputer, ActionKindFixed, evidenceReference),
				item("browser-home", "Browser: home", Entry{0x03, 0x00, 0x23, 0x02}, ActionKindFixed, evidenceReference),
				item("browser-search", "Browser: search", Entry{0x03, 0x00, 0x21, 0x02}, ActionKindFixed, evidenceReference),
				item("browser-back", "Browser: back", Entry{0x03, 0x00, 0x24, 0x02}, ActionKindFixed, evidenceReference),
				item("browser-forward", "Browser: forward", Entry{0x03, 0x00, 0x25, 0x02}, ActionKindFixed, evidenceReference),
				item("browser-stop", "Browser: stop", Entry{0x03, 0x00, 0x26, 0x02}, ActionKindFixed, evidenceReference),
				item("browser-refresh", "Browser: refresh", Entry{0x03, 0x00, 0x27, 0x02}, ActionKindFixed, evidenceReference),
				item("browser-favorites", "Browser: favorites", Entry{0x03, 0x00, 0x2a, 0x02}, ActionKindFixed, evidenceReference),
			},
		},
		{
			ID: "scroll", Label: "Scroll",
			Items: []Action{
				item("scroll-up", "Scroll up", ScrollUp, ActionKindFixed, evidenceReference),
				item("scroll-down", "Scroll down", ScrollDown, ActionKindFixed, evidenceReference),
				item("scroll-variant-3", "Scroll variant 3 (unconfirmed)", Entry{0x04, 0x00, 0x03, 0x00}, ActionKindFixed, evidenceReference),
				item("scroll-variant-4", "Scroll variant 4 (unconfirmed)", Entry{0x04, 0x00, 0x04, 0x00}, ActionKindFixed, evidenceReference),
			},
		},
		{
			ID: "performance", Label: "Mouse controls",
			Items: []Action{
				item("dpi-cycle", "DPI cycle", DPICycle, ActionKindFixed, evidenceReference),
				item("dpi-up", "DPI +", DPIPlus, ActionKindFixed, evidenceReference),
				item("dpi-down", "DPI −", DPIMinus, ActionKindFixed, evidenceReference),
				item("polling-cycle", "Polling-rate cycle", PollingCycle, ActionKindFixed, evidenceReference),
				item("polling-up", "Polling-rate +", Entry{0x05, 0x00, 0x01, 0x00}, ActionKindFixed, evidenceReference),
				item("polling-down", "Polling-rate −", Entry{0x05, 0x00, 0x02, 0x00}, ActionKindFixed, evidenceReference),
				item("lighting-cycle", "Lighting-mode cycle", LightingMode, ActionKindFixed, evidenceReference),
			},
		},
		{
			ID: "rapidfire", Label: "Rapid fire",
			Items: []Action{
				item("rapid-fire-custom", "Rapid fire (custom)…", Entry{0x0a, 0xf0, 0x05, 0x00}, ActionKindRapidFire, evidenceReference),
				item("fire-click", "Fire Click", FireClick, ActionKindFixed, evidenceTargetLabel),
				item("double-click", "Double click preset", Entry{0x0a, 0xf0, 0x32, 0x02}, ActionKindFixed, evidenceReference),
				item("triple-click", "Triple click preset", Entry{0x0a, 0xf0, 0x32, 0x03}, ActionKindFixed, evidenceReference),
			},
		},
		{
			ID: "disabled", Label: "Disabled",
			Items: []Action{
				item("disabled", "Disable this button", Disabled, ActionKindDisabled, evidenceReference),
			},
		},
	}
}

// CodeLabel is a conservative label used in logs and diagnostics. Unknown
// codes are shown as hex instead of being guessed at.
func CodeLabel(e Entry) string {
	for _, group := range ActionGroups() {
		for _, action := range group.Items {
			if action.Kind == ActionKindKeyboard || action.Kind == ActionKindRapidFire {
				continue
			}
			if action.Code == e {
				return action.Label
			}
		}
	}
	switch {
	case e == Disabled:
		return "Disabled"
	case e[0] == 0x00 && e[1] != 0x00 && e[3] == 0x00:
		return "Keyboard shortcut"
	case e[0] == 0x0a && e[1] == 0xf0:
		return "Rapid fire"
	default:
		return "Unknown function (" + hexEntry(e) + ")"
	}
}

func hexEntry(e Entry) string {
	const hex = "0123456789abcdef"
	out := make([]byte, 0, 8)
	for _, b := range e {
		out = append(out, hex[b>>4], hex[b&0x0f])
	}
	return string(out)
}
