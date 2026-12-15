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
   backed up.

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
| `internal/holtek` | Target and Argus cipher vectors, checksums, packet build/decrypt, malformed-packet rejection, 0x83 handshake/key detection/fallback/token echo, write sequence and step errors, cancellation before/after a transfer, table parsing, safety, reference defaults, physical button mapping, unknown-code preservation, slot diffs, action catalog evidence |
| `internal/store` | Schema/version guard, atomic writes, create/save/rename/duplicate/delete/reset, last-profile guard, import/export, backup/restore, theme persistence, journal replacement, software-macro round-trip/validation |
| `internal/macro` | Macro validation/limits, playback order, held-key release on completion/error/cancel, repeat/interval/start delay, key catalog, recorder delay reconstruction; optional real uinput create/destroy test |
| `internal/usb` | USBFS struct sizes, descriptor parsing of the captured target blob, interface/endpoint helpers, sysfs HID report-descriptor lookup |
| `internal/device` | Mock scan, automatic selection only for one device, multiple-device selection, verification cache, disconnect/reconnect invalidation, gates, write failure propagation, polling cancellation, read-only feature-report and handshake-probe gates, hardware/short/valid response decoding, mock no-bytes behaviour |
| `internal/platform` | KDE/KWin D-Bus bridge selection, property parsing, validation, read-back, double-click config and notification, using a fake command runner |
| `internal/app` | Token auth, API profile lifecycle, no startup write, required acknowledgement, active-profile guard, mock write outcome, write-failure classification, export/import, theme, OS-settings endpoints, capability matrix, macro play/record/permission API with injected fakes |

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
- Software macros are host-side. Playback and recording are refused while the
  other operation is active; playback releases held keys/buttons on normal
  completion, error and cancellation. No test writes macro data to the mouse.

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
- Software-macro uinput device creation/destruction was exercised with the
  opt-in test (`SM809_TEST_UINPUT=1`). No input event was injected by that
  test, and playback into a target window was not observed.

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
requires an explicit acknowledgement for this reason. A tester who needs to
preserve the current behavior should first use the vendor Windows software (on
a separate Windows machine) or avoid writing until the risk is accepted. This
Linux project itself does **not** use Windows or Wine.

The least invasive transport test is to write a layer whose reference
defaults are known and then verify that the mouse still behaves as expected.
That is **not** a no-op if the mouse's actual table differs. Record the
decision and the exact table/profile used.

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
2. Launch `./solakaka-sm809` on KDE Wayland. Confirm the status header reports
   the selected device and a verified interface.
3. Open **Device** and record the capability matrix, interface table and
   compatibility checks. Export diagnostics.
4. Open **Buttons**. Select layer 1. Choose a reversible, non-essential
   assignment:
   - A safe example is an unused reference slot such as slot 11 (the reference
     default is disabled) or slot 7 (the reference default is lighting-mode
     cycle). Do not take that as proof of physical slot mapping; it is only a
     reference default.
   - Select a key/media assignment that is easy to observe, save the profile
     and write the layer.
5. In the confirmation dialog, acknowledge that the write cannot be verified.
   The result must read “USB transfer completed — not verified”. Any other
   wording is a bug.
6. Test the mouse:
   - Left, right, middle and scroll still work.
   - The changed button produces the selected action.
   - If the changed slot is not physically observable, the slot mapping is
     unknown; do not label the test passed for that slot.
7. Unplug and reconnect the mouse. Re-test the changed action. Record whether
   it persisted. The app must show the app-side last-write record after
   reconnect, but must not claim it read the mouse.
8. Restore a known-good table through the app (for example, reset the profile
   to reference defaults, save and write). Verify the mouse still works.
9. Test the one-click safety guard by attempting to remove every left, right
   and middle click from a draft. The UI and API must refuse it.
10. If a write is deliberately interrupted (only with a recoverable test
    device), confirm the app reports the device state as unknown and does not
    auto-retry. Recover by reconnecting and writing known-good data.

### Hardware-verified features expected after a successful run

- Button-table layer 1 write and persistence.
- Layer 2 write and persistence if tested.
- Physical button behavior for the tested slots.
- Basic scroll/click functions after reconnect.

### Features that cannot be physically tested by this build

- DPI, lighting, polling-rate, debounce and other performance value writes:
  not implemented. The official-driver captures provide partial evidence
  (see [PROTOCOL_CAPTURES.md](PROTOCOL_CAPTURES.md)), but not a complete safe
  command set.
- Hardware macros and onboard profile switching/factory reset: no command is
  identified.
- Reading the current table or verifying a write by read-back: not available.
- The exact physical button-to-slot mapping by pressing each button: the
  mapping is derived from the official-driver captures, not from button
  presses in this session.
- Software-macro playback into a focused application: the engine and a real
  uinput device create/destroy were tested, but an injected sequence was not
  observed in a target window.

### Next experiments (not performed)

The official-driver captures answer the 0x83/READ and 0x03-handshake questions
(see above), and show the complete four-block write. The next experiments
should be done only with explicit consent and, where applicable, a recoverable
test device:

1. **Minimal button-table write.** On a recoverable device, write one layer
   with a known-good table, confirm that the mouse remains usable, and record
   whether the other three table blocks and the DPI/lighting settings are
   unchanged. This tests whether the application's handshake + single 0x12
   block + 0x08 commit is accepted without the vendor driver's other commands.
2. **DPI captures.** Change one stage value, the stage count/enable mask and
   the active stage in the vendor utility, one at a time, with the before and
   after full configuration stored.
3. **Lighting captures.** Label every mode, brightness, speed, direction,
   colour and zone change, recording the 0x0d payload and both 0x10 tables.
4. **Polling captures.** Capture every supported rate and the 0x01 argument.
5. **Block roles.** Edit table blocks 2–4 in the vendor utility to establish
   which block is which user layer/profile.
6. **Macros.** Create, upload and use an onboard macro in the vendor utility
   while capturing. If no macro command appears, the host-side conclusion is
   further supported but still not proven.
7. **Read-back.** Any tool or protocol capture that returns configuration
   values would enable safe read-modify-write; none is known.

Do not guess DPI/lighting/polling commands from the Beken SM809-Control
protocol. The target's key and handshake must be verified with the read-only
probe before any controlled write.

### Recording results

Store each result with:

- app version, date, KDE/Plasma/KWin version, session type;
- `--diagnostics` JSON;
- USB descriptor capture;
- layer/profile and slot values written;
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
  this application's reduced single-block sequence is accepted by the
  firmware.
- A mid-sequence failure's effect on the mouse's flash is not known and is
  intentionally reported as unknown.
- Software-macro playback uses a real Linux uinput device; creation/destruction
  was tested. End-to-end injection into a target application (including
  focus handoff) and recording from /dev/input were not tested in this
  session. Recording permissions are reported, not bypassed.
