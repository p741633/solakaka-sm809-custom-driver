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
			Note:               "The gate checks the interface layout and the exact 28-byte interface-2 report descriptor through USBFS before enabling a write. The target's descriptor was read and matched byte-for-byte (docs/PROTOCOL_HOLTEK.md).",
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
			Note:               "Per-button captures map the vendor driver's physical buttons to the 16 table slots: slots 1-5 are buttons 12-16, slots 6-11 are buttons 1-6, slot 12 is button 9, slots 13-14 are buttons 7-8, slots 15-16 are buttons 10-11. The UI shows both the physical button and the protocol slot.",
		},
		{
			Feature:            "Button mapping",
			GUI:                true,
			ProtocolIdentified: true,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "64-byte table, 0x12 header, two 32-byte output reports and 0x08 commit, with the target key and the observed 0x83/0x03 handshake. The vendor driver writes four 0x12 blocks; this application writes only the selected block so the other three are not overwritten. The firmware has no table read-back, so a write result is reported as transfer complete but unverified. Forward/back codes and many button actions were verified from the target captures.",
		},
		{
			Feature:            "DPI",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapEvidenceOnly,
			Note:               "Captures show a 0x11 index/08 block of eight one-byte values and 0x10 index/18 colour blocks. DPI 3200->3300 changed one 0x11 byte from 0x26 to 0x27, but the encoding, stage count, active-stage selection and full transaction are not established. No DPI write is implemented because it could overwrite unknown values over one unverified data point.",
		},
		{
			Feature:            "DPI stages",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapEvidenceOnly,
			Note:               "The eight-byte 0x11 block and the 0x10 colour blocks are consistent with eight stages, but stage enable/disable, colours-per-stage and the DPI value scale are not proven. DPI +/−/cycle can be assigned as firmware button actions.",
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
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapEvidenceOnly,
			Note:               "Target captures show a 0x0d three-byte command. Its first byte changed with lighting mode: 00 (captures 01-02), 01 (capture 03, off->standard), 04 (later captures, wave) and 02 (capture 17, wave->breath). The remaining two bytes and the required transaction were not isolated, so no lighting write is implemented.",
		},
		{
			Feature:            "RGB",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapEvidenceOnly,
			Note:               "The vendor driver writes 8xRGB colour tables with 0x10 index/18. One table is constant across all captures and one changed between sessions, but no labelled colour action was captured. These are not exposed as lighting/ZONE colour controls.",
		},
		{
			Feature:            "Lighting effects",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapEvidenceOnly,
			Note:               "Only the mode byte of the 0x0d command has evidence (off/standard/wave/breath). Brightness, speed, direction, colour and zones are not established. The effective controls are not exposed and no simulated editor is shown.",
		},
		{
			Feature:            "Polling Rate",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapEvidenceOnly,
			Note:               "Capture 02 (1000->500 Hz) changed the 0x01 command argument from 01 to 02, and 01 recurs in captures without a polling label. That suggests 01=1000 Hz and 02=500 Hz, but no other rates were captured and the 0x01 write was not isolated. No polling-rate write is implemented. Interface 0's bInterval is a descriptor maximum, not the current rate.",
		},
		{
			Feature:            "Mouse Speed",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Implemented as a KDE Plasma Wayland OS setting through KWin's org.kde.KWin.InputDevice pointerAcceleration property (the same API as Plasma's Mouse KCM). Read-back was verified in this session. It is not sensor DPI and no cursor-movement measurement was made.",
		},
		{
			Feature:            "Scroll Speed",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Implemented as a KDE/KWin per-device scrollFactor OS setting using Plasma's preset values. It is not a mouse firmware command and is not stored on the mouse.",
		},
		{
			Feature:            "Double Click Speed",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Implemented as the global KDE desktop DoubleClickInterval (kdeglobals, 100-2000 ms) with the org.kde.KGlobalSettings notify signal. It is an OS setting, not firmware debounce.",
		},
		{
			Feature:            "Debounce / Key Response",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapUnknown,
			Note:               "No debounce or key-response value command is identified. Per-button rapid-fire interval/count exists in the button table and is not a global debounce setting.",
		},
		{
			Feature:            "Hardware Macros",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        false,
			HardwareVerified:   false,
			Status:             CapUnknown,
			Note:               "No macro-storage layout, upload or playback command appears in the available captures. The observed macro feature is therefore not exposed as onboard macro support. The Beken SM809-Control macro format is not applied to this device.",
		},
		{
			Feature:            "Software Macros (Host-side)",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Host-side only: definitions are stored in the application profile, playback uses Linux uinput (Wayland/KDE compatible), and recording reads Linux evdev input. No macro data is sent to the mouse. Playback needs write access to /dev/uinput; recording needs read access to /dev/input/event* (input group or udev ACL).",
		},
		{
			Feature:            "Profile Switching",
			GUI:                true,
			ProtocolIdentified: false,
			Implemented:        true,
			HardwareVerified:   false,
			Status:             CapImplementedNotVerified,
			Note:               "Software profiles are stored locally and switching them writes nothing to the mouse. Onboard layer/profile selection is not identified; writing layer 1 or 2 is not proof of an onboard selector.",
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
