package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"solakaka-sm809/internal/device"
	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/platform"
	"solakaka-sm809/internal/store"
	"solakaka-sm809/internal/usb"
)

// applyPollingRate writes only the captured 0x01 polling-rate command.
func (s *Server) applyPollingRate(r *http.Request) (any, error) {
	return s.applyFeature(r, "polling-rate", "polling rate",
		func(p store.Profile) error {
			_, err := holtek.PollingRateCode(p.Performance.PollingRate)
			return err
		},
		func(ctx context.Context, p store.Profile) (device.WriteRecordMeta, error) {
			return s.manager.ApplyPollingRate(ctx, p.Performance.PollingRate)
		})
}

// applyDPI writes the active-stage, DPI-colour and DPI-table blocks.
func (s *Server) applyDPI(r *http.Request) (any, error) {
	return s.applyFeature(r, "dpi", "DPI configuration",
		func(p store.Profile) error {
			return holtek.ValidateDPIConfig(p.Performance.DPI)
		},
		func(ctx context.Context, p store.Profile) (device.WriteRecordMeta, error) {
			return s.manager.ApplyDPI(ctx, p.Performance.DPI)
		})
}

// applyLighting writes the 0x0c fixed-colour and 0x0d lighting commands.
func (s *Server) applyLighting(r *http.Request) (any, error) {
	return s.applyFeature(r, "lighting", "lighting configuration",
		func(p store.Profile) error {
			return holtek.ValidateLightingConfig(p.Lighting)
		},
		func(ctx context.Context, p store.Profile) (device.WriteRecordMeta, error) {
			return s.manager.ApplyLighting(ctx, p.Lighting)
		})
}

// applyFeature is the shared preflight and result path for the feature writes.
// Like the button-table write it requires an explicit acknowledgement, refuses
// to touch a non-active profile or a closed write gate, backs up the local
// store first, and never turns USB transfer completion into a verified state.
func (s *Server) applyFeature(r *http.Request, feature, label string,
	validate func(store.Profile) error,
	write func(context.Context, store.Profile) (device.WriteRecordMeta, error)) (any, error) {
	var req struct {
		ID          string `json:"id"`
		Acknowledge bool   `json:"acknowledge"`
	}
	if err := decodeJSON(r, &req); err != nil {
		return nil, err
	}
	if !req.Acknowledge {
		return nil, newStatusError(http.StatusBadRequest, "not-acknowledged", errors.New("the write was not confirmed; no packet was sent"))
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
	if err := validate(profile); err != nil {
		return nil, newStatusError(http.StatusBadRequest, "invalid-config", err)
	}
	dev := s.manager.View()
	if dev.WriteGate != "ready" && dev.WriteGate != "mock" {
		return nil, newStatusError(http.StatusConflict, "write-gate-closed",
			fmt.Errorf("write gate is closed (%s): %s", dev.WriteGate, dev.WriteGateDetail))
	}

	// The mouse cannot be read back. The only backup that can be made is the
	// local profile store immediately before the transfer.
	if _, err := s.store.Backup("pre-device-write"); err != nil {
		return nil, newStatusError(http.StatusInternalServerError, "backup-failed", fmt.Errorf("could not back up local profiles before write: %w", err))
	}

	meta, err := write(r.Context(), profile)
	if err != nil {
		s.notifyFeatureWriteFailure(err, label, dev.Mock)
		return nil, classifyFeatureWriteError(err, label)
	}
	mock := s.manager.IsMock()
	outcome := store.OutcomeTransferComplete
	state := OpUnverified
	message := "The USB transfers completed. This firmware has no configuration read-back, so the " + label + " is not verified. The local profile is not proof of the mouse state."
	if mock {
		outcome = "mock-transfer-simulated"
		state = OpMock
		message = "The mock backend accepted the " + label + ". No USB hardware was addressed."
	}
	if !mock {
		go func() {
			if nerr := platform.Notify("SM809 settings sent", label+" was sent to the mouse.", false); nerr != nil {
				s.log.Warn("desktop notification failed", "error", nerr)
			}
		}()
	}
	return FeatureApplyResult{
		Feature:     feature,
		Outcome:     outcome,
		State:       state,
		Message:     message,
		ProfileID:   profile.ID,
		ProfileName: profile.Name,
		DeviceID:    meta.DeviceID,
		Mock:        mock,
		CompletedAt: time.Now().UTC(),
	}, nil
}

func classifyFeatureWriteError(err error, label string) error {
	var step *holtek.StepError
	switch {
	case errors.As(err, &step):
		return newStatusError(http.StatusBadGateway, "write-failed-device-state-unknown",
			fmt.Errorf("the %s write failed during %s: %v. The device state is unknown; do not assume the previous settings are intact. Reconnect the mouse and review the setting before retrying", label, step.Step, step.Err))
	case errors.Is(err, usb.ErrPermission):
		return newStatusError(http.StatusForbidden, "permission-denied", err)
	case errors.Is(err, usb.ErrDisconnected), errors.Is(err, usb.ErrNotFound):
		return newStatusError(http.StatusConflict, "device-disconnected", err)
	case errors.Is(err, usb.ErrBusy):
		return newStatusError(http.StatusConflict, "interface-busy", err)
	default:
		return newStatusError(http.StatusBadGateway, "write-not-sent", err)
	}
}

func (s *Server) notifyFeatureWriteFailure(err error, label string, mock bool) {
	if mock {
		return
	}
	var step *holtek.StepError
	body := "The " + label + " was not sent. Check the mouse connection and try again."
	if errors.As(err, &step) {
		body = "The " + label + " transfer was interrupted. Reconnect the mouse and apply the settings again."
	}
	go func() {
		if nerr := platform.Notify("SM809 settings not sent", body, true); nerr != nil {
			s.log.Warn("desktop notification failed", "error", nerr)
		}
	}()
}
