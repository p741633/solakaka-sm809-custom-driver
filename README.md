# Solakaka SM809 Custom Driver

A native Linux desktop configuration application for the **SOLAKAKA SM809
Wired** family and compatible OEM mice that use the **Holtek** `04d9:a09f`
configuration protocol. The application is built as `solakaka-sm809` and is
also referred to as **SM809 Control (Wired)** in its command-line output and
logs.

It targets **KDE Plasma 6 on Wayland** (X11/XWayland is a secondary path) and
runs as a normal desktop user. The interface is a native WebKitGTK window
served by an embedded, token-protected local API.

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

**Supported device.** The target is a **Holtek** `04d9:a09f` mouse with the
documented three-interface layout and 28-byte configuration HID report
descriptor. The attached development device reports `E-Signal` /
`USB Gaming Mouse`, `bcdDevice 03.01`. Other OEM mice share this USB ID, so the
application verifies the interface layout and report descriptor before
enabling any write.

**Not supported.** The Beken `04f3:026e` SM809/SM809 Pro protocol is a
different chip and is never used. Other **Holtek** `04d9:a09f` firmware layouts
are rejected by the compatibility gate.

**Verification status.** Device detection, the compatibility gate and the
read-only `0x83`/`GET_REPORT` cipher handshake have been exercised on the
attached mouse. Button, DPI, polling-rate and lighting writes are implemented
and covered by protocol, sequence and mock tests, but have **not** been
verified on physical hardware. The firmware has no configuration read-back, so
the API labels a completed transfer **transfer completed — unverified** and the
UI reports only that the settings were sent. See the
[hardware support matrix](docs/HARDWARE_SUPPORT.md),
[testing notes](docs/TESTING.md) and
[physical verification workflow](docs/HARDWARE_VERIFICATION.md).

## Features

- **Device discovery and compatibility gate.** Finds `04d9:a09f` devices
  through sysfs, selects only one automatically, and verifies the interface
  layout and the exact 28-byte interface-2 HID report descriptor through
  USBFS before any write. Kernel drivers on interfaces 0 and 1 are never
  detached.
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
- **Lighting.** Offers the twelve captured lighting effects with only the
  parameters each effect transmits, plus fixed RGB colour, colour cycling,
  brightness, speed and length. The eight-colour cycle palette stored on the
  mouse is preserved and is not rewritten.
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
lift-off/distance. Key response, scroll-one-page and lift-off have no
identified firmware command. See
[hardware support](docs/HARDWARE_SUPPORT.md) and
[the protocol record](docs/usb-protocol.md).

## Requirements

- **OS:** Arch Linux with KDE Plasma 6 on Wayland for the primary experience.
  X11/XWayland is supported as a secondary path.
- **Build:** Go 1.24 or newer, `gcc`, `pkgconf`, GTK 3 and WebKitGTK 4.1
  development files. The build uses cgo.
- **Runtime:** GTK 3, WebKitGTK 4.1 and glibc. `notify-send` from `libnotify`
  provides optional desktop notifications. `kdialog` provides optional native
  save/open dialogs, and `kconfig` (`kreadconfig6`/`kwriteconfig6`) plus
  systemd's `busctl` provide the optional KDE pointer settings.
- **Mouse:** a `04d9:a09f` **Holtek** device with the supported interface layout.
  The bundled udev rule is required for access. No user-group membership is
  needed, and the GUI must not be run with `sudo`.

The application has no Python, libusb, Qt, WebView2, Wine or Windows-driver
dependency.

## Installation and build (Arch Linux)

### 1. Install dependencies

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify kde-cli-tools kconfig
```

- `go`, `gcc` and `pkgconf` are build tools. `gcc` and `pkgconf` are needed
  because the application links to GTK and WebKitGTK through cgo.
- `gtk3` and `webkit2gtk-4.1` provide both the development files used by the
  build and the shared libraries needed at runtime.
- `libnotify` provides `notify-send` for best-effort desktop notifications.
- `kde-cli-tools` and `kconfig` are the KDE integration packages included in
  the recommended install command. The application uses `kdialog` for native
  save/open dialogs and the `kreadconfig6`/`kwriteconfig6` helpers from
  `kconfig` for the KDE double-click setting. On current Arch packaging
  `kdialog` is provided by the separate `kdialog` package; install it if
  native file dialogs are unavailable (the UI falls back to a browser file
  picker).
- Systemd's `busctl` is used for KWin pointer settings and ships with
  systemd on a normal Plasma system.

### 2. Clone the repository

```bash
git clone -b develop https://github.com/p741633/solakaka-sm809-custom-driver.git
cd solakaka-sm809-custom-driver
```

This checks out the `develop` branch, which is the branch used by this
documentation and build command.

### 3. Build the executable

```bash
go build -o solakaka-sm809 ./cmd/solakaka-sm809
```

This compiles the `solakaka-sm809` command, links GTK 3 and WebKitGTK 4.1 via
cgo, and embeds the files under `web/` into the binary. The executable is
written to `./solakaka-sm809` in the repository root.

The WebKitGTK Go wrapper is vendored in `third_party/webview_go` and referenced
through a `replace` directive in `go.mod`, so the Go build does not need to
download modules from the network. `CGO_ENABLED=1` is required and is the
default on a normal Arch Go installation.

The executable is a normal dynamically linked Linux binary. It is **not**
static: GTK 3, WebKitGTK 4.1, glibc and the other shared libraries it links to
must be installed at runtime. Build tools such as `go`, `gcc` and `pkgconf` are
not needed at runtime. The embedded web assets mean the binary does not need
the source directory to run and can be copied to another location; the udev
rule must still be installed. To check its shared-library dependencies:

```bash
ldd ./solakaka-sm809
```

For a system package, build options, and packaging details, see
[docs/BUILD.md](docs/BUILD.md). To build and install the Arch package, see
[docs/INSTALLATION.md](docs/INSTALLATION.md).

## Running the application

Install the udev rule once (a system operation, so it uses `sudo`), then
reconnect the mouse if it was already plugged in:

```bash
sudo ./packaging/install-udev.sh
# unplug and reconnect the mouse
```

Start the application as your normal desktop user:

```bash
./solakaka-sm809
```

If you installed the Arch package instead of building from source, run:

```bash
solakaka-sm809
```

The udev rule grants the active local desktop session access to the USB device
node using `uaccess` and also sets permissions on the matching USB and hidraw
devices. Do not add yourself to a special group for this application and do
not run the GUI with `sudo`. The header's connection indicator shows
**Connected** or **Disconnected**; click it to open the **Device** dialog for
guidance, a device list, refresh and retry.

The **Profiles**, **Keys**, **Performance** and **Lighting** pages edit the
active local profile. **Save** stores the profile locally; **Apply to mouse**
is the explicit action that sends the selected feature's blocks to the mouse.
The mouse cannot be read back. A write result therefore means only that the
USB transfer completed, not that the firmware applied or persisted the value;
the API labels that result **transfer completed — unverified** and the UI
reports only that the settings were sent.

Useful commands:

```bash
./solakaka-sm809 --version
./solakaka-sm809 --diagnostics
./solakaka-sm809 --help
```

`--diagnostics` prints a JSON report and sends no configuration packet.
`--read-feature` and `--probe-handshake` are read-only hardware diagnostics.
`--serve` runs the local UI without a native window, and `--mock` starts the
explicit demo mode. Full flag descriptions and permission details are in
[docs/INSTALLATION.md](docs/INSTALLATION.md).

## Updating the application

For a source checkout on the `develop` branch:

```bash
cd solakaka-sm809-custom-driver
git pull
go build -o solakaka-sm809 ./cmd/solakaka-sm809
```

Restart the application after rebuilding. Local profiles, settings and backups
are preserved in your XDG directories. If the pull changed dependencies or
the udev rule, install any new packages and re-run
`sudo ./packaging/install-udev.sh`, then reconnect the mouse.

If you installed the Arch package, rebuild `dist/` with
`./packaging/build-package.sh` and reinstall the resulting package with
`sudo pacman -U`. See [docs/INSTALLATION.md](docs/INSTALLATION.md) for
package update and uninstall instructions.

## Troubleshooting

- **A shared library is missing.** Install the runtime packages with
  `sudo pacman -S --needed gtk3 webkit2gtk-4.1 libnotify`, then check with
  `ldd ./solakaka-sm809`.
- **The build fails.** Confirm Go 1.24 or newer, the dependencies above, and
  that cgo is enabled (`go env CGO_ENABLED` should report `1`). On a system
  with a read-only Go build cache, set a writable cache such as
  `GOCACHE="$(mktemp -d)"`.
- **The mouse is not detected.** Check `lsusb -d 04d9:a09f`, use wired mode,
  and use **Refresh** in the **Device** dialog. Only `04d9:a09f` devices are
  listed; multiple matching devices must be selected explicitly.
- **The mouse is detected but access is denied.** Install the udev rule as
  shown above, reload the rules with `sudo udevadm control --reload-rules`,
  reconnect the mouse, and run the GUI as the same normal user. Do not run it
  with `sudo`.
- **The application reports a layout mismatch or a busy interface.** A
  matching VID/PID is not enough; the interface layout and 28-byte descriptor
  must match. Close other configuration software, reconnect the mouse, and do
  not force a write.
- **A write result is unverified.** That is expected: the firmware has no
  configuration read-back. See [docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md)
  and [docs/HARDWARE_SUPPORT.md](docs/HARDWARE_SUPPORT.md).
- **The window is blank on X11/XWayland.** The application applies the
  documented WebKitGTK rendering workaround when a usable Wayland session is
  not available. Wayland is the primary path.
- **Pointer settings are unavailable.** They require a KDE Plasma Wayland
  session, systemd's `busctl`, and the `kconfig` helpers. They are host
  settings and are not stored on the mouse.

For logs, diagnostic commands and the full list, see
[docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md).

## Documentation

**Using and building the application**

- [docs/BUILD.md](docs/BUILD.md) — detailed build instructions, dependencies
  and build options.
- [docs/INSTALLATION.md](docs/INSTALLATION.md) — package and source
  installation, udev permissions, updates, removal and file locations.
- [docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md) — common problems and
  diagnostic procedures.
- [docs/KDE_WAYLAND.md](docs/KDE_WAYLAND.md) — KDE Plasma and Wayland
  integration.

**Development and architecture**

- [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) — development environment,
  repository layout, testing workflow and contribution notes.
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — application architecture,
  components, data flow and security boundaries.
- [docs/TESTING.md](docs/TESTING.md) — automated tests, mock scenarios and the
  physical test procedures.
- [docs/TEST_RESULTS.md](docs/TEST_RESULTS.md) — recorded test results and
  outstanding physical validation work.

**Protocol, hardware and evidence**

- [docs/usb-protocol.md](docs/usb-protocol.md) — USB HID protocol recovered
  from captures 00–92: handshake, DPI, polling, lighting, profiles and open
  questions.
- [docs/PROTOCOL_**Holtek**.md](docs/PROTOCOL_**Holtek**.md) — **Holtek** `04d9:a09f`
  cipher, handshake, transaction sequence, button table and action encodings.
- [docs/PROTOCOL_CAPTURES.md](docs/PROTOCOL_CAPTURES.md) — capture 00–18
  evidence, frame references, byte-level differentials and confidence notes.
- [docs/CAPTURE_INVENTORY.md](docs/CAPTURE_INVENTORY.md) — complete inventory
  of all supplied USBPcap files and analysis status.
- [docs/HARDWARE_SUPPORT.md](docs/HARDWARE_SUPPORT.md) — capability matrix,
  verified facts and known limitations.
- [docs/HARDWARE_INVESTIGATION.md](docs/HARDWARE_INVESTIGATION.md) — read-only
  investigation of the attached device.
- [docs/HARDWARE_VERIFICATION.md](docs/HARDWARE_VERIFICATION.md) — controlled
  procedure for physical write verification.

**Historical research and audits**

- [docs/FEATURE_AUDIT.md](docs/FEATURE_AUDIT.md) — pre-capture feature and
  architecture audit, retained for its analysis and references.
- [docs/PHASE1_ANALYSIS.md](docs/PHASE1_ANALYSIS.md) — initial repository,
  GUI and Windows-dependency analysis.
- [docs/IMPLEMENTATION_SUMMARY.md](docs/IMPLEMENTATION_SUMMARY.md) — changes
  made during the capture 00–92 review.
- [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) — third-party projects,
  licences and reused assets.

## License

MIT. See [LICENSE](LICENSE) and
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

The GUI's visual language and reusable assets are adapted from
[SM809-Control](https://github.com/maxim4ik163/SM809-Control) (MIT). The
**Holtek** protocol work is based on the
[pcyes-argus-mouse-linux](https://github.com/JConradoN/pcyes-argus-mouse-linux)
research (MIT). The target cipher key and handshake were recovered from the
official-driver captures. The WebKitGTK wrapper is the vendored `webview_go`
project (MIT).

This is independent software and is not affiliated with SOLAKAKA, **Holtek**,
E-Signal, PCYes, the SM809-Control authors or the Argus project authors.
