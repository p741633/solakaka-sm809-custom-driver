# Testing

The tests deliberately separate four kinds of evidence:

1. **Protocol and application logic** exercised with unit tests.
2. **USB-interface integration** exercised with a mock backend and injected
   faults.
3. **Desktop integration** exercised with the real KDE Plasma Wayland session.
4. **Physical mouse behavior** — read-only checks were completed on the
   attached target on 2026-12-15: descriptor read, the legacy GET_REPORT-only
   probe, and the observed 0x83/GET_REPORT read handshake. The handshake
   confirmed the cipher key `FB1570`. Configuration writes were deliberately
   not attempted because the mouse's current button table cannot be read or
   backed up. The DPI, polling-rate and lighting write paths added from
   captures 19–92 have protocol/mock tests but have **not** been exercised on
   physical hardware either.

For the physical DPI, polling-rate and lighting procedure, see
[HARDWARE_VERIFICATION.md](HARDWARE_VERIFICATION.md). This file keeps the
general test inventory and the button-table procedure.

## Run the automated tests

```bash
go test ./...
go test -race ./...
go vet ./...
```

The suite needs the usual build dependencies (`go`, `gcc`, `pkgconf`, GTK 3,
WebKitGTK 4.1) because `go test ./...` also builds the desktop entry point.
It does not need a mouse, udev access, root, network or display.

Test packages:

| Package | What it covers |
|---|---|
| `internal/holtek` | Target and Argus cipher vectors, checksums, packet build/decrypt, malformed-packet rejection, 0x83 handshake/key detection/fallback/token echo, write sequence and step errors, cancellation before/after a transfer, table parsing, safety, captured factory defaults, locked-button validation, physical button mapping, unknown-code preservation, slot diffs, action catalog evidence, DPI/polling/lighting encoders, the captured default DPI table, 3200→3300, the four polling rates, all twelve lighting mode/parameter combinations, RGB validation, feature-only write sequences, the full 100–24000 DPI range, the captured-command allow-list, and direct USBPcap parsing/decryption of every file 00–92 (enumeration-only 00, all 94 action files and 96 vendor transactions, high-DPI tables, profile switches, YO-YO/Marbles and the byte-identical Mouse-page captures 76–92) |
| `internal/store` | Schema/version guard, atomic writes, create/save/rename/duplicate/delete/reset, last-profile guard, import/export, backup/restore, theme persistence, journal replacement, legacy profile field handling, migration of pre-feature profiles, performance/lighting round-trip, high-DPI range-crossing preservation |
| `internal/usb` | USBFS struct sizes, descriptor parsing of the captured target blob, interface/endpoint helpers, sysfs HID report-descriptor lookup |
| `internal/device` | Mock scan, automatic selection only for one device, multiple-device selection, verification cache, disconnect/reconnect invalidation, gates, write failure propagation, polling cancellation, read-only feature-report and handshake-probe gates, hardware/short/valid response decoding, mock no-bytes behaviour, feature-write gate and validation |
| `internal/platform` | KDE/KWin D-Bus bridge selection, property parsing, validation, read-back, double-click config and notification, using a fake command runner |
| `internal/app` | Token auth, API profile lifecycle, no startup write, required acknowledgement, active-profile guard, mock write outcome, write-failure classification, export/import, theme, OS-settings endpoints, capability matrix, feature defaults/capabilities and feature-apply endpoints |

The capture audit is not a hand-picked fixture. `TestAllCaptureTransactionsUseOnlyCapturedCommands`
reads every `usbpcap/*.pcapng`, resolves the target by its `0x83` handshake,
decrypts each feature report with `FB1570`, requires the captured 15-command
and 11-OUT-block sequence, and counts the expected 94 action files and 96
transactions (19 and 80 contain two each). `TestCaptures76To92DoNotChangeTheConfigurationPayload`
requires all 18 files numbered 76–92 to be byte-identical to the capture-76
baseline, which is the evidence that the vendor Mouse-page settings are
host-level. `TestUncapturedVendorCommandsAreBlocked` verifies that the command
builders reject `0x04`, `0x07`, `0x8b` and any other identifier outside the
captured allow-list.

The mock backend is selected only by an explicit test, `--mock`, or
`SM809_MOCK=1`. It is branded in the UI and its records are marked
`mock-transfer-simulated`. No normal run silently falls back to a mock.

## Integration scenarios exercised with fakes

- Device appears, is auto-selected only when exactly one target is present,
  is verified once and cached.
- Two matching devices are not guessed; the user must select one.
- Disconnect clears the compatibility cache and selected device; reconnect
  forces a fresh read-only verification.
- A write is rejected while the compatibility gate is not open.
- A step failure (header, output, commit) is wrapped with its stage.
- A context cancellation after the header is no longer reported as “nothing
  was sent”; it becomes a partial-sequence failure with unknown state.
- A mid-sequence failure is reported by the API as
  `write-failed-device-state-unknown`; no journal record is created.
- A write requires acknowledgement and the active profile.
- Startup, scanning, verification and profile selection never call the write
  backend.
- The read-only 0x83 handshake probe is blocked while the compatibility gate
  is closed. A failed handshake is reported as a StepError before any header,
  output transfer or commit; a device that accepts only the Argus key is
  detected by the fallback candidate.
These are not substitutes for the physical test below.

## Read-only checks on the attached target

These commands were run on 2026-12-15. None sends the 0x03 token echo, a 0x12
configuration block or an interrupt OUT configuration transfer.

```bash
# USB enumeration and descriptor evidence
lsusb -t
lsusb -v -d 04d9:a09f
udevadm info -a -n /dev/bus/usb/002/013

# Full JSON diagnostics, including the interface-2 descriptor actually read
./solakaka-sm809 --diagnostics > /tmp/sm809-diagnostics.json

# Legacy GET_REPORT-only probe (read-only)
./solakaka-sm809 --read-feature

# Observed 0x83/GET_REPORT read handshake (no 0x03 echo, no block write)
./solakaka-sm809 --probe-handshake
```

The 2026-12-15 result was:

- the interface-2 report descriptor was read through USBFS and matched the
  documented 28-byte descriptor;
- the GET_REPORT-only probe returned `27 28 f5 ff f0 0d 66 76`; with the
  target key `FB1570` it decrypts to all zeros (`00 00 00 00 00 00 00 00`).
  The earlier `06 06 00 03 …` decoding used the Argus key `FB1313` and was
  not target firmware evidence;
- the 0x83/GET_REPORT handshake returned wire `27 28 f5 ff 04 fa f6 ee`,
  plaintext `83 02 0f f2 00 00 00 00` with key `FB1570`, state
  `key-confirmed`, token `02 0f f2 00 00 00`. The live token differed from
  the capture's `02 0f f2 40 00 00` in one byte;
- no 0x03 echo, 0x12 block or 0x08 commit was sent.

The KDE/KWin OS settings (pointer acceleration, scroll factor and the global
double-click interval) were also exercised through the real session. The
pointer-acceleration value was changed, read back and restored. This is
host-level evidence, not mouse firmware verification.

## Desktop evidence obtained

- Native KDE Plasma 6.8.4 Wayland session with the real application.
- Window is a native WebKitGTK surface (not a browser tab or WebView2).
- The local API and UI work; periodic 2-second state polling runs.
- A mock write, profile creation, theme switching and unsupported-feature
  pages were exercised in the same UI via a headless browser at the same
  resolution.
- X11/XWayland fallback was exercised with
  `WEBKIT_DISABLE_DMABUF_RENDERER=1`; without that workaround WebKitGTK can
  paint a blank surface on X11 in this environment.
- Very large `XDG`/wayland-socket changes can force GTK to XWayland; the app
  detects an unavailable Wayland socket and applies the X11 workaround.

## Physical test procedure

**Current status (2026-12-15): read-only checks completed; writes not
attempted.** The attached mouse could be opened through its `uaccess` ACL.
The actual 28-byte interface-2 HID report descriptor was read and matches the
documented descriptor. One read-only GET_REPORT request (repeated three times)
returned a stable, checksum-invalid reply that is not interpreted. The
observed 0x83/GET_REPORT read handshake confirmed the cipher key `FB1570` and
returned a live token. The write gate reached `ready`.

The configuration-write steps below remain **not completed**. The only
SET_REPORT sent was the 0x83 read request; no 0x03 token echo, 0x12 block,
0x08 commit or interrupt OUT configuration transfer was sent to the physical
mouse. A write is not a no-op: the current button table cannot be read and
cannot be backed up. Do not mark the write steps as passed until they are
executed with explicit consent and recorded.

### Preconditions

1. Install the udev rule and reconnect the mouse:

   ```bash
   sudo ./packaging/install-udev.sh
   sudo udevadm control --reload-rules
   # unplug/reconnect the mouse after the rule is installed
   ```

2. Confirm the target in `lsusb`. The ID may appear under a generic OEM name.
3. Run as the normal desktop user:

   ```bash
   solakaka-sm809 --diagnostics > /tmp/sm809-diagnostics.json
   solakaka-sm809 --probe-handshake > /tmp/sm809-handshake.json
   ```

4. Check the report:
   - `device.writeGate` must be `ready`.
   - `device.compatibility.state` must be `verified`.
   - The 28-byte descriptor check must pass.
   - The handshake probe must report `keyConfirmed: true` and a cipher key.
   - `udev.installed` should be true.

If the gate is not ready, stop here and resolve the reported permission or
layout issue. Do not use root to force a write.

### Safety decision before the first write

The firmware cannot be read back. The app cannot capture the current table.
The first write may overwrite a table the user considers working. The app
requires an explicit acknowledgement for this reason at the API boundary; the
UI sets it when the user chooses **Apply to mouse**. There is no separate
first-write warning dialog, and the app never claims it read the current table.
A tester who needs to preserve the current behavior should first use the
vendor Windows software (on a separate Windows machine) or avoid writing until
the risk is accepted. This Linux project itself does **not** use Windows or
Wine.

The least invasive transport test is to write the active button table using
the captured SM809 factory defaults and then verify that the mouse still
behaves as expected. That is **not** a no-op if the mouse's actual table
differs. Record the decision and the exact table/profile used.

### Steps

1. Capture the descriptor/config evidence:
   ```bash
   ./solakaka-sm809 --diagnostics > /tmp/sm809-diagnostics.json
   lsusb -v -d 04d9:a09f > /tmp/sm809-usb.txt
   ./solakaka-sm809 --read-feature > /tmp/sm809-feature-probe.json
   ```
   (`lsusb -v` is a human-readable record; the app's JSON contains the
   interface-2 descriptor actually read through USBFS. `--read-feature` is the
   read-only diagnostic and does not write configuration.)
2. Launch `./solakaka-sm809` on KDE Wayland. Confirm the header shows the
   selected device as connected.
3. The capability matrix, interface table and compatibility checks are
   available from `--diagnostics` and the internal API. Record them from
   there; the normal UI does not display them.
4. Open **Keys**. Select a physical button on the mouse photograph or in the
   tile list. Confirm that the red marker lands on the selected physical
   button for each selection (including locked Buttons 12/13) and stays on
   that button when the window is resized. Choose a reversible, non-essential
   assignment:
   - A safe example is Button 5 (default `Button 5`) or Button 10 (default
     `Fire Click`). Buttons 12/13 must show as locked and must not offer
     alternative functions.
   - Select a key/media assignment that is easy to observe and click
     **Apply to mouse**.
5. The API result must remain “transfer completed — unverified”, and the UI
   must not claim that the mouse was read back. Any claim of verified success
   is a bug.
6. Test the mouse:
   - Left, right, middle and scroll still work.
   - The changed button produces the selected action.
   - If the changed slot is not physically observable, the slot mapping is
     unknown; do not label the test passed for that slot.
7. Unplug and reconnect the mouse. Re-test the changed action. Record whether
   it persisted. The app must not claim it read the mouse.
8. Restore a known-good table through the app (for example, reset the profile
   to the captured SM809 defaults, save and apply the button table). Verify
   the mouse still works.
9. Test the locked-button guard: attempt to change Button 12/Left Click or
   Button 13/Right Click in the UI, through a profile export/import and
   through the API. The UI must not offer an editor and the API must reject
   the change. Also confirm the table still contains its click functions.
10. If a write is deliberately interrupted (only with a recoverable test
    device), confirm the app reports the device state as unknown and does not
    auto-retry. Recover by reconnecting and writing known-good data.

### Hardware-verified features expected after a successful run

- Active button-table (block 1) write and persistence.
- Physical button behavior for the tested physical buttons.
- Locked Button 12/13 behavior after every profile/import/reset workflow.
- Basic scroll/click functions after reconnect.

### Features still unverified or not implemented

- DPI, lighting and polling-rate writes are **implemented but not yet
  hardware-tested**. Use the controlled procedure in
  [HARDWARE_VERIFICATION.md](HARDWARE_VERIFICATION.md). Debounce, lift-off and
  other sensor/performance values remain unidentified and unimplemented.
- Onboard profile switching/factory reset: no command is identified.
- Reading the current table or verifying a write by read-back: not available.
- The exact physical button-to-slot mapping by pressing each button: the
  mapping is derived from the official-driver captures, not from button
  presses in this session.

### Next experiments (not performed)

The official-driver captures answer the 0x83/READ and 0x03-handshake questions
(see above), and show the complete four-block write. The next experiments
should be done only with explicit consent and, where applicable, a recoverable
test device:

1. **Minimal feature-only write.** On a recoverable device, write one polling,
   DPI or lighting value and record whether the mouse accepts the feature-only
   sequence (handshake + selected blocks + 0x08 commit) without the vendor
   driver's other blocks. If it fails, capture the vendor's full transaction
   for the same change and compare. The procedure is in
   [HARDWARE_VERIFICATION.md](HARDWARE_VERIFICATION.md).
2. **High-DPI range flag.** Captures 59–62 already show vendor changes from
   ≤12,000 to >12,000 DPI and back with no `0x04`/`0x07` command. The app now
   supports 100–24,000 DPI and range crossings. A remaining experiment is a
   capture with the vendor `Distance` setting non-zero to establish when the
   vendor uses `0x04`/`0x07` at all.
3. **Vendor handshake delta.** The downloaded vendor application contains an
   `0x8b` step in its handshake routine that no supplied capture shows. A
   capture from a matching firmware would resolve whether it is required.
4. **Block roles.** Edit table blocks 2–4 in the vendor utility to establish
   their roles. The app intentionally writes only block 1.
5. **Read-back.** Any tool or protocol capture that returns configuration
   values would enable safe read-modify-write; none is known.

Do not guess DPI/lighting/polling commands from the Beken SM809-Control
protocol. The target's key and handshake must be verified with the read-only
probe before any controlled write.

### Recording results

Store each result with:

- app version, date, KDE/Plasma/KWin version, session type;
- `--diagnostics` JSON;
- USB descriptor capture;
- profile and physical button/slot values written;
- before/after behavior observed;
- whether the change survived a reconnect.

The expected physical result is a completed button-table transfer and a
behavioral observation. It is not a “verified write”, because no read-back
exists. Any claim beyond that would violate the project's safety rules.

## Known test limitations

- The mock transport exercises the protocol encoder and write sequence but not
  USB timing, endpoint stalls, flash latency or firmware acceptance.
- The interface-2 HID report descriptor was physically read and matched. The
  read-only 0x83/GET_REPORT handshake was physically performed and confirmed
  the target key. The configuration-write path (0x03 echo, 0x12 block, 0x08
  commit) was not physically exercised.
- The target key, handshake and full vendor configuration write are known
  from the official-driver captures in `./usbpcap/`; they are not proof that
  this application's reduced single-block or feature-only sequence is accepted
  by the firmware. The captured high-DPI writes use only the standard `0x11`
  table; the vendor `0x07` high-range flag command is still absent from
  captures.
- A mid-sequence failure's effect on the mouse's flash is not known and is
  intentionally reported as unknown.
