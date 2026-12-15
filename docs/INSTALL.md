# Installation, update and removal

Target: Arch Linux, KDE Plasma 6 (Wayland primary, X11 secondary).

## Dependencies

Build and runtime packages:

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify
```

Optional KDE file-dialog support:

```bash
sudo pacman -S --needed kde-cli-tools
```

Optional KDE/KWin OS pointer settings (Performance page):

```bash
sudo pacman -S --needed kconfig
# busctl is provided by systemd
```

The application has no Python, libusb, Qt, WebView2, Wine or Windows-driver
dependency. Go is needed only to build. Runtime packages are GTK 3,
WebKitGTK 4.1 and glibc; `notify-send` (libnotify) is used when available.
On KDE Plasma the Performance page also uses systemd's `busctl` and
`kreadconfig6`/`kwriteconfig6` from the `kconfig` package. These are normally
installed on a Plasma desktop; without them only the OS section of that page
is unavailable.

## Arch package

From the project root:

```bash
./packaging/build-package.sh
sudo pacman -U dist/solakaka-sm809-0.1.0-1-x86_64.pkg.tar.zst
```

`build-package.sh` creates a source archive from this checkout (excluding
development directories), copies `packaging/PKGBUILD` and its `.install` file
into a temporary directory and runs `makepkg`. The package installs:

- `/usr/bin/solakaka-sm809`
- `/usr/share/applications/solakaka-sm809.desktop`
- hicolor icons 16–256 px
- `/usr/lib/udev/rules.d/70-solakaka-sm809.rules`
- docs, README, licence and third-party notices

After installation, reconnect a mouse that was already plugged in so the new
udev rule is applied. The package's post-install message repeats the exact
commands.

For a published package, replace the local tarball source in `PKGBUILD` with
a tagged release URL and pin its `sha256sums`. The local build uses `SKIP`
because the archive is created at build time.

## Source build

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify
go build -o solakaka-sm809 ./cmd/solakaka-sm809
sudo ./packaging/install-udev.sh
./solakaka-sm809
```

The dependency `github.com/webview/webview_go` is vendored in
`third_party/webview_go` and patched only for the WebKitGTK 4.1 pkg-config
name. There is no network dependency for the Go build.

Optional per-user launcher/icon without a system package:

```bash
./packaging/install-user.sh
# or with a specific binary:
SM809_BIN=/path/to/solakaka-sm809 ./packaging/install-user.sh
```

## udev

The manual install rule is:

```bash
sudo ./packaging/install-udev.sh
```

This copies `70-solakaka-sm809.rules` to `/etc/udev/rules.d/`, reloads rules
and triggers the matching USB IDs. If access still fails, unplug and reconnect
the mouse. The rule uses `TAG+="uaccess"`, which grants the active local
session user access to that USB device node. It does not require a group
change and does not make the GUI run as root.

Manual removal of the source-installed rule:

```bash
sudo ./packaging/remove-udev.sh
```

The removal script only removes the `/etc/udev/rules.d/` copy. A
package-installed rule under `/usr/lib/udev/rules.d/` is removed by
`pacman -Rns solakaka-sm809`.

## Running

```bash
solakaka-sm809
```

Run as your normal desktop user. The application acquires a single-instance
lock under `$XDG_RUNTIME_DIR` (falling back to the state directory). A second
GUI launch exits with a message instead of opening another writer.

Useful flags:

```bash
solakaka-sm809 --version
solakaka-sm809 --diagnostics   # JSON report, no GUI, no configuration writes
solakaka-sm809 --read-feature   # legacy GET_REPORT-only read probe
solakaka-sm809 --probe-handshake # observed 0x83/GET_REPORT read handshake
solakaka-sm809 --serve         # loopback UI, no native window
solakaka-sm809 --mock          # explicit mock device, no hardware
```

`--mock` is a development mode only. The window and every result are marked
as mock.

## Software macro permissions

Software Macro (Host-side) is optional and separate from mouse access. It needs
two host permissions:

- `/dev/uinput` write access for playback;
- read access to `/dev/input/event*` for recording.

These are security-sensitive (input injection and input capture). The app
never uses sudo and never installs the permissions itself. The Macros page
shows the current status and the exact error. See
[KDE_WAYLAND.md](KDE_WAYLAND.md) for the optional udev/group commands. Manual
macro creation/editing and saving do not require either permission.

## Update

- Package: rebuild the package and run `sudo pacman -U` on the new artifact.
- Source: rebuild the binary and restart the app.

Profiles, backups and the last-written journal use versioned schemas. A future
store-schema change must migrate explicitly; this build rejects unknown schema
versions instead of overwriting them. Keep `~/.local/share/solakaka-sm809/`
backups when the device configuration matters.

## Uninstall

Package:

```bash
sudo pacman -Rns solakaka-sm809
```

Source:

```bash
sudo ./packaging/remove-udev.sh
./packaging/install-user.sh --uninstall
rm -f ~/.local/bin/solakaka-sm809  # only if you copied it there yourself
```

User data removal is explicit and separate:

```bash
rm -rf ~/.config/solakaka-sm809
rm -rf ~/.local/state/solakaka-sm809
rm -rf ~/.local/share/solakaka-sm809
```

Deleting those directories removes local profiles, logs, app-side write
records and backups. It does not change the mouse's stored table, which this
application cannot read.

## Troubleshooting

### The mouse is detected but access is denied

Check the **Device** page's USB access card and the compatibility checks. The
device node is normally `/dev/bus/usb/BBB/DDD`. The GUI needs read and write
access to that node; interfaces 0 and 1 remain with `usbhid`.

1. Install the udev rule (package or `sudo ./packaging/install-udev.sh`).
2. Run:

```bash
sudo udevadm control --reload-rules
sudo udevadm trigger --subsystem-match=usb --attr-match=idVendor=04d9 --attr-match=idProduct=a09f
```

3. Unplug and reconnect the mouse.
4. Run the GUI as the same normal desktop user, not with sudo.

If the node is absent, check `/dev/bus/usb` exists and the USB cable/port.
Do not attempt to fix permissions by running the GUI as root.

### No target device is listed

The app lists only `04d9:a09f` devices. Check that the mouse is connected in
wired mode and that `lsusb` reports the ID. If multiple matching devices are
present, select the intended one on **Device**; the app never guesses.

### “Layout mismatch”

A matching VID/PID is not sufficient. The interface layout, 28-byte HID report
descriptor, absence of an IN endpoint on interface 2 and the OUT endpoint must
match the documented protocol. Do not force a write. Capture a diagnostic
report and investigate the firmware variant.

### The interface is “busy”

Interface 2 must be free. The app does not detach kernel drivers. Close other
configuration software, reconnect the mouse and re-check. Do not run the app
as root to bypass this.

### Software macros report that /dev/uinput or /dev/input is unavailable

Playback needs `/dev/uinput` write access; recording needs read access to
`/dev/input/event*`. This is a host permission, not a mouse permission, and
it must not be solved by running the whole GUI as root. Use the optional
uinput/input-group setup in [KDE_WAYLAND.md](KDE_WAYLAND.md), log out and back
in, and retry. Manual macro editing and playback may still work with only the
uinput permission; recording is unavailable without input-device access.

### The window is blank on X11/XWayland

WebKitGTK can fail to paint through the DMABUF renderer on some X11 setups.
The app detects that a usable Wayland socket is not available and sets
`WEBKIT_DISABLE_DMABUF_RENDERER=1` before WebKit starts. This is the tested
workaround for the X11 secondary path. It is not applied in a working Wayland
session. If you are in an unusual mixed session, verify with:

```bash
echo "$XDG_SESSION_TYPE $WAYLAND_DISPLAY $XDG_RUNTIME_DIR"
```

Wayland is the primary supported path.

### The write result says “not verified”

That is expected and intentional. The firmware has no button-table read-back.
The app only knows that the USB transfer sequence returned without an error.
See [PROTOCOL_HOLTEK.md](PROTOCOL_HOLTEK.md) and
[HARDWARE_SUPPORT.md](HARDWARE_SUPPORT.md).

### A write failed during a USB transfer

The app reports the device state as unknown. It does not retry automatically.
Reconnect the mouse, verify the compatibility gate, and write a known-good
table (for example, a profile reset to the captured reference defaults) before
continuing. All local profiles and the previous app-side write record are
backed up before each write, but the mouse's previous table itself cannot be
read.

### Where are the logs?

`~/.local/state/solakaka-sm809/app.log` and `errors.log`. The **Device** page
can export a JSON diagnostic report. Logs do not contain the API token.

## Package file list

The package installs docs under `/usr/share/doc/solakaka-sm809/`, licences
under `/usr/share/licenses/solakaka-sm809/`, the rule under
`/usr/lib/udev/rules.d/`, and the desktop entry under
`/usr/share/applications/`.
