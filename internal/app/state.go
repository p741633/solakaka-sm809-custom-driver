package app

import (
	"time"

	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/platform"
	"solakaka-sm809/internal/store"
)

// stateView builds the pollable state. It performs no device I/O beyond what
// the device manager already cached.
func (s *Server) stateView() StateView {
	dev := s.manager.View()
	snap := s.store.Snapshot()
	v := StateView{
		Version:           s.version,
		Platform:          s.system,
		Device:            dev,
		Udev:              platform.CheckUdev(),
		Capabilities:      Capabilities(),
		ReadbackSupported: false,
		Mock:              s.manager.IsMock(),
		Theme:             snap.Settings.Theme,
		GeneratedAt:       time.Now().UTC(),
	}
	var active *store.Profile
	for i := range snap.Profiles {
		if snap.Profiles[i].ID == snap.Settings.ActiveProfile {
			p := snap.Profiles[i]
			active = &p
			break
		}
	}
	if active != nil {
		v.ActiveProfile = active.ID
		v.ActiveProfileName = active.Name
	}
	bt := ButtonTableState{}
	if dev.Selected == nil {
		bt.Note = "No target device is selected; there is no app-side write record to compare."
	} else {
		rec, ok := s.journal.Lookup(dev.Selected.Fingerprint)
		if !ok {
			bt.Note = "No button table has been written by this app for this device."
		} else {
			bt.HasRecord = true
			bt.Record = &WriteRecordSummary{
				DeviceID:    rec.DeviceID,
				ProfileID:   rec.ProfileID,
				ProfileName: rec.ProfileName,
				Digest:      rec.Digest,
				RecordedAt:  rec.RecordedAt,
				Outcome:     rec.Outcome,
			}
			if active != nil {
				bt.Matches = active.Buttons.Digest() == rec.Digest
				bt.ChangedSlots = holtek.DiffSlots(rec.Table, active.Buttons)
			}
			if bt.Matches {
				bt.Note = "The saved active profile matches the last table this app sent. This is an app-side comparison, not a device read-back."
			} else {
				bt.Note = "The saved active profile differs from the last table this app sent to this device."
			}
		}
	}
	v.ButtonTable = bt
	return v
}

// allView builds the full initial browser state.
func (s *Server) allView() AllView {
	snap := s.store.Snapshot()
	backups, err := s.store.Backups()
	if err != nil {
		s.log.Warn("cannot list backups", "error", err)
	}
	return AllView{
		Version:         s.version,
		State:           s.stateView(),
		Profiles:        snap.Profiles,
		ActiveProfile:   snap.Settings.ActiveProfile,
		DefaultButtons:  holtek.DefaultButtonTable(),
		Actions:         holtek.ActionGroups(),
		Backups:         backups,
		PhysicalButtons: holtek.PhysicalButtons(),

		PerformanceDefaults: holtek.DefaultPerformanceConfig(),
		LightingDefaults:    holtek.DefaultLightingConfig(),
		PollingRates:        holtek.PollingRates,
		LightingModes:       holtek.LightingModes(),
	}
}
