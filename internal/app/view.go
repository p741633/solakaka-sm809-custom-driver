package app

import (
	"time"

	"solakaka-sm809/internal/device"
	"solakaka-sm809/internal/holtek"
	"solakaka-sm809/internal/platform"
	"solakaka-sm809/internal/store"
)

// WriteRecordSummary is the non-table part of the app-side write journal.
type WriteRecordSummary struct {
	DeviceID    string    `json:"deviceId"`
	ProfileID   string    `json:"profileId"`
	ProfileName string    `json:"profileName"`
	Layer       int       `json:"layer"`
	Digest      string    `json:"digest"`
	RecordedAt  time.Time `json:"recordedAt"`
	Outcome     string    `json:"outcome"`
}

// LayerState compares the saved active-profile table with this app's last
// recorded transfer for the selected device. "Matches" is never read-back.
type LayerState struct {
	Layer        int                 `json:"layer"`
	HasRecord    bool                `json:"hasRecord"`
	Matches      bool                `json:"matchesLastAppWrite"`
	ChangedSlots []int               `json:"changedSlots,omitempty"`
	Record       *WriteRecordSummary `json:"record,omitempty"`
	Note         string              `json:"note"`
}

// StateView is the pollable application state.
type StateView struct {
	Version           string              `json:"version"`
	Platform          platform.SystemInfo `json:"platform"`
	Device            device.View         `json:"device"`
	Udev              platform.UdevStatus `json:"udev"`
	Capabilities      []Capability        `json:"capabilities"`
	Layers            []LayerState        `json:"layers"`
	ActiveProfile     string              `json:"activeProfile"`
	ActiveProfileName string              `json:"activeProfileName"`
	Theme             string              `json:"theme"`
	ReadbackSupported bool                `json:"readbackSupported"`
	Mock              bool                `json:"mock"`
	GeneratedAt       time.Time           `json:"generatedAt"`
}

// AllView is returned by /api/all and contains everything the UI needs to
// render, including profile data and the action catalog.
type AllView struct {
	Version         string                         `json:"version"`
	State           StateView                      `json:"state"`
	Profiles        []store.Profile                `json:"profiles"`
	ActiveProfile   string                         `json:"activeProfile"`
	Defaults        [holtek.NumLayers]holtek.Table `json:"defaults"`
	Actions         []holtek.ActionGroup           `json:"actions"`
	Backups         []store.BackupInfo             `json:"backups"`
	PhysicalButtons []holtek.PhysicalButton        `json:"physicalButtons"`

	// Feature defaults and capabilities are what the UI is allowed to offer.
	// They are the values recovered from the captures and the vendor app, not
	// a read-back from the mouse.
	PerformanceDefaults holtek.PerformanceConfig  `json:"performanceDefaults"`
	LightingDefaults    holtek.LightingConfig     `json:"lightingDefaults"`
	PollingRates        []int                     `json:"pollingRates"`
	LightingModes       []holtek.LightingModeInfo `json:"lightingModes"`
}

// ApplyResult explicitly separates transfer completion from verification.
type ApplyResult struct {
	Outcome     string    `json:"outcome"`
	State       string    `json:"state"`
	Message     string    `json:"message"`
	Layer       int       `json:"layer"`
	ProfileID   string    `json:"profileId"`
	ProfileName string    `json:"profileName"`
	DeviceID    string    `json:"deviceId"`
	RecordSaved bool      `json:"recordSaved"`
	Mock        bool      `json:"mock"`
	CompletedAt time.Time `json:"completedAt"`
}

// FeatureApplyResult is the result of a polling, DPI or lighting transfer.
// It is never a verification: the firmware has no configuration read-back.
type FeatureApplyResult struct {
	Feature     string    `json:"feature"`
	Outcome     string    `json:"outcome"`
	State       string    `json:"state"`
	Message     string    `json:"message"`
	ProfileID   string    `json:"profileId"`
	ProfileName string    `json:"profileName"`
	DeviceID    string    `json:"deviceId"`
	Mock        bool      `json:"mock"`
	CompletedAt time.Time `json:"completedAt"`
}

// Diagnostics is the exportable report. It never contains the API token.
type Diagnostics struct {
	GeneratedAt       time.Time            `json:"generatedAt"`
	Version           string               `json:"version"`
	System            platform.SystemInfo  `json:"system"`
	Udev              platform.UdevStatus  `json:"udev"`
	Device            device.View          `json:"device"`
	Capabilities      []Capability         `json:"capabilities"`
	Journal           []store.WriteRecord  `json:"journal"`
	Backups           []store.BackupInfo   `json:"backups"`
	LastFeatureProbe  *device.FeatureProbe `json:"lastFeatureProbe,omitempty"`
	ReadbackSupported bool                 `json:"readbackSupported"`
	SafetyNotes       []string             `json:"safetyNotes"`
}
