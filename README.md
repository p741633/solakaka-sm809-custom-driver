# SM809 Control — Wired (Linux)

A native Linux desktop control application for the **SOLAKAKA SM809 Wired**
family and its Holtek `04d9:a09f` protocol. It targets KDE Plasma Wayland
(X11 and XWayland are secondary), with a dedicated Linux USBFS backend, a
native WebKitGTK window and an embedded token-protected local API.

![SM809 Control on Linux](docs/screenshots/buttons-dark.png)

This build is based on the
[SM809-Control](https://github.com/maxim4ik163/SM809-Control) UI and the
[pcyes-argus-mouse-linux](https://github.com/JConradoN/pcyes-argus-mouse-linux)
Holtek research. It is **not** the Beken `04f3:026e` SM809/SM809 Pro protocol.
The two must not be mixed. The attached device reports `E-Signal` /
`USB Gaming Mouse`; the same USB ID is shared by other OEM mice, so the
application verifies the interface layout and the 28-byte configuration HID
report descriptor before enabling a write.

## Verification status — read this first

The official Windows driver was captured with USBPcap on 2026-12-15. The
captures and the byte-level analysis are in
[`docs/PROTOCOL_CAPTURES.md`](docs/PROTOCOL_CAPTURES.md). The most important
findings are:

- The target firmware uses cipher key **`FB1570`**, not the Argus reference
  key `FB1313`. Every feature-report sequence in the 18 action captures
  decrypts with a valid checksum using `FB1570`.
- Every configuration action starts with a **`0x83` read request** followed by
  `GET_REPORT` and a `0x03` echo of the six returned token bytes. The reply is
  a live token, not a configuration read-back.
- The official driver writes four 64-byte button-table blocks (`0x12` indices
  1–4), two colour tables (`0x10`), a DPI table (`0x11`) and a lighting
  command (`0x0d`) on every action. Only block 1 was edited in the
  per-button captures.
- The per-button captures establish the physical button ↔ table-slot mapping
  and many button function encodings. The target uses `01 00 f4` for
  **forward** and `01 00 f3` for **back**, the reverse of the Argus labels.
- No capture contains a configuration read-back, and none contains macro
  upload/playback traffic. Onboard macro storage is therefore not exposed; a
  separate **Software Macro (Host-side)** feature is provided.

The read-only `0x83`/`GET_REPORT` handshake was performed on the attached
device with the new probe. It returned the live token
`02 0f f2 00 00 00` and confirmed key `FB1570`. No `0x03` echo, button-table
write or other configuration packet was sent. The live token differed from
the earlier capture in one byte, so the application always echoes the token
it just read.

| Feature | Protocol identified | Implemented | Physical hardware verified |
|---|---|---|---|
| Device detection, interface layout, descriptor gate | yes | yes | **yes** (read-only) |
| Cipher key / read handshake | yes | yes | **yes** (read-only probe, 2026-12-15) |
| Physical button → table slot mapping | yes (captures) | yes | mapping capture-derived; buttons not pressed in this session |
| Button table write, block 1 | yes | yes | **no** (not written in this session) |
| Button table write, block 2 | reference | yes | **no** |
| Read current button table | no | no | no |
| DPI values / stages / colours | partial capture evidence | no | no |
| Lighting mode / colour / brightness | partial capture evidence | no | no |
| Polling-rate value | partial capture evidence | no | no |
| Performance / debounce / sensor values | no | no | no |
| Hardware macros | no | no | no |
| Software Macros (Host-side) | n/a (host) | **yes** | uinput device setup tested; no injection into a target app observed |
| KDE pointer/scroll/double-click settings | n/a (host API) | yes | OS-level only |

The UI shows this matrix on **Device** and on the feature pages. A result is
never reported as "applied" or "verified": the mouse cannot be read back.
Every write must be confirmed and the result is labelled **transfer
completed — unverified**.

The read-only handshake and the descriptor gate are separate from a
configuration write. The button-table write path is covered by protocol,
sequence and mock tests; it was deliberately not exercised on the physical
mouse in this session because the current table cannot be backed up.

## What works

- **Native Linux application.** Go serves a token-protected loopback API and
  embeds the adapted SM809-Control GUI in a WebKitGTK window. No WebView2,
  Wine, vendor Windows driver, Python, libusb or root helper is needed at
  runtime.
- **Device discovery and compatibility gate.** Enumerates sysfs for
  `04d9:a09f`, reports descriptors, endpoints and HID report lengths, reads the
  interface-2 report descriptor through USBFS and compares it byte-for-byte
  with the documented 28-byte descriptor. It never detaches interfaces 0/1 and
  never writes based on VID/PID alone.
- **Target cipher and handshake.** Uses the target key, verifies it with the
  read-only `0x83`/`GET_REPORT` probe before a write, and falls back to the
  Argus key only if the handshake proves that build accepts it. The `0x03`
  echo uses the live token.
- **Button mapping.** The app identifies physical buttons from the capture
  mapping, exposes the 16 table slots with the physical button number, and
  preserves unknown entries. The action catalog includes the capture-confirmed
  forward/back codes, editing shortcuts, media and browser actions, DPI and
  polling button actions, scroll and rapid fire.
- **Local profiles and backups.** Create, rename, duplicate, delete, reset,
  import/export, switch active profile. Saves and backups are atomic under the
  XDG config directory. The app-side journal records the last table it sent;
  it is explicitly not a device read-back.
- **Software Macro (Host-side).** Separate from hardware configuration:
  definitions are stored in the application profile; playback uses Linux
  uinput (KDE Plasma Wayland compatible); recording reads Linux evdev. It
  supports key-down/key-up, mouse button down/up, wheel, delays, repeat count
  and interval, start delay, and step editing. It is never written to the
  mouse and is never labelled onboard storage.
- **Diagnostics.** Exportable JSON with session/desktop, paths, udev state,
  device descriptors, compatibility checks, capability matrix, last software
  probe result, macro/uinput/input permission status and journal. The Device
  page includes a read-only descriptor check, the legacy GET_REPORT probe and
  the 0x83 handshake probe.
- **KDE integration.** Native window, desktop launcher/icons, dark/light theme
  following KDE, notifications through `notify-send`, native dialogs through
  `kdialog`, and OS pointer/scroll/double-click settings through KWin D-Bus and
  KDE config. Those OS settings are never presented as mouse firmware.

![Software Macro (Host-side) page](docs/screenshots/macros-software.png)

*The Macros page separates host-side software macros from mouse firmware. The screenshot shows a test profile on the development machine with uinput available and /dev/input recording unavailable because the user is not in the input group.*

## What is deliberately not implemented

- **DPI value/stage/stage-colour configuration.** The captures show a `0x11`
  eight-byte block and `0x10` RGB tables, and capture 18 changed one `0x11`
  byte (`0x26`→`0x27`) for 3200→3300. The complete encoding, stage count,
  enable mask, active-stage selection and transaction are not established.
  A guessed write could overwrite unknown values, so no DPI editor is offered.
- **Lighting mode/colour/brightness/speed.** The captures show a `0x0d`
  three-byte command whose first byte changes with mode (00/01/02/04), but the
  remaining parameters and transaction are not established. No lighting editor
  is offered.
- **Polling-rate value.** Capture 02 correlates the `0x01` argument with
  1000→500 Hz, but only two points exist and the write transaction is not
  isolated. No polling-rate editor is offered.
- **Performance/sensor/debounce values.** No command is identified. Mouse
  speed, scroll speed and double-click speed on the Performance page are KDE
  OS settings, not firmware.
- **Onboard macros.** No macro storage/upload/playback command appears in the
  captures. Only Software Macro (Host-side) is exposed.
- **Button-table read-back.** No read command exists. The 0x83 handshake
  returns a token, not the table. No "read from mouse" state is shown.
- **Onboard profile switching and factory reset.** No selector/reset command
  is identified. Local profile reset is not a factory reset.
- **Global input hooks, X11-only shortcuts, `xdotool`, background macro
  triggers.** Software macros are started explicitly from the Macros page;
  there is no tray daemon, no autostart and no automatic macro playback.
- **Windows binaries, Wine and the Beken `04f3:026e` protocol.** Not used.

The Beken SM809-Control DPI, lighting, macro and debounce commands are for a
different chip and are never sent to this device. Product advertising for
related OEM mice is not a command set.

## Requirements

Arch Linux with:

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify
# optional, for native KDE file dialogs:
sudo pacman -S --needed kde-cli-tools
# KDE Plasma normally provides these; needed for the Performance page OS settings:
sudo pacman -S --needed kconfig
```

Runtime: GTK 3, WebKitGTK 4.1, glibc. KDE Plasma 6 with Wayland is the primary
target; X11/XWayland is supported with a documented WebKit rendering
workaround. The udev rule for the mouse is installed by the package or by the
provided script.

Software Macro playback needs `/dev/uinput` write access; recording needs read
access to `/dev/input/event*`. These are security-sensitive permissions
(input injection / input capture). The app never requests root and never
installs them itself. See [docs/KDE_WAYLAND.md](docs/KDE_WAYLAND.md) for the
optional udev/group setup and the focus limitation.

## Install

### Arch package from this checkout

```bash
cd /path/to/solakaka-sm809-driver
./packaging/build-package.sh
sudo pacman -U dist/solakaka-sm809-0.1.0-1-x86_64.pkg.tar.zst
```

The package installs the binary, desktop entry, hicolor icons, docs and udev
rule. The build script creates a source archive and runs `makepkg`; use a
tagged release URL and a pinned checksum if you publish the package widely.

### Build and run from source

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify
go build -o solakaka-sm809 ./cmd/solakaka-sm809
sudo ./packaging/install-udev.sh
# unplug/reconnect the mouse if needed
./solakaka-sm809
```

The `go.mod` uses a vendored, patched WebKitGTK wrapper in
`third_party/webview_go`, so no network is needed for the Go dependency.
`go build` must have cgo enabled (the default) and the GTK/WebKit development
files.

For a per-user desktop launcher and icons from a source checkout:

```bash
./packaging/install-user.sh
# uninstall:
./packaging/install-user.sh --uninstall
```

### Run without hardware

```bash
./solakaka-sm809 --mock
```

Mock mode is explicit; the window displays a permanent **MOCK** banner and
marks every operation simulated. It is for UI/API development only. Software
macro playback and recording are disabled in mock mode because they would act
on the real desktop rather than on the mock mouse.

### Other entry points

```bash
./solakaka-sm809 --version
./solakaka-sm809 --diagnostics          # JSON report, no configuration write
./solakaka-sm809 --read-feature         # legacy GET_REPORT-only probe
./solakaka-sm809 --probe-handshake      # observed 0x83/GET_REPORT read handshake
./solakaka-sm809 --serve                # local UI without a native window
./solakaka-sm809 --help
```

`--serve` prints a tokenized loopback URL. The token protects the API; do not
copy it into logs or share it.

## Normal-user permissions

Never run the GUI with `sudo`. The configuration interface is USB interface 2.
It has no input endpoint, so `usbhid` does not bind it and Linux does not
create `/dev/hidraw` for it. The app opens `/dev/bus/usb/BBB/DDD` directly
through USBFS. The udev rule grants the active local desktop session access to
that node using `TAG+="uaccess"`:

```udev
SUBSYSTEM=="usb", ATTR{idVendor}=="04d9", ATTR{idProduct}=="a09f", TAG+="uaccess"
```

Install it once, reload udev and reconnect the mouse if access is still
denied. The **Device** page shows the state and commands. Do not work around a
permission failure by running the GUI as root.

For software macros, see the uinput/evdev section in
[docs/KDE_WAYLAND.md](docs/KDE_WAYLAND.md). The app checks permissions at
runtime and reports the exact error.

## Using the application

1. Connect the mouse, open SM809 Control and open **Device**. Confirm the
   compatibility gate says the 28-byte descriptor was verified. The optional
   cipher-handshake probe reports the key (`FB1570` for this target) and the
   live token without writing configuration.
2. Go to **Buttons**. The tiles show physical buttons in the capture-derived
   mapping; the tooltip shows the protocol slot. Select a button and assign an
   action. **Save profile** stores the edit locally. **Write layer** is
   disabled until the profile is saved.
3. Click **Write layer**, read the warning, tick the acknowledgement and
   confirm. The app sends the handshake, the selected `0x12` block and the
   `0x08` commit. The result is **USB transfer completed — not verified**.
4. Use **Profiles** for local profile management and backups. **Reset** means
   the reference defaults, not a factory reset of the mouse.
5. Use **Macros** for **Software Macro (Host-side)** definitions. Create/edit
   steps, record from physical input when permission is available, save the
   profile, then press **Play**. Use a start delay and switch to the target
   window because Wayland does not let the app focus another window.

A layer is sent as the complete 64-byte table. The protocol offers no
per-entry write. The mouse's current table cannot be read or backed up. The
official driver's full write also includes blocks 2–4 and the DPI/lighting
commands; this application deliberately does not send those because their
semantics and preservation rules are not fully established.

## Files and paths

Defaults (XDG variables are honored):

| Purpose | Default |
|---|---|
| Versioned profile/settings store | `~/.config/solakaka-sm809/store.json` |
| Logs | `~/.local/state/solakaka-sm809/app.log` |
| Error-only log | `~/.local/state/solakaka-sm809/errors.log` |
| App-side last-written journal | `~/.local/state/solakaka-sm809/last-written.json` |
| Full-store backups | `~/.local/share/solakaka-sm809/backups/` |
| Per-user launcher (source install) | `~/.local/share/applications/solakaka-sm809.desktop` |

The store has `schemaVersion: 1` and user-private permissions. Profile JSON
includes both hardware button layers and the optional `macros` array
(host-side software macros). Saves and backups are atomic. Backups are pruned
to the newest 30.

## Testing

```bash
go test ./...
# optional real-uinput device create/destroy test (no events emitted):
SM809_TEST_UINPUT=1 go test ./internal/macro -run TestUinputCreateDestroyWhenEnabled -v
```

Coverage includes:

- Target and Argus cipher vectors, checksums, malformed packets, the `0x83`
  handshake, key detection, key fallback, token echo, and the exact write
  sequence (including a failed handshake leaving configuration untouched).
- Reference table defaults, unknown-entry preservation, primary-click safety,
  physical button mapping, slot diffs and action catalog evidence.
- Profile create/save/rename/duplicate/delete/reset, last-profile protection,
  import/export, backup/restore, theme, journal and software-macro
  round-trip/validation.
- USB descriptor parsing, interface/endpoint checks, USBFS struct layout and
  sysfs HID report descriptors.
- Mock device discovery, selection, disconnect/reconnect invalidation, write
  gating, read-only probes and failure propagation.
- Software macro validation, playback order, held-key release on completion,
  error and cancellation, repeat/interval, recorder delay reconstruction and
  the macro API (play, record, permission status, busy/recording guards).
- HTTP API auth, no startup writes, required write acknowledgement, active
  profile guard, mock outcomes, write-failure classification, profile
  lifecycle, theme, KDE/KWin OS-settings endpoints and the capability matrix.

The test suite does not claim physical verification of a configuration write.
See [docs/TESTING.md](docs/TESTING.md) for the physical procedure and the
current evidence.

## Linux desktop notes

- **Wayland:** the app uses a native WebKitGTK window. Hardware button actions
  live in the mouse firmware. Software Macro (Host-side) uses Linux uinput;
  it is explicitly started from the Macros page. No X11 global hooks,
  `xdotool` or other X11-only input tools are used.
- **Focus limitation:** Wayland does not let an application focus another
  window. Use the macro's start delay and switch to the target window after
  pressing Play. Injected input goes to whichever window is focused.
- **X11/XWayland:** a WebKitGTK DMABUF rendering issue can produce a blank
  surface on some X11 setups. The app detects that Wayland is unavailable and
  sets `WEBKIT_DISABLE_DMABUF_RENDERER=1` before WebKit starts. Under a normal
  Wayland session this workaround is not applied.
- **Single instance:** a runtime lock prevents two GUI instances from writing
  concurrently. A second launch exits with a message.
- **KDE notifications:** `notify-send` is best-effort for write results.
- **File dialogs:** `kdialog` when available; the web UI has a file
  input/download fallback.
- **KDE/KWin OS settings:** pointer acceleration, scroll factor, natural
  scrolling and double-click interval use KWin's D-Bus API and KDE config.
  They are read back after every change and are never presented as mouse
  firmware.
- **No root:** the GUI never elevates privileges and never runs vendor Windows
  software.

| Dark theme | Light theme |
|---|---|
| ![Buttons dark](docs/screenshots/buttons-dark.png) | ![Buttons light](docs/screenshots/buttons-light.png) |

More detail: [docs/KDE_WAYLAND.md](docs/KDE_WAYLAND.md).

## Hardware protocol and support documentation

- [docs/PROTOCOL_CAPTURES.md](docs/PROTOCOL_CAPTURES.md) — capture inventory,
  frame references, byte-level differentials, evidence matrix, confidence and
  missing evidence.
- [docs/PROTOCOL_HOLTEK.md](docs/PROTOCOL_HOLTEK.md) — cipher/key, handshake,
  packets, write sequence, table model, button encodings and unknowns.
- [docs/HARDWARE_INVESTIGATION.md](docs/HARDWARE_INVESTIGATION.md) — attached
  target's descriptors, interface map, read-only probes and the no-write
  record.
- [docs/HARDWARE_SUPPORT.md](docs/HARDWARE_SUPPORT.md) — capability matrix and
  physical verification status.
- [docs/FEATURE_AUDIT.md](docs/FEATURE_AUDIT.md) — feature dependency map,
  root causes, protocol compatibility report.
- [docs/PHASE1_ANALYSIS.md](docs/PHASE1_ANALYSIS.md) — repository, GUI and
  Windows-dependency analysis.
- [docs/INSTALL.md](docs/INSTALL.md) — install, update, uninstall and
  troubleshooting.
- [docs/TESTING.md](docs/TESTING.md) — tests, mocks, physical procedure.
- [docs/KDE_WAYLAND.md](docs/KDE_WAYLAND.md) — desktop integration, software
  macro permissions and Wayland limits.

## Credits and licence

MIT. The GUI's visual language and reusable assets are adapted from
SM809-Control (MIT). The Holtek protocol implementation is based on the
pcyes-argus-mouse-linux research (MIT); the target cipher key and handshake
were recovered from the official-driver captures. The WebKitGTK wrapper is
the vendored webview_go project (MIT). See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

This is independent software and is not affiliated with SOLAKAKA, Holtek,
E-Signal, PCYes, the SM809-Control authors or the Argus project authors.
