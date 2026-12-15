# Hardware support matrix

Target family: **SOLAKAKA SM809 Wired**, USB vendor `04d9`, product `a09f`,
chip family Holtek. The same USB ID is shared by several OEM mice, so the
application does not rely on the ID or the product string alone.

This file is the capability and verification record for the build. The matrix
in `internal/app/capabilities.go` is the machine-readable form returned by
`--diagnostics` and the loopback API. The GUI exposes the **Profiles**,
**Keys**, **Performance** and **Lighting** pages plus the **Device** dialog and
settings; it does not render this full matrix. The **GUI** column below refers
to the user-facing flow (including explanatory text), and the Performance
page's KDE/KWin controls are host settings, listed separately.

## 1. Verified target facts

Measured read-only on the attached development device (2026-12-15):

| Property | Value |
|---|---|
| VID:PID | `04d9:a09f` |
| sysfs name | `2-2` (earlier attach: `2-3.1`) |
| USB version / speed | 2.00 / Full Speed (12 Mbps) |
| Device release (`bcdDevice`) | 3.01 |
| Manufacturer string | E-Signal |
| Product string | USB Gaming Mouse |
| Serial string | none |
| Configuration | one, 100 mA, remote wakeup |
| Interfaces | 3 |

| Interface | Class | HID report length | Endpoint | Kernel driver |
|---|---|---|---|---|
| 0 | HID (boot mouse subclass/protocol) | 71 | IN `0x81`, interrupt, 16 B | usbhid |
| 1 | HID | 117 | IN `0x82`, interrupt, 32 B | usbhid |
| 2 | HID (vendor configuration) | 28 | OUT `0x03`, interrupt, 64 B | none |

Interface 2 has no input endpoint, so Linux does not create a `hidraw` node
for it. It is the configuration channel. The application claims it through
USBFS and never detaches `usbhid` from interfaces 0 and 1.

The expected 28-byte configuration report descriptor is:

```text
06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08 95 20 09 21 91 02 09 22 95 08 b1 02 c0
```

The two-phase write sequence and cipher are documented in
[PROTOCOL_HOLTEK.md](PROTOCOL_HOLTEK.md).

## 2. Feature matrix

Legend: “Backend” means this application can use the feature after the
compatibility gate opens. “Protocol” means a command or encoding is documented
by the official-driver captures and/or the Argus reference. “Hardware
verified” means an actual effect was observed on the attached target. A
read-only transfer is not a verified configuration write. The detailed
capture evidence is in [PROTOCOL_CAPTURES.md](PROTOCOL_CAPTURES.md).

| Feature | GUI | Backend | Protocol | Hardware verified | Status / evidence |
|---|---|---|---|---|---|
| Device detection | yes | yes | yes | **yes** | Enumeration, interface/endpoint layout, `bcdDevice` and interface 0/1 HID report descriptors read from the attached target. |
| Interface/descriptor compatibility gate | yes | yes | yes | **yes** | The actual interface-2 28-byte report descriptor was read through USBFS and matched the documented descriptor byte-for-byte. |
| Firmware cipher key / read handshake | no (CLI/API probe; write preflight) | yes | yes | **yes** (read handshake) | Target key `FB1570` recovered from the official captures; read-only 0x83/GET_REPORT probe performed on 2026-12-15, state `key-confirmed`. The live token is used, not the captured token. The handshake is used automatically by every write; the standalone read-only probe is available through `--probe-handshake` and the API, not as a GUI control. |
| Physical button → slot mapping | yes | yes | yes | no (capture-derived) | Per-button captures establish the mapping; buttons 4/9 rely on labels plus the untouched block-3 table. The Keys page overlays the selected-button red marker on the embedded SM809 photograph; marker positions follow the official SM809 web driver's numbered button diagram. |
| Button table write, active block 1 | yes | yes | yes | no | 0x83/GET_REPORT, 0x03 echo, 0x12 index 1, two 32-byte interrupt OUT transfers, 0x08 commit. Not written to the physical mouse in this session. Buttons 12 (Left Click) and 13 (Right Click) are locked in validation. |
| Other button table blocks 2–4 | no | yes (low-level) | yes (vendor) | no | The vendor writes indices 1–4 but only edits index 1. The app has no layer selector and never writes these blocks; their roles are not fully established. |
| Read current button table | no | no | no | no | No read-back command exists. The 0x83 handshake returns a token, not the table. |
| Feature-report diagnostic (GET_REPORT) | no (CLI/API) | yes | yes | **yes** (read transfer only) | The GET_REPORT-only reply is zeros with the target key; the 0x83/GET_REPORT handshake returns the token. Neither is configuration. The read-only probes are available through `--read-feature`, `--probe-handshake` and the API, not as a GUI control. |
| Verify write by read-back | no | no | no | no | The API reports every completed firmware write as **transfer completed — unverified**; the UI reports only that the settings were sent. |
| DPI values / stages / colours / active stage | yes | yes | yes (captures 19–62 + vendor encoder) | no | 0x11 table (eight codes), 0x0b active stage and 0x10 index 1 stages colours. Encoding and transaction are documented in [usb-protocol.md](usb-protocol.md). Captures 59–62 show the official driver writing up to 24000 DPI with no extra high-range command, so the app supports 100–24000 DPI and range crossings. 8,000 DPI is not directly captured (the vendor table gives it 0x5f, the byte captured for 16,000). 32,000 DPI is not captured, lies outside the vendor table plus halving path, and is rejected. The feature-only write and the exact high-value interpretation are not hardware tested. |
| DPI switching via firmware button action | yes | yes | yes (captured codes) | no (not exercised) | `07 00 01 00` DPI+ and `07 00 02 00` DPI− observed in captures 15/16. |
| Lighting On/Off, RGB, effects | yes | yes | yes (captures 33–58, 65–75) | no | All twelve 0x0d modes, per-mode parameters, 0x0c fixed RGB and the 0x10 colour blocks are documented in [usb-protocol.md](usb-protocol.md). Captures 65–75 show YO-YO and Marbles transmit the speed/pulsation field; the app no longer offers a length control for them. The lighting write does not rewrite the cycle palette. Not hardware tested. |
| Polling-rate value | yes | yes | yes (captures 22–25) | no | 0x01 argument 08=125 Hz, 04=250 Hz, 02=500 Hz, 01=1000 Hz. Four rates only; the feature-only write is not hardware tested. Polling cycle/+/- remain button actions. |
| Debounce / key response | yes (explanation) | no | none | no | No debounce or key-response command is identified. Captures 90–92 change the vendor Key Response (4→100 ms, 100→1 ms, 1→4 ms) while every feature report and OUT block remains byte-identical to capture 76. Per-button rapid fire is not a global debounce setting. |
| Mouse move speed (OS pointer acceleration) | yes | yes | n/a (OS) | no (not firmware) | KDE/KWin `pointerAcceleration` per-device property via D-Bus. Captures 76–77 change the vendor Move Speed (6→1, 1→11) with no USB payload change. |
| Enhance pointer precision (OS) | yes | yes | n/a (OS) | no (not firmware) | KDE/KWin pointer-acceleration profile toggle. Captures 78 toggle the vendor control with no USB payload change. |
| Scroll speed (OS) | yes | yes | n/a (OS) | no (not firmware) | KDE/KWin `scrollFactor` per-device property using Plasma's presets. Captures 81–82, 84 and 86 change the vendor scroll speed with no USB payload change. |
| Scroll one page | yes (explanation) | no | n/a (host) | no (not firmware) | Captures 83–86 toggle the vendor control with no USB payload change. KWin exposes no per-device page-scroll equivalent, so this host setting is not implemented. |
| Double-click speed (OS) | yes | yes | n/a (OS) | no (not firmware) | Global KDE `DoubleClickInterval` in `kdeglobals`; 100–2000 ms. Captures 87–89 change the vendor double-click speed with no USB payload change. |
| Distance / lift-off | yes (explanation) | no | none | no | No capture changes the vendor `Distance` setting. The vendor 0x04 routine is gated by it and no 0x04 command appears in 00–92. |
| 32,000 DPI | no | no | none | no | Not demonstrated by any capture and outside the vendor sensor-3311 lookup table plus halving path; the app rejects values above 24,000. |
| Profile switching | yes | yes (software profiles) | no | no | Software profiles are local and write nothing to the mouse. Captures 63–64 switch the vendor application's profile 1→2→3 with a full configuration write; `0x02` stays `01` and only `0x0b` changes, so no onboard selector command is established. |
| Factory reset | no | no | no | no | No firmware reset command is identified. Local profile reset is not a factory reset. |

The capability matrix returned by `--diagnostics` and the API contains the full
list with the requested statuses. Product
advertising for DPI or RGB lighting on a related OEM mouse is not evidence for
a command on this firmware.

## 3. Button-table model

The table is 16 entries of 4 bytes. The app exposes one active table (block 1)
through 16 numbered physical buttons; the former layer 1/2 selection was
removed because the official driver only edits block 1 for button
reassignment.

- The physical button-to-slot mapping is derived from the official-driver
  captures (2026-12-15), not read from the device. The Keys page shows the
  physical button number and places a red marker on that button in the
  embedded mouse photograph; the protocol slot remains internal. The capture
  evidence and the confidence caveat for buttons 4/9 are in
  [PROTOCOL_CAPTURES.md](PROTOCOL_CAPTURES.md) §5.3.
- The entire 64-byte active table is written. The protocol has no per-entry
  write.
- The captured SM809 factory table from capture 19 is the application-side
  default. It is not read from the mouse. Earlier Argus-reference defaults are
  migrated locally as described in [PROTOCOL_HOLTEK.md](PROTOCOL_HOLTEK.md)
  §5.3.
- Buttons 12 (Left Click) and 13 (Right Click) are locked. Validation rejects
  any save, import or write that changes them, and the GUI shows them as
  locked in both the mouse photograph and the list.
- A table must retain at least one documented click and at least one
  left/right/middle click. This port's rule is stricter than the reference's
  “any byte 0x01” check.
- A table write is refused before USB traffic if the table is unsafe, the
  profile is not active/saved, the gate is closed, or the pointer changed.

### Known button-action encodings

The action catalog comes from the official Windows program's function table
via the Argus reference. The reference reports basic clicks and a keyboard
shortcut as exercised on its hardware; the remaining entries are from the
static table and are not claimed as physically verified for this build.

| Category | Examples |
|---|---|
| Mouse | Left `01 00 f0 00`, right `01 00 f1 00`, middle `01 00 f2 00`, forward `01 00 f4 00`, back `01 00 f3 00` (target capture labels; the Argus reference labels f3/f4 the other way around) |
| Keyboard | `00 <mods> <usage> 00`; mods bit 0 Ctrl, 1 Shift, 2 Alt, 3 Win |
| Editing shortcuts | Ctrl+C/V/X/A/N/O/S/P/F/Z/Y, Alt+Tab, Alt+F4, Win+D, Win+R, Win+L |
| Media / browser | Consumer usages in `03 00 <lo> <hi>` form (play/pause, stop, tracks, volume, mute, media player, mail, calculator, file manager, browser controls) |
| Scroll | `04 00 01 00` up, `04 00 02 00` down; variants 3 and 4 are labelled unconfirmed |
| Mouse control actions | DPI cycle/+/- `07 00 xx 00`; polling cycle/+/- `05 00 xx 00`; lighting-cycle `0b 00 00 00` |
| Rapid fire | `0a f0 <interval> <count>`; presets and a custom interval/count editor |
| Disabled | `00 00 00 00` |
| Unknown | `0c 00 00 00` is preserved from the former reference layer 2, never offered as a new assignment |

## 4. Linux permission and compatibility gates

The write gate opens only when all of these hold:

1. A `04d9:a09f` device is selected.
2. The current user can read/write its USB device node. The bundled udev rule
   grants this via `uaccess` and also sets mode `0666` on the matching USB and
   hidraw devices; no root GUI or group membership is needed.
3. Interface 2 is not bound to a kernel driver and has no IN endpoint.
4. Interface 2 declares a 28-byte HID report descriptor.
5. Interface 2 has an OUT endpoint at `0x03` with a max packet of at least 32
   bytes.
6. Opening and claiming interface 2 succeeds.
7. The 28-byte descriptor read from the device matches the documented
   descriptor byte-for-byte.

Failure of a check is reflected in the **Device** dialog's connection state.
The exact check names and details are returned by `--diagnostics` and the API.
A device with a matching VID/PID but a different layout is marked
`incompatible`; writes remain disabled.

The write function re-scans sysfs and re-checks the descriptor on the same
open handle immediately before sending any configuration packet. A cached UI
verification is a gate, not a substitute for this live check.

## 5. Physical verification status

### Verified on the attached mouse

- USB enumeration and identity as `04d9:a09f` / Holtek.
- Manufacturer/product strings, bcdDevice, USB version/speed, power.
- Three interfaces, endpoints, HID report lengths.
- Interface 2 has no IN endpoint and no kernel driver.
- Interface 0/1 are claimed by `usbhid`; interface 2 is free.
- Interface 0/1 HID report descriptors read from sysfs.
- The exact 28-byte interface-2 report descriptor read through USBFS; it
  matches the documented descriptor byte-for-byte.
- Interface 2 can be opened and claimed by the local user through the
  `uaccess` ACL on the device node. The write gate reached `ready`.
- The read-only 0x83/GET_REPORT read handshake was performed through the
  application's probe. It returned a live token and confirmed the target
  cipher key `FB1570`. The probe did not send the 0x03 echo or any
  configuration block.
- The GET_REPORT-only diagnostic returns zeros with the target key; it is not
  a configuration read.
- KDE/KWin OS pointer settings: a per-device `pointerAcceleration` change was
  applied, read back and restored through the live KWin D-Bus API. This is
  host-level evidence, not mouse firmware verification.

### Not verified on the attached mouse

- Any 0x03 token echo, 0x12 button-table block write, interrupt OUT
  configuration transfer, 0x08 commit or persistence.
- Any button-table write. It was deliberately not attempted: the current
  table cannot be read and therefore cannot be backed up.
- Any button effect, scroll effect, DPI/polling/lighting button action, or
  behavior after reconnect. The physical button-to-slot mapping is
  capture-derived, not established by pressing buttons in this session.
- Whether the target's factory table matches the Argus reference defaults. This is now established from capture 19: it does not, and the app uses the captured SM809 table instead.

### Not applicable / unsupported

- DPI, polling and lighting writes are implemented from captures 19–92 but
  have not been run on physical hardware. Their feature-only transaction
  (selected blocks + commit) is not present in the vendor captures; the
  vendor always writes every block. The controlled test procedure is in
  [HARDWARE_VERIFICATION.md](HARDWARE_VERIFICATION.md).
- The vendor high-range flag command (`0x07`), the vendor `0x04` command and a
  vendor `0x8b` handshake step appear only in the downloaded vendor
  application, not in any supplied capture 00–92. Captures 59–62 show
  high-DPI writes (to 24000 DPI) without them, and captures 76–92 show the
  Mouse-page settings without them. The application therefore allows the full
  100–24000 range but rejects these identifiers in its command builder. The
  exact device interpretation of the halved high-range codes still needs
  hardware testing.
- Debounce, lift-off, sleep, sensor and factory-reset **writes** are not
  implemented. No such command appears in the captures. Captures 76–92 show
  the vendor Mouse-page settings are host-level and do not change the USB
  configuration.
- Button-table read-back: not available by protocol. The read-only feature
  report diagnostic is not a table read.
- Onboard profile switching: no selector command identified; captures 63–64
  switch the vendor application's profile 1→2→3 while `0x02` remains `01`.
- The Beken `04f3:026e` SM809/SM809 Pro protocol (including its DPI, lighting
  and debounce commands) is a different chip and is not used.

The complete test procedures are in [TESTING.md](TESTING.md) and
[HARDWARE_VERIFICATION.md](HARDWARE_VERIFICATION.md). The final deliverable
must be read with the limitation above: this checkout does not contain a
claim of a physically verified configuration write.

## 6. Why the captured defaults are local-only

The application now stores the SM809 Wired factory table captured from the
official Windows driver (capture 19) as its profile template. It is not the
mouse's current table; the mouse has no configuration read-back, and capture
19 is a reset-profile write, not a read. The Argus reference defaults remain
only as a migration marker for profiles written by earlier builds. The
currently
attached product string is
“USB Gaming Mouse,” not “SM809 Wired”; the same ID is used by several OEM
mice. For that reason:

- the app does not identify the device solely by VID/PID;
- the app checks the interface and report descriptor;
- the app does not show a “current device table” that it cannot read;
- every write requires an explicit **Apply to mouse** action, and the app does
  not imply that the current table can be backed up from the mouse.
