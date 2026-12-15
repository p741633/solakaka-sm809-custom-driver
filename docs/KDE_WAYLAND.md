# KDE Plasma and Wayland integration

## What is native

- The window is a GTK 3 / WebKitGTK 4.1 window created by the Go process.
  There is no WebView2, embedded browser tab, Wine or Windows runtime.
- The UI is served by a token-protected loopback HTTP API and embedded assets.
- KDE Plasma 6.8.4 on Wayland was used to test the native window.
- The application acquires a runtime single-instance lock and runs as the
  normal desktop user.

## Wayland-first behavior

- No X11 global keyboard/mouse hooks, `xdotool`, `wmctrl` or X11-only window
  properties are used.
- Hardware button assignments are sent to and executed by the mouse firmware,
  so they work without the application and independently of the compositor.
- **Software Macro (Host-side)** is a separate, explicitly labelled feature.
  Playback uses Linux uinput, which delivers real input events through
  libinput/KWin under Wayland. Recording reads Linux evdev input. No X11 tool
  or global hook is used. Macro definitions stay in the application profile.
- The app cannot make another window focused under Wayland. Playback therefore
  starts after an optional start delay; the user presses Play and switches to
  the target window. This limitation is stated in the Macros page.
- The window and its input widgets use the native Wayland backend when a
  usable Wayland socket is present.

## Theme integration

The page follows the system color scheme through `prefers-color-scheme` when
the setting is **Follow system**. In a normal KDE session WebKitGTK reports
the KDE-preferred scheme, so the light/dark choice follows Plasma. The app
also offers explicit Dark and Light settings. The theme preference is stored
in the versioned application store (`settings.theme`), not only in browser
storage. The window frame itself follows KDE's titlebar theme.

The page's design retains SM809-Control's compact dark surfaces and green
accent. A light palette is included. The test environment's temporary
`XDG_CONFIG_HOME` could make WebKitGTK report a different scheme; the manual
selector remains available.

## X11 and XWayland

Wayland is primary. X11 is a secondary path. On X11/XWayland, WebKitGTK's
DMABUF renderer can paint a blank web surface on some drivers. The app checks
before WebKit starts:

- if a usable Wayland socket exists, the normal Wayland path is used;
- otherwise (or if `GDK_BACKEND=x11` / the session reports X11), it sets
  `WEBKIT_DISABLE_DMABUF_RENDERER=1`.

This was exercised under XWayland in the development environment: without
the workaround the page was blank; with it the page rendered and accepted
input. The workaround is not required or set in a working Wayland session.
The app does not set `GDK_BACKEND`, so it does not force X11 under Wayland.

## KDE integration points

| Integration | Implementation |
|---|---|
| Launcher | `packaging/solakaka-sm809.desktop`, installed by the package |
| Icon | hicolor PNGs 16–256 px; monochrome/light follows the product icon |
| Notifications | `notify-send -a "SM809 Control"` on real write completion/failure; best-effort and never part of the operation result |
| File dialogs | `kdialog --getsavefilename` / `--getopenfilename` when available |
| OS pointer settings | KWin's `org.kde.KWin.InputDevice` D-Bus properties (`pointerAcceleration`, acceleration profile, `scrollFactor`, `naturalScroll`) read and written with `busctl` |
| OS double-click interval | `kdeglobals [KDE] DoubleClickInterval` through `kreadconfig6`/`kwriteconfig6`, followed by the `org.kde.KGlobalSettings.notifyChange(3, 0)` signal that Plasma's Workspace Options KCM sends |
| Theme | WebKitGTK system color scheme plus explicit Dark/Light setting |
| Window manager | Native GTK window; no borderless/X11-only tricks |
| Single instance | `flock` on `$XDG_RUNTIME_DIR/solakaka-sm809.lock`, fallback to state dir |

The desktop entry uses `StartupWMClass=Solakaka-sm809`, matching the GTK
window class on X11. On Wayland, KDE associates the application by its
desktop entry and application identity.

## What is intentionally absent

- Tray icon and background daemon. The app's only hardware operations are
  explicit configuration writes; it does not need to run in the tray, and no
  automatic profile switching is implemented.
- Autostart. There is no background behavior that would justify it.
- On-screen display, battery widget, software button mode, program rules, text
  typing, program launching and background macro triggers. These belonged to
  the Windows SM809 Pro product and are not supported by this Holtek firmware
  according to the available protocol evidence. Software macros are triggered
  explicitly from the Macros page; there is no global button/keyboard trigger
  and no tray daemon.
- Any use of GNOME-only components. GTK/WebKit are used as Linux-native
  libraries; the desktop integration is KDE/freedesktop-oriented.

## OS pointer settings versus mouse firmware

The Performance page separates two layers:

- **Mouse firmware**: polling-rate, debounce/sensor values, DPI and lighting.
  The official-driver captures provide partial command evidence but not a
  complete safe command set, so the page does not offer value controls.
  Software macros are host-side and not in this section.
- **KDE/KWin host settings**: pointer acceleration, scroll factor, natural
  scrolling and the global double-click interval. These are real
  Linux desktop settings, applied through KWin's own D-Bus objects and KDE's
  configuration files. They persist in KDE configuration, apply to the
  device while KWin owns it, and are **not stored on the mouse**.

KWin is the compositor that owns libinput on Wayland, so writing KWin's
properties is the supported path. The application does not write X11
properties, does not use `xinput`, and does not invent a firmware command for
any of these values. Each changed property is read back before the API reports
success; a changed value is never inferred solely from a successful D-Bus
call.

The double-click interval is desktop-wide (all pointers and applications),
not per-mouse. The page labels it as a global KDE setting.

## Permissions and session

The udev rule uses `TAG+="uaccess"`, the freedesktop/logind way to grant the
active seat user access to a device node. The app explains how to install and
reload it. It never invokes `sudo`; a second launch notification is not used
to bypass permissions.

The application's `--diagnostics` JSON includes the session type, desktop,
Plasma/KWin versions, display variables, uid/gid/groups, config/state/data
paths, the udev check and device/permission state. It does not include the API
token.

### Software macro permissions

The software macro engine needs two different host permissions:

| Operation | Device | What it allows | Suggested access |
|---|---|---|---|
| Playback | `/dev/uinput` | Create a virtual input device and inject keyboard/mouse events | A udev rule granting the active user/group write access, or the distribution's existing `uaccess` ACL |
| Recording | `/dev/input/event*` | Read physical keyboard/mouse events | Membership of the `input` group (or a targeted ACL) |

These are security-sensitive. Read access to input devices is keylogging
capability; write access to uinput is input-injection capability. The app
never asks for root, never installs these rules itself, and reports missing
permissions in the Macros page and in diagnostics. A typical trusted
single-user KDE desktop can use:

```bash
# Playback: allow the active session to use /dev/uinput
sudo groupadd -f uinput
sudo usermod -aG uinput "$USER"
echo 'KERNEL=="uinput", SUBSYSTEM=="misc", MODE="0660", GROUP="uinput", OPTIONS+="static_node=uinput"' \
  | sudo tee /etc/udev/rules.d/70-sm809-uinput.rules
sudo udevadm control --reload-rules
sudo udevadm trigger --name-match=uinput

# Recording: read physical input events
sudo usermod -aG input "$USER"
```

Log out and back in after changing group membership. If a rule/ACL is already
present (some desktops grant `/dev/uinput` through `uaccess`), no change is
needed. The app checks access at runtime and shows the exact error. Manually
created macros can be saved and edited even when recording is unavailable.

The diagnostics export includes the host input-device names and paths and the
permission errors, because those are needed to explain a recording failure.
It never includes captured keystrokes or mouse events.

## Security boundaries

- The API binds to `127.0.0.1` only and requires a random 128-bit token supplied
  in the initial URL. The webview receives that URL; logs do not include the
  token.
- No raw USB command console is exposed.
- The file dialogs are user-mediated. The bound save/open functions are only
  available to the local page.
- Only the captured button-table write sequence (0x83 handshake, 0x12 block,
  0x08 commit) can be sent as configuration; no DPI, lighting, polling,
  performance or macro configuration write is implemented.
- The Device page exposes a read-only GET_REPORT diagnostic and the observed
  0x83/GET_REPORT read handshake. The handshake does not send the 0x03 token
  echo, a 0x12 block or the 0x08 commit. Neither diagnostic is a
  configuration read-back.
- Software-macro playback and recording require an explicit click. There is no
  automatic playback at startup, no macro execution from a scanned/imported
  profile, and no background trigger. Macro steps are validated and bounded
  before playback.
- The app never writes at startup, on scanning, on verification, on browsing,
  on selecting a profile or on switching a layer.
