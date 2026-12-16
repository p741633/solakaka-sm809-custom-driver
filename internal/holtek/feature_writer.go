package holtek

import (
	"context"
	"errors"
	"time"
)

// beginFeatureConfig performs the captured 0x83/GET_REPORT read handshake and
// the 0x03 token echo, returning the key accepted by the device.
func beginFeatureConfig(ctx context.Context, t Transport, delay time.Duration) (Key, error) {
	if t == nil {
		return Key{}, errors.New("holtek: nil transport")
	}
	if err := ctx.Err(); err != nil {
		return Key{}, err
	}
	key, token, err := ProbeKey(t, KeyCandidates())
	if err != nil {
		return Key{}, &StepError{Step: "configuration handshake (0x83 read request)", Err: err}
	}
	if setter, ok := t.(cipherKeySetter); ok {
		setter.SetCipherKey(key)
	}
	if err := AcknowledgeHandshake(t, key, token); err != nil {
		return Key{}, &StepError{Step: "configuration handshake (0x03 token echo)", Err: err}
	}
	if err := sleepContext(ctx, delay); err != nil {
		return Key{}, &StepError{Step: "delay after the configuration handshake", Err: err}
	}
	return key, nil
}

// sendFeatureData builds and sends one feature report with the detected key
// and is followed by the vendor's inter-transfer delay.
func sendFeatureData(ctx context.Context, t Transport, key Key, cmd byte, data []byte, delay time.Duration, step string) error {
	packet, err := CommandWithKey(cmd, data, key)
	if err != nil {
		return err
	}
	if err := t.SetFeature(packet); err != nil {
		return &StepError{Step: step, Err: err}
	}
	if err := sleepContext(ctx, delay); err != nil {
		return &StepError{Step: "delay after " + step, Err: err}
	}
	return nil
}

// sendOutputBlock sends the block as one or more 32-byte interrupt OUT
// transfers, zero-filling the final transfer exactly as the vendor driver
// does (24-byte colour blocks become one 32-byte OUT with 8 zero bytes, an
// 8-byte DPI block becomes one 32-byte OUT with 24 zero bytes).
func sendOutputBlock(ctx context.Context, t Transport, block []byte, delay time.Duration, step string) error {
	if len(block) == 0 {
		return nil
	}
	padded := block
	if rem := len(block) % OutputSize; rem != 0 {
		padded = make([]byte, len(block)+(OutputSize-rem))
		copy(padded, block)
	}
	for off := 0; off < len(padded); off += OutputSize {
		chunk := padded[off : off+OutputSize]
		if err := t.WriteOutput(chunk); err != nil {
			return &StepError{Step: step, Err: err}
		}
		if err := sleepContext(ctx, delay); err != nil {
			return &StepError{Step: "delay after " + step, Err: err}
		}
	}
	return nil
}

// writeSteps sends the feature report for each step, followed by its output
// block when present, and finally the captured 0x08 commit.
func writeSteps(ctx context.Context, t Transport, key Key, steps []WriteStep, delay time.Duration) error {
	for _, step := range steps {
		if err := sendFeatureData(ctx, t, key, step.Cmd, step.Data, delay, step.Step); err != nil {
			return err
		}
		if len(step.Block) > 0 {
			if err := sendOutputBlock(ctx, t, step.Block, delay, step.Step+" output"); err != nil {
				return err
			}
		}
	}
	commit, err := CommandWithKey(CmdCommitTable, []byte{0xaa, 0xcc, 0xee}, key)
	if err != nil {
		return err
	}
	if err := t.SetFeature(commit); err != nil {
		return &StepError{Step: "configuration commit (0x08)", Err: err}
	}
	return nil
}

// WritePollingRate sends the captured 0x01 command and commits.
//
// Only the polling-rate command is sent; the vendor driver also writes every
// other configuration block on each action. The firmware has no read-back and
// minimal write acceptance is not established by the captures, so success
// means only that the USB transfers completed.
func WritePollingRate(ctx context.Context, t Transport, hz int, delay time.Duration) error {
	steps, err := PollingSteps(hz)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	key, err := beginFeatureConfig(ctx, t, delay)
	if err != nil {
		return err
	}
	return writeSteps(ctx, t, key, steps, delay)
}

// WriteDPIConfig sends the active-stage, DPI-colour and DPI-table blocks and
// commits. It does not touch polling, lighting or button tables. The vendor's
// 0x02 prefix and the still-uncaptured high-range mask command (0x07) are not
// sent; captures 59-62 show that the official driver writes the full DPI
// range through this command alone, so the encoder covers 100..24000. See
// docs/usb-protocol/README.md.
func WriteDPIConfig(ctx context.Context, t Transport, cfg DPIConfig, delay time.Duration) error {
	steps, err := DPISteps(cfg)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	key, err := beginFeatureConfig(ctx, t, delay)
	if err != nil {
		return err
	}
	return writeSteps(ctx, t, key, steps, delay)
}

// WriteLighting sends the fixed-colour and lighting commands and commits. It
// does not rewrite the vendor's 8-colour cycle palette (0x10 index 0) or the
// DPI, polling or button blocks.
func WriteLighting(ctx context.Context, t Transport, cfg LightingConfig, delay time.Duration) error {
	steps, err := LightingSteps(cfg)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	key, err := beginFeatureConfig(ctx, t, delay)
	if err != nil {
		return err
	}
	return writeSteps(ctx, t, key, steps, delay)
}
