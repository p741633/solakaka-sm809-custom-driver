package app

// Capability is one row of the user-visible feature matrix. Protocol,
// implementation and hardware verification are deliberately separate. In
// particular, an OS-level KDE setting is not mouse firmware and is never
// marked hardware verified.
type Capability struct {
	Feature            string `json:"feature"`
	GUI                bool   `json:"gui"`
	ProtocolIdentified bool   `json:"protocolIdentified"`
	Implemented        bool   `json:"implemented"`
	HardwareVerified   bool   `json:"hardwareVerified"`
	Status             string `json:"status"`
	Note               string `json:"note"`
}

const (
	CapHardwareVerified       = "Implemented and hardware verified"
	CapImplementedNotVerified = "Implemented but not hardware verified"
	CapBackendProtocolUnknown = "Backend implemented, protocol unverified"
	CapEvidenceOnly           = "Capture evidence only; write not implemented"
	CapHostSettingUnavailable = "Host-level setting; not implemented in this application"
	CapUIOnly                 = "UI only"
	CapUnsupported            = "Unsupported by hardware"
	CapUnknown                = "Unknown / Requires investigation"
)

// Capabilities is the honest feature matrix for this build. It is compiled
// from the official-driver captures (./usbpcap, 2026-12-15), the attached
// target's read-only measurements, the Argus reference analysis and the
// automated test results, not from a product page or a mock test.
func Capabilities() []Capability {
	return []Capability{
		{
			Feature:            "Device detection",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   true,
			Status:             CapHardwareVerified,
			Note:               "04d9:a09f enumeration, three-interface layout, endpoints and the interface 0/1 HID report descriptors were read from the attached target. Interface 2 has no kernel HID driver, so its descriptor content requires a USBFS control transfer.",
		},
		{
			Feature:            "Interface compatibility gate",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   true,
			Status:             CapHardwareVerified,
			Note:               "The gate checks the interface layout and the exact 28-byte interface-2 report descriptor through USBFS before enabling a write. The target's descriptor was read and matched byte-for-byte (docs/usb-protocol/README.md).",
		},
		{
			Feature:            "Firmware cipher key / read handshake",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   true,
			Status:             CapHardwareVerified,
			Note:               "The SM809 Wired captures use key FB1570, not the Argus reference key FB1313; every 15-packet sequence decrypts with a valid checksum. The 0x83/GET_REPORT read handshake, key identification and 0x03 token echo are implemented. The read-only probe was performed on the attached target on 2026-12-15 and confirmed FB1570; the live token differed from the earlier capture in one byte, so the code always uses the live token.",
		},
		{
			Feature:            "Physical button-to-slot mapping",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Per-button captures map the vendor driver's physical buttons to the 16 table slots: slots 1-5 are buttons 12-16, slots 6-11 are buttons 1-6, slot 12 is button 9, slots 13-14 are buttons 7-8, slots 15-16 are buttons 10-11. The UI shows the physical button number; the protocol slot is internal.",
		},
		{
			Feature:            "Button mapping",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "64-byte table, 0x12 header, two 32-byte output reports and 0x08 commit, with the target key and the observed 0x83/0x03 handshake. The vendor driver writes four 0x12 blocks; this application writes only the active block (block 1) so the other three are not overwritten. No table read-back command is known, so a write result is reported as transfer complete but unverified. Forward/back codes and many button actions were verified from the target captures.",
		},
		{
			Feature:            "DPI",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "The 0x11 table carries eight one-byte DPI codes. The vendor encoder maps DPI/100 through a 120-entry lookup table and halves the index above 12000. The lookup table was recovered from the installed official application (Data.ini key FB1570, Sensor=3311) and matches the captured default table 0b 12 1b 26 39 4c 8f 88, capture 18's 3200->3300 change (0x26->0x27) and captures 59-62 (24000->0x8f, 16000->0x5f, 12000->0x8f, 1600->0x12). The official driver's high-DPI transactions contain no additional command, so the app supports 100-24000 DPI and permits range crossings. 8,000 DPI was not directly captured; the vendor table assigns it 0x5f, the byte captured for 16,000. No capture contains 32,000 DPI, and the vendor table plus its halving path covers at most 24,000, so higher values are rejected. The vendor's 0x07 high-range mask is absent from every capture and is not sent. The app writes 0x0b active stage, 0x10 index 1 stage colours, 0x11 table and 0x08 commit. Minimal-write acceptance is not hardware verified.",
		},
		{
			Feature:            "DPI stages",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "The 0x11 header data[0] is the stage count (3 or 8 in captures; the vendor profile field is DPI count) and 0x0b selects the active stage 1-based. Captures 26-32 change only 0x0b (03..08, then 04). Values 01..08 are editable in the app; DPI colours use the 0x10 index 1 block. Per-stage enable flags seen in the vendor profile are not sent by the sensor-3311 encoder and are not exposed.",
		},
		{
			Feature:            "DPI switching (firmware button action)",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "DPI + (07 00 01 00) and DPI - (07 00 02 00) were directly observed in target button captures. This only invokes the firmware's own switching; the host does not set DPI values.",
		},
		{
			Feature:            "Lighting On/Off",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "0x0d mode 0 is Off (capture 37 sends 00 00 00). Modes 0-11 and their names come from the vendor UI; all twelve were captured in 33-58 and YO-YO/Marbles were exercised again in 65-75. The app sends 0x0c fixed colour, 0x0d mode/parameters and 0x08 commit. The vendor writes the full configuration on each action; this app sends only the lighting subset, so minimal-write acceptance needs hardware confirmation.",
		},
		{
			Feature:            "RGB",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "0x0c carries the fixed lighting colour R,G,B: captures 47-49 change ff0000 -> 00ff00 -> 0000ff while 0x0d keeps the same mode/parameters. The 0x10 index 1 block is the eight DPI-stage colours (it changed with capture 21's profile switch and matches the vendor profile data). The 0x10 index 0 block is the eight-colour cycle palette, constant in every capture; it is not exposed for editing and is not rewritten by the lighting write.",
		},
		{
			Feature:            "Lighting effects",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "0x0d data[1..2] are mode-dependent (vendor encoder): brightness 0-255, pulsation 0-4, length 0-4 and loop/fixed colour. Captures 33-58 cover all twelve modes; captures 65-75 independently establish that YO-YO (mode 9) and Marbles (mode 10) transmit the speed/pulsation field, not the length field: YO-YO sends its inverted value in the high nibble plus colour mode in the low nibble, Marbles sends the inverted value in data[2]. Capture 65 (Wave with speed 3 -> YO-YO 09 ff 12) and captures 66/68 (slow/fast) confirm the field. The UI now shows Speed for modes 9/10 and no Length control.",
		},
		{
			Feature:            "Polling Rate",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Captures 22-25 give the complete mapping for the four vendor options: 0x01 argument 08=125 Hz, 04=250 Hz, 02=500 Hz, 01=1000 Hz. The app writes 0x01 and 0x08 commit. Higher rates (2000/4000/8000) are not in the captures or vendor UI and are not exposed. Interface 0's bInterval is descriptor timing, not the configurable reporting rate.",
		},
		{
			Feature:            "Mouse Speed",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Implemented as a KDE Plasma Wayland OS setting through KWin's org.kde.KWin.InputDevice pointerAcceleration property (the same API as Plasma's Mouse KCM). Read-back was verified in this session. Captures 76-77 change the vendor Move Speed from 6 to 1 and 1 to 11 and send the unchanged full configuration transaction, so this is a host pointer setting, not a mouse firmware value. It is not sensor DPI and no cursor-movement measurement was made.",
		},
		{
			Feature:            "Scroll Speed",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Implemented as a KDE/KWin per-device scrollFactor OS setting using Plasma's preset values. Captures 81-82 and 84-85 change the vendor scroll speed and send the unchanged full configuration transaction, so this is a host setting, not a mouse firmware command and not stored on the mouse.",
		},
		{
			Feature:            "Double Click Speed",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Implemented as the global KDE desktop DoubleClickInterval (kdeglobals, 100-2000 ms) with the org.kde.KGlobalSettings notify signal. Captures 87-89 change the vendor double-click speed with no USB configuration payload change. It is an OS setting, not firmware debounce.",
		},
		{
			Feature:            "Debounce / Key Response",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapUnknown,
			Note:               "No debounce or key-response value command is identified. Captures 90-92 change the vendor Key Response from 4 ms to 100 ms and from 100 ms to 1 ms, but every feature report and OUT block remains byte-identical to capture 76; no 1-100 ms value appears on the USB configuration channel. Per-button rapid-fire interval/count exists in the button table and is not a global debounce setting.",
		},
		{
			Feature:            "Enhance pointer precision",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Implemented as the KDE/KWin pointer-acceleration profile toggle (adaptive versus flat). Captures 78 toggle the vendor's Enhance pointer precision option and send the unchanged full configuration transaction, so it is a host pointer setting and not a mouse firmware value.",
		},
		{
			Feature:            "Scroll one page",
			GUI:                false,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapHostSettingUnavailable,
			Note:               "The vendor utility's Scroll one page option is covered by captures 83-86; none changes a USB feature report or OUT block. KDE/KWin exposes scrollFactor but no per-device page-scroll toggle, so this host setting is not implemented. It is not a firmware command in the captured protocol.",
		},
		{
			Feature:            "Distance / Lift-off",
			GUI:                false,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapUnknown,
			Note:               "No capture changes the vendor Distance setting. The vendor application's separate 0x04 routine is gated by Distance and no 0x04 command appears in captures 00-93, so no lift-off value or command is implemented.",
		},
		{
			Feature:            "32,000 DPI",
			GUI:                false,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapUnknown,
			Note:               "No capture contains 32,000 DPI, and the vendor sensor-3311 encoder table with its above-12,000 halving path covers at most 24,000 DPI. The application rejects values above 24,000 instead of extending the formula without evidence.",
		},
		{
			Feature:            "Profile Switching",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Software profiles are stored locally and switching them writes nothing to the mouse. Captures 19-21 (reset/create/switch profile) and 63-64 (profile 1->2->3) show the official application rewriting the whole configuration; the 0x02 profile/index argument stays 0x01 in every capture, so no distinct onboard-profile selector was established. Captures 63/64 change only the active DPI stage (0x0b 06/08). Onboard profile switching is not exposed; sending a profile's settings to the mouse remains an explicit per-feature action.",
		},
		{
			Feature:            "Feature report read (diagnostic)",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   true,
			Status:             CapHardwareVerified,
			Note:               "A read-only GET_REPORT diagnostic and the observed 0x83/GET_REPORT handshake probe are implemented and physically performed. The handshake identifies the cipher key and token; the legacy GET_REPORT without 0x83 returns zeros and is not a configuration read. Neither is a button-table read-back.",
		},
		{
			Feature:            "Read current button table",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapUnknown,
			Note:               "The reference explicitly has no button-table read command, and no 0x83/0x03 handshake capture contains the table contents. The diagnostic reads above do not provide a table read-back.",
		},
		{
			Feature:            "Factory reset",
			GUI:                false,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapUnknown,
			Note:               "No firmware reset command is identified. Local profile reset is available and is not a factory reset.",
		},
	}
}
