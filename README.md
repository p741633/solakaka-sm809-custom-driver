# SM809 Control — Wired (Linux)

A native Linux desktop control application for the **SOLAKAKA SM809 Wired**
family and its Holtek `04d9:a09f` protocol. It targets KDE Plasma Wayland
(X11 and XWayland are secondary), with a dedicated Linux USBFS backend, a
native WebKitGTK window and an embedded token-protected local API.

![SM809 on Linux](docs/screenshots/buttons-dark.png)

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
capture analysis is in [`docs/PROTOCOL_CAPTURES.md`](docs/PROTOCOL_CAPTURES.md)
(00–18) and [`docs/usb-protocol.md`](docs/usb-protocol.md) (19–92). The
complete per-file inventory (95 files, missing 79, duplicated 12 and 78) is in
[`docs/CAPTURE_INVENTORY.md`](docs/CAPTURE_INVENTORY.md). The most
important findings are:

- The target firmware uses cipher key **`FB1570`**, not the Argus reference
  key `FB1313`. Every feature-report sequence in the supplied action captures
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
- Captures 19–58 complete the polling-rate map (`0x01` argument 08=125 Hz,
  04=250 Hz, 02=500 Hz, 01=1000 Hz), recover the DPI table (
  `0x11` with the vendor DPI/100 lookup, active stage `0x0b`, stage colours
  `0x10` index 1) and all twelve lighting modes (`0x0d`; fixed RGB `0x0c`).
- Captures 59–62 show the official driver configuring 24000, 16000 and
  12000 DPI with the same `0x11` table and no extra high-range command, so the
  application supports the full 100–24000 DPI range and range crossings.
  Captures 65–75 show that YO-YO and Marbles transmit the speed/pulsation
  field (inverted), not the length field. Captures 63–64 switch the vendor
  application's profiles 1→2→3; the protocol still sends `0x02 01` and has no
  demonstrated onboard-profile selector.
- **Captures 76–92 are a negative result for the vendor Mouse page.** Changing
  move speed, pointer precision, scroll speed, scroll-one-page, double-click
  speed or key response never changes a USB feature report or OUT block: every
  file rewrites the same full profile transaction as capture 76. Those
  controls are host/OS settings in the captured utility, not mouse firmware.
  The vendor commands `0x04`, `0x07` and `0x8b` appear in none of the 95
  supplied files; the protocol layer now rejects any command identifier
  outside the captured allow-list.
- No capture contains a configuration read-back, and none contains macro
  upload or playback traffic, so no onboard macro protocol is implemented.
- The official driver writes every configuration block on every action and
  then sends the `0x08` commit. This application writes only the selected
  feature's blocks. That minimal feature-only transaction is protocol-tested
  and mock-tested but not yet hardware-verified.

The read-only `0x83`/`GET_REPORT` handshake was performed on the attached
device with the new probe. It returned the live token
`02 0f f2 00 00 00` and confirmed key `FB1570`. No `0x03` echo, button-table
write or other configuration packet was sent. The live token differed from
the earlier capture in one byte, so the application always echoes the token
it just read. A later read-only run of the same probe returned
`02 0f f2 40 00 00` and reconfirmed `FB1570`; in both runs the token was read
from the device, never hard-coded.

| Feature | Protocol identified | Implemented | Physical hardware verified |
|---|---|---|---|
| Device detection, interface layout, descriptor gate | yes | yes | **yes** (read-only) |
| Cipher key / read handshake | yes | yes | **yes** (read-only probe, 2026-12-15) |
| Physical button → table slot mapping | yes (captures) | yes | mapping capture-derived; buttons not pressed in this session |
| Button table write, block 1 | yes | yes | **no** (not written in this session) |
| Button table write, block 2 | reference | yes | **no** |
| Read current button table | no | no | no |
| DPI values / stages / colours | yes (captures 19–62 + vendor table) | **yes** | **no** (write not tested on hardware) |
| Lighting mode / colour / intensity / speed | yes (captures 33–58, 65–75) | **yes** | **no** |
| Polling-rate value | yes (captures 22–25) | **yes** | **no** |
| Vendor Mouse-page move/scroll/double-click/pointer-precision values | host-only in captures 76–92; no USB field | **yes** via KDE/KWin equivalents | OS-level only |
| Key response / lift-off / sensor values | no | no | no |
| KDE pointer/scroll/double-click settings | n/a (host API) | yes | OS-level only |

The normal UI is limited to Profiles, Keys, Performance and Lighting.
The detailed capability matrix and protocol diagnostics remain available
internally for development and troubleshooting, but they are not part of the
normal user interface. A result is never reported as "applied" or "verified":
the mouse cannot be read back. Every write requires an explicit Apply action.
The underlying API result is labelled **transfer completed — unverified**; the
UI reports only that the settings were sent.

The read-only handshake and the descriptor gate are separate from a
configuration write. The button-table, DPI, polling and lighting write paths
are covered by protocol, sequence and mock tests. None of those writes was
exercised on the physical mouse in this session. A write result is always
**transfer completed — unverified**.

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
  mapping, shows them on the embedded SM809 mouse photograph with a red marker
  on the selected physical button, and preserves
  unknown entries. Buttons 12 (Left Click) and 13 (Right Click) are locked at
  the validation layer and cannot be reassigned. The action catalog includes
  the capture-confirmed forward/back codes, editing shortcuts, media and
  browser actions, DPI and polling button actions, scroll and rapid fire.
- **Keys, Performance and Lighting.** The **Keys** page edits one active
  64-byte button table (the block the official driver changes) and the action
  catalog. The captured SM809 factory defaults come from capture 19; the mouse
  cannot be read back, so they are explicit application-side defaults. The **Performance** page edits up to
  eight 100-step DPI stages over the full 100–24,000 DPI range (including
  values above 12,000), the active stage, per-stage indicator colours, the
  four captured polling rates and the KDE pointer settings. The KDE controls
  are explicitly host settings: captures 76–92 show the vendor utility's
  move speed, pointer precision, scroll speed, scroll-one-page, double-click
  and key-response controls produce no USB configuration change. The page
  states that key response, lift-off/distance and 32,000 DPI are not
  implemented. The
  **Lighting** page offers the twelve captured modes with only the parameters
  each mode transmits, plus colour, brightness and speed; YO-YO and Marbles
  expose the speed control established by captures 65–75. Every firmware
  write uses the captured handshake, the relevant commands and the `0x08`
  commit; it does not touch the other feature blocks. The mouse cannot be
  read back, so a result is labelled unverified.
- **Local profiles and backups.** Create, rename, duplicate, delete, reset,
  import/export, switch active profile. Saves and backups are atomic under the
  XDG config directory. The app-side journal records the last table it sent;
  it is explicitly not a device read-back.
- **Diagnostics.** The engineering diagnostics remain available through
  `--diagnostics` and the loopback API: session/desktop, paths, udev state,
  device descriptors, compatibility checks, capability matrix, last software
  probe result and journal. They are not exposed in the normal user
  interface.
- **KDE integration.** Native window, desktop launcher/icons, dark/light theme
  following KDE, notifications through `notify-send`, native dialogs through
  `kdialog`, and OS pointer/scroll/double-click settings through KWin D-Bus and
  KDE config. Those OS settings are never presented as mouse firmware.

## What is deliberately not implemented or not yet verified

- **Exact interpretation of high DPI values.** The vendor encoder halves the
  DPI/100 index above 12,000, so 24,000 and 12,000 (for example) send the same
  `0x11` byte. Captures 59–62 show the official driver writing those values
  with no extra high-range command, so the app now supports the full
  100–24,000 range and range crossings. The vendor's `0x07` high-range mask
  is still absent from every capture and is not sent. Whether the mouse
  applies the exact requested high value needs a physical check.
- **Minimal feature-only write acceptance.** The vendor always writes the full
  configuration. The app sends only the DPI, polling or lighting blocks plus
  the captured commit so it does not overwrite unrelated settings. This
  transaction is not shown in a capture and must be verified on hardware. A
  failed minimal write leaves the device state unknown.
- **Uncaptured vendor commands (`0x04`, `0x07`, `0x8b`).** They appear in the
  installed vendor application but in none of the 95 supplied files 00–92,
  including the high-DPI captures 59–62 and the Mouse-page captures 76–92.
  The protocol command builders reject every identifier outside the captured
  allow-list, so they cannot be sent.
- **Performance/sensor/debounce values.** No sensor, debounce, lift-off,
  sleep or motion-value command is identified. Mouse speed, pointer
  precision, scroll speed and double-click speed on the Performance page are
  KDE OS settings, not firmware. Key response (90–92), scroll one page
  (83–86) and lift-off/distance have no implemented host or firmware value.
  32,000 DPI is not demonstrated by any capture and is rejected; the captured
  vendor table plus its halving path covers at most 24,000 DPI.
- **Button-table read-back.** No read command exists. The 0x83 handshake
  returns a token, not the table. No "read from mouse" state is shown.
- **Onboard profile switching and factory reset.** No selector/reset command
  is identified. Captures 63–64 switch the vendor application's profiles
  1→2→3 but still send `0x02 01`; the application therefore keeps local
  profiles and does not claim onboard profile banks. Local profile reset is
  not a factory reset.
- **Windows binaries, Wine and the Beken `04f3:026e` protocol.** Not used.

The Beken SM809-Control commands are for a different chip and are never sent
to this device. Product advertising for related OEM mice is not a command set.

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
marks every operation simulated. It is for UI/API development only.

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
denied. The connection indicator in the header shows the state; click it for
simple guidance. Do not work around a permission failure by running the GUI
as root.

## Using the application

1. Connect the mouse. The header shows **Connected** when the device is ready
   (or **Disconnected**, with simple guidance when it is not). The optional
   compatibility and handshake diagnostics remain available through the CLI
   and the internal API.
2. Open **Keys**. Select a numbered physical button on the mouse photograph
   or in the tile list; the red marker moves to that physical button and the
   matching control panel opens for it.
   **Save** stores the edit locally. **Apply to mouse** saves the profile and
   sends the complete active 64-byte button table. Buttons 12 and 13 are
   highlighted as locked and cannot be edited.
3. Open **Performance**. Edit DPI stages, the active stage, indicator colours
   and polling rate. **Apply to mouse** sends DPI and polling-rate commands
   (with the captured commit). The KDE pointer speed, scroll speed and
   double-click controls are separate host settings and have their own Apply
   button; they are not stored in the profile. Captures 76–92 confirm that the
   vendor utility's equivalent Mouse-page controls are not USB configuration.
   DPI values from 100 to 24,000 in 100-step increments are supported,
   including changes across 12,000; 32,000 DPI is not supported by the
   captured encoder. Key response and lift-off/distance are shown as
   unavailable rather than guessed.
4. Open **Lighting**. Choose an effect; the page shows only the controls that
   effect uses (colour, colour cycle, brightness, speed and length). YO-YO and
   Marbles show the speed control (captures 65–75).
   **Apply to mouse** sends the lighting commands and the commit.
5. Open **Profiles** to create, rename, duplicate, export, reset, delete and
   switch local profiles. **Reset** means the captured profile defaults, not a
   factory reset of the mouse.
The button table is sent as the complete 64-byte active block. The protocol
offers no per-entry write. The mouse's current table cannot be read or backed
up. The official driver's full write also includes blocks 2–4, the cycle
colour palette and every other feature block. This application sends only the
active button block for Keys, or only the DPI, polling or lighting blocks for
those feature pages, followed by the same commit. The cycle palette and button
blocks 2–4 are not sent by the feature pages. The Layer 1/Layer 2 selector
from earlier builds has been removed: the official driver edits only block 1
for button reassignment, so the app now has one straightforward button table.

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
includes the active `buttons` table and the `performance` (polling rate and
DPI) and `lighting` configurations. Profiles written by older builds with the
two-entry `layers` field are migrated on load: the first table becomes the
active table and an untouched Argus-era default is upgraded to the captured
SM809 factory table. Unknown legacy fields are ignored. Saves and backups are
atomic. Backups are pruned to the newest 30.

## Testing

```bash
go test ./...
```

Coverage includes:

- Target and Argus cipher vectors, checksums, malformed packets, the `0x83`
  handshake, key detection, key fallback, token echo, and the exact write
  sequence (including a failed handshake leaving configuration untouched).
- DPI/polling/lighting encoders against captured payloads (default DPI
  table, 3200→3300, all four polling rates, all twelve lighting mode/parameter
  combinations, RGB changes), validation, the high-DPI boundary rule,
  feature-only write sequences and mock feature transfers.
- Direct audit of every USBPcap file 00–92: the 00 enumeration-only capture,
  all 94 action files and 96 vendor transactions, the captured command
  allow-list (including the absence of 0x04/0x07/0x8b), and byte-for-byte
  equality of the Mouse-page captures 76–92 with the capture-76 baseline.
- The protocol command builders refuse any command identifier outside the
  captured allow-list.
- Captured SM809 factory defaults for all 16 physical buttons, protected
  Button 12/13 validation, unknown-entry preservation, physical button
  mapping, slot diffs and action catalog evidence. Store/API tests cover
  rejected protected-button saves/imports, legacy-layer migration and reset.
  The embedded UI is checked for the removed Layer 1/Layer 2 selector.
- Profile create/save/rename/duplicate/delete/reset, last-profile protection,
  import/export, backup/restore, theme, journal and legacy-field handling.
- USB descriptor parsing, interface/endpoint checks, USBFS struct layout and
  sysfs HID report descriptors.
- Mock device discovery, selection, disconnect/reconnect invalidation, write
  gating, read-only probes and failure propagation.
- HTTP API auth, no startup writes, required write acknowledgement, active
  profile guard, mock outcomes, write-failure classification, profile
  lifecycle, theme, KDE/KWin OS-settings endpoints and the capability matrix.

The test suite does not claim physical verification of a configuration write.
See [docs/TESTING.md](docs/TESTING.md) for the physical procedure and the
current evidence.

## Linux desktop notes

- **Wayland:** the app uses a native WebKitGTK window. Hardware button actions
  live in the mouse firmware. No X11 global hooks, `xdotool` or other
  X11-only input tools are used.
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
| ![Keys dark](docs/screenshots/buttons-dark.png) | ![Keys light](docs/screenshots/buttons-light.png) |

More detail: [docs/KDE_WAYLAND.md](docs/KDE_WAYLAND.md).

## Hardware protocol and support documentation

- [docs/PROTOCOL_CAPTURES.md](docs/PROTOCOL_CAPTURES.md) — capture inventory,
  frame references, byte-level differentials, evidence matrix, confidence and
  missing evidence.
- [docs/CAPTURE_INVENTORY.md](docs/CAPTURE_INVENTORY.md) — complete inventory
  of all 95 USBPcap files 00–92, with missing/duplicate numbers and per-file
  analysis status.
- [docs/PROTOCOL_HOLTEK.md](docs/PROTOCOL_HOLTEK.md) — cipher/key, handshake,
  packets, write sequence, table model, button encodings and unknowns.
- [docs/usb-protocol.md](docs/usb-protocol.md) — DPI, polling-rate and
  lighting protocol recovered from captures 19–92, the Mouse-page negative
  result in 76–92, and the protocol evidence matrix.
- [docs/HARDWARE_VERIFICATION.md](docs/HARDWARE_VERIFICATION.md) — controlled
  test workflow for the physical mouse (DPI, polling rate, lighting and
  persistence).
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
- [docs/TEST_RESULTS.md](docs/TEST_RESULTS.md) — automated results for this
  pass and the remaining physical-validation work.
- [docs/IMPLEMENTATION_SUMMARY.md](docs/IMPLEMENTATION_SUMMARY.md) — files and
  behaviour changed by the capture 00–92 review.
- [docs/KDE_WAYLAND.md](docs/KDE_WAYLAND.md) — desktop integration and Wayland
  limits.

## Credits and licence

MIT. The GUI's visual language and reusable assets are adapted from
SM809-Control (MIT). The Holtek protocol implementation is based on the
pcyes-argus-mouse-linux research (MIT); the target cipher key and handshake
were recovered from the official-driver captures. The WebKitGTK wrapper is
the vendored webview_go project (MIT). See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

This is independent software and is not affiliated with SOLAKAKA, Holtek,
E-Signal, PCYes, the SM809-Control authors or the Argus project authors.
