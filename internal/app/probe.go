package app

import (
	"strings"
	"time"

	"solakaka-sm809/internal/device"
)

// rememberFeatureProbe keeps the most recent read-only probe for the
// exportable diagnostics report. It records failed attempts as well as
// transfer-level invalid responses; it never turns a failure into success.
func (s *Server) rememberFeatureProbe(p device.FeatureProbe, err error) {
	rec := p
	if err != nil {
		if rec.State == "" {
			rec.State = OpFailed
		}
		if msg := strings.TrimSpace(err.Error()); msg != "" {
			if rec.Note != "" {
				rec.Note += " "
			}
			rec.Note += msg
		}
		if rec.CompletedAt.IsZero() {
			rec.CompletedAt = time.Now().UTC()
		}
	}
	s.probeMu.Lock()
	s.lastProbe = &rec
	s.probeMu.Unlock()
}

func (s *Server) featureProbeSnapshot() *device.FeatureProbe {
	s.probeMu.Lock()
	defer s.probeMu.Unlock()
	if s.lastProbe == nil {
		return nil
	}
	rec := *s.lastProbe
	return &rec
}
