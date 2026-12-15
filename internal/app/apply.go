package app

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/platform"
	"solakaka-sm809/internal/store"
	"solakaka-sm809/internal/usb"
)

func (s *Server) apply(r *http.Request) (any, error) {
	var req struct {
		ID          string `json:"id"`
		Layer       int    `json:"layer"`
		Acknowledge bool   `json:"acknowledge"`
	}
	if err := decodeJSON(r, &req); err != nil {
		return nil, err
	}
	if !req.Acknowledge {
		return nil, newStatusError(http.StatusBadRequest, "not-acknowledged", errors.New("the write was not confirmed; no packet was sent"))
	}
	if err := holtek.ValidateLayer(req.Layer); err != nil {
		return nil, err
	}

	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	snap := s.store.Snapshot()
	if snap.Settings.ActiveProfile != req.ID {
		return nil, newStatusError(http.StatusConflict, "not-active-profile", errors.New("activate the profile first; only the active profile can be written"))
	}
	profile, ok := s.store.Profile(req.ID)
	if !ok {
		return nil, store.ErrNotFound
	}
	table := profile.Layers[req.Layer-1]
	if err := holtek.ValidateForWrite(table); err != nil {
		return nil, err
	}
	dev := s.manager.View()
	if dev.WriteGate != "ready" && dev.WriteGate != "mock" {
		return nil, newStatusError(http.StatusConflict, "write-gate-closed",
			fmt.Errorf("write gate is closed (%s): %s", dev.WriteGate, dev.WriteGateDetail))
	}

	// We cannot read the mouse's current table. Before sending anything, keep
	// a local snapshot of profiles and of this app's previous last-written
	// record. These are the only backups the firmware permits us to make.
	if _, err := s.store.Backup("pre-device-write"); err != nil {
		return nil, newStatusError(http.StatusInternalServerError, "backup-failed", fmt.Errorf("could not back up local profiles before write: %w", err))
	}
	if _, err := s.journal.Backup(s.paths.BackupDir, "pre-device-write"); err != nil {
		return nil, newStatusError(http.StatusInternalServerError, "backup-failed", fmt.Errorf("could not back up the app-side write record before write: %w", err))
	}

	meta, err := s.manager.ApplyLayer(r.Context(), req.Layer, table)
	if err != nil {
		s.notifyWriteFailure(err, dev.Mock)
		return nil, classifyWriteError(err)
	}
	mock := s.manager.IsMock()
	outcome := store.OutcomeTransferComplete
	state := OpUnverified
	message := "The four USB transfers completed. This firmware has no button-table read-back, so the mouse state is not verified. The app recorded the table it sent."
	if mock {
		outcome = "mock-transfer-simulated"
		state = OpMock
		message = "The mock backend accepted the table. No USB hardware was addressed."
	}
	rec := store.WriteRecord{
		DeviceID:    meta.DeviceID,
		ProfileID:   profile.ID,
		ProfileName: profile.Name,
		Layer:       req.Layer,
		Table:       table,
		Digest:      table.Digest(),
		Outcome:     outcome,
	}
	recordSaved := true
	if err := s.journal.Record(rec); err != nil {
		recordSaved = false
		s.log.Error("USB transfer completed but the app-side write record could not be saved", "error", err)
		message += " The app could not save its own write record; do not rely on the displayed last-written state."
	}
	if !mock {
		go func() {
			if err := platform.Notify("SM809: USB write transfer completed", message, false); err != nil {
				s.log.Warn("desktop notification failed", "error", err)
			}
		}()
	}
	return ApplyResult{
		Outcome:     outcome,
		State:       state,
		Message:     message,
		Layer:       req.Layer,
		ProfileID:   profile.ID,
		ProfileName: profile.Name,
		DeviceID:    meta.DeviceID,
		RecordSaved: recordSaved,
		Mock:        mock,
		CompletedAt: time.Now().UTC(),
	}, nil
}

// classifyReadError maps errors from the read-only feature request to API
// status codes without claiming that any configuration was written.
func classifyReadError(err error) error {
	switch {
	case errors.Is(err, usb.ErrPermission):
		return newStatusError(http.StatusForbidden, "permission-denied", err)
	case errors.Is(err, usb.ErrDisconnected), errors.Is(err, usb.ErrNotFound):
		return newStatusError(http.StatusConflict, "device-disconnected", err)
	case errors.Is(err, usb.ErrBusy):
		return newStatusError(http.StatusConflict, "interface-busy", err)
	default:
		return newStatusError(http.StatusConflict, "feature-read-failed", err)
	}
}

func classifyWriteError(err error) error {
	var step *holtek.StepError
	switch {
	case errors.As(err, &step):
		return newStatusError(http.StatusBadGateway, "write-failed-device-state-unknown",
			fmt.Errorf("the write failed during %s: %v. The device state is unknown; do not assume the previous table is intact. Reconnect the mouse and write a known-good table if needed", step.Step, step.Err))
	case errors.Is(err, usb.ErrPermission):
		return newStatusError(http.StatusForbidden, "permission-denied", err)
	case errors.Is(err, usb.ErrDisconnected), errors.Is(err, usb.ErrNotFound):
		return newStatusError(http.StatusConflict, "device-disconnected", err)
	case errors.Is(err, usb.ErrBusy):
		return newStatusError(http.StatusConflict, "interface-busy", err)
	case isSafetyError(err):
		return newStatusError(http.StatusBadRequest, "unsafe-table", err)
	default:
		return newStatusError(http.StatusBadGateway, "write-not-sent", err)
	}
}

func (s *Server) notifyWriteFailure(err error, mock bool) {
	if mock {
		return
	}
	var step *holtek.StepError
	body := "No configuration packet was reported as transferred. Check the diagnostics."
	if errors.As(err, &step) {
		body = "The failure happened during " + step.Step + ". The mouse state is unknown. Reconnect the mouse and write a known-good table if needed."
	}
	go func() {
		if nerr := platform.Notify("SM809: USB write failed", body, true); nerr != nil {
			s.log.Warn("desktop notification failed", "error", nerr)
		}
	}()
}
