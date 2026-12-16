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
		"No configuration read-back command has been identified. The 0x83/GET_REPORT handshake returns a cipher token, not the button table or settings.",
		"The target cipher key was recovered from the official Windows driver captures (FB1570); the Argus reference key (FB1313) is a different firmware build and is used only as an explicit probe fallback.",
		"The button-table write sends the 0x12 button-table block and 0x08 commit. The DPI, polling-rate and lighting writers send only their feature commands and the same commit. The vendor driver's 0x02 prefix and unrelated blocks are not sent.",
		"Button defaults are the captured SM809 Wired factory table from capture 19 (reset profile), not a device read-back. Buttons 12 (Left Click) and 13 (Right Click) are locked in validation and cannot be reassigned.",
		"DPI, polling-rate and lighting writes are implemented from captures 19-93 but are not hardware verified. Factory reset and configuration read-back are not implemented.",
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
		ReadbackSupported: false,
		SafetyNotes:       notes,
	}
}

// Diagnostics returns the exportable report to the command-line diagnostics
// mode. It performs no configuration write.
func (s *Server) Diagnostics() Diagnostics { return s.diagnostics() }
