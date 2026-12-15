# Hardware support matrix

Target family: **SOLAKAKA SM809 Wired**, USB vendor `04d9`, product `a09f`,
chip family Holtek. The same USB ID is shared by several OEM mice, so the
application does not rely on the ID or the product string alone.

This file is the source of truth for what the UI may offer. The same matrix is
rendered in the app on the **Device** page, the informational DPI and Lighting
pages, the **Macros** page (Software Macro, host-side) and the Performance
page's firmware-limitation section. The Performance page's KDE/KWin controls
are OS settings and are listed separately in the matrix below.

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
| Firmware cipher key / read handshake | yes | yes | yes | **yes** (read handshake) | Target key `FB1570` recovered from the official captures; read-only 0x83/GET_REPORT probe performed on 2026-12-15, state `key-confirmed`. The live token is used, not the captured token. |
| Physical button → slot mapping | yes | yes | yes | no (capture-derived) | Per-button captures establish the mapping; buttons 4/9 rely on labels plus the untouched layer-3 table. |
| Button table write, block 1 (“Layer 1”) | yes | yes | yes | no | 0x83/GET_REPORT, 0x03 echo, 0x12 index 1, two 32-byte interrupt OUT transfers, 0x08 commit. Not written to the physical mouse in this session. |
| Button table write, block 2 (“Layer 2”) | yes | yes | yes (reference) | no | Same sequence with 0x12 index 2. The target captures write indices 1–4 but only edit index 1; the role of blocks 2–4 is not fully established. |
| Read current button table | yes (explanation) | no | no | no | No read-back command exists. The 0x83 handshake returns a token, not the table. |
| Feature-report diagnostic (GET_REPORT) | yes | yes | yes | **yes** (read transfer only) | The GET_REPORT-only reply is zeros with the target key; the 0x83/GET_REPORT handshake returns the token. Neither is configuration. |
| Verify write by read-back | no | no | no | no | Every write result is labelled “USB transfer completed — not verified”. |
| DPI values / stages / colours / active stage | yes (evidence page) | no | partial capture evidence | no | Captures show 0x11 (eight one-byte values) and 0x10 (two 8×RGB tables). Capture 18 changed 0x11 byte 1 `0x26`→`0x27` and index `03`→`08`. Encoding/transaction incomplete; no write implemented. |
| DPI switching via firmware button action | yes | yes | yes (captured codes) | no (not exercised) | `07 00 01 00` DPI+ and `07 00 02 00` DPI− observed in captures 15/16. |
| Lighting On/Off, RGB, effects | yes (evidence page) | no | partial capture evidence | no | 0x0d three-byte payload changes with lighting mode (00/01/02/04); 0x10 colour tables exist. Brightness/speed/colour/zone semantics and transaction are incomplete; no write implemented. |
| Polling-rate value | yes (evidence page) | no | partial capture evidence | no | Capture 02 correlates 0x01 argument `02` with 1000→500 Hz; other rates and the write transaction are unknown. Polling cycle/+/- exist as button actions. |
| Debounce / key response | yes (explanation) | no | none | no | No debounce command is identified. Per-button rapid fire is not a global debounce setting. |
| Hardware macros | yes (explanation) | no | none | no | No macro storage/upload/playback command in the captures. |
| Software Macros (Host-side) | yes | yes | n/a (host) | n/a (host-side) | Implemented in the application: profile storage, editing, recording through evdev, playback through Linux uinput. **Not sent to the mouse.** Playback was not verified by observing injected input in a focused application; uinput device creation was verified. Recording was not physically verified because `/dev/input/event*` was permission-denied in the development session (the app reported the exact error). |
| Mouse speed (OS pointer acceleration) | yes | yes | n/a (OS) | no (not firmware) | KDE/KWin `pointerAcceleration` per-device property via D-Bus. |
| Scroll speed (OS) | yes | yes | n/a (OS) | no (not firmware) | KDE/KWin `scrollFactor` per-device property using Plasma's presets. |
| Double-click speed (OS) | yes | yes | n/a (OS) | no (not firmware) | Global KDE `DoubleClickInterval` in `kdeglobals`; 100–2000 ms. |
| Profile switching | yes | yes (software profiles) | no | no | Software profiles are local and write nothing to the mouse. |
| Factory reset | no | no | no | no | No firmware reset command is identified. Local profile reset is not a factory reset. |

The in-app matrix contains the full list with the requested statuses. Product
advertising for DPI, RGB lighting or macros on a related OEM mouse is not
evidence for a command on this firmware.

## 3. Button-table model

The table is 16 entries of 4 bytes. The app exposes each entry as a numbered
slot, separately for layer 1 and layer 2.

- The physical button-to-slot mapping is derived from the official-driver
  captures (2026-12-15), not read from the device. The UI shows the physical
  button number and the protocol slot. The capture evidence and the
  confidence caveat for buttons 4/9 are in
  [PROTOCOL_CAPTURES.md](PROTOCOL_CAPTURES.md) §5.3.
- The entire 64-byte layer is written. The protocol has no per-entry write.
- The reference's two default layers are local starting points; they are not
  read from the mouse.
- A table must retain at least one documented click and at least one
  left/right/middle click. This port's rule is stricter than the reference's
  “any byte 0x01” check, so a user cannot leave a layer with no primary click.
- A layer write is refused before USB traffic if the table is unsafe, the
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
| Unknown | `0c 00 00 00` is preserved from the reference layer 2, never offered as a new assignment |

## 4. Linux permission and compatibility gates

The write gate opens only when all of these hold:

1. A `04d9:a09f` device is selected.
2. The current user can read/write its USB device node. The bundled udev rule
   grants this via `uaccess`; no root GUI is needed.
3. Interface 2 is not bound to a kernel driver and has no IN endpoint.
4. Interface 2 declares a 28-byte HID report descriptor.
5. Interface 2 has an OUT endpoint at `0x03` with a max packet of at least 32
   bytes.
6. Opening and claiming interface 2 succeeds.
7. The 28-byte descriptor read from the device matches the documented
   descriptor byte-for-byte.

Failure of a check is shown on the **Device** page with the exact reason. A
device with a matching VID/PID but a different layout is marked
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
- Linux uinput device creation and destruction for the software-macro engine
  was exercised on the development machine with the opt-in
  `SM809_TEST_UINPUT=1` test. No macro event was injected into the desktop by
  that test.

### Not verified on the attached mouse

- Any 0x03 token echo, 0x12 button-table block write, interrupt OUT
  configuration transfer, 0x08 commit or persistence.
- Any button-table write. It was deliberately not attempted: the current
  table cannot be read and therefore cannot be backed up.
- Any button effect, scroll effect, DPI/polling/lighting button action, or
  behavior after reconnect. The physical button-to-slot mapping is
  capture-derived, not established by pressing buttons in this session.
- Whether the target's factory table matches the Argus reference defaults.
- Software-macro playback into a focused application (the engine and uinput
  device setup are implemented and tested, but observed injection into a
  target window was not performed).

### Not applicable / unsupported

- Host-side DPI, polling, lighting, debounce and factory-reset **writes** are
  not implemented. The captures provide partial command evidence (see
  [PROTOCOL_CAPTURES.md](PROTOCOL_CAPTURES.md)), but not enough to address
  each setting safely without overwriting unknown configuration. This is not
  the same as proving the hardware cannot support them.
- Onboard hardware macros are not implemented. Software macros are implemented
  as a separate host-side feature and are never written to the mouse.
- Button-table read-back: not available by protocol. The read-only feature
  report diagnostic is not a table read.
- Onboard profile switching: no selector command identified.
- The Beken `04f3:026e` SM809/SM809 Pro protocol (including its DPI, lighting,
  macro and debounce commands) is a different chip and is not used.

The complete test procedure is in [TESTING.md](TESTING.md). The final
deliverable must be read with the limitation above: this checkout does not
contain a claim of a physically verified configuration write.

## 6. Why the reference defaults are local-only

The Argus reference's button table defaults were captured from the official
Windows program. This application stores them as profile templates. They are
not the mouse's current table, and the SM809 Wired captures show that the
target's four table blocks differ from the Argus defaults. The currently
attached product string is
“USB Gaming Mouse,” not “SM809 Wired”; the same ID is used by several OEM
mice. For that reason:

- the app does not identify the device solely by VID/PID;
- the app checks the interface and report descriptor;
- the app does not show a “current device table” that it cannot read;
- the app warns before the first write that the current table cannot be backed
  up from the mouse.
