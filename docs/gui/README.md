# GUI and desktop integration

This document describes the user interface and its KDE Plasma/Wayland
integration. The application's internal design is in
[../architecture.md](../architecture.md); installation and permissions are in
[../installation.md](../installation.md).

## 1. Interface overview

The interface is a single-page web UI embedded in the native window. The
window title is **Solakaka SM809**. The header contains:

- the active-profile selector, available on every page;
- the connection indicator;
- the Settings button.

The main navigation has four pages:

| Page | Purpose |
|---|---|
| **Profiles** | Create, use, rename, duplicate, export, reset and delete local profiles; import a profile. |
| **Keys** | Edit the active 64-byte button table through a photograph of the mouse and a numbered button list. |
| **Performance** | Edit DPI stages, the active stage, stage colours, the polling rate and KDE pointer settings. |
| **Lighting** | Edit the lighting mode and the parameters used by that mode. |

The header selector switches the active local profile without sending a
device write. The same action is available on the Profiles page. Switching
profiles does not change the mouse until a feature is explicitly applied.

### Save and Apply

**Save** writes edits to the active local profile. **Apply to mouse** is the
only action that sends configuration to the mouse. If the page has unsaved
changes, Apply saves them first and then performs the device transfer.

The DPI and polling sections of **Performance** are two separate feature
transactions, each with its own handshake and commit. The UI may report one
of them as sent if the other fails; it does not automatically roll back the
first.

Because no configuration read-back command is known, a completed transfer is
reported by the API as `unverified` with outcome
`transfer-complete-unverified`. The UI reports only that the settings were
sent. **Save** updates local state; it does not update the mouse.

### Device dialog

The header's connection indicator shows the simplified state (`Connected`,
`Disconnected` or `Demo`) and opens the **Device** dialog. The dialog shows
state-specific guidance and:

- a device list when more than one matching target is present;
- **Refresh**, which rescans sysfs immediately;
- **Try again** when verification or checking failed.

Only `04d9:a09f` devices are listed. If more than one is present and none is
selected, the application does not guess; select one explicitly. Detailed
compatibility checks, the live write gate and the full device model are in
`--diagnostics` and the local API, not in the normal dialog.

### Settings

The Settings dialog provides **Match system**, **Dark** and **Light** themes.
The preference is stored in the application store (`settings.theme`) and is
also mirrored in browser storage so the initial page render can use it before
the API responds.

### Profiles page and profile files

The Profiles page lists the local profiles. Each row can be activated, renamed,
duplicated, exported, reset to defaults, or deleted. The last profile cannot
be deleted. **New profile** and **Import** are in the page action bar.

Export produces a JSON file with:

```json
{
  "format": "solakaka-sm809-profile",
  "schemaVersion": 1,
  "profile": {}
}
```

The filename is derived from the profile name and ends in
`.sm809-profile.json`. Import always creates a new profile with a new ID; a
colliding name receives a numeric suffix. The existing profile is never
overwritten.

Profile reset restores the captured SM809 button defaults and the captured
DPI, polling and lighting defaults. It is a local operation and is not a
hardware factory reset. The UI does not expose backup restore; backups are
listed in diagnostics and can be restored through the local API.

### Keys page

The Keys page shows the embedded SM809 product photograph with a red marker on
the selected physical button. A numbered tile list remains available for
keyboard navigation and for buttons that are hard to select on the photograph.
The marker uses physical-button numbers; the protocol slot is internal.

The editor offers categories for mouse clicks, keyboard and key combinations,
media/browser actions, scroll, mouse-control actions, rapid fire and disabled.
Unknown current actions are preserved and shown as unknown until the user
chooses a replacement.

Buttons 12 (Left Click) and 13 (Right Click) are locked. The UI explains the
lock and offers no replacement controls. Validation also enforces the lock in
the API and during imports. **Reset buttons** restores the captured defaults
for the draft; it still requires **Save** and **Apply to mouse**.

### Performance page

The DPI section edits up to eight stages, the active stage, each stage's DPI
and each stage's indicator colour. DPI values use 100-DPI steps from 100 to
24,000. Values above 12,000 use the vendor encoder's halving path, so some
wire values are aliased with lower values; there is no read-back to resolve
the alias.

The polling-rate selector offers the four captured rates: 125, 250, 500 and
1000 Hz.

The **Pointer** panel is the KDE/KWin host-settings path. It is deliberately
separate from DPI and polling and is never stored in a mouse profile.

### Lighting page

The Lighting page offers the twelve captured effects. It shows only the
controls a mode transmits: fixed colour or cycle colour, brightness, speed or
length. The cycle-colour palette is stored on the mouse and is preserved; the
application does not rewrite it.

The write path always sends the fixed-colour command, even for modes whose
parameters do not use a fixed colour. The visible controls and the mode's
wire parameters are defined in
[../usb-protocol/README.md](../usb-protocol/README.md).

## 2. KDE Plasma and Wayland integration

### Native window

- The window is a GTK 3 / WebKitGTK 4.1 window created by the Go process.
  There is no WebView2, embedded browser tab, Wine or Windows runtime.
- The UI is served from embedded assets by a token-protected loopback HTTP
  API.
- The application acquires a single-instance lock and runs as the normal
  desktop user.
- KDE Plasma 6.8.4 on Wayland was used for the recorded native-window tests.

### Wayland-first behaviour

- No X11 global keyboard/mouse hooks, `xdotool`, `wmctrl` or X11-only window
  properties are used.
- The window and its widgets use the native Wayland backend when a usable
  Wayland socket is present and no X11 backend override is set.
- Button assignments are written to the mouse firmware. After a successful
  write they are intended to operate independently of this application and the
  compositor; their physical behaviour and persistence are not yet verified by
  this project.

### Theme integration

The page follows the system colour scheme through `prefers-color-scheme` when
the setting is **Match system**. In a normal KDE session WebKitGTK reports the
KDE-preferred scheme. Explicit **Dark** and **Light** settings are also
available. The window frame follows KDE's titlebar theme.

The interface adapts the SM809-Control visual language with dark and light
palettes. The Keys photograph has a light-background and a dark-background
variant with identical framing.

### X11 and XWayland

Wayland is the primary path; X11 is secondary. On X11/XWayland, WebKitGTK's
DMABUF renderer can paint a blank web surface on some drivers. Before WebKit
starts, the application:

- uses the normal Wayland path when a usable Wayland socket exists;
- otherwise, or when `GDK_BACKEND=x11` or the session reports X11, sets
  `WEBKIT_DISABLE_DMABUF_RENDERER=1`.

This was exercised under XWayland: without the workaround the page was blank;
with it the page rendered and accepted input. The application does not set
`GDK_BACKEND`, so it does not force X11 under Wayland.

## 3. KDE integration points

| Integration | Implementation |
|---|---|
| Launcher | `packaging/solakaka-sm809.desktop`; installed by the package or the per-user launcher script |
| Icon | hicolor PNGs from 16 to 256 px; the window uses the `solakaka-sm809` icon name |
| Notifications | `notify-send -a SM809` on write completion or failure; best-effort and never part of the operation result |
| File dialogs | `kdialog --getsavefilename` / `--getopenfilename` when available in the native window; otherwise the browser file input/download path |
| OS pointer settings | KWin's `org.kde.KWin.InputDevice` D-Bus properties (`pointerAcceleration`, acceleration profile, `scrollFactor`, `naturalScroll`) read and written with `busctl` |
| OS double-click interval | `kdeglobals [KDE] DoubleClickInterval` through `kreadconfig6`/`kwriteconfig6`, followed by the `org.kde.KGlobalSettings.notifyChange(3, 0)` signal |
| Theme | WebKitGTK system colour scheme plus the explicit application setting |
| Window manager | Native GTK window; no borderless or X11-only tricks |
| Single instance | `flock` on `$XDG_RUNTIME_DIR/solakaka-sm809.lock`; falls back to the state directory |

The desktop entry sets `StartupWMClass=Solakaka-sm809` for X11 association. On
Wayland, KDE associates the application by its desktop entry and application
identity. The X11 window class itself has not been separately verified in the
recorded sessions.

## 4. OS pointer settings versus mouse firmware

The **Performance** page separates two levels:

- **Mouse firmware** — polling rate and DPI stages (values, active stage and
  indicator colours). These are local profile values sent to the mouse only by
  **Apply to mouse**. Lighting has its own page and the same rule. A completed
  transfer is unverified because no configuration read-back command is known.
- **KDE/KWin host settings** — pointer acceleration, acceleration profile,
  scroll factor, natural scrolling and the global double-click interval.
  These are desktop settings applied through KWin's D-Bus objects and KDE's
  configuration files. They persist in KDE configuration, apply to the device
  while KWin owns it, and are **not stored on the mouse**.

Captures 76–92 show that the vendor utility's move speed, enhance pointer
precision, scroll speed, scroll-one-page, double-click speed and key response
controls do not change the USB configuration payload. This application
provides host equivalents where a KDE/KWin API exists: pointer acceleration,
the acceleration profile, scroll factor, natural scrolling and the global
double-click interval. Key response and scroll-one-page have no implemented
host equivalent here, and lift-off/distance remains unidentified. These
features are not presented as mouse firmware.

KWin is the compositor that owns libinput on Wayland, so writing KWin's
properties is the supported path. The application does not write X11
properties, does not use `xinput`, and does not invent a firmware command for
any of these values. Every changed property is read back before the API
reports success; a changed value is never inferred solely from a successful
D-Bus call.

The double-click interval is desktop-wide (all pointers and applications), not
per-mouse. The page labels it as a global KDE setting. If KWin exposes more
than one pointer with the target USB ID, the Pointer panel does not guess which
device to tune.

The host settings are disabled in `--mock` mode so a simulated device cannot
change the real desktop.

## 5. Permissions and session

The udev rule uses `TAG+="uaccess"`, the freedesktop/logind way to grant the
active seat user access to a device node; the bundled rule also sets mode
`0666` on the matching USB and hidraw devices. The **Device** dialog guides the
user to install the rule and reconnect the mouse, and
[../installation.md](../installation.md) contains the commands. The
application never invokes `sudo`.

`--diagnostics` includes the session type, desktop, Plasma/KWin versions,
display variables, uid/gid/groups, config/state/data paths, the udev check and
device/permission state. It does not include the API token.

## 6. What is intentionally absent

- Tray icon and background daemon. Hardware operations are explicit
  configuration writes plus read-only compatibility and diagnostic probes; no
  automatic profile switching is implemented.
- Autostart. There is no background behaviour that would justify it.
- On-screen display, battery widget, software button mode, program rules, text
  typing and program launching. These belong to the Windows SM809 Pro product
  or to host-side software and are not implemented here; no Holtek protocol
  support for them was identified.
- GNOME-only components. GTK and WebKit are used as Linux-native libraries;
  the desktop integration is KDE/freedesktop-oriented.

The read-only GET_REPORT and `0x83`/GET_REPORT probes remain available through
the CLI and local API. They are not exposed in the normal UI and are not
configuration read-back. The application never writes configuration at
startup, during scanning or verification, while browsing, on profile
selection or on a button edit.

The local API's token requirement, loopback binding and protocol safety
boundaries are described in [../architecture.md](../architecture.md).
