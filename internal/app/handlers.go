package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"solakaka-sm809/internal/store"
)

func (s *Server) dispatch(r *http.Request, path string) (any, error) {
	switch path {
	case "all":
		if err := method(r, "GET"); err != nil {
			return nil, err
		}
		return s.allView(), nil
	case "state":
		if err := method(r, "GET"); err != nil {
			return nil, err
		}
		return s.stateView(), nil
	case "diagnostics":
		if err := method(r, "GET"); err != nil {
			return nil, err
		}
		return s.diagnostics(), nil
	case "device/select":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			ID string `json:"id"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		if strings.TrimSpace(req.ID) == "" {
			return nil, fmt.Errorf("device id is required")
		}
		if err := s.manager.Select(r.Context(), req.ID); err != nil {
			return nil, newStatusError(409, "device-not-present", err)
		}
		if err := s.store.SetSelectedDevice(req.ID); err != nil {
			s.log.Warn("cannot persist selected device", "error", err)
		}
		return s.stateView(), nil
	case "device/rescan":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		if err := s.manager.Rescan(r.Context()); err != nil {
			return nil, newStatusError(500, "scan-failed", err)
		}
		return s.stateView(), nil
	case "device/verify":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		if _, err := s.manager.VerifySelected(r.Context()); err != nil {
			return nil, newStatusError(409, "no-selected-device", err)
		}
		return s.stateView(), nil
	case "device/read-feature":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		probe, err := s.manager.ReadFeature(r.Context())
		s.rememberFeatureProbe(probe, err)
		if err != nil {
			return nil, classifyReadError(err)
		}
		return probe, nil
	case "device/probe-handshake":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		probe, err := s.manager.ProbeHandshake(r.Context())
		s.rememberFeatureProbe(probe, err)
		if err != nil {
			return nil, classifyReadError(err)
		}
		return probe, nil
	case "os-settings":
		switch r.Method {
		case http.MethodGet:
			return s.readOSSettings(r)
		case http.MethodPost:
			return s.applyOSSettings(r)
		default:
			return nil, newStatusError(http.StatusMethodNotAllowed, "method-not-allowed", fmt.Errorf("GET or POST required"))
		}
	case "profile/create":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			Name string `json:"name"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		p, err := s.store.Create(req.Name)
		if err != nil {
			return nil, err
		}
		return map[string]any{"profile": p}, nil
	case "profile/save":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			Profile store.Profile `json:"profile"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		p, err := s.store.SaveProfile(req.Profile)
		if err != nil {
			return nil, err
		}
		return map[string]any{"profile": p}, nil
	case "profile/rename":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		p, err := s.store.Rename(req.ID, req.Name)
		if err != nil {
			return nil, err
		}
		return map[string]any{"profile": p}, nil
	case "profile/duplicate":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		p, err := s.store.Duplicate(req.ID, req.Name)
		if err != nil {
			return nil, err
		}
		return map[string]any{"profile": p}, nil
	case "profile/delete":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			ID string `json:"id"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		if err := s.store.Delete(req.ID); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil
	case "profile/reset":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			ID string `json:"id"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		p, err := s.store.Reset(req.ID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"profile": p}, nil
	case "profile/activate":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			ID string `json:"id"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		if err := s.store.SetActive(req.ID); err != nil {
			return nil, err
		}
		return s.stateView(), nil
	case "profile/export":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			ID string `json:"id"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		exp, err := s.store.Export(req.ID)
		if err != nil {
			return nil, err
		}
		raw, err := json.MarshalIndent(exp, "", "  ")
		if err != nil {
			return nil, err
		}
		raw = append(raw, '\n')
		return map[string]any{
			"filename": safeFilename(exp.Profile.Name) + ".sm809-profile.json",
			"content":  string(raw),
		}, nil
	case "profile/import":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			Text string `json:"text"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		if strings.TrimSpace(req.Text) == "" {
			return nil, fmt.Errorf("empty import")
		}
		p, err := s.store.Import([]byte(req.Text))
		if err != nil {
			return nil, err
		}
		return map[string]any{"profile": p}, nil
	case "backups/restore":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			Name string `json:"name"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		if _, err := s.store.RestoreBackup(req.Name); err != nil {
			return nil, err
		}
		return s.stateView(), nil
	case "profile/apply":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		return s.apply(r)
	case "profile/apply-polling":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		return s.applyPollingRate(r)
	case "profile/apply-dpi":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		return s.applyDPI(r)
	case "profile/apply-lighting":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		return s.applyLighting(r)
	case "settings/theme":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			Theme string `json:"theme"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		if err := s.store.SetTheme(req.Theme); err != nil {
			return nil, err
		}
		return s.stateView(), nil
	case "client-error":
		if err := method(r, "POST"); err != nil {
			return nil, err
		}
		var req struct {
			Message string `json:"message"`
			Where   string `json:"where"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return nil, err
		}
		msg := req.Message
		if len(msg) > 4000 {
			msg = msg[:4000]
		}
		s.log.Error("web UI error", "where", req.Where, "message", msg)
		return map[string]any{"ok": true}, nil
	default:
		return nil, newStatusError(404, "not-found", fmt.Errorf("unknown API path %q", path))
	}
}

func method(r *http.Request, want string) error {
	if r.Method != want {
		return newStatusError(405, "method-not-allowed", fmt.Errorf("%s required", want))
	}
	return nil
}

func safeFilename(name string) string {
	name = strings.TrimSpace(name)
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-_")
	if out == "" {
		out = "profile"
	}
	if len(out) > 60 {
		out = out[:60]
	}
	return out
}
