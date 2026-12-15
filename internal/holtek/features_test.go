package holtek

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestDPICodesMatchCapturedTables(t *testing.T) {
	cases := []struct {
		dpi  int
		code byte
	}{
		{1000, 0x0b}, {1600, 0x12}, {2400, 0x1b}, {3200, 0x26},
		{3300, 0x27}, {4800, 0x39}, {6400, 0x4c}, {12000, 0x8f},
		{16000, 0x5f}, {22800, 0x88}, {24000, 0x8f},
	}
	for _, tc := range cases {
		got, err := DPIValueCode(tc.dpi)
		if err != nil {
			t.Errorf("DPIValueCode(%d): %v", tc.dpi, err)
			continue
		}
		if got != tc.code {
			t.Errorf("DPIValueCode(%d) = %#02x, want %#02x", tc.dpi, got, tc.code)
		}
	}
	// Capture 19's 0x11 table for the default profile.
	var got []byte
	for _, dpi := range DefaultDPIStageValues {
		code, err := DPIValueCode(dpi)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, code)
	}
	want := []byte{0x0b, 0x12, 0x1b, 0x26, 0x39, 0x4c, 0x8f, 0x88}
	if !bytes.Equal(got, want) {
		t.Fatalf("default DPI table = %x, want %x", got, want)
	}
}

func TestDPICodeCandidatesDocumentHighRangeAlias(t *testing.T) {
	got := DPICodeCandidates(0x88)
	want := []int{11400, 22800}
	if len(got) != len(want) {
		t.Fatalf("DPI candidates for 0x88 = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("DPI candidates for 0x88 = %v, want %v", got, want)
		}
	}
	if got := DPICodeCandidates(0x26); len(got) != 1 || got[0] != 3200 {
		t.Fatalf("DPI candidates for 0x26 = %v, want [3200]", got)
	}
	// Captures 59-61 show the high-range alias directly: 24000 and 12000
	// share 0x8f, and 16000 shares 0x5f with 8000.
	if got := DPICodeCandidates(0x8f); len(got) != 2 || got[0] != 12000 || got[1] != 24000 {
		t.Fatalf("DPI candidates for 0x8f = %v, want [12000 24000]", got)
	}
	if got := DPICodeCandidates(0x5f); len(got) != 2 || got[0] != 8000 || got[1] != 16000 {
		t.Fatalf("DPI candidates for 0x5f = %v, want [8000 16000]", got)
	}
}

func TestDPIValidationRejectsUnsupportedValues(t *testing.T) {
	cfg := DefaultPerformanceConfig().DPI
	for _, dpi := range []int{0, 50, 1050, 24100, -100} {
		c := cfg
		c.Stages[0] = dpi
		if err := ValidateDPIConfig(c); err == nil {
			t.Errorf("DPI %d was accepted", dpi)
		}
	}
	c := cfg
	c.StageCount = 3
	c.ActiveStage = 4
	if err := ValidateDPIConfig(c); err == nil {
		t.Fatal("active stage above the stage count was accepted")
	}
	c = cfg
	c.Colors[3] = [3]int{256, 0, 0}
	if err := ValidateDPIConfig(c); err == nil {
		t.Fatal("out-of-range RGB channel was accepted")
	}
}

func TestDPIValidationAcceptsHighValuesAndRangeCrossing(t *testing.T) {
	// Captures 59-62 change stage 2 between 1500, 24000, 16000, 12000 and
	// 1600 DPI using only the 0x11 table. The full 100..24000 range is valid.
	for _, dpi := range []int{1500, 24000, 16000, 12000, 1600} {
		cfg := DefaultPerformanceConfig().DPI
		cfg.Stages[1] = dpi
		if err := ValidateDPIConfig(cfg); err != nil {
			t.Errorf("captured high-range DPI %d rejected: %v", dpi, err)
		}
	}
}

func TestPollingRateCodec(t *testing.T) {
	cases := map[int]byte{125: 8, 250: 4, 500: 2, 1000: 1}
	for hz, want := range cases {
		got, err := PollingRateCode(hz)
		if err != nil || got != want {
			t.Errorf("PollingRateCode(%d) = %#02x, %v; want %#02x", hz, got, err, want)
		}
		back, err := PollingRateFromCode(want)
		if err != nil || back != hz {
			t.Errorf("PollingRateFromCode(%#02x) = %d, %v; want %d", want, back, err, hz)
		}
	}
	for _, hz := range []int{0, 2000, 4000, 8000} {
		if _, err := PollingRateCode(hz); err == nil {
			t.Errorf("unsupported polling rate %d accepted", hz)
		}
	}
	if _, err := PollingRateFromCode(0); err == nil {
		t.Fatal("unknown polling code accepted")
	}
}

func TestLightingPayloadMatchesCapturePairs(t *testing.T) {
	// cfg is the state after each labelled capture. The expected bytes are
	// the three 0x0d data bytes in that capture.
	base := DefaultLightingConfig()
	cases := []struct {
		name string
		mod  func(*LightingConfig)
		want [3]byte
	}{
		{"off", func(c *LightingConfig) { c.Mode = 0 }, [3]byte{0x00, 0x00, 0x00}},
		{"standard loop high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.LoopColor = 1, 255, true
		}, [3]byte{0x01, 0xff, 0x02}},
		{"standard fixed high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.LoopColor = 1, 255, false
		}, [3]byte{0x01, 0xff, 0x00}},
		{"standard fixed low", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.LoopColor = 1, 0, false
		}, [3]byte{0x01, 0x00, 0x00}},
		{"standard loop middle", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.LoopColor = 1, 0x7e, true
		}, [3]byte{0x01, 0x7e, 0x02}},
		{"breathing fast loop", func(c *LightingConfig) {
			c.Mode, c.Frequency, c.LoopColor = 2, 4, true
		}, [3]byte{0x02, 0x04, 0x02}},
		{"neon fast high", func(c *LightingConfig) {
			c.Mode, c.Frequency, c.Brightness = 3, 4, 255
		}, [3]byte{0x03, 0x04, 0xff}},
		{"wave slow high", func(c *LightingConfig) {
			c.Mode, c.Frequency, c.Brightness = 4, 0, 255
		}, [3]byte{0x04, 0x00, 0xff}},
		{"wave fast high", func(c *LightingConfig) {
			c.Mode, c.Frequency, c.Brightness = 4, 4, 255
		}, [3]byte{0x04, 0x04, 0xff}},
		{"key reaction loop high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.LoopColor = 5, 255, true
		}, [3]byte{0x05, 0xff, 0x02}},
		{"key reaction fixed high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.LoopColor = 5, 255, false
		}, [3]byte{0x05, 0xff, 0x00}},
		{"trailing short fixed", func(c *LightingConfig) {
			c.Mode, c.Length, c.LoopColor = 6, 0, false
		}, [3]byte{0x06, 0x04, 0x00}},
		{"trailing long fixed", func(c *LightingConfig) {
			c.Mode, c.Length, c.LoopColor = 6, 4, false
		}, [3]byte{0x06, 0x00, 0x00}},
		{"trailing long loop", func(c *LightingConfig) {
			c.Mode, c.Length, c.LoopColor = 6, 4, true
		}, [3]byte{0x06, 0x00, 0x02}},
		{"drag long loop", func(c *LightingConfig) {
			c.Mode, c.Length, c.LoopColor = 7, 4, true
		}, [3]byte{0x07, 0x00, 0x02}},
		{"slide loop high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.LoopColor = 8, 255, true
		}, [3]byte{0x08, 0xff, 0x01}},
		{"yoyo fast loop high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.Frequency, c.LoopColor = 9, 255, 4, true
		}, [3]byte{0x09, 0xff, 0x02}},
		{"yoyo slow fixed high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.Frequency, c.LoopColor = 9, 255, 0, false
		}, [3]byte{0x09, 0xff, 0x40}},
		{"yoyo freq 3 loop high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.Frequency, c.LoopColor = 9, 255, 3, true
		}, [3]byte{0x09, 0xff, 0x12}},
		{"marbles fast high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.Frequency = 10, 255, 4
		}, [3]byte{0x0a, 0xff, 0x00}},
		{"marbles slow high", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.Frequency = 10, 255, 0
		}, [3]byte{0x0a, 0xff, 0x04}},
		{"flying star high loop", func(c *LightingConfig) {
			c.Mode, c.Brightness, c.LoopColor = 11, 255, true
		}, [3]byte{0x0b, 0xff, 0x02}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := base
			tc.mod(&c)
			if err := ValidateLightingConfig(c); err != nil {
				t.Fatal(err)
			}
			if got := LightingPayload(c); got != tc.want {
				t.Fatalf("payload = %02x %02x %02x, want %02x %02x %02x", got[0], got[1], got[2], tc.want[0], tc.want[1], tc.want[2])
			}
		})
	}
}

func TestLightingValidation(t *testing.T) {
	c := DefaultLightingConfig()
	c.Mode = 12
	if err := ValidateLightingConfig(c); err == nil {
		t.Fatal("unknown lighting mode accepted")
	}
	for _, mutate := range []func(*LightingConfig){
		func(c *LightingConfig) { c.Brightness = 256 },
		func(c *LightingConfig) { c.Frequency = 5 },
		func(c *LightingConfig) { c.Length = -1 },
		func(c *LightingConfig) { c.FixedColor = [3]int{0, 0, 256} },
	} {
		c := DefaultLightingConfig()
		mutate(&c)
		if err := ValidateLightingConfig(c); err == nil {
			t.Fatalf("invalid lighting config accepted: %+v", c)
		}
	}
}

func TestDPISTepsMatchCapturedHeaderAndBlock(t *testing.T) {
	cfg := DefaultPerformanceConfig().DPI
	steps, err := DPISteps(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 {
		t.Fatalf("got %d DPI steps, want 3", len(steps))
	}
	if steps[0].Cmd != 0x0b || !bytes.Equal(steps[0].Data, []byte{2}) {
		t.Fatalf("active-stage step = %#x %x", steps[0].Cmd, steps[0].Data)
	}
	if steps[1].Cmd != 0x10 || !bytes.Equal(steps[1].Data, []byte{1, 24}) {
		t.Fatalf("colour header = %#x %x", steps[1].Cmd, steps[1].Data)
	}
	if len(steps[1].Block) != 24 {
		t.Fatalf("colour block length = %d", len(steps[1].Block))
	}
	if steps[2].Cmd != 0x11 || !bytes.Equal(steps[2].Data, []byte{8, 8}) {
		t.Fatalf("DPI header = %#x %x", steps[2].Cmd, steps[2].Data)
	}
	if want := []byte{0x0b, 0x12, 0x1b, 0x26, 0x39, 0x4c, 0x8f, 0x88}; !bytes.Equal(steps[2].Block, want) {
		t.Fatalf("DPI block = %x, want %x", steps[2].Block, want)
	}
}

func TestFeatureWriteSequences(t *testing.T) {
	t.Run("polling", func(t *testing.T) {
		tr := &recordingTransport{}
		if err := WritePollingRate(t.Context(), tr, 500, 0); err != nil {
			t.Fatal(err)
		}
		if got := featureCommands(t, tr); !bytes.Equal(got, []byte{0x83, 0x03, 0x01, 0x08}) {
			t.Fatalf("commands = %x", got)
		}
		if len(tr.data) != 4 || len(tr.data[2]) != 8 || tr.data[2][1] != 2 {
			t.Fatalf("polling command data = %+v", tr.data)
		}
	})
	t.Run("dpi", func(t *testing.T) {
		tr := &recordingTransport{}
		if err := WriteDPIConfig(t.Context(), tr, DefaultPerformanceConfig().DPI, 0); err != nil {
			t.Fatal(err)
		}
		if got := featureCommands(t, tr); !bytes.Equal(got, []byte{0x83, 0x03, 0x0b, 0x10, 0x11, 0x08}) {
			t.Fatalf("commands = %x", got)
		}
		var outs [][]byte
		for _, d := range tr.data {
			if len(d) == OutputSize {
				outs = append(outs, d)
			}
		}
		if len(outs) != 2 {
			t.Fatalf("got %d output reports, want 2", len(outs))
		}
		if !bytes.Equal(outs[0][:24], flattenColors(DefaultDPIColors)) || !bytes.Equal(outs[0][24:], make([]byte, 8)) {
			t.Fatal("DPI colour output padding or contents differ from the vendor block")
		}
		if !bytes.Equal(outs[1][:8], []byte{0x0b, 0x12, 0x1b, 0x26, 0x39, 0x4c, 0x8f, 0x88}) || !bytes.Equal(outs[1][8:], make([]byte, 24)) {
			t.Fatal("DPI table output padding or contents differ from the vendor block")
		}
	})
	t.Run("lighting", func(t *testing.T) {
		tr := &recordingTransport{}
		if err := WriteLighting(t.Context(), tr, DefaultLightingConfig(), 0); err != nil {
			t.Fatal(err)
		}
		if got := featureCommands(t, tr); !bytes.Equal(got, []byte{0x83, 0x03, 0x0c, 0x0d, 0x08}) {
			t.Fatalf("commands = %x", got)
		}
		if !bytes.Equal(tr.data[2][:4], []byte{0x0c, 0xff, 0, 0}) {
			t.Fatalf("fixed colour = %x", tr.data[2])
		}
		if !bytes.Equal(tr.data[3][:4], []byte{0x0d, 0x04, 0x03, 0xff}) {
			t.Fatalf("lighting = %x", tr.data[3])
		}
	})
}

func TestFeatureWritersRejectInvalidInputBeforeTransfers(t *testing.T) {
	tr := &recordingTransport{}
	if err := WritePollingRate(t.Context(), tr, 2000, 0); err == nil {
		t.Fatal("unsupported polling rate accepted")
	}
	if len(tr.calls) != 0 {
		t.Fatalf("invalid polling reached transport: %v", tr.calls)
	}
	cfg := DefaultLightingConfig()
	cfg.Mode = 99
	tr = &recordingTransport{}
	if err := WriteLighting(t.Context(), tr, cfg, 0); err == nil {
		t.Fatal("invalid lighting mode accepted")
	}
	if len(tr.calls) != 0 {
		t.Fatalf("invalid lighting reached transport: %v", tr.calls)
	}
	tr = &recordingTransport{}
	err := WriteDPIConfig(t.Context(), tr, DefaultPerformanceConfig().DPI, 0)
	if err != nil {
		t.Fatal(err)
	}
	bad := DefaultPerformanceConfig().DPI
	bad.Stages[0] = 1234
	tr = &recordingTransport{}
	if err := WriteDPIConfig(t.Context(), tr, bad, 0); err == nil {
		t.Fatal("non-100-step DPI accepted")
	}
	if len(tr.calls) != 0 {
		t.Fatalf("invalid DPI reached transport: %v", tr.calls)
	}
}

func TestFeatureWritersReportTransferStep(t *testing.T) {
	tr := &recordingTransport{failAt: "commit", err: errors.New("usb timeout")}
	err := WriteLighting(t.Context(), tr, DefaultLightingConfig(), 0)
	if err == nil {
		t.Fatal("expected an error")
	}
	var step *StepError
	if !errors.As(err, &step) {
		t.Fatalf("error %v is not a StepError", err)
	}
	if !strings.Contains(err.Error(), "usb timeout") {
		t.Fatalf("cause was not retained: %v", err)
	}
}

func featureCommands(t *testing.T, tr *recordingTransport) []byte {
	t.Helper()
	var out []byte
	for _, d := range tr.data {
		if len(d) == FeatureSize {
			out = append(out, d[0])
		}
	}
	return out
}

func flattenColors(colors [NumDPIStages][3]int) []byte {
	out := make([]byte, 0, NumDPIStages*3)
	for _, rgb := range colors {
		out = append(out, byte(rgb[0]), byte(rgb[1]), byte(rgb[2]))
	}
	return out
}
