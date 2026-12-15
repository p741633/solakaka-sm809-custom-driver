package holtek

import "fmt"

// Configuration values for the DPI, polling-rate and lighting commands that
// the official Windows driver sends to the target. Command IDs and packet
// shapes come from USBPcap captures 19-58; the DPI lookup table comes from
// the installed vendor application (the same FB1570 key and sensor 3311) and
// is validated against the captured tables. See docs/usb-protocol.md.
const (
	NumDPIStages = 8

	DPIMin  = 100
	DPIMax  = 24000
	DPIStep = 100
	// DPIHighThreshold is the highest DPI value the vendor encoder writes
	// without the high-range path. Values above it are encoded after halving
	// and also need a device-side high-range flag that is not present in the
	// supplied captures (see docs/usb-protocol.md).
	DPIHighThreshold = 12000

	// Lighting parameters are bounded by the official application's sliders.
	LightingBrightnessMax = 255
	LightingFrequencyMax  = 4
	LightingLengthMax     = 4
)

// PollingRates are the rates for which the 0x01 argument was observed in the
// captures. No higher rate appears in any capture or in the vendor UI.
var PollingRates = []int{125, 250, 500, 1000}

// DPIConfig is the DPI part of a profile. Values are in DPI (not the vendor's
// DPI/100 storage units). Colors are RGB triples.
type DPIConfig struct {
	StageCount  int                  `json:"stageCount"`
	ActiveStage int                  `json:"activeStage"`
	Stages      [NumDPIStages]int    `json:"stages"`
	Colors      [NumDPIStages][3]int `json:"colors"`
}

// PerformanceConfig contains the firmware performance values known for this
// target: the polling rate and the eight DPI stages.
type PerformanceConfig struct {
	PollingRate int       `json:"pollingRate"`
	DPI         DPIConfig `json:"dpi"`
}

// LightingConfig is the 0x0c/0x0d lighting state. LoopColor selects the
// cycle-colour mode (wire value 2) instead of the fixed RGB colour (wire 0).
type LightingConfig struct {
	Mode       int    `json:"mode"`
	Brightness int    `json:"brightness"`
	Frequency  int    `json:"frequency"`
	Length     int    `json:"length"`
	LoopColor  bool   `json:"loopColor"`
	FixedColor [3]int `json:"fixedColor"`
}

// LightingModeInfo describes which visible parameters a lighting mode
// transmits. The vendor encoder uses different parameter meanings in
// different modes, so the GUI must not show controls that a mode ignores.
type LightingModeInfo struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	UsesBrightness bool   `json:"usesBrightness"`
	UsesFrequency  bool   `json:"usesFrequency"`
	UsesLength     bool   `json:"usesLength"`
	UsesColorMode  bool   `json:"usesColorMode"`
}

var lightingModes = []LightingModeInfo{
	{ID: 0, Name: "Off"},
	{ID: 1, Name: "Standard", UsesBrightness: true, UsesColorMode: true},
	{ID: 2, Name: "Breathing", UsesFrequency: true, UsesColorMode: true},
	{ID: 3, Name: "Neon", UsesBrightness: true, UsesFrequency: true},
	{ID: 4, Name: "Wave", UsesBrightness: true, UsesFrequency: true},
	{ID: 5, Name: "Key reaction", UsesBrightness: true, UsesColorMode: true},
	{ID: 6, Name: "Trailing", UsesLength: true, UsesColorMode: true},
	{ID: 7, Name: "Drag back and forth", UsesLength: true, UsesColorMode: true},
	{ID: 8, Name: "Slide", UsesBrightness: true, UsesColorMode: true},
	{ID: 9, Name: "YO-YO", UsesBrightness: true, UsesLength: true, UsesColorMode: true},
	{ID: 10, Name: "Marbles", UsesBrightness: true, UsesLength: true},
	{ID: 11, Name: "Flying star", UsesBrightness: true, UsesColorMode: true},
}

// LightingModes returns a copy of the mode capability table. The mode names
// are the vendor application's names (lan.xml light_mode_*).
func LightingModes() []LightingModeInfo {
	out := make([]LightingModeInfo, len(lightingModes))
	copy(out, lightingModes)
	return out
}

// LightingModeInfoFor returns the capability record for one mode.
func LightingModeInfoFor(mode int) (LightingModeInfo, bool) {
	if mode < 0 || mode >= len(lightingModes) {
		return LightingModeInfo{}, false
	}
	return lightingModes[mode], true
}

// DefaultDPIStageValues are the eight defaults recovered from the vendor
// profile data and from the captured 0x11 table: the resulting codes are
// 0b 12 1b 26 39 4c 8f 88, exactly capture 19's table.
var DefaultDPIStageValues = [NumDPIStages]int{1000, 1600, 2400, 3200, 4800, 6400, 12000, 22800}

// DefaultDPIColors are the 0x10 index-1 DPI stage colours (capture 19 and the
// vendor profile data).
var DefaultDPIColors = [NumDPIStages][3]int{
	{255, 0, 0}, {0, 255, 0}, {0, 0, 255}, {255, 0, 255},
	{255, 255, 0}, {0, 255, 255}, {255, 83, 0}, {255, 255, 255},
}

// DefaultPerformanceConfig is the target's captured default performance
// state: 1000 Hz, eight stages, active stage 2, the default DPI table and
// colours.
func DefaultPerformanceConfig() PerformanceConfig {
	return PerformanceConfig{
		PollingRate: 1000,
		DPI: DPIConfig{
			StageCount:  NumDPIStages,
			ActiveStage: 2,
			Stages:      DefaultDPIStageValues,
			Colors:      DefaultDPIColors,
		},
	}
}

// DefaultLightingConfig matches capture 19's 0x0d payload 04 03 ff and the
// vendor profile defaults (wave, brightness 255, frequency 3, length 2,
// cycle colour, fixed colour red).
func DefaultLightingConfig() LightingConfig {
	return LightingConfig{
		Mode:       4,
		Brightness: 255,
		Frequency:  3,
		Length:     2,
		LoopColor:  true,
		FixedColor: [3]int{255, 0, 0},
	}
}

// dpiCodeByStep is the vendor's DPI code table at file offset 0x251e4 of the
// official application, indexed by DPI/100. Entry 0 is unused by the vendor
// (it is 0x50); entries 1..120 are the codes for 100..12000 DPI. Values above
// 12000 are sent after halving the index, with the high-range flag stored
// outside this table (see docs/usb-protocol.md).
var dpiCodeByStep = [121]byte{
	0x50, 0x00, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x09, 0x0a,
	0x0b, 0x0c, 0x0d, 0x0e, 0x10, 0x11, 0x12, 0x13, 0x14, 0x16,
	0x17, 0x18, 0x19, 0x1a, 0x1b, 0x1d, 0x1e, 0x1f, 0x20, 0x21,
	0x23, 0x25, 0x26, 0x27, 0x28, 0x29, 0x2a, 0x2c, 0x2d, 0x2e,
	0x2f, 0x30, 0x32, 0x33, 0x34, 0x35, 0x36, 0x38, 0x39, 0x3a,
	0x3b, 0x3c, 0x3e, 0x3f, 0x40, 0x41, 0x42, 0x44, 0x45, 0x46,
	0x47, 0x48, 0x4a, 0x4b, 0x4c, 0x4d, 0x4e, 0x50, 0x51, 0x52,
	0x53, 0x54, 0x56, 0x57, 0x58, 0x59, 0x5a, 0x5c, 0x5d, 0x5e,
	0x5f, 0x60, 0x62, 0x63, 0x64, 0x65, 0x66, 0x68, 0x69, 0x6a,
	0x6b, 0x6c, 0x6e, 0x6f, 0x70, 0x71, 0x72, 0x74, 0x75, 0x76,
	0x77, 0x78, 0x7a, 0x7b, 0x7c, 0x7d, 0x7e, 0x80, 0x81, 0x82,
	0x83, 0x84, 0x86, 0x87, 0x88, 0x89, 0x8a, 0x8c, 0x8d, 0x8e,
	0x8f,
}

// PollingRateCode maps the UI polling rate to the 0x01 argument. Captures
// 22-25 show 1000->125: 0x01 0x08, 125->250: 0x04, 250->500: 0x02 and
// 500->1000: 0x01.
func PollingRateCode(hz int) (byte, error) {
	switch hz {
	case 125:
		return 8, nil
	case 250:
		return 4, nil
	case 500:
		return 2, nil
	case 1000:
		return 1, nil
	default:
		return 0, fmt.Errorf("holtek: polling rate %d Hz is not one of the captured rates 125, 250, 500, 1000", hz)
	}
}

// PollingRateFromCode reverses PollingRateCode.
func PollingRateFromCode(code byte) (int, error) {
	switch code {
	case 8:
		return 125, nil
	case 4:
		return 250, nil
	case 2:
		return 500, nil
	case 1:
		return 1000, nil
	default:
		return 0, fmt.Errorf("holtek: polling-rate code 0x%02x is not 01, 02, 04 or 08", code)
	}
}

// DPIValueCode encodes one DPI value. Values are supported in 100-DPI steps
// from 100 to 24000. Values above 12000 use the vendor's halving path; the
// resulting code is indistinguishable from a lower value by itself, so the
// device-side high-range flag matters (not captured; see docs).
func DPIValueCode(dpi int) (byte, error) {
	if dpi < DPIMin || dpi > DPIMax {
		return 0, fmt.Errorf("holtek: DPI %d is outside the supported range %d-%d", dpi, DPIMin, DPIMax)
	}
	if dpi%DPIStep != 0 {
		return 0, fmt.Errorf("holtek: DPI %d is not a multiple of %d", dpi, DPIStep)
	}
	step := dpi / DPIStep
	if step > DPIHighThreshold/DPIStep {
		step /= 2
	}
	if step < 1 || step >= len(dpiCodeByStep) {
		return 0, fmt.Errorf("holtek: DPI %d has no encoder entry", dpi)
	}
	return dpiCodeByStep[step], nil
}

// DPICodeCandidates returns every captured-range DPI value that would produce
// the same 0x11 byte. Codes from stages above 12000 collide with a lower
// 100-DPI value, so a software read of the byte alone could not distinguish
// them. No device read-back is implemented.
func DPICodeCandidates(code byte) []int {
	var out []int
	for step := 1; step < len(dpiCodeByStep); step++ {
		if dpiCodeByStep[step] != code {
			continue
		}
		out = append(out, step*DPIStep)
		highStep := step * 2
		if highStep > DPIHighThreshold/DPIStep && highStep <= DPIMax/DPIStep {
			out = append(out, highStep*DPIStep)
		}
	}
	return out
}

// ValidateDPIConfig checks ranges and the stage-count/active-stage relation.
func ValidateDPIConfig(c DPIConfig) error {
	if c.StageCount < 1 || c.StageCount > NumDPIStages {
		return fmt.Errorf("holtek: DPI stage count %d must be 1-%d", c.StageCount, NumDPIStages)
	}
	if c.ActiveStage < 1 || c.ActiveStage > c.StageCount {
		return fmt.Errorf("holtek: active DPI stage %d must be between 1 and the stage count %d", c.ActiveStage, c.StageCount)
	}
	for i, dpi := range c.Stages {
		if _, err := DPIValueCode(dpi); err != nil {
			return fmt.Errorf("holtek: DPI stage %d: %w", i+1, err)
		}
	}
	for i, rgb := range c.Colors {
		if err := validateRGB(fmt.Sprintf("DPI stage %d colour", i+1), rgb); err != nil {
			return err
		}
	}
	return nil
}

// ValidateDPIConfigTransition blocks a change that would move a stage between
// the captured low range (<=12000) and the high range (>12000). The vendor
// encoder halves the code step for high values, and the separate high-range
// flag command is not present in the supplied captures. Sending such a change
// without that command would alias the new value to a lower one.
func ValidateDPIConfigTransition(prev, next DPIConfig) error {
	for i := 0; i < NumDPIStages; i++ {
		if (prev.Stages[i] > DPIHighThreshold) != (next.Stages[i] > DPIHighThreshold) {
			return fmt.Errorf("holtek: DPI stage %d cannot change from %d to %d: crossing the 12000 DPI boundary requires the uncaptured high-range flag command", i+1, prev.Stages[i], next.Stages[i])
		}
	}
	return nil
}

// ValidatePerformanceConfig checks both parts of the performance configuration.
func ValidatePerformanceConfig(c PerformanceConfig) error {
	if _, err := PollingRateCode(c.PollingRate); err != nil {
		return err
	}
	return ValidateDPIConfig(c.DPI)
}

func validateRGB(what string, rgb [3]int) error {
	for i, v := range rgb {
		if v < 0 || v > 255 {
			return fmt.Errorf("holtek: %s channel %d is %d, must be 0-255", what, i, v)
		}
	}
	return nil
}

// ValidateLightingConfig checks the ranges. Fields that are not used by the
// selected mode are still range-checked so a corrupt profile cannot hide.
func ValidateLightingConfig(c LightingConfig) error {
	if _, ok := LightingModeInfoFor(c.Mode); !ok {
		return fmt.Errorf("holtek: lighting mode %d is not one of the 12 captured modes", c.Mode)
	}
	if c.Brightness < 0 || c.Brightness > LightingBrightnessMax {
		return fmt.Errorf("holtek: lighting brightness %d must be 0-%d", c.Brightness, LightingBrightnessMax)
	}
	if c.Frequency < 0 || c.Frequency > LightingFrequencyMax {
		return fmt.Errorf("holtek: lighting frequency %d must be 0-%d", c.Frequency, LightingFrequencyMax)
	}
	if c.Length < 0 || c.Length > LightingLengthMax {
		return fmt.Errorf("holtek: lighting length %d must be 0-%d", c.Length, LightingLengthMax)
	}
	return validateRGB("lighting fixed colour", c.FixedColor)
}

// PollingSteps, DPISteps and LightingSteps are the minimal command sequences
// derived from the vendor's full transaction. The vendor writes every block
// on every change; these sequences contain only the blocks that belong to the
// requested feature and still end with the captured 0x08 commit. Minimal-write
// acceptance is not established by the captures and must be verified on
// hardware. The vendor's 0x02 prefix (profile selector/index) is deliberately
// omitted so a write does not address a different onboard profile.
type WriteStep struct {
	// Cmd is the feature-report command byte.
	Cmd byte
	// Data is the six-byte command payload (before padding/checksum).
	Data []byte
	// Block is unencrypted interrupt-OUT block data. It is zero-filled to the
	// next 32-byte boundary. Empty means no OUT transfer.
	Block []byte
	// Step is a human-readable transfer name used in errors.
	Step string
}

// PollingSteps returns the 0x01 command for a polling rate.
func PollingSteps(hz int) ([]WriteStep, error) {
	code, err := PollingRateCode(hz)
	if err != nil {
		return nil, err
	}
	return []WriteStep{{Cmd: CmdPollingRate, Data: []byte{code}, Step: "polling-rate command (0x01)"}}, nil
}

// DPISteps returns the active-stage (0x0b), DPI-colour (0x10 index 1) and DPI
// table (0x11) commands in the order the vendor uses.
func DPISteps(c DPIConfig) ([]WriteStep, error) {
	if err := ValidateDPIConfig(c); err != nil {
		return nil, err
	}
	codes := make([]byte, NumDPIStages)
	for i, dpi := range c.Stages {
		code, err := DPIValueCode(dpi)
		if err != nil {
			return nil, err
		}
		codes[i] = code
	}
	colors := make([]byte, 0, NumDPIStages*3)
	for _, rgb := range c.Colors {
		colors = append(colors, byte(rgb[0]), byte(rgb[1]), byte(rgb[2]))
	}
	return []WriteStep{
		{Cmd: CmdActiveDPIStage, Data: []byte{byte(c.ActiveStage)}, Step: "active DPI-stage command (0x0b)"},
		{Cmd: CmdWriteBlock0, Data: []byte{1, byte(len(colors))}, Block: colors, Step: "DPI stage colour block (0x10 index 1)"},
		{Cmd: CmdWriteDPITable, Data: []byte{byte(c.StageCount), NumDPIStages}, Block: codes, Step: "DPI table (0x11)"},
	}, nil
}

// LightingSteps returns the fixed RGB (0x0c) and lighting (0x0d) commands.
func LightingSteps(c LightingConfig) ([]WriteStep, error) {
	if err := ValidateLightingConfig(c); err != nil {
		return nil, err
	}
	payload := LightingPayload(c)
	return []WriteStep{
		{Cmd: CmdFixedColor, Data: []byte{byte(c.FixedColor[0]), byte(c.FixedColor[1]), byte(c.FixedColor[2])}, Step: "fixed lighting colour (0x0c)"},
		{Cmd: CmdLighting, Data: payload[:], Step: "lighting command (0x0d)"},
	}, nil
}

// LightingPayload returns the three 0x0d data bytes for a configuration. The
// rules are the vendor encoder's mode switch (appendices in
// docs/usb-protocol.md) and are verified against captures 33-58.
func LightingPayload(c LightingConfig) [3]byte {
	colorMode := byte(0)
	if c.LoopColor {
		colorMode = 2
	}
	var p1, p2 byte
	switch c.Mode {
	case 0:
		p1, p2 = 0, 0
	case 1: // Standard
		p1, p2 = byte(c.Brightness), colorMode
	case 2: // Breathing
		p1, p2 = byte(c.Frequency), colorMode
	case 3, 4: // Neon, Wave
		p1, p2 = byte(c.Frequency), byte(c.Brightness)
	case 5: // Key reaction
		p1, p2 = byte(c.Brightness), colorMode
	case 6, 7: // Trailing, Drag back and forth
		p1, p2 = byte(LightingLengthMax-c.Length), colorMode
	case 8: // Slide: colour is only a boolean in this command
		loop := byte(0)
		if c.LoopColor {
			loop = 1
		}
		p1, p2 = byte(c.Brightness), loop
	case 9: // YO-YO: low nibble colour, high nibble inverted length
		p1, p2 = byte(c.Brightness), colorMode|byte((LightingLengthMax-c.Length)<<4)
	case 10: // Marbles: inverted length in byte 2, no colour mode
		p1, p2 = byte(c.Brightness), byte(LightingLengthMax-c.Length)
	case 11: // Flying star
		p1, p2 = byte(c.Brightness), colorMode
	default:
		p1, p2 = 0, 0
	}
	return [3]byte{byte(c.Mode), p1, p2}
}
