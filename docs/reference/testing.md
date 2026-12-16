# Testing

The automated tests separate four kinds of evidence:

1. **Protocol and application logic** exercised by unit tests.
2. **USB-interface integration** exercised with a mock backend and injected
   faults.
3. **Desktop integration** exercised with the real KDE Plasma Wayland session.
4. **Physical mouse behaviour** — read-only checks only, so far.

Read-only hardware checks and physical write procedures are in
[../hardware/verification.md](../hardware/verification.md). Recorded run
results are in [test-results.md](test-results.md). This document describes the
automated suite and its limits.

## 1. Run the automated tests

```bash
go test ./...
go test -race ./...
go vet ./...
```

The suite needs the usual build dependencies (`go`, `gcc`, `pkgconf`, GTK 3 and
WebKitGTK 4.1) because `go test ./...` also builds the desktop entry point. It
does not need a mouse, udev access, root, network or a display. It does need
the files under `usbpcap/`, which are test fixtures.

The default Go build cache can be read-only in a sandbox. Use a writable cache
when needed:

```bash
GOCACHE="$(mktemp -d)" go test ./...
```

## 2. Test packages

| Package | What it covers |
|---|---|
| `internal/holtek` | Target and Argus cipher vectors, checksums, packet build/decrypt, malformed-packet rejection, `0x83` handshake/key detection/fallback/token echo, write sequence and step errors, cancellation before and after a transfer, table parsing, safety rules, captured factory defaults, locked-button validation, physical button mapping, unknown-code preservation, slot diffs, action catalog evidence, DPI/polling/lighting encoders, the captured default DPI table, 3200→3300, the four polling rates, all twelve lighting mode/parameter combinations, RGB validation, feature-only write sequences, the full 100–24,000 DPI range, the captured-command allow-list, and direct USBPcap parsing/decryption of every file 00–94 (enumeration-only 00, all 94 action files and 96 vendor transactions, high-DPI tables, profile switches, YO-YO/Marbles and the matching configuration transactions in the Mouse-page captures 76–93). |
| `internal/store` | Schema/version guard, atomic writes, create/save/rename/duplicate/delete/reset, last-profile guard, import/export, backup/restore, theme persistence, journal replacement, legacy profile field handling, migration of pre-feature profiles, performance/lighting round-trip and high-DPI range-crossing preservation. |
| `internal/usb` | USBFS struct sizes, descriptor parsing of the captured target blob, interface/endpoint helpers and sysfs HID report-descriptor lookup. |
| `internal/device` | Mock scan, automatic selection only for one device, multiple-device selection, verification cache, disconnect/reconnect invalidation, gates, write failure propagation, polling cancellation, read-only feature-report and handshake-probe gates, hardware/short/valid response decoding, mock no-bytes behaviour, and feature-write gate and validation. |
| `internal/platform` | KDE/KWin D-Bus bridge selection, property parsing, validation, read-back, double-click configuration and notification, using a fake command runner. |
| `internal/app` | Token auth, API profile lifecycle, no startup write, required acknowledgement, active-profile guard, mock write outcome, write-failure classification, export/import, theme, OS-settings endpoints, capability matrix, feature defaults/capabilities and feature-apply endpoints. |
| `web` | Embedded UI invariants: no removed macro feature, no removed layer selector, the local mouse photograph and marker mapping, and the global header profile selector. |

The capture audit is not a hand-picked fixture.
`TestAllCaptureTransactionsUseOnlyCapturedCommands` reads every
`usbpcap/*.pcapng`, resolves the target by its `0x83` handshake, decrypts each
feature report with `FB1570`, requires the captured 15-command/11-OUT-block
sequence, and counts the expected 94 action files and 96 transactions (19 and
81 contain two each).
`TestCaptures76To93DoNotChangeTheConfigurationPayload` requires the decoded
configuration transactions in all 18 files numbered 76–93 to match the
capture-76 transaction, which is the evidence that the vendor Mouse-page
settings are host-level.
`TestUncapturedVendorCommandsAreBlocked` verifies that the command builders
reject `0x04`, `0x07`, `0x8b` and identifiers outside the captured allow-list.

The mock backend is selected only by an explicit test, `--mock` or
`SM809_MOCK=1`. The UI marks it as **Demo**, and its write outcomes are marked
as mock. No normal run silently falls back to a mock.

## 3. Integration scenarios exercised with fakes

- Device appears, is auto-selected only when exactly one target is present,
  is verified once and cached.
- Two matching devices are not guessed; the user must select one.
- Disconnect clears the compatibility cache and selected device; reconnect
  forces a fresh read-only verification.
- A write is rejected while the compatibility gate is not open.
- A step failure (header, output or commit) is wrapped with its stage.
- A context cancellation after the header is not reported as “nothing was
  sent”; it becomes a partial-sequence failure with unknown state.
- A mid-sequence failure is reported by the API as
  `write-failed-device-state-unknown`; no journal record is created.
- A write requires acknowledgement and the active profile.
- Startup, scanning, verification and profile selection never call the write
  backend.
- The read-only `0x83` handshake probe is blocked while the compatibility gate
  is closed. A failed handshake is reported as a `StepError` before any
  header, output transfer or commit; a device that accepts only the Argus key
  is detected by the fallback candidate.

These are not substitutes for physical tests.

## 4. Desktop and UI evidence

Recorded runs exercised:

- the native KDE Plasma 6.8.4 Wayland session with the real application;
- the local API and 2-second state polling;
- profile creation, theme switching and mock writes through the embedded UI;
- the real KDE/KWin pointer-settings API;
- the Keys page's mouse photograph, marker mapping, locked buttons and
  selection behaviour at several window sizes.

The native window, X11/XWayland workaround and KDE integration are described in
[../gui/README.md](../gui/README.md). Automated tests assert UI asset
invariants; they do not replace manual interaction checks.

## 5. Known test limitations

- The mock backend and fake transport exercise validation, protocol encoders
  and write-sequence logic, but not USB timing, endpoint stalls, flash latency
  or firmware acceptance.
- The interface-2 HID report descriptor was physically read and matched. The
  read-only `0x83`/GET_REPORT handshake was physically performed and confirmed
  the target key.
- The configuration-write path (`0x03` echo, `0x12` block, `0x08` commit) has
  not been physically exercised. No physical write has been recorded.
- The target key, handshake and full vendor configuration write are known from
  the official-driver captures in `usbpcap/`; they do not prove that this
  application's reduced single-block or feature-only sequences are accepted by
  the firmware.
- The captured high-DPI writes use only the standard `0x11` table; the vendor
  `0x07` high-range flag command is absent from every capture.
- A mid-sequence failure's effect on the mouse's flash is unknown and is
  intentionally reported as unknown.
- The automated suite does not cover physical cursor movement, measured
  polling rate, lighting appearance or reconnect persistence.

## 6. Adding tests

- Protocol changes belong in `internal/holtek` and should use the capture
  files rather than a hand-copied fixture when possible.
- Device-gating and write-failure changes belong in `internal/device` with
  fakes or the mock backend.
- API, profile and capability changes belong in `internal/app`; keep the
  acknowledgement and active-profile guards covered.
- Decoder changes need known-vector tests and, when a capture exists, a test
  that parses that capture directly.
- Update this document and [../hardware/README.md](../hardware/README.md) when
  a test changes the verification status of a feature.

Protocol validation on physical hardware is described in
[../hardware/verification.md](../hardware/verification.md). Do not mark a
feature hardware-verified from a unit test, mock run or completed USB transfer.
