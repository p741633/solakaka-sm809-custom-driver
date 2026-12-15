# Test results — capture 00–92 pass

Date: 2026-12-15

Environment: Linux, Go `go1.24.5 linux/amd64`, TShark 5.0.0 for the capture
inspection. The supplied USBPcap files are in `usbpcap/`.

The default `~/.cache/go-build` path was read-only in this environment, so the
Go build cache was placed in a writable temporary directory:

```bash
GOCACHE="$(mktemp -d)" go test ./...
```

## Automated results

| Command | Result |
|---|---|
| `go test ./...` | **pass** — all packages |
| `go test -race ./...` | **pass** — all packages |
| `go vet ./...` | **pass** |
| `go build -o /tmp/solakaka-sm809 ./cmd/solakaka-sm809` | **pass** |

## New capture-audit tests

| Test | Result | What it proves |
|---|---|---|
| `TestCapture00IsEnumerationOnly` | pass | Capture 00 contains the target device descriptor (`04d9:a09f`, bcdDevice `03.01`) and no configuration `SET_REPORT`. |
| `TestAllCaptureTransactionsUseOnlyCapturedCommands` | pass | All 94 action files and 96 transactions use the captured 15-command/11-OUT-block sequence and only the captured command allow-list. Captures 19 and 80 contain exactly two transactions each. |
| `TestCaptures76To92DoNotChangeTheConfigurationPayload` | pass | All 18 files numbered 76–92 are byte-identical to the capture-76 baseline. The vendor Mouse-page settings do not reach the USB configuration channel. |
| `TestUncapturedVendorCommandsAreBlocked` | pass | The command builders reject `0x04`, `0x07`, `0x8b`, `0x00`, `0x05`, `0x99`; every captured command ID remains constructible. |

The existing cipher, payload, DPI, polling, lighting, button-table, profile,
store, USB descriptor, device-gating, mock, API, OS-settings and capability
tests also pass as part of `go test ./...`.

## Capture audit summary

- 95 files present, 00–92; 79 absent; 12 duplicated twice; 78 duplicated three
  times.
- 00 enumeration/descriptors only; 94 action files; 96 full transactions.
- Every configuration feature report decrypts with `FB1570` and a valid
  checksum.
- Command IDs found: `01 02 03 08 0b 0c 0d 10 11 12 83` only.
- `0x04`, `0x07`, `0x8b` are absent as command IDs in every file.
- All 18 files in 76–92 have identical feature reports and OUT blocks to
  capture 76.

## Tests not performed

### Physical hardware

None of the configuration writes were run on a physical SM809 Pro in this
pass. The following remain **not hardware verified**:

The target was physically reachable and passed the read-only checks in this
pass:

- `lsusb -d 04d9:a09f` reported bus 5, device 6.
- `--diagnostics` resolved the sysfs device `5-4`, manufacturer `E-Signal`,
  product `USB Gaming Mouse`, bcdDevice `03.01`, and the USBFS node
  `/dev/bus/usb/005/006`. It read the **28-byte interface-2 report
  descriptor** through USBFS (`06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08
  95 20 09 21 91 02 09 22 95 08 b1 02 c0`) and reported compatibility
  `verified`, udev installed, and `writeGate: ready` with the note that future
  writes still require confirmation.
- `--read-feature` completed a **GET_REPORT-only** diagnostic. Wire
  `2728f5fff00d6676` decrypts to all zeros with `FB1570`; its checksum is
  invalid and it is not interpreted as configuration.
- `--probe-handshake` sent the **read-only** `0x83` request followed by
  GET_REPORT. Wire `2528f5ff04faf6ee` decrypts to `83 02 0f f2 40 00 00 00`;
  the service reported `state: key-confirmed`, key `FB1570`, token
  `020ff2400000`, and `transferCompleted: true`. It did **not** send the `0x03`
  token echo, any configuration block, the `0x02` prefix or the `0x08` commit.

No configuration write was attempted after these checks, because the mouse's
current configuration cannot be read back or backed up and the feature-only
write sequence is exactly the untested behavior. The device was left
untouched. The list below is therefore still open:

- Button-table writes and reconnection persistence.
- DPI value writes, including 8,000, 12,000, 16,000 and 24,000 DPI, and
  whether 24,000 behaves differently from 12,000.
- Minimal feature-only DPI, polling-rate and lighting writes (the vendor
  captures always write every block).
- Polling-rate value effect measured from evdev.
- Lighting modes, YO-YO/Marbles speed, brightness and colour effects.
- Persistence of any setting after unplug/reconnect.
- Key response and lift-off/distance: no USB command is established; they
  cannot be tested as firmware values.
- Configuration read-back: no command exists; it cannot be tested.

The exact procedure and recording requirements are in
[`HARDWARE_VERIFICATION.md`](HARDWARE_VERIFICATION.md). Do not mark these
tests passed on the basis of a USB transfer completing or a mock backend.

### Interactive GUI

The embedded web assets were built and their automated tests passed. An
interactive KDE session was not used for this pass; the new UI text and the
capability matrix are covered by source/automated checks, not by a new
screenshot or pointer-behaviour measurement.

## Failed tests

None in the automated suite. The only environment note is the read-only
default Go build cache, which was replaced with a checkout-local cache as
shown above.
