# Troubleshooting

Start with the read-only diagnostics and the logs:

```bash
./solakaka-sm809 --diagnostics > /tmp/sm809-diagnostics.json
./solakaka-sm809 --probe-handshake
cat ~/.local/state/solakaka-sm809/errors.log
```

`--diagnostics` prints the device state, compatibility checks, access state,
udev check, capability matrix, backups and app-side write journal. It sends no
configuration packet. The diagnostics and logs do not contain the API token.
Use `--probe-handshake` for read-only cipher handshake evidence.

Useful device checks:

```bash
lsusb -d 04d9:a09f
ls -l /dev/bus/usb/*/*
```

The device node is normally `/dev/bus/usb/BBB/DDD` and is shown in the
diagnostics report. The **Device** dialog in the application header shows a
simplified connection state; the diagnostic report contains the detailed
checks.

## Build problems

### The build cannot find pkg-config packages

Typical errors mention `webkit2gtk-4.1`, `gtk+-3.0`, `Package ... was not
found`, or a missing `webkit/webkit.h`. Install the build dependencies and
verify that pkg-config can see them:

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1
pkg-config --modversion gtk+-3.0 webkit2gtk-4.1
```

See [build.md](build.md) for the full dependency list.

### cgo is disabled

The build needs cgo. Check and enable it:

```bash
go env CGO_ENABLED
CGO_ENABLED=1 go build -o solakaka-sm809 ./cmd/solakaka-sm809
```

### Go is too old

`go.mod` requires Go 1.27 or newer. Check `go version`; on Arch Linux update
the `go` package as described in [build.md](build.md#requirements). Run the
build from the repository root, where `go.mod` is located.

### The Go build cache is read-only

Some sandboxed or managed environments make the default cache read-only. Use a
writable cache:

```bash
GOCACHE="$(mktemp -d)" go build -o solakaka-sm809 ./cmd/solakaka-sm809
GOCACHE="$(mktemp -d)" go test ./...
```

The Go module dependency is vendored in `third_party/webview_go`, so a network
connection is not required for the Go module itself.

### Other build failures

Check the first error in the output. A missing C header or shared library
points to the packages above. A compiler or linker error that mentions
WebKitGTK usually means a version or pkg-config mismatch rather than a Go
problem. Include the full output and the contents of `go env` when asking for
help.

## The application does not start

### A shared library is missing

The executable is dynamically linked. Check which library cannot be loaded:

```bash
ldd ./solakaka-sm809
```

Install the runtime packages:

```bash
sudo pacman -S --needed gtk3 webkit2gtk-4.1 libnotify
```

Go, GCC and pkgconf are not needed at runtime.

### No native window can be created

The application needs a Wayland or X11 desktop session. If the display
session is unavailable, the following message is printed:

```text
cannot create a native window. Ensure a Wayland or X11 desktop session is available, or use --serve.
```

Check that the application is started from the user's desktop session with
the expected `WAYLAND_DISPLAY`, `DISPLAY` and `XDG_RUNTIME_DIR` variables. For
diagnostics, `--serve` runs the same local API and UI without a native window;
it prints a tokenized loopback URL.

### The window is blank on X11/XWayland

WebKitGTK's DMABUF renderer can produce a blank web surface on some X11
drivers. When a usable Wayland socket is not available, the application sets
`WEBKIT_DISABLE_DMABUF_RENDERER=1` before WebKit starts. The workaround is not
applied in a working Wayland session. Wayland is the primary and tested path.
Check the session with:

```bash
echo "$XDG_SESSION_TYPE $WAYLAND_DISPLAY $XDG_RUNTIME_DIR"
```

See [gui/README.md](gui/README.md) for the KDE/Wayland behaviour.

### The application says it is already running

A single-instance lock prevents two GUI processes from writing the same
profile store and device. Close the existing window or stop the existing
process. The lock file is under `$XDG_RUNTIME_DIR` (falling back to the state
directory).

### The profile store cannot be opened

The application refuses to overwrite a store with an unknown schema or a
malformed file. It leaves the file untouched and prints the error. Keep a copy
of `~/.config/solakaka-sm809/store.json` and inspect the latest full-store
backup under `~/.local/share/solakaka-sm809/backups/` before trying any manual
recovery. Do not delete the store while the mouse configuration matters.

## Device not detected

The application only enumerates `04d9:a09f` devices. Confirm the ID:

```bash
lsusb -d 04d9:a09f
```

Check that the mouse is connected in wired mode with a working USB cable and
port. The application rescans sysfs every two seconds; use **Refresh** in the
**Device** dialog to scan immediately.

If several matching devices are present, the application does not guess: the
**Device** dialog lists them and one must be selected. If the device appears
under a generic OEM name, that is expected; the product string is not used as
the primary compatibility test.

The `04d9:a09f` ID is shared by other Holtek OEM mice. A matching ID with a
different interface layout or report descriptor is shown as incompatible, not
as a supported device.

## USB permission problems

### The mouse is connected but access is denied

The configuration interface is USB interface 2 and is accessed through the USB
device node, not `/dev/hidraw`. The bundled udev rule grants access:

```bash
sudo ./packaging/install-udev.sh
sudo udevadm control --reload-rules
# unplug and reconnect the mouse
```

Then run the application as the same normal desktop user. Do not use `sudo`
for the GUI. No group membership is required.

If the package was installed, the rule is under
`/usr/lib/udev/rules.d/70-solakaka-sm809.rules`. Reconnect the mouse after
package installation so the device node receives the new permissions.

Check the device node permissions:

```bash
ls -l /dev/bus/usb/BBB/DDD
getfacl /dev/bus/usb/BBB/DDD
```

Use the bus and device number from `lsusb` or the diagnostics report. Confirm
that the udev rule exists in one of the directories reported by the
diagnostics. Do not work around a permission failure by running the GUI as
root.

### The interface is busy

Interface 2 must be free while the application claims it. The application does
not detach kernel drivers and does not force a claim. Close other mouse
configuration utilities, unplug and reconnect the mouse, and retry. A
successful write needs the write gate to be `ready` in the diagnostic report.

## Compatibility and layout problems

### The mouse reports a layout mismatch

A matching VID/PID is not sufficient. The interface layout and the exact
28-byte configuration HID report descriptor must match the documented Holtek
protocol. The application marks any other layout as incompatible and keeps
writes disabled. Do not force a write or use a different mouse's protocol.
Capture the `--diagnostics` report and investigate the firmware variant.

The Beken `04f3:026e` SM809/SM809 Pro protocol is a different device family and
is not supported. The application also rejects the vendor commands `0x04`,
`0x07` and `0x8b`, which do not appear as commands in any supplied capture.

### The configuration interface cannot be claimed

The error may be a permission failure, a busy interface or a device layout
problem. Check the `device.compatibility` checks and `device.access` fields in
the diagnostic report. Do not detach the kernel driver: interfaces 0 and 1
must remain with `usbhid` for the mouse to work normally.

## Write and verification problems

### “Apply to mouse” is disabled

The write gate is not open. Check the **Device** dialog and the diagnostic
report. Common causes are no selected device, a disconnected mouse, missing
USB permissions, an incompatible layout or an unverified device. Also make
sure an active profile exists and that the page has valid values.

### The result is unverified

This is expected and intentional. No configuration read-back command is
known. The API returns state `unverified` and outcome
`transfer-complete-unverified`; the UI reports only that the settings were
sent. The application can prove that the USB transfer sequence completed; it
cannot prove that the mouse accepted or persisted the value. See
[hardware/README.md](hardware/README.md) and
[usb-protocol/README.md](usb-protocol/README.md).

### A write failed during a USB transfer

The device state may be unknown and the application does not retry
automatically. Unplug and reconnect the mouse, check the compatibility state,
and apply a known-good profile value again. A full-store backup is made before
each device write; a button-table write also backs up the app-side write
record. The mouse's previous configuration itself cannot be read or backed up.

A failed minimal feature write is not proof that the mouse is broken. The
vendor driver always writes the complete configuration, while this application
sends only the selected feature's blocks plus the commit. That reduced
transaction is not hardware-verified; see
[hardware/verification.md](hardware/verification.md).

### Settings do not appear to change

Button, DPI, polling and lighting writes are implemented but have not been
verified on physical hardware. There is no read-back with which to show the
mouse's current values. Confirm that the page's **Apply to mouse** action was
used (not only **Save**), check the log for the USB transfer result, and use
the controlled procedure in
[hardware/verification.md](hardware/verification.md) to record physical
behaviour. Key response, lift-off/distance, 32,000 DPI, scroll-one-page and
hardware macros are not implemented.

## KDE and desktop integration problems

### Pointer settings are unavailable

The **Performance** page's Pointer panel requires:

- a KDE Plasma Wayland session;
- KWin's `org.kde.KWin.InputDevice` D-Bus API, accessed with `busctl` from
  systemd;
- `kreadconfig6`/`kwriteconfig6` from the `kconfig` package for the global
  double-click interval.

If the panel says the settings are not available, run the application inside
the normal Plasma session and install the helpers:

```bash
sudo pacman -S --needed kconfig
```

These are host KDE settings. They are not mouse firmware and are not stored in
the application's profiles. See [gui/README.md](gui/README.md).

### Native file dialogs do not appear

The application uses `kdialog` for native save/open dialogs when it is
available and otherwise falls back to the browser's file input/download
behaviour. On current Arch packaging, install the separate package:

```bash
sudo pacman -S --needed kdialog
```

### Desktop notifications do not work

Notifications use `notify-send` from `libnotify` and are best-effort. Install
`libnotify` and make sure the desktop notification service is running. A
missing notification never changes the USB transfer result.

### The theme does not match KDE

Open the settings button in the header and choose **Match system**, **Dark** or
**Light**. The theme preference is stored in the application store. See
[gui/README.md](gui/README.md).

## Logs and reports

| Purpose | Default path |
|---|---|
| Application log | `~/.local/state/solakaka-sm809/app.log` |
| Error-only log | `~/.local/state/solakaka-sm809/errors.log` |
| Profile store | `~/.config/solakaka-sm809/store.json` |
| Last-written journal | `~/.local/state/solakaka-sm809/last-written.json` |
| Full-store backups | `~/.local/share/solakaka-sm809/backups/` |

Logs rotate to `.1` at the next start once a file reaches 5 MiB. The logs and
the JSON diagnostics do not contain the API token. Do not copy the tokenized
`--serve` URL into logs or bug reports.

For a diagnostic report:

```bash
./solakaka-sm809 --diagnostics > /tmp/sm809-diagnostics.json
./solakaka-sm809 --probe-handshake > /tmp/sm809-handshake.json
```

`--probe-handshake` is read-only. It does not send the `0x03` token echo, a
`0x12` button-table block or the `0x08` commit.
