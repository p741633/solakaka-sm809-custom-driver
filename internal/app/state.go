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
	v.Layers = make([]LayerState, 0, holtek.NumLayers)
	for layer := 1; layer <= holtek.NumLayers; layer++ {
		ls := LayerState{Layer: layer}
		if dev.Selected == nil {
			ls.Note = "No target device is selected; there is no app-side write record to compare."
			v.Layers = append(v.Layers, ls)
			continue
		}
		rec, ok := s.journal.Lookup(dev.Selected.Fingerprint, layer)
		if !ok {
			ls.Note = "No table has been written by this app for this device/layer."
			v.Layers = append(v.Layers, ls)
			continue
		}
		ls.HasRecord = true
		ls.Record = &WriteRecordSummary{
			DeviceID:    rec.DeviceID,
			ProfileID:   rec.ProfileID,
			ProfileName: rec.ProfileName,
			Layer:       rec.Layer,
			Digest:      rec.Digest,
			RecordedAt:  rec.RecordedAt,
			Outcome:     rec.Outcome,
		}
		if active != nil {
			ls.Matches = active.Layers[layer-1].Digest() == rec.Digest
			ls.ChangedSlots = holtek.DiffSlots(rec.Table, active.Layers[layer-1])
		}
		switch {
		case ls.Matches:
			ls.Note = "The saved active profile matches the last table this app sent. This is an app-side comparison, not a device read-back."
		default:
			ls.Note = "The saved active profile differs from the last table this app sent to this device."
		}
		v.Layers = append(v.Layers, ls)
	}
	return v
}

// allView builds the full initial browser state.
func (s *Server) allView() AllView {
	snap := s.store.Snapshot()
	var defaults [holtek.NumLayers]holtek.Table
	for i := 0; i < holtek.NumLayers; i++ {
		defaults[i], _ = holtek.ReferenceDefaultLayer(i + 1)
	}
	backups, err := s.store.Backups()
	if err != nil {
		s.log.Warn("cannot list backups", "error", err)
	}
	return AllView{
		Version:         s.version,
		State:           s.stateView(),
		Profiles:        snap.Profiles,
		ActiveProfile:   snap.Settings.ActiveProfile,
		Defaults:        defaults,
		Actions:         holtek.ActionGroups(),
		Backups:         backups,
		PhysicalButtons: holtek.PhysicalButtons(),

		PerformanceDefaults: holtek.DefaultPerformanceConfig(),
		LightingDefaults:    holtek.DefaultLightingConfig(),
		PollingRates:        holtek.PollingRates,
		LightingModes:       holtek.LightingModes(),
	}
}
