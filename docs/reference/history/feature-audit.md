# Feature audit — DPI, lighting, performance and macros

> **Historical record.** This pre-capture audit is retained for its
> feature/architecture analysis. It has been archived under
> `reference/history/`; links point to the current documents. The
> official-driver USBPcap analysis now in
> [capture evidence](../../usb-protocol/captures.md) supersedes its protocol
> statements: the target key is `FB1570` (not `FB1313`), the 0x83/GET_REPORT/
> 0x03 handshake is captured, the physical button-to-slot mapping and many
> button encodings are capture-derived, partial evidence exists for DPI
> (`0x11`/`0x10`), lighting (`0x0d`) and polling (`0x01`). Captures 19–58 (see
> [the protocol record](../../usb-protocol/README.md)) add complete
> polling-rate, DPI and
> lighting protocols; captures 59–75 add high-DPI writes up to 24000 DPI,
> profile-switch transactions and the YO-YO/Marbles parameter evidence;
> captures 76–93 change the vendor Mouse-page performance controls and add no
> USB configuration field (they rewrite the same transaction). The
> corresponding feature writes are implemented in this checkout but have not
> been hardware-verified. The audit text below is retained as the earlier
> pre-capture analysis. Its references to a Device page, DPI page or the old
> tab layout describe the earlier UI, not the current
> Profiles/Keys/Performance/Lighting interface.
> Capture numbers in this archived note use the current 00–94 sequence.



Date: 2026-12-15. Target: attached `04d9:a09f` device (sysfs `2-3.1`, USB bus 2
device 9). This audit separates source-code evidence, reference evidence,
physical read-only captures and changes made in this pass.

## 1. Target identity and the non-compatible references

The attached device is:

- VID:PID `04d9:a09f`, manufacturer string `E-Signal`, product string
  `USB Gaming Mouse`, `bcdDevice 3.01`;
- three HID interfaces (0 mouse, 1 keyboard/consumer/vendor, 2 vendor
  configuration);
- interface 2 with a 28-byte HID report descriptor, an 8-byte feature report
  and a 32-byte output report, endpoint `0x03` interrupt OUT, no IN endpoint,
  no kernel driver.

`04d9` is Holtek, but the USB ID and the generic product string are shared by
several OEM mice. The product string does not itself identify a SOLAKAKA
SM809.

The two projects named in the task are **not** interchangeable with this
firmware:

| Project | Device / chip | Why it matters |
|---|---|---|
| [pcyes-argus-mouse-linux](https://github.com/JConradoN/pcyes-argus-mouse-linux) | PCYes Argus, Holtek `04d9:a09f` | Primary reference. Documents the encrypted 8-byte feature protocol and the 16×4-byte button table. It implements **only** button mapping. It has no DPI, lighting, polling-value, debounce or macro command. |
| [SM809-Control](https://github.com/maxim4ik163/SM809-Control) | Beken BK3633, VID `04f3`, PIDs `026e/026f/026d` | Has full DPI, lighting, performance and macro implementations, but for a different chip and report protocol (feature report `0x06`, status report `0x04`, feature report `0xBF` IAP reads). Those commands are not valid for the attached Holtek device and were not applied. |

A third Holtek data point, UtechSmart Venus `04d9:fc55`, uses a different
report protocol (reports `02`/`03`, 16/64 bytes, `F1/F2/F3/F5` commands). It
also cannot be applied to this device.

Conclusion: the only verified host configuration protocol for the attached
device is the Argus button-table protocol. DPI, lighting, polling-rate,
debounce and macro **value** commands are genuinely unknown, not merely
unwired in the GUI.

## 2. How the current application is wired

The only path that reaches the mouse configuration interface is the
button-table path:

```text
Keys page (web/app.js)
  -> draft / Save profile (POST /api/profile/save)
  -> Apply button table (POST /api/profile/apply, explicit acknowledgement)
  -> app.Server.apply (internal/app/apply.go)
  -> device.Manager.ApplyTable (internal/device/manager.go)
  -> device.RealBackend.WriteLayer (internal/device/backend.go)
  -> holtek.WriteLayer (internal/holtek/writer.go)
  -> USBFS SET_REPORT + two interrupt OUT transfers + SET_REPORT
  -> Holtek firmware
```

The feature pages before this pass were a different, deliberately short
chain:

```text
DPI / Lighting / Performance tab
  -> viewUnsupported() informational page (web/app.js)
  -> no API, no backend, no USB transfer
```

There was no hidden call chain that "almost worked". The GUI already told the
truth that the features were not available on this firmware. The problem is
the absence of a verified protocol, not a broken `setDpi()` function.

### 2.1 Hardware backend review

The common USB implementation errors were checked against the current code
and the physical target:

| Check | Finding |
|---|---|
| Interface number | `2` is claimed. Interfaces 0 and 1 stay with `usbhid`; the app never detaches them. |
| Endpoint | `0x03` interrupt OUT, 64-byte max packet. The two 32-byte button-table transfers use this endpoint. |
| Transfer type | Linux's `USBDEVFS_BULK` ioctl is valid for a single-shot interrupt endpoint: `usb_bulk_msg()` and usbdevfs convert it to an interrupt URB when the endpoint descriptor says interrupt. This was checked in the kernel source and is not a bulk-vs-interrupt bug. |
| Report ID and wValue | Feature report 0: SET/GET `wValue=0x0300`, `wIndex=2`; GET uses `bmRequestType=0xA1, bRequest=0x01`. |
| Feature length | 8 bytes, encrypted with the FB1313 transform. |
| Output length | 32 bytes per transfer; two transfers form the raw 64-byte table. The endpoint maximum is 64, but the descriptor declares a 32-byte report. |
| Byte order/scaling | Not applicable to the raw 4-byte action entries. The keyboard modifier/usage layout was verified against the reference table. |
| Cipher/checksum | Known-vector tests pass for the reference capture. GET responses are decrypted and checksum-tested, but not interpreted. |
| Initialisation | The reference's button-table write has no separate init. The official utility's `0x83`/`0x03` handshake seen in the reference is **not** implemented; its semantics are unknown. |
| Acknowledgement | No acknowledgement is documented for the button-table sequence. The app does not wait for one and does not claim success. |
| Timeouts | 2000 ms control and OUT transfers, 30 ms between the reference transfers. |
| Read-back | Not available for the button table. |
| Padding | Command data is zero-padded to the 6 data bytes before checksum/encryption; the table itself is raw. |
| Claim/release | Interface 2 is claimed per operation and released on close. |
| Permissions | Normal user through the udev `uaccess` ACL; no root, no driver detach. |
| Logging | Structured `[USB]` records cover descriptor reads, SET_REPORT, interrupt OUT, GET_REPORT and failures. Successful records are emitted only after the transfer completes. |

## 3. Feature-by-feature root cause

### 3.1 DPI

- **What is broken:** no host-side DPI value, stage count, stage colour or
  active-stage configuration.
- **Why:** the Argus reference implements only the button table. The 4-byte
  action codes `07 00 01/02/03 00` select DPI +, DPI − and DPI cycle inside
  the firmware, but there is no command to write the DPI table. The Beken
  SM809-Control command `[2, seq, ...]` is a different report protocol and a
  different chip.
- **What changed:** nothing on the DPI hardware path. The page remains an
  explicit limitation page. The capability matrix now distinguishes DPI
  value configuration (unknown) from DPI switching via a firmware button
  action (implemented but not hardware verified).
- **Can the user test it:** the mouse's own DPI button, and the DPI +/−/cycle
  actions assignable through the button table, are firmware features. Host
  values cannot be tested because no command exists.
- **Physical mouse required:** yes for any firmware effect. The DPI value
  configuration itself is not implemented, so it cannot be tested at all.
- **Verification level:** source/reference analysis only; no hardware test.

### 3.2 Lighting

- **What is broken:** no host-side lighting mode, RGB colour, brightness,
  effect speed, zone or enable/disable control.
- **Why:** the Argus protocol has a lighting-mode cycle button action
  (`0b 00 00 00`) but no host write command. The vendor marketing and the
  Beken project's 11-mode lighting protocol are not evidence for this
  firmware.
- **What changed:** nothing on the lighting hardware path. No simulated RGB
  editor was added.
- **Can the user test it:** only the firmware's own lighting button/effect.
  A host lighting command cannot be tested.
- **Physical mouse required:** yes for the firmware's own action. The host
  feature is not implemented.
- **Verification level:** source/reference analysis only.

### 3.3 Performance

The task splits this into several different kinds of setting:

| Setting | Layer | Finding |
|---|---|---|
| Polling rate | Mouse firmware | No value command. The interface 0 interrupt-IN endpoint descriptor reports bInterval 1 ms at Full Speed (a 1000 Hz descriptor maximum, not proof of the current rate). Polling +/−/cycle exist as firmware button actions. |
| Mouse movement speed | Operating system | Implemented as KDE/KWin per-device `pointerAcceleration`. It is not sensor DPI. |
| Scroll speed | Operating system | Implemented as KDE/KWin per-device `scrollFactor` using Plasma's preset list. |
| Double-click speed | Operating system (global) | Implemented as the global KDE `DoubleClickInterval` in `kdeglobals` (100–2000 ms). This is not firmware debounce. |
| Debounce / key response | Mouse firmware | No command. Captures 91–93 change the vendor Key Response with no USB payload change, so it is host-level in the captured utility. Per-button rapid-fire interval/count exists in the button table and is not a global debounce setting. |

The new OS path is:

```text
Performance page (web/app.js)
  -> GET/POST /api/os-settings
  -> app.Server.readOSSettings / applyOSSettings
  -> platform.KWin
  -> busctl --user get-property/set-property org.kde.KWin
  -> /org/kde/KWin/InputDevice/eventN (org.kde.KWin.InputDevice)
  -> KWin / libinput -> pointer behaviour
```

The OS double-click path is:

```text
Performance page
  -> POST /api/os-settings { doubleClickIntervalMs }
  -> platform.KWin.Apply
  -> kwriteconfig6 --file kdeglobals --group KDE --key DoubleClickInterval --notify
  -> kreadconfig6 read-back
  -> busctl emit /KGlobalSettings org.kde.KGlobalSettings notifyChange 3 0
```

Both paths read back every changed property. They are host settings and are
labelled as such throughout the UI and the capability matrix.

### 3.4 Macros

- **What is broken:** no hardware macro editor, storage, upload or playback;
  no software macro engine.
- **Why:** no macro storage layout, event encoding, upload command, playback
  command or macro action code is documented for this Holtek protocol. The
  button table can encode a single key/consumer action, rapid fire, DPI /
  polling / lighting cycle and clicks; it cannot encode a sequence. The
  original Windows utility's macro editor (for the Beken SM809) is not
  evidence for hardware macro support on this device.
- **What changed:** macro configuration is not part of the application, which
  exposes only hardware configuration features. No macro engine, page or
  profile data is implemented.
- **Software macro feasibility:** a host macro engine is technically feasible
  on Wayland, but it would need:
  - a Wayland-compatible injection path (xdg-desktop-portal RemoteDesktop,
    `uinput`, or a ydotool-style daemon);
  - permission to read or intercept the mouse button;
  - a verified physical button mapping;
  - explicit labelling that it is a software macro and does not persist on
    the mouse.

  None of those requirements is satisfied by this build, so it is not
  implemented. `xdotool` is not used.
- **Can the user test it:** no hardware macro test is possible without a
  command. A software macro test is not available because the engine is not
  implemented.
- **Physical mouse required:** yes for onboard macros.
- **Verification level:** protocol/reference analysis only.

## 4. Protocol compatibility report

| Evidence | Status | Notes |
|---|---|---|
| Interface 2 is the configuration interface | Confirmed from descriptors and reference | No IN endpoint, no kernel driver, 28-byte HID report descriptor declared. |
| Interface 2 report descriptor content | **Hardware verified** | Read through USBFS; matches the Argus descriptor byte-for-byte. |
| 8-byte feature report transport (SET/GET, report 0, interface 2) | Confirmed by reference and hardware read | GET_REPORT hardware capture obtained; SET_REPORT not sent. |
| FB1313 cipher | Confirmed from reference source and known-vector tests | Not yet confirmed on a real write. |
| Button table 16×4 bytes, active block 1 | Confirmed by target captures | The app stores one active table; the former layer 1/2 selector was removed. Capture 19 supplies the SM809 factory defaults. Write sequence identified but not executed. |
| 0x12 header / 0x08 commit | Confirmed from reference | Not executed on hardware. |
| 0x83 block read / 0x03 write | Observed in the Argus reference's driver investigation | Addressing, payload and reply semantics unknown; **not implemented and not sent.** |
| DPI value/stage commands | Unknown | No command in the verified protocol. |
| Lighting commands | Unknown | No command in the verified protocol. |
| Polling-rate value command | Unknown | No command in the verified protocol. |
| Debounce command | Unknown | No command in the verified protocol. |
| Macro commands | Unknown | No command in the verified protocol. |

The reference's GET_REPORT capture (`27 68 f5 ff e4 ea ee ee`) decrypts to
`83 00 0f f2 08 00 00 00` with an invalid checksum. The attached device's
GET_REPORT response (`27 28 f5 ff f0 0d 66 76`) decrypts to
`06 06 00 03 00 00 00 00`, also with an invalid checksum. This difference is
direct evidence that the attached firmware must not be assumed identical to
the PCYes Argus reference.

## 5. Hardware capability matrix

The detailed matrix is in [hardware support](../../hardware/README.md) and in
the application's Device and feature pages. The short version:

| Feature | Status |
|---|---|
| Device detection | Implemented and hardware verified |
| Interface-2 descriptor gate | Implemented and hardware verified |
| Read-only feature report diagnostic | Implemented; read transfer hardware verified; reply meaning unverified |
| Button-table write | Implemented but not hardware verified |
| DPI / DPI stages / host DPI values | Unknown / Requires investigation |
| DPI switching via firmware button action | Implemented but not hardware verified |
| Lighting On/Off / RGB / effects | Unknown / Requires investigation |
| Polling-rate value | Unknown / Requires investigation |
| Mouse speed (OS) | Implemented but not hardware verified (not firmware) |
| Scroll speed (OS) | Implemented but not hardware verified (not firmware) |
| Double-click speed (OS) | Implemented but not hardware verified (not firmware) |
| Debounce / key response | Unknown / Requires investigation |
| Profile switching (software profiles) | Implemented but not hardware verified |
| Factory reset | Unknown / Requires investigation |

## 6. What was changed in this pass

- Added read-only sysfs HID report-descriptor capture for interfaces 0/1 and
  exposed the interface-2 descriptor actually read through USBFS in the
  diagnostics and Device page.
- Added a read-only HID GET_REPORT diagnostic (`--read-feature` and the
  Device-page button). It is not a button-table read and never sends
  SET_REPORT or an OUT configuration transfer.
- Added structured `[USB]` logs for report-descriptor reads, SET_REPORT,
  interrupt OUT, GET_REPORT, sequence completion and errors.
- Added operation-state constants and used them in API results. Hardware
  writes with no read-back end in `unverified`; OS settings end in `success`
  only after read-back.
- Added a real KDE Plasma Wayland OS-settings bridge for pointer
  acceleration/profile, scroll factor, natural scrolling and the global
  double-click interval. Invalid values are rejected before any write; every
  changed property is read back.
- Rebuilt the capability matrix with GUI/backend/protocol/hardware/status
  columns and honest rows for OS-level vs firmware features.
- Added tests for the KWin bridge, OS-settings API, read-only feature probe,
  sysfs descriptor lookup, and the hardware-captured GET_REPORT vector.

### 6.1 Operation states

The API result types carry a terminal state; the transfer layer logs the
individual steps. The state names are:

| State | Meaning in this build |
|---|---|
| `idle` | Nothing changed (for example, an OS-settings request whose values already match). |
| `preparing` | Input/table validation and local backup before any USB transfer. |
| `sending` | The documented SET_REPORT/OUT sequence (button table) or a read request is in progress. |
| `waiting-for-response` | A GET_REPORT reply is awaited. The button-table write has no documented reply; it does not claim this state. |
| `verifying` | A read-back is being compared. The button table cannot use it; OS settings do. |
| `success` | Only after a read-back proves the requested OS value. Never used for a button-table write. |
| `failed` | A transfer or validation failed; the error is returned. |
| `invalid-response` | A GET_REPORT reply had the wrong length; bytes are retained. |
| `unsupported` | No verified command exists; the UI explains rather than simulating. |
| `unverified` | The USB transfer completed but the device state cannot be proven (button-table writes, feature-report reply with unknown meaning). |
| `mock` | The explicit mock backend simulated or declined the operation; never a hardware result. |

The button-table apply result uses `unverified` for a real transfer and
`mock` for the explicit mock. The feature probe uses `unverified`,
`invalid-response` or `failed`. OS-setting results use `success` only after
the KWin/KConfig read-back.

## 7. What is still missing

The information needed for DPI/lighting/polling host commands is:

1. the address and length parameters of the Argus `0x83` block-read and
   `0x03` block-write commands;
2. the reply format with a valid checksum (or a documented reason it is
   checksum-free);
3. a captured official-utility session that changes DPI, lighting and polling
   rate, recording every SET_FEATURE, GET_REPORT and OUT packet;
4. confirmation that those commands apply to this exact firmware, not just
   the PCYes Argus (`04d9:a09f` is shared by several OEMs);
5. a way to read the existing table before writing, or an explicit user
   decision to accept that it cannot be backed up.

Without those, any DPI or lighting command would be invented. This project
does not do that.

## 8. References

- [pcyes-argus-mouse-linux](https://github.com/JConradoN/pcyes-argus-mouse-linux)
  — primary Holtek `04d9:a09f` button-table protocol reference.
- [SM809-Control](https://github.com/maxim4ik163/SM809-Control) — Beken
  `04f3:026e` SM809/SM809 Pro implementation and its protocol notes; a
  different chip and report protocol.
- [UtechSmart Venus protocol notes](https://github.com/es00bac/utechsmart-venus-pro-linux-mmo-mouse-utility/blob/f1f2363175c540adac7e7339e1f9f5d4e44fb2a5/PROTOCOL.md)
  — a third Holtek mouse (`04d9:fc55`) with a different report layout,
  included only to show that "Holtek" alone does not define one protocol.
- [KDE Plasma mouse KCM, KWin wayland backend](https://github.com/KDE/plasma-desktop/blob/master/kcms/mouse/kwin_wl_device.cpp)
  — confirms the per-device `org.kde.KWin.InputDevice` property API used for
  pointer acceleration, scroll factor and natural scrolling.
- [KDE Plasma workspace options KCM](https://github.com/KDE/plasma-desktop/blob/master/kcms/workspaceoptions/workspaceoptions.cpp)
  — confirms the `kdeglobals [KDE] DoubleClickInterval` key and the
  `org.kde.KGlobalSettings.notifyChange(3, 0)` signal used after the change.
- [Linux `usb_bulk_msg`](https://github.com/torvalds/linux/blob/master/drivers/usb/core/message.c)
  and [usbdevfs `do_proc_bulk`](https://github.com/torvalds/linux/blob/master/drivers/usb/core/devio.c)
  — confirm that the `USBDEVFS_BULK` ioctl converts an interrupt endpoint to
  an interrupt URB rather than treating it as a bulk endpoint.
