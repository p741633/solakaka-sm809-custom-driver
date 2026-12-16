# Architecture

This document describes how the application is structured and how a
configuration operation moves from the UI to the mouse. The protocol itself is
documented in [usb-protocol/README.md](usb-protocol/README.md) and the capture
evidence in [usb-protocol/captures.md](usb-protocol/captures.md).

## Overview

`solakaka-sm809` is a single Go executable for Linux. It has no background
daemon, tray process or separate service. The process combines:

- a native GTK 3 / WebKitGTK 4.1 window;
- an embedded single-page UI served over a token-protected loopback HTTP API;
- a device manager that discovers `04d9:a09f` devices through sysfs and opens
  interface 2 through Linux USBFS;
- a versioned local profile store and app-side write journal;
- KDE/KWin host integration for pointer settings, notifications and dialogs.

```text
WebKitGTK window (web/)
        |
        |  HTTP 127.0.0.1:<ephemeral>/?t=<token>
        v
internal/app (Server, API, state, apply workflows)
        |
        +--> internal/store      profiles, backups, journal
        +--> internal/device     Manager, Backend, RealBackend/MockBackend
        +--> internal/platform   paths, logs, lock, KWin, dialogs, notifications
        |
        v
internal/device RealBackend
        |
        +--> internal/usb        sysfs enumeration, descriptors, USBFS
        +--> internal/holtek     cipher, commands, table, feature writers
        |
        v
mouse interface 2
```

The implementation intentionally separates protocol knowledge
(`internal/holtek`), USB transport (`internal/usb`), device policy
(`internal/device`), storage (`internal/store`) and presentation/API
(`internal/app`). The UI is plain static assets embedded with Go's `embed`
package; there is no external web server, browser tab or WebView2 runtime.

## Process startup

The entry point is `cmd/solakaka-sm809/main.go`:

1. Parse flags and handle `--version` and usage errors.
2. On X11/XWayland (including when `GDK_BACKEND=x11` or the session reports
   X11), or when no usable Wayland socket exists, set
   `WEBKIT_DISABLE_DMABUF_RENDERER=1` before WebKit starts. A working Wayland
   session without an X11 override is left untouched.
3. Resolve XDG paths and create the config, state, data and backup directories
   with user-private permissions.
4. Create the structured logger.
5. Choose the real USBFS backend unless `--mock` or `SM809_MOCK=1` was
   supplied.
6. Acquire the single-instance lock. `--diagnostics` skips the lock and exits
   without starting the server; the read-only probe modes acquire it.
7. Open the profile store and the app-side write journal.
8. Create the device manager and perform the initial read-only scan. This can
   verify the interface layout and descriptor but never sends a configuration
   write.
9. Handle `--read-feature` or `--probe-handshake` and exit with JSON output.
10. Construct the loopback server, which binds to `127.0.0.1:0` and generates
    a random token.
11. Handle `--diagnostics` and exit with the read-only JSON report.
12. Start the server and the device manager's periodic rescan.
13. For `--serve`, print the tokenized loopback URL and wait for Ctrl-C.
    Otherwise create the WebKitGTK window, navigate to the tokenized URL and
    run the GTK main loop.

The application never sends a configuration packet during any startup step,
during a scan, during verification or while browsing profiles.

## Components

| Component | Responsibility |
|---|---|
| `cmd/solakaka-sm809` | Flags, startup wiring, store/journal/server/device manager construction, optional window and process lifetime. |
| `internal/app` | Loopback server, token check, API dispatch, state views, profile and feature apply flows, capability matrix, diagnostics, read-only probe result retention and KDE OS-settings endpoints. |
| `internal/device` | Backend interface, device manager, selection, compatibility cache, live write gate, real USBFS backend, explicit mock backend. |
| `internal/holtek` | Target constants and cipher, packet builders with captured-command allow-list, button table and action catalog, DPI/polling/lighting encoders and writers. |
| `internal/usb` | Read-only sysfs enumeration, descriptor parsing, HID report-descriptor lookup and the Linux USBFS ioctl transport. |
| `internal/store` | Schema-versioned profile database, atomic saves, backups, import/export, two-layer migration and the app-side last-written journal. |
| `internal/platform` | XDG paths, logs, instance lock, udev check, system information, KDE KWin/KConfig settings, notifications and `kdialog` helpers. |
| `internal/gui` | GTK calls not exposed by the webview wrapper: window presentation and icon name. |
| `web` | Embedded `index.html`, `app.js`, `keys.js`, `style.css`, icon and mouse photograph. |
| `packaging` | Arch package recipe, build script, udev rule, install scripts, desktop entry and icons. |

## Device discovery and the compatibility gate

`internal/usb` reads `/sys/bus/usb/devices` and parses each device's
configuration and HID descriptors. `internal/device` filters the result to
`04d9:a09f`. The manager:

- selects the only device automatically when exactly one target is present;
- never guesses a new selection when several target devices are present, and
  keeps a previously selected device only while it is still present;
- clears verification and selection on disconnect;
- rescans every two seconds (the hotplug mechanism, without a libudev
  dependency); and
- caches the last read-only verification result per device fingerprint.

The compatibility gate checks:

- the device is `04d9:a09f`;
- USB configuration descriptors are readable;
- there are three HID interfaces;
- interface 2 exists, is HID, has no input endpoint and has no kernel driver;
- interface 2 declares a 28-byte HID report descriptor;
- interface 2 has an output endpoint at `0x03` with a max packet of at least
  32 bytes.

Verification then opens the USB device node, claims interface 2, reads the
HID report descriptor through USBFS and compares it byte-for-byte with the
documented 28-byte descriptor. It never detaches a kernel driver and never
opens interfaces 0 or 1.

The write gate is derived from the selected device's presence, the node's
read/write access for the current user, the compatibility state and the mock
mode. Its states include `ready`, `permission-denied`, `node-missing`,
`incompatible`, `verification-failed`, `not-verified`, `device-disconnected`,
`no-selection` and `mock`. Before a write the backend re-scans sysfs, confirms
the device fingerprint, opens interface 2 and re-checks the report descriptor
on the same handle that will perform the transfer. A cached UI verification is
only a gate; it is not a substitute for this live check.

## Configuration write paths

Every write is an explicit user action from an active, saved local profile.
The API requires `acknowledge: true`, rejects a non-active profile and rejects
a closed write gate. A full-store backup is written before any device write.
A button-table write also backs up the app-side journal. There is no automatic
retry after a partial sequence.

### Button table

The **Keys** page edits one 64-byte active table (16 entries of 4 bytes) for
block 1. The full table is sent; the protocol has no per-entry write. Buttons
12 (Left Click) and 13 (Right Click) are locked by validation and cannot be
reassigned through a save, import, reset or write.

The sequence in `internal/holtek/writer.go` is:

```text
0x83 read request
GET_REPORT (live token)
0x03 echo of the six token bytes
0x12 header for block 1 and length 64
two 32-byte interrupt OUT transfers
0x08 aa cc ee commit
```

The target key is tried first; the Argus reference key is an explicit fallback
only if the read handshake proves that the device accepts it. The other
configuration commands (`0x02`, `0x01`, `0x0b`, `0x0c`, `0x0d`, `0x10`, `0x11`)
and the other `0x12` blocks are not sent by this path; only the role of `0x02`
remains unconfirmed. On success the app records the table it sent in its own
journal; the result remains unverified.

### DPI

The **Performance** page's DPI section writes:

```text
handshake (0x83, GET_REPORT, 0x03 token echo)
0x0b <active stage>
0x10 01 18 + 24-byte stage-colour block
0x11 <stage count> 08 + 8-byte DPI table
0x08 aa cc ee commit
```

Values are 100-DPI steps from 100 to 24,000, with at most eight stages. Values
above 12,000 use the vendor encoder's halving path, which makes some wire
bytes ambiguous with lower values; there is no read-back to resolve the alias.
The cycle-colour palette (`0x10` index 0) is not rewritten.

### Polling rate

The polling-rate path writes the handshake, `0x01 <code>` for one of the four
captured rates, and the `0x08` commit. The **Performance** page applies DPI and
polling as two separate feature transactions (two API calls), each with its
own handshake and commit.

### Lighting

The **Lighting** page writes the handshake, `0x0c <R G B>`, `0x0d
<mode> <param1> <param2>` and the `0x08` commit. It does not rewrite the
`0x10` index-0 cycle palette or the DPI colour block. The fixed-colour command
is always sent; the `0x0d` command sends only the parameters defined for the
selected mode.

### Feature-only transactions

The official driver writes all four button-table blocks, both colour blocks,
the DPI table, the polling rate, the lighting commands and the `0x02` prefix
on every action. This application sends only the blocks belonging to the
selected feature and the commit. That reduced transaction is covered by
protocol and mock tests but is not present in any capture and is not
hardware-verified. See [usb-protocol/README.md](usb-protocol/README.md).

### KDE/KWin host settings

The **Performance** page's Pointer panel is a separate path:

- pointer acceleration value, acceleration profile (enhance pointer
  precision), scroll factor and natural scrolling are read and written through
  KWin's `org.kde.KWin.InputDevice` D-Bus properties using `busctl`;
- the global double-click interval is read and written in `kdeglobals` with
  `kreadconfig6`/`kwriteconfig6`, followed by the KDE KGlobalSettings change
  notification.

Values are validated, and every changed property is read back before the API
reports success. These settings are not mouse firmware and are not stored in
the application's profiles. Their relationships to the vendor Mouse-page
captures are documented in [gui/README.md](gui/README.md).

## Data model and storage

The store is a JSON file with `schemaVersion: 1`. Each profile contains:

- `buttons` — the 64-byte active button table;
- `configVersion` — the profile configuration version (currently 2);
- `performance` — polling rate and the DPI stage configuration;
- `lighting` — lighting mode, brightness, frequency, length, cycle-colour
  choice and fixed RGB colour;
- timestamps.

Settings hold the active profile, selected device and theme. Saves are atomic.
Full-store backups are kept (newest 30) and are made before device writes,
profile deletion and reset. Profiles from older builds with the two-entry
`layers` field are migrated on load: the first table becomes the active table,
an untouched Argus-era default is replaced by the captured SM809 table, and
unknown legacy fields are ignored. A malformed or unknown-schema store is left
untouched and reported as an error.

The app-side journal (`last-written.json`, `schemaVersion: 1`) records a
button table that the application sent: device fingerprint, profile, table,
digest, outcome and time. It is explicitly not a device read-back. The UI's
state view includes a comparison of the active profile with the last app
write; that comparison is app-side only.

Paths follow the XDG base-directory specification; the defaults are listed in
[installation.md](installation.md).

## API and UI

The server listens only on `127.0.0.1`. Its API requires a random 16-byte
(128-bit) token generated at startup; the token is passed to the webview in
the initial URL and accepted as the `X-Token` header or the `t` query
parameter. Static assets do not require the token, but are reachable only on
the loopback listener. Logs do not contain the token. Static assets are served
from the embedded filesystem with `no-store` and other basic security headers.

The API provides:

- `all`, `state` and `diagnostics` for views and the read-only report;
- `device/select`, `device/rescan`, `device/verify`, `device/read-feature` and
  `device/probe-handshake` for device state and read-only probes;
- `os-settings` for the KDE/KWin host settings;
- `profile/create`, `save`, `rename`, `duplicate`, `delete`, `reset`,
  `activate`, `export`, `import` and `backups/restore` for local profiles;
- `profile/apply`, `profile/apply-dpi`, `profile/apply-polling` and
  `profile/apply-lighting` for firmware writes;
- `settings/theme` and `client-error`.

The UI is a single-page, dependency-free JavaScript application in `web/`. It
loads the initial state from `all`, polls `state` every two seconds, renders
the **Profiles**, **Keys**, **Performance** and **Lighting** pages and opens
the **Device** and settings dialogs from the header. The same header contains
the global profile selector: a dropdown listing every local profile, marking
the active one, and switching through `profile/activate` without sending a
device write. Because it is outside the page view it stays available on every
page. The Device dialog shows a simplified connection state, device selection,
refresh and retry; detailed compatibility checks are available in
`--diagnostics` and the API.

`--serve` exposes the same UI without the native window. API calls still need
the token from the printed URL. `--debug-webview` enables WebKit developer
extras for development.

## Desktop and platform integration

- GTK 3 and WebKitGTK 4.1 provide the native window. The webview is created
  only after the loopback server exists.
- The theme preference (`system`, `dark`, `light`) is stored in the app store
  and applied through WebKit's colour scheme, with explicit manual choices.
- KDE/KWin settings are described above. KDE notifications use `notify-send`;
  native save/open dialogs use `kdialog` when available and fall back to the
  browser file picker.
- A single-instance lock prevents two GUI processes from writing the same
  store and device simultaneously.
- Logs are structured text at info level, with error records mirrored to
  `errors.log`; files rotate at the next start when they reach 5 MiB.
- See [gui/README.md](gui/README.md) for desktop behaviour and the Wayland
  and X11 rendering details.

## Security boundaries and known constraints

- The API is loopback-only and token-protected. There is no raw USB command
  console in the UI or API.
- The application runs as the desktop user. It never elevates privileges,
  never invokes `sudo`, and never detaches `usbhid` from interfaces 0 or 1.
- Configuration writes are limited to the captured button-table sequence and
  the feature-only DPI, polling and lighting sequences. The command builders
  reject any identifier outside the captured allow-list, including `0x04`,
  `0x07` and `0x8b`.
- Writes require an explicit acknowledgement, the active profile and an open
  write gate. Startup, scanning, verification and profile selection never
  write configuration.
- No configuration read-back command has been identified, so firmware writes
  are reported as unverified. Onboard profile switching, factory reset,
  hardware macros, 32,000 DPI, key response, scroll-one-page and
  lift-off/distance are not implemented or not supported by the available
  evidence.
- The reduced feature-only write transaction and high-DPI value interpretation
  have not been physically verified. The unresolved protocol questions are
  listed in [usb-protocol/README.md](usb-protocol/README.md) and
  [hardware/verification.md](hardware/verification.md).
