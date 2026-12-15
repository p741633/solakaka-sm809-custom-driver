package holtek

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Transport is the narrow hardware surface needed by the configuration
// writer. The real implementation is Linux USBFS; tests use an in-memory
// transport.
type Transport interface {
	SetFeature(packet Packet) error
	// GetFeature reads the 8-byte feature report that answers the preceding
	// 0x83 read request. The vendor driver always follows 0x83 with
	// GET_REPORT (capture 01 frames 37-40).
	GetFeature() (Packet, error)
	WriteOutput(data []byte) error
}

// ErrHandshake is returned when no candidate key produced the 0x83 handshake
// response. In that case no configuration packet has been sent.
var ErrHandshake = errors.New("holtek: configuration handshake was not acknowledged")

// cipherKeySetter lets a transport decode packets for logging with the key
// that the device actually accepted. It is optional.
type cipherKeySetter interface {
	SetCipherKey(Key)
}

// KeyCandidates returns the key search order. The target firmware's key is
// tried first; the published Argus reference key is kept as an explicit
// fallback so the application can also talk to a sibling 04d9:a09f build.
func KeyCandidates() []Key { return []Key{TargetKey, ReferenceKey} }

// ProbeKey sends the observed 0x83 read request and reads the 8-byte feature
// report. It does not send 0x03 or any configuration block. A response is
// accepted only when it decrypts to the 0x83 command and the expected zero
// trailing byte; the captured reply does not carry a valid checksum, so the
// checksum is deliberately not used as an acceptance test.
func ProbeKey(t Transport, candidates []Key) (Key, [6]byte, error) {
	probe, err := ProbeKeyDetailed(t, candidates)
	if err != nil {
		return Key{}, [6]byte{}, err
	}
	return probe.Key, probe.Token, nil
}

// KeyProbe is the evidence returned by a successful read handshake.
type KeyProbe struct {
	Key   Key
	Token [6]byte
	Wire  Packet
	Plain Packet
}

// ProbeKeyDetailed is ProbeKey with the wire reply and decrypted bytes kept
// for diagnostics.
func ProbeKeyDetailed(t Transport, candidates []Key) (KeyProbe, error) {
	if t == nil {
		return KeyProbe{}, errors.New("holtek: nil transport")
	}
	if len(candidates) == 0 {
		candidates = KeyCandidates()
	}
	for _, key := range candidates {
		request, err := CommandWithKey(CmdReadHandshake, nil, key)
		if err != nil {
			return KeyProbe{}, err
		}
		if err := t.SetFeature(request); err != nil {
			return KeyProbe{}, err
		}
		response, err := t.GetFeature()
		if err != nil {
			return KeyProbe{}, err
		}
		plain := DecryptWithKey(response, key)
		if plain[0] != CmdReadHandshake || plain[7] != 0x00 {
			continue
		}
		var token [6]byte
		copy(token[:], plain[1:7])
		return KeyProbe{Key: key, Token: token, Wire: response, Plain: plain}, nil
	}
	return KeyProbe{}, ErrHandshake
}

// AcknowledgeHandshake echoes the six token bytes with the 0x03 command, as
// the official driver does at capture 01 frame 41.
func AcknowledgeHandshake(t Transport, key Key, token [6]byte) error {
	ack, err := CommandWithKey(CmdWriteToken, token[:], key)
	if err != nil {
		return err
	}
	return t.SetFeature(ack)
}

// StepError identifies the transfer during which a write failed.
type StepError struct {
	Step string
	Err  error
}

func (e *StepError) Error() string {
	return fmt.Sprintf("holtek: %s failed: %v", e.Step, e.Err)
}

func (e *StepError) Unwrap() error { return e.Err }

// WriteLayer performs the sequence established by the target captures:
//
//	0x83 handshake read request, GET_REPORT token, 0x03 token echo,
//	0x12 button-table header, two 32-byte output reports, 0x08 commit.
//
// The unknown 0x02/0x01/0x0b/0x0c/0x0d/0x10/0x11 commands that the vendor
// driver also sends before the table blocks are deliberately not sent: they
// carry other configuration and their full semantics are not established.
// No 0x02/0x01/0x0b/0x0c command is required by the Argus reference's known
// button-table write, and no configuration field other than the selected
// layer is addressed by this sequence.
//
// It deliberately has no automatic retry: if a transfer fails after a partial
// sequence the device state is unknown, and silently replaying commits would
// cause unnecessary flash writes.
func WriteLayer(ctx context.Context, t Transport, layer int, table Table, delay time.Duration) error {
	if t == nil {
		return errors.New("holtek: nil transport")
	}
	if err := ValidateLayer(layer); err != nil {
		return err
	}
	if err := ValidateForWrite(table); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	key, token, err := ProbeKey(t, KeyCandidates())
	if err != nil {
		return &StepError{Step: "configuration handshake (0x83 read request)", Err: err}
	}
	if setter, ok := t.(cipherKeySetter); ok {
		setter.SetCipherKey(key)
	}
	if err := AcknowledgeHandshake(t, key, token); err != nil {
		return &StepError{Step: "configuration handshake (0x03 token echo)", Err: err}
	}
	if err := sleepContext(ctx, delay); err != nil {
		return &StepError{Step: "delay after the configuration handshake", Err: err}
	}

	header, err := CommandWithKey(CmdWriteTableHeader, []byte{byte(layer), TableSize}, key)
	if err != nil {
		return err
	}
	if err := t.SetFeature(header); err != nil {
		return &StepError{Step: "button-table header", Err: err}
	}
	if err := sleepContext(ctx, delay); err != nil {
		return &StepError{Step: "delay after the button-table header", Err: err}
	}

	raw := table.Bytes()
	if err := t.WriteOutput(raw[:OutputSize]); err != nil {
		return &StepError{Step: "button-table first 32 bytes", Err: err}
	}
	if err := sleepContext(ctx, delay); err != nil {
		return &StepError{Step: "delay after the first output report", Err: err}
	}
	if err := t.WriteOutput(raw[OutputSize:]); err != nil {
		return &StepError{Step: "button-table second 32 bytes", Err: err}
	}
	if err := sleepContext(ctx, delay); err != nil {
		return &StepError{Step: "delay before the button-table commit", Err: err}
	}

	commit, err := CommandWithKey(CmdCommitTable, []byte{0xaa, 0xcc, 0xee}, key)
	if err != nil {
		return err
	}
	if err := t.SetFeature(commit); err != nil {
		return &StepError{Step: "button-table commit", Err: err}
	}
	return nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
