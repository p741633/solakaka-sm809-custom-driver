# Solakaka SM809 Custom Driver

A native Linux desktop configuration application for the **SOLAKAKA SM809
Wired** family and compatible OEM mice that use the **Holtek** `04d9:a09f`
configuration protocol. The executable is `solakaka-sm809`; the command-line
help calls it **SM809 Control (Wired)**, and logs use **SM809 Control**.

The application targets **KDE Plasma 6 on Wayland** as the primary desktop
(X11/XWayland is a secondary path). It runs as a normal desktop user in a
native GTK 3 / WebKitGTK 4.1 window served by an embedded, token-protected
local API.

| Dark theme | Light theme |
|---|---|
| ![Keys page in the dark theme](docs/screenshots/buttons-dark.png) | ![Keys page in the light theme](docs/screenshots/buttons-light.png) |

The dark-theme screenshot uses the theme-matched mouse photograph
[`web/assets/sm809-mouse-dark.jpg`](web/assets/sm809-mouse-dark.jpg).

## Project overview

The application configures the mouse's button table, DPI stages, polling rate
and lighting through the vendor HID configuration interface (USB interface 2).
It also provides local profiles, KDE desktop integration and read-only
diagnostic probes.

**Supported device.** A Holtek `04d9:a09f` mouse with the documented
three-interface layout and 28-byte configuration HID report descriptor. The
attached development device reports `E-Signal` / `USB Gaming Mouse`,
`bcdDevice 03.01`. Other OEM mice share this USB ID, so the application
verifies the interface layout and report descriptor before enabling any write.

**Not supported.** The Beken `04f3:026e` SM809/SM809 Pro protocol is a
different chip and is never used. Other Holtek `04d9:a09f` firmware layouts are
rejected by the compatibility gate.

**Verification status.** Device detection, the compatibility gate, the
interface-2 descriptor check and the read-only `0x83`/GET_REPORT cipher
handshake have been exercised on the attached mouse. Button, DPI, polling-rate
and lighting writes are implemented and covered by protocol, sequence and mock
tests, but have **not** been verified on physical hardware. No configuration
read-back command is known, so the API returns state `unverified` with outcome
`transfer-complete-unverified`; the UI reports only that the settings were
sent. See [hardware support](docs/hardware/README.md),
[physical verification](docs/hardware/verification.md) and
[testing](docs/reference/testing.md).

## Features

- **Device discovery and compatibility gate.** Finds `04d9:a09f` devices
  through sysfs, selects the only device automatically when one is present,
  and verifies the interface layout and the exact 28-byte interface-2 HID
  report descriptor through USBFS before any write. Kernel drivers on
  interfaces 0 and 1 are never detached.
- **Keys.** Edits the one active 64-byte button table used by the official
  driver, shows the 16 physical buttons on an embedded SM809 photograph, uses
  the captured SM809 factory defaults, and locks Left Click and Right Click.
  The action catalog covers mouse buttons, keyboard and editing shortcuts,
  media/browser actions, scroll, DPI/polling/lighting button actions and rapid
  fire. Unknown entries are preserved.
- **Performance.** Configures up to eight DPI stages from 100 to 24,000 DPI in
  100-DPI steps, the active stage, per-stage indicator colours, and the four
  captured polling rates (125, 250, 500 and 1000 Hz). KDE/KWin pointer
  settings are edited separately and are never presented as mouse firmware.
- **Lighting.** Offers the twelve captured lighting effects with the controls
  each effect transmits, fixed RGB colour, cycle colours, brightness, speed
  and length. The eight-colour cycle palette stored on the mouse is preserved
  and is not rewritten.
- **Profiles.** Local profiles with create, rename, duplicate, delete, reset,
  import/export and switching. Profiles are saved atomically, full-store
  backups are kept, and older two-layer profiles are migrated on load. The
  profile selector in the shared header switches the active profile from any
  page without sending a configuration write to the mouse.
- **KDE integration.** Native WebKitGTK window, system dark/light theme
  following, desktop notifications, optional `kdialog` file dialogs and
  KWin/KConfig pointer settings.
- **Diagnostics.** Read-only `--diagnostics`, `--read-feature` and
  `--probe-handshake` commands, an explicit `--mock` development mode, and a
  single-instance lock. The application never writes configuration at
  startup, during scanning, or when selecting a profile.

**Not implemented:** configuration read-back, onboard profile switching or
factory reset, hardware macros, 32,000 DPI, key response, scroll-one-page and
lift-off/distance. The vendor-only commands `0x04`, `0x07` and `0x8b` are
absent from the supplied captures and are rejected by the command allow-list.
See [hardware support](docs/hardware/README.md) and
[the protocol record](docs/usb-protocol/README.md).

## Requirements

- **OS:** Arch Linux with KDE Plasma 6 on Wayland for the primary experience.
  X11/XWayland is supported as a secondary path.
- **Build:** Go 1.24 or newer, `gcc`, `pkgconf`, GTK 3 and WebKitGTK 4.1
  development files. The build uses cgo.
- **Runtime:** GTK 3, WebKitGTK 4.1 and glibc. `notify-send` from `libnotify`
  provides optional notifications; the Arch package currently depends on
  `libnotify`, while a source build can run without it. `kdialog` provides
  optional native save/open dialogs. `kreadconfig6`/`kwriteconfig6` from
  `kconfig` and systemd's `busctl` provide the optional KDE pointer settings.
- **Mouse:** a `04d9:a09f` Holtek device with the supported interface layout.
  A udev rule granting access is required; the bundled rule provides it. No
  user-group membership is needed, and the GUI must not be run with `sudo`.

The application has no Python, libusb, Qt, WebView2, Wine or Windows-driver
dependency. `kde-cli-tools` is not required on current Arch packaging;
`kdialog` is a separate package.

## Quick start

Install build dependencies and optional runtime helpers:

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 \
  libnotify kdialog kconfig
```

Clone and build:

```bash
git clone -b develop https://github.com/p741633/solakaka-sm809-custom-driver.git
cd solakaka-sm809-custom-driver
go build -o solakaka-sm809 ./cmd/solakaka-sm809
```

Install the udev rule once (a system operation), reconnect the mouse, then run
the application as the normal desktop user:

```bash
sudo ./packaging/install-udev.sh
# unplug and reconnect the mouse if it is already connected
./solakaka-sm809
```

The executable is dynamically linked and embeds the `web/` assets. It is not
static and does not need the source tree at runtime, but it still needs GTK 3,
WebKitGTK 4.1, glibc and the udev rule. The WebKitGTK Go wrapper is vendored in
`third_party/webview_go`; the build does not download Go modules from the
network.

Useful commands:

```bash
./solakaka-sm809 --version
./solakaka-sm809 --help
./solakaka-sm809 --diagnostics > /tmp/sm809-diagnostics.json
./solakaka-sm809 --probe-handshake
./solakaka-sm809 --serve
./solakaka-sm809 --mock
```

`--diagnostics` prints a JSON report without sending a configuration packet.
`--read-feature` and `--probe-handshake` are read-only hardware diagnostics.
`--mock` is an explicit demo mode with no hardware access.

The **Profiles**, **Keys**, **Performance** and **Lighting** pages edit the
active local profile. **Save** stores that profile locally; **Apply to mouse**
is the explicit action that sends the selected page's settings to the mouse.
The connection indicator shows the connection state and opens the **Device**
dialog, which shows state-specific guidance and provides refresh/retry
controls.

For package installation, udev details, updates, removal and file locations,
see [installation](docs/installation.md). Build options and packaging are in
[build](docs/build.md). Common problems are covered in
[troubleshooting](docs/troubleshooting.md).

## Documentation

The complete documentation index is [docs/README.md](docs/README.md). Key
entry points:

- [Architecture](docs/architecture.md) — components, data flow, write paths,
  storage, API and security.
- [Development](docs/development.md) — repository layout, design rules and
  contribution workflows.
- [USB protocol](docs/usb-protocol/README.md) and
  [capture evidence](docs/usb-protocol/captures.md) — protocol specification
  and the complete USBPcap record.
- [Hardware support](docs/hardware/README.md) and
  [physical verification](docs/hardware/verification.md) — capability matrix,
  verified facts and remaining unknowns.
- [GUI and desktop integration](docs/gui/README.md) — interface behaviour and
  KDE/Wayland integration.
- [Testing](docs/reference/testing.md) and
  [recorded test results](docs/reference/test-results.md).
- [Historical material](docs/README.md#historical-material) — dated
  pre-capture analysis retained for provenance.

## License

MIT. See [LICENSE](LICENSE) and
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

The GUI's visual language and reusable assets are adapted from
[SM809-Control](https://github.com/maxim4ik163/SM809-Control) (MIT). The
Holtek protocol work is based on the
[pcyes-argus-mouse-linux](https://github.com/JConradoN/pcyes-argus-mouse-linux)
research (MIT). The target cipher key and handshake were recovered from the
official-driver captures. The WebKitGTK wrapper is the vendored `webview_go`
project (MIT).

This is independent software and is not affiliated with SOLAKAKA, Holtek,
E-Signal, PCYes, the SM809-Control authors or the Argus project authors.
