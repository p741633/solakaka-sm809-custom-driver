# Installation, update and removal

This guide covers installing and running the application on Arch Linux and
setting up access to the mouse. Build instructions, dependency details and
build options are in [build.md](build.md). Common problems are covered in
[troubleshooting.md](troubleshooting.md).

## Supported system and device

- **OS:** Arch Linux. KDE Plasma 6 on Wayland is the primary target;
  X11/XWayland is a secondary path.
- **Mouse:** a Holtek `04d9:a09f` device with the documented three-interface
  layout and 28-byte configuration HID report descriptor. The attached target
  reports `E-Signal` / `USB Gaming Mouse`, `bcdDevice 03.01`. Other OEM mice
  share the USB ID, so the application verifies the layout and descriptor
  before enabling a write.
- **Not supported:** the Beken `04f3:026e` SM809/SM809 Pro protocol, and
  Holtek devices with a different interface layout.

## Runtime dependencies

- GTK 3, WebKitGTK 4.1 and glibc are required for the native window.
- `notify-send` from `libnotify` provides best-effort desktop notifications.
  The application still runs without it, but no notification is shown. The
  Arch package currently lists `libnotify` as a dependency.
- `kdialog` provides optional native KDE save/open dialogs in the native
  window. Without it the UI falls back to the browser file picker. On current
  Arch packaging `kdialog` is its own package; it is not part of
  `kde-cli-tools`.
- `kreadconfig6` and `kwriteconfig6` from `kconfig` are needed to read and
  write the global KDE double-click interval.
- `busctl` from systemd is needed to read and write the KWin pointer
  settings. A normal KDE Plasma session provides it.
- A udev rule is needed for access to the configuration interface. See
  [udev rules and permissions](#udev-rules-and-permissions).

The application does not use Python, libusb, Qt, WebView2, Wine or the Windows
driver at runtime. Build tools such as Go, GCC and pkgconf are not runtime
dependencies.

## Install

### Arch package from this checkout

`./packaging/build-package.sh` builds a local package from the checkout. It
requires `makepkg` and the build dependencies listed in [build.md](build.md).
It creates a source archive, runs `makepkg` in a temporary directory, and
copies the result to `dist/`:

```bash
./packaging/build-package.sh
sudo pacman -U dist/solakaka-sm809-1.0.7-1-x86_64.pkg.tar.zst
```

The exact package filename depends on the version and architecture; install
the package that appears in `dist/`. The package installs:

- `/usr/bin/solakaka-sm809`
- `/usr/share/applications/solakaka-sm809.desktop`
- hicolor icons from 16 to 256 px
- `/usr/lib/udev/rules.d/70-solakaka-sm809.rules`
- the README, documentation, licence and third-party notices

After installation, unplug and reconnect a mouse that was already connected so
the new udev rule is applied. The package's post-install message repeats the
reload commands. For a published package, replace the local source archive in
`packaging/PKGBUILD` with a tagged release URL and pin its `sha256sums`; the
local checkout build uses `SKIP` because the archive is created at build time.

### Source build

Build the executable as described in [build.md](build.md), then install the
udev rule once and run the application as your normal desktop user:

```bash
go build -o solakaka-sm809 ./cmd/solakaka-sm809
sudo ./packaging/install-udev.sh
./solakaka-sm809
```

See [udev rules and permissions](#udev-rules-and-permissions) for what the
install script does and when to reconnect the mouse.

### Per-user launcher and icons

A source checkout can install a launcher and icons for the current user
without a system package:

```bash
./packaging/install-user.sh
# or, with a specific binary:
SM809_BIN=/path/to/solakaka-sm809 ./packaging/install-user.sh
```

The launcher points to the absolute path of the binary found in the checkout
or on `PATH`. This script does not install the udev rule and does not install
the binary system-wide. Remove the launcher and icons with:

```bash
./packaging/install-user.sh --uninstall
```

## udev rules and permissions

The configuration interface is USB interface 2. It has no input endpoint, so
Linux does not create `/dev/hidraw` for it and `usbhid` does not bind it. The
application opens the USB device node under `/dev/bus/usb/` directly through
USBFS. Interfaces 0 and 1 remain with `usbhid`; the application never detaches
them.

The bundled rule is:

```udev
SUBSYSTEM=="usb", ATTR{idVendor}=="04d9", ATTR{idProduct}=="a09f", TAG+="uaccess"
SUBSYSTEM=="usb", ENV{DEVTYPE}=="usb_device", ATTR{idVendor}=="04d9", ATTR{idProduct}=="a09f", MODE="0666"
KERNEL=="hidraw*", SUBSYSTEM=="hidraw", ATTRS{idVendor}=="04d9", ATTRS{idProduct}=="a09f", MODE="0666"
```

- `TAG+="uaccess"` grants the active local desktop session access to the USB
  device node.
- The USB-device and hidraw rules also set mode `0666` on matching devices.
  This is the rule shipped with the application; no user-group membership is
  required.
- Installing the rule is a privileged system operation. The application
  itself never runs with `sudo` and must be started as your normal desktop
  user.

Install the rule from a source checkout with:

```bash
sudo ./packaging/install-udev.sh
```

The script copies `packaging/udev/70-solakaka-sm809.rules` to
`/etc/udev/rules.d/70-solakaka-sm809.rules`, reloads the udev rules and
triggers the matching USB IDs and hidraw devices. If access is still denied,
unplug and reconnect the mouse. Remove the source-installed rule with:

```bash
sudo ./packaging/remove-udev.sh
```

The removal script only removes the `/etc/udev/rules.d/` copy. A
package-installed rule under `/usr/lib/udev/rules.d/` is removed with
`pacman -Rns solakaka-sm809`.

The application's `--diagnostics` report includes the udev check result and
the device-node access state. The header's connection indicator and the
**Device** dialog show the user-facing state. Do not attempt to fix a
permission problem by running the GUI as root.

## Running the application

Run the executable as your normal desktop user:

```bash
./solakaka-sm809
```

If the package is installed, run `solakaka-sm809` from any directory. The
application acquires a single-instance lock under `$XDG_RUNTIME_DIR`
(falling back to the state directory). A second GUI launch exits with a message
instead of opening another writer.

The main pages are **Profiles**, **Keys**, **Performance** and **Lighting**.
**Save** stores the active profile locally. **Apply to mouse** is the explicit
action that sends the selected page's settings to the mouse. A successful API
result has state `unverified` and outcome `transfer-complete-unverified`; the
UI reports only that the settings were sent, because no configuration
read-back command is known. The **Device** dialog is opened from the header
indicator and can refresh the device list or retry verification.

Useful flags:

```bash
solakaka-sm809 --version
solakaka-sm809 --diagnostics        # JSON report, no GUI, no configuration writes
solakaka-sm809 --read-feature       # legacy GET_REPORT-only read probe
solakaka-sm809 --probe-handshake    # observed 0x83/GET_REPORT read handshake
solakaka-sm809 --serve              # loopback UI without a native window
solakaka-sm809 --mock               # explicit demo device, no hardware access
solakaka-sm809 --debug-webview      # enable WebKit developer extras
solakaka-sm809 --help
```

- `--diagnostics` prints the read-only JSON report, including the device and
  compatibility state, capability matrix, backups and app-side write journal.
  It contains no API token. Use `--probe-handshake` for the read-only cipher
  handshake evidence.
- `--read-feature` sends one HID `GET_REPORT` on the configuration interface.
  It never sends `SET_REPORT` or an output configuration transfer.
- `--probe-handshake` sends the observed `0x83` read request followed by
  `GET_REPORT`. It identifies the cipher key and token but does not send the
  `0x03` token echo or any configuration block.
- `--serve` serves the local UI without opening a native window. It prints a
  tokenized loopback URL; do not share the token.
- `--mock` is a development mode only. The UI marks it as **Demo**, and no
  hardware is accessed. `SM809_MOCK=1` in the environment has the same effect.

Logs are written to `~/.local/state/solakaka-sm809/app.log` and
`errors.log`. The logs do not contain the API token. Use `--diagnostics` for a
shareable diagnostic report; the **Device** dialog does not export a JSON
report.

## Update

For a source checkout:

```bash
git pull
go build -o solakaka-sm809 ./cmd/solakaka-sm809
```

Restart the application after rebuilding. Check the pull output for new
dependencies and re-run the udev installer if the rule changed, then reconnect
the mouse. Local profiles, settings and backups are preserved.

For an Arch package, rebuild `dist/` with `./packaging/build-package.sh` and
install the new package with `sudo pacman -U`. The `pkgver` in
`packaging/PKGBUILD` sets the package version, and the build injects it into
the executable with `-X main.version=...`.

Profiles, backups and the app-side write journal use versioned schemas. A
future store-schema change must migrate explicitly; this build rejects an
unknown schema version instead of overwriting it. Keep
`~/.local/share/solakaka-sm809/` backups when the mouse configuration matters.
Profile import/export is described in [gui/README.md](gui/README.md).

## Uninstall

Package:

```bash
sudo pacman -Rns solakaka-sm809
```

Source build:

```bash
sudo ./packaging/remove-udev.sh
./packaging/install-user.sh --uninstall
```

A source build does not install the binary system-wide. Remove the built
`solakaka-sm809` file yourself if you no longer need it; remove
`~/.local/bin/solakaka-sm809` only if you copied it there.

User data removal is explicit and separate:

```bash
rm -rf ~/.config/solakaka-sm809
rm -rf ~/.local/state/solakaka-sm809
rm -rf ~/.local/share/solakaka-sm809
```

Deleting those directories removes local profiles, logs, app-side write
records and backups. It does not change the mouse's stored configuration,
which this application cannot read or restore.

## Files and paths

The application follows the XDG base-directory variables. With a standard
desktop environment the defaults are:

| Purpose                            | Default                                                            |
| ---------------------------------- | ------------------------------------------------------------------ |
| Versioned profile/settings store   | `~/.config/solakaka-sm809/store.json`                              |
| Logs                               | `~/.local/state/solakaka-sm809/app.log`                            |
| Error-only log                     | `~/.local/state/solakaka-sm809/errors.log`                         |
| App-side last-written journal      | `~/.local/state/solakaka-sm809/last-written.json`                  |
| Full-store backups                 | `~/.local/share/solakaka-sm809/backups/`                           |
| Single-instance lock               | `$XDG_RUNTIME_DIR/solakaka-sm809.lock` (fallback: state directory) |
| Per-user launcher (source install) | `~/.local/share/applications/solakaka-sm809.desktop`               |

The store has `schemaVersion: 1`. Profiles include the active `buttons` table,
the `performance` settings (polling rate and DPI) and the `lighting`
configuration. Saves and backups are atomic, and backups are pruned to the
newest 30. Profiles from older builds with a two-entry `layers` field are
migrated on load: the first table becomes the active table, and an untouched
Argus-era default is upgraded to the captured SM809 factory table. Unknown
legacy fields are ignored.

The app-side journal records the last button table the application sent. It is
not a device read-back and is never presented as the mouse's current state.

## Package file list

The package installs the top-level README and the `docs/` tree under
`/usr/share/doc/solakaka-sm809/`, licences under
`/usr/share/licenses/solakaka-sm809/`, the udev rule under
`/usr/lib/udev/rules.d/`, and the desktop entry under
`/usr/share/applications/`.

## See also

- [build.md](build.md) — building from source and build options.
- [troubleshooting.md](troubleshooting.md) — common problems and diagnostics.
- [gui/README.md](gui/README.md) — interface, KDE Plasma and Wayland
  integration.
- [hardware/README.md](hardware/README.md) — what is implemented and
  verified.
