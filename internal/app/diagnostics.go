package app

import (
	"time"

	"solakaka-sm809/internal/platform"
)

// diagnostics builds the exportable report. It is read-only and never sends a
// configuration packet.
func (s *Server) diagnostics() Diagnostics {
	backups, err := s.store.Backups()
	if err != nil {
		s.log.Warn("cannot list backups for diagnostics", "error", err)
	}
	notes := []string{
		"The application never writes a configuration packet at startup, on profile selection, or during a scan.",
		"The target firmware has no configuration read-back command. The 0x83/GET_REPORT handshake returns a cipher token, not the button table or settings.",
		"The target cipher key was recovered from the official Windows driver captures (FB1570); the Argus reference key (FB1313) is a different firmware build and is used only as an explicit probe fallback.",
		"The application sends the 0x12 button-table block and 0x08 commit only. It does not send the vendor driver's 0x02/0x01/0x0b/0x0c/0x0d/0x10/0x11 commands, whose full semantics are not established.",
		"The 0c 00 00 00 entry in the reference layer-2 defaults is unknown and is preserved rather than interpreted.",
		"DPI values, polling-rate values, lighting and factory reset are not implemented as writes. Capture evidence exists but is not sufficient to safely address and preserve the related configuration.",
		"Software macros are host-side only (uinput playback, evdev recording). They are never written to the mouse and are not onboard macro storage.",
		"Hardware-verified detection, protocol-layout checks and the read-only handshake are not the same as physical verification of a configuration write or button effect.",
	}
	return Diagnostics{
		GeneratedAt:       time.Now().UTC(),
		Version:           s.version,
		System:            s.system,
		Udev:              platform.CheckUdev(),
		Device:            s.manager.View(),
		Capabilities:      Capabilities(),
		Journal:           s.journal.Records(),
		Backups:           backups,
		LastFeatureProbe:  s.featureProbeSnapshot(),
		MacroStatus:       s.macros.status(),
		ReadbackSupported: false,
		SafetyNotes:       notes,
	}
}

// Diagnostics returns the exportable report to the command-line diagnostics
// mode. It performs no configuration write.
func (s *Server) Diagnostics() Diagnostics { return s.diagnostics() }
