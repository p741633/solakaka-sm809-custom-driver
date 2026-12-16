# Phase 1 — repository and protocol analysis

> **Historical record.** This earlier repository/GUI analysis is retained for
> its architecture and Windows-dependency findings. It has been archived
> under `reference/history/`; links point to the current documents. For
> current protocol facts see
> [capture evidence](../../usb-protocol/captures.md) and
> [the protocol record](../../usb-protocol/README.md). In particular the
> target key is `FB1570` and the 0x83/GET_REPORT/0x03 handshake is captured.
> Statements below that refer to `FB1313` describe the state before the
> 2026-12-15 capture analysis. The repository layout below is the original
> proposal, not the current documentation layout.



Date: 2026-12-15

> Later update (2026-12-15): this file records the initial repository and
> permission state. After the udev rule was installed, a later audit read the
> actual interface-2 report descriptor and performed read-only GET_REPORT
> requests. See [hardware verification](../../hardware/verification.md) and
> [the feature audit](feature-audit.md). No configuration write was attempted.

Development host: Arch Linux (CachyOS kernel `7.3.8-1-cachyos`), KDE Plasma
`6.8.4`, Wayland session, Go `1.24.6` (local toolchain), GCC, Gtk 3.24.52,
WebKitGTK 4.1 (2.54.5).

The two reference repositories were cloned and inspected in full before any
application code was written:

- `maxim4ik163/SM809-Control` — the primary GUI and workflow reference.
- `JConradoN/pcyes-argus-mouse-linux` — the Holtek `04d9:a09f` Linux
  communication reference.

Both are MIT licensed. Their licences and origins are preserved in
[`THIRD_PARTY_NOTICES.md`](../../../THIRD_PARTY_NOTICES.md).

## 1. SM809-Control

### 1.1 Architecture

SM809-Control is a **Windows-only Go 1.24 application** whose desktop shell is
WebView2. It is not a web application with a separate backend: the Go process
embeds the web assets, starts a token-protected HTTP API on loopback and hosts
an embedded WebView window.

| Layer | Files | Responsibility |
|---|---|---|
| Windows shell | `main.go`, `uihost.go`, `winapi.go`, `winapi2.go`, `winstate.go`, `icon.go`, `osd.go`, `autostart_windows.go` | Tray icon, native window, window state, OSD, Windows autostart, Win32 helpers |
| GUI | `web/index.html`, `web/app.js`, `web/style.css`, `web/keys.js`, `web/mouse.png`, `web/icon.png` | Complete SPA: header, profile bar, tabs, modals, keyboard picker, mouse image |
| HTTP API | `api.go`, `util.go` | Loopback HTTP server, token check, JSON API, SSE, `/api/*` dispatch |
| Application engine | `engine.go`, `store.go`, `mousemem.go`, `flashdump.go`, `commands.go`, `macrogroups.go` | Profile model, per-profile diffing, writes, macro slots, reading the mouse flash, backups |
| SM809 Pro hardware | `hid.go`, `protocol.go`, `battery.go` | Beken BK3633 command channel (HID feature report 6), status report 4, battery, protocol |
| Software buttons | `soft_windows.go`, `soft_actions_windows.go`, `softbind.go`, `softkeys.go` | Windows global keyboard/mouse interception, program-following profiles, text typing, password DPAPI, launching programs |
| Diagnostics | `errlog.go` | Error log |

The Go module uses a local replacement for `go-webview2` and Win32 helper
packages. Nearly every non-web Go file has `//go:build windows`; the build is
therefore not portable to Linux as-is.

### 1.2 GUI inventory

The web SPA is substantial and well structured:

- **Header** — brand, device/connection chips, active profile summary.
- **Profile edit bar** — profile picker, section tabs (Buttons, DPI, Lighting,
  Performance), dirty marker and pending-write marker, Revert, Save/Write.
- **Buttons** — clickable mouse picture, 16 numbered side/top button grid,
  action category picker, key-combination recorder, rapid-fire editor, macro
  assignment, pinning, hardware/software mode.
- **DPI** — 1–6 stages, values, per-stage colours, active stage.
- **Lighting** — 11 firmware modes, zones, on/off, colour palette.
- **Performance** — polling rate, LOD, sleep, wake, sensor flags.
- **Macros** — recorder, manual editor, folders, macro-to-button bindings.
- **Profiles & games** — profile folders, create/rename/delete/duplicate,
  program rules, import/export, backup/restore.
- **Battery** — connection mode, history chart, drain forecast.
- **Settings** — language, button mode, game switching, autostart, reading
  from the mouse, experimental debounce.
- **OSD / modal / toast / palette / keyboard picker** — reusable interaction
  components.

The style is a dark, compact desktop control panel with a green accent, rounded
cards, chip/status rows and a multi-tab profile bar. `web/style.css`,
`web/keys.js` and `web/icon.png` are reusable and were reused in the Linux UI.
`web/mouse.png` was considered but not used: its printed numbers are the
SM809 Pro physical numbering, not the Holtek table slots.

### 1.3 Windows-specific dependency inventory

| Dependency | Where | Linux consequence |
|---|---|---|
| WebView2 runtime and `go-webview2` | `uihost.go`, `third_party/go-webview2` | Replaced by WebKitGTK 4.1 through a vendored, patched `webview_go` |
| Win32 `SetupDi*` / `HidD_*` / `CreateFileW` | `hid.go` | Replaced by Linux USBFS + sysfs |
| Win32 tray, message loop, OSD, window state | `main.go`, `winapi.go`, `winstate.go`, `osd.go` | Replaced by a GTK/WebKit window and the desktop entry |
| Windows autostart (`Run` key, Task Scheduler) | `autostart_windows.go` | Not needed for the Linux control app |
| Global keyboard/mouse hooks, RawInput, DPAPI, Win32 `SendInput` | `soft*_windows.go` | Not portable and not usable globally on Wayland; not implemented |
| Windows HID report IDs 4/5/6, Beken protocol, firmware IAP | `protocol.go`, `hid.go`, `battery.go` | Explicitly **not** reused for Holtek hardware |
| Windows path conventions (`LOCALAPPDATA`) | `main.go`, `store.go` | Replaced by XDG paths |

The original web SPA is tightly coupled to the Pro data model and to Windows
software-button features. Carrying it over unmodified would expose controls
that the Holtek firmware cannot be shown to support. The Linux port therefore
reuses its CSS, visual components, key tables and design language, with a new
HTML/JS shell for the verified Holtek feature set.

## 2. PCYes Argus Linux reference

### 2.1 Architecture

The reference is a small Python 3 application (PyUSB + PyQt6):

| File | Responsibility |
|---|---|
| `argus_proto.py` | 8-byte packet checksum, packet build, byte permutation/XOR/rotate/add cipher |
| `argus_buttons.py` | 16×4-byte button table, function table, keyboard shortcuts, two layers, USB write sequence |
| `argus_app.py` | PyQt6 button table UI |
| `argus_bridge.py` | UHID ↔ USB bridge used during reverse engineering; requires root |
| `70-argus-mouse.rules`, `instalar_udev.sh` | `uaccess` permission rule and installer |

The production GUI uses only the first three files. The UHID bridge is
explicitly historical and is not needed by the normal application.

### 2.2 Device facts established by the reference

- USB ID used by the reference: `04d9:a09f`.
- The mouse exposes three HID interfaces. Interface 2 is a vendor
  configuration channel with an OUT endpoint and a feature report, but **no
  input endpoint**. Because there is no input endpoint, Linux `usbhid` does not
  bind it and no `/dev/hidraw` node is created.
- Interfaces 0 and 1 are normal HID interfaces claimed by `usbhid` (mouse and
  keyboard/consumer). The Linux configurator must not detach or claim them.
- Configuration packets are 8 bytes carried in feature report 0 (SET_REPORT /
  GET_REPORT, interface 2), encrypted with the `FB1313` transform.
- The button table is 64 bytes (16 entries × 4 bytes). It is written as two
  32-byte interrupt OUT transfers on endpoint `0x03` after a feature-report
  header, then committed with another feature report.
- Layers are written independently.
- The reference has **no command to read the button table back**. Its own
  documentation and source both say the state shown by the GUI is only what
  that tool last wrote, not what is in the mouse.
- The reference hides the configuration interface behind a device-specific
  vendor protocol; Windows official software accesses it through the Microsoft
  HID stack. Linux is expected to use USBFS/libusb directly.

### 2.3 Reference limitations and risks to check

These are not blindly accepted:

1. The official program's function table was extracted statically. The
   reference marks almost none of it as physically tested. Basic clicks and a
   keyboard shortcut are reported as exercised.
2. The reference's layer 2 default table begins with `0c 00 00 00`, a function
   code the reference does not decode. Its effect is unknown.
3. The reference cannot confirm that a write was accepted. It only knows the
   USB transfers returned.
4. The reference does not verify the target product string; many OEM mice
   share `04d9:a09f`.
5. The reference does not describe DPI, polling-rate, lighting or macro
   configuration commands. Those features are **not** evidence for this port.
6. The encryption key and cipher are a vendor implementation detail. They
   must be isolated and covered by known-vector tests.

## 3. Target device measurements

The target mouse was physically attached during analysis. Measurements were
read from `/sys` and `lsusb` (read-only):

| Property | Value |
|---|---|
| VID:PID | `04d9:a09f` |
| sysfs name | `2-3.1` |
| USB version | 2.00 |
| Device class | 00 (defined at interface level) |
| bcdDevice | 3.01 |
| Manufacturer | E-Signal |
| Product | USB Gaming Mouse |
| Serial | none |
| Speed | Full Speed (12 Mbps) |
| Configuration | one, 100 mA, remote wakeup |
| Interfaces | 3 |

Interface layout:

| Interface | Class | Subclass/Protocol | HID report descriptor length | Endpoint | Driver |
|---|---|---|---|---|---|
| 0 | HID | 1 / 2 (boot mouse) | 71 | IN `0x81`, interrupt, 16 bytes | `usbhid` |
| 1 | HID | 0 / 0 | 117 | IN `0x82`, interrupt, 32 bytes | `usbhid` |
| 2 | HID | 0 / 0 | 28 | OUT `0x03`, interrupt, 64 bytes | none |

The interface-2 report descriptor path is not readable without opening the USB
device, but its length and endpoint layout match the Argus reference exactly.
The expected 28-byte descriptor from the reference is:

```text
06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08 95 20 09 21 91 02 09 22 95 08 b1 02 c0
```

It decodes to: vendor usage page `0xFF00`, application collection, 32-byte
output report, 8-byte feature report, no report IDs. That matches the
reference's two-transfer 64-byte table write and 8-byte feature commands.

The target's interface 2 is unbound; interfaces 0 and 1 are bound to `usbhid`.
The reference's claim that interface 2 never becomes `hidraw` is confirmed.

### 3.1 Permission result at the initial analysis

The device node `/dev/bus/usb/002/007` is owned by root and is mode `0644`.
No udev rule for `04d9:a09f` is installed. The development user cannot open it
for write. A read-only open succeeded at the device-node level, but
`USBDEVFS_CLAIMINTERFACE` and control transfers on interface 2 returned
`EPERM`.

Consequences:

- USB enumeration, interface layout and raw configuration descriptors are
  physically verified.
- The configuration interface itself, the cipher traffic and any write were
  **not** physically exercised on this host.
- This document and the application must not claim physical button-mapping
  verification. The app reports the runtime result and refuses to write when
  it cannot open/verify the device.

A later run of the same host with `/etc/udev/rules.d/70-solakaka-sm809.rules`
installed found the device at `/dev/bus/usb/002/009` with a `uaccess` ACL.
The interface-2 descriptor was read and matched, and a read-only GET_REPORT
was performed. The configuration-write path was still not exercised. The
current state is recorded in
[hardware verification](../../hardware/verification.md).

## 4. Hardware capability analysis for this port

| Feature | Protocol identified | Evidence | Implemented in this port |
|---|---|---|---|
| Device detection | Yes | sysfs VID/PID, USB descriptors, no driver on interface 2 | Yes, with layout checks |
| Interface/descriptor compatibility check | Yes | 28-byte report descriptor in reference; target length confirmed | Yes, exact descriptor check when permitted |
| Button mapping, layer 1 | Yes | reference `argus_buttons.py` constants and write sequence | Yes |
| Button mapping, layer 2 | Yes, semantics of some codes unknown | reference layer 2 defaults | Yes |
| Read button table | No | reference explicitly says no read command | No; UI states read-back is unavailable |
| Verify a write by read-back | No | same | No; result is labelled unverified |
| DPI values/stages | Not identified | no command in the reference | No; only DPI+/-/cycle can be assigned to buttons as firmware functions |
| Polling-rate setting | Not identified | no command in the reference | No; only a rate-cycle button function is available |
| Lighting configuration | Not identified | no command in the reference | No; only a lighting-mode button function is available |
| Macros | Not identified for this protocol | no reference command or storage layout | No |
| Hardware profile switching | Not identified | two writeable button layers exist, but no selector command | No; profiles are software-side |
| Factory reset | Not identified | no reference command | No |

The product category advertises DPI, lighting and macros for some OEM mice
with the same USB ID (for example HAVIT HV-MS735, LUOM G10). That is marketing
evidence, not a verified command set for this firmware. This port does not
invent controls for those features. The capability matrix exposed by the
application reflects the table above.

## 5. Migration architecture

The Linux application keeps the recognizable SM809-Control shell and
interaction patterns, but separates the hardware protocol completely.

```text
┌──────────────────────────────────────────────────────────────┐
│ KDE Plasma / Wayland or X11                                  │
│ native WebKitGTK window (GTK 3 + WebKitGTK 4.1)              │
│  ┌────────────────────────────────────────────────────────┐  │
│  │ reused SM809-Control CSS/design + adapted web SPA      │  │
│  └────────────────────────────────────────────────────────┘  │
└───────────────────────┬──────────────────────────────────────┘
                        │ token-protected loopback HTTP API
┌───────────────────────▼──────────────────────────────────────┐
│ Go application server                                        │
│  profiles / backups / clipboard and file dialogs / notify    │
└───────────────────────┬──────────────────────────────────────┘
                        │ device abstraction
┌───────────────────────▼──────────────────────────────────────┐
│ Holtek SM809 Wired backend                                   │
│  sysfs discovery → USBFS claim interface 2 → descriptor check │
│  → 8-byte encrypted feature commands → 64-byte table          │
└──────────────────────────────────────────────────────────────┘
```

Key decisions:

1. **Language**: Go. The primary reference is Go and its web shell is already
   a Go-embedded HTTP/SPA application. A Go backend avoids a second runtime
   and keeps the build to one binary. USBFS is accessed directly through
   Linux ioctls; no Python, libusb, subprocess, root helper or Wine is needed.
2. **GUI**: Keep the original HTML/CSS/JS design language and reusable
   components. Replace the WebView2/Windows shell with a vendored
   `webview_go` patched to use webkit2gtk-4.1. The front-end is served from the
   same token-protected local API pattern.
3. **Protocol isolation**: all Holtek packet/table logic lives under
   `internal/holtek`; it does not import the SM809 Pro command encoders.
4. **Safety**: writes are opt-in, verified first (device descriptor and
   permissions), never automatic, and reported as transport-complete only.
   Because read-back is unavailable, the UI never uses the word "successful"
   for device state.
5. **Profiles**: profiles are local. Each profile carries the two hardware
   button tables. Applying a layer is an explicit action. The app keeps an
   app-side last-written record and backups; it does not claim onboard profile
   switching.
6. **Unsupported features**: DPI, Lighting and Performance were represented
   as informational pages with capability evidence and no controls at that
   stage. This preserved the navigation structure without fabricating
   hardware support.
7. **Wayland**: no X11 hooks, no xdotool, no global input injection. The
   configured hardware actions run in the mouse firmware and are independent
   of the desktop.
8. **Permissions**: standard `TAG+="uaccess"` udev rule. No root at runtime.
   The GUI explains how to install the rule and reconnect the mouse.

## 6. Proposed repository layout

```text
cmd/solakaka-sm809/       Linux entry point
internal/holtek/          8-byte packet cipher, button table, write sequence
internal/usb/             sysfs discovery, USBFS claim/control/bulk
internal/device/          real backend, mock backend, compatibility gate
internal/store/           versioned profiles, settings, backups, last-written
internal/app/             HTTP API, state, apply workflow, diagnostics
internal/platform/        XDG paths, logs, KDE integration, file dialogs
web/                      reused SM809-Control design and adapted SPA
packaging/                udev, scripts, desktop entry, icon, PKGBUILD
docs/                     protocol, support matrix, install, testing
```

## 7. Build inputs

- Go module root depends only on the Go standard library and a vendored,
  MIT-licensed `webview_go` (patched `webkit2gtk-4.0` → `webkit2gtk-4.1`).
- Runtime libraries: GTK 3 and WebKitGTK 4.1.
- No Python at runtime, no libusb at runtime, no Wine, no root, no X11-only
  tooling.
