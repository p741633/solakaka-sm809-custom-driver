# Hardware support

This is the capability and verification record for the current build. The
machine-readable matrix is `Capabilities()` in `internal/app/capabilities.go`;
it is returned by `--diagnostics` and the loopback API but is not rendered as a
separate page in the GUI. The protocol itself is in
[../usb-protocol/README.md](../usb-protocol/README.md); physical test
procedures and the inspection record are in
[verification.md](verification.md).

The machine-readable list's `gui` flag is diagnostic metadata. It is broader
than the normal interface: some entries are CLI/API diagnostics or explanatory
text only. The **GUI** column below describes actual interface exposure.

Target family: **SOLAKAKA SM809 Wired**, USB vendor `04d9`, product `a09f`,
Holtek chip family. The same USB ID is shared by several OEM mice, so the
application does not rely on the ID or the product string alone.

## 1. Supported target

The attached development device reports:

| Property | Value |
|---|---|
| VID:PID | `04d9:a09f` |
| bcdDevice | `3.01` |
| Manufacturer / product | `E-Signal` / `USB Gaming Mouse` |
| USB version / speed | 2.00 / Full Speed (12 Mbps) |
| Configuration | one, 100 mA, remote wakeup |
| Interfaces | 3 HID interfaces |

| Interface | Purpose | Report descriptor | Endpoint | Kernel driver |
|---|---|---|---|---|
| 0 | Mouse | 71 bytes | IN `0x81`, interrupt, 16 B | `usbhid` |
| 1 | Keyboard/consumer/vendor | 117 bytes | IN `0x82`, interrupt, 32 B | `usbhid` |
| 2 | Vendor configuration | 28 bytes | OUT `0x03`, interrupt, 64 B | none |

Interface 2 has no input endpoint, so Linux does not create a `hidraw` node for
it. The application claims interface 2 through USBFS and never detaches
`usbhid` from interfaces 0 and 1. The exact 28-byte configuration report
descriptor is compared byte-for-byte before a write is enabled.

The target is not identified solely by VID/PID. The compatibility gate also
requires three HID interfaces, a driverless interface 2 with no input
endpoint, a declared 28-byte report descriptor, and an OUT endpoint `0x03`
whose maximum packet is at least 32 bytes. The descriptor read from the device
must then match the expected bytes. A matching ID with a different layout is
marked incompatible.

### Known firmware variants

- **Primary target:** SOLAKAKA SM809 Wired, `04d9:a09f`, bcdDevice `03.01`,
  cipher key `FB1570`, with the three-interface layout above.
- **Argus sibling build:** the published Argus reference uses the same
  `04d9:a09f` ID with key `FB1313`. The application tries the target key first
  and can use the Argus key only when the read handshake proves that the device
  accepts it. This is an interoperability fallback, not a claim that the
  SM809 Wired profiles and defaults fit every sibling firmware.
- **Other Holtek `04d9:a09f` builds:** the ID is shared by several OEM mice.
  A different interface layout or report descriptor is rejected as
  incompatible. A different key is not assumed.
- **Beken `04f3:026e` SM809/SM809 Pro:** a different chip and protocol. It is
  not supported and its commands are not used.

No firmware revision beyond the attached `03.01` target has been physically
verified. Supporting another revision requires capture evidence and a
compatibility review; see [../development.md](../development.md).

## 2. Mouse firmware features

Legend:

- **Backend** — not a separate service; the Go packages can perform this after
  the compatibility gate opens.
- **Protocol** — command or encoding established by the official-driver
  captures and/or the Argus reference.
- **Physical verification** — an actual effect was observed on the attached
  target. A read-only transfer is not a verified configuration write.

| Feature | GUI | Backend | Protocol | Physical verification | Status and notes |
|---|---|---|---|---|---|
| Device detection | yes | yes | USB descriptors | yes (read-only) | Implemented and verified. Enumeration, interface layout, endpoints and the interface 0/1 descriptors were read. |
| Interface/descriptor compatibility gate | yes | yes | USB descriptors | yes (read-only) | Implemented and verified. The 28-byte interface-2 descriptor was read through USBFS and matched. |
| Cipher key and read handshake | write preflight; standalone probe is CLI/API | yes | yes | yes (read handshake) | Implemented. Key `FB1570` was confirmed by the read-only `0x83`/GET_REPORT probe. The live token is echoed only during a write. |
| Read-only feature diagnostic | no (CLI/API) | yes | yes | yes (read-only) | Implemented. The GET_REPORT-only reply is not configuration and does not represent a table read. |
| Physical button to slot mapping | yes | yes | capture-derived | no | Implemented for the UI and button editor. The mapping comes from per-button captures, not button presses through this application. |
| Button-table write (block 1) | yes | yes | yes | no | Implemented but not hardware verified. Sequence: `0x83` handshake, `0x03` token echo, `0x12` index 1, two 32-byte OUT transfers, `0x08` commit. Buttons 12 and 13 are locked. |
| Button-table blocks 2–4 | no | legacy block 2 only; not reachable from the app | vendor writes 1–4 | no | Partially implemented at the low level, not exposed. The vendor captures never edit these blocks, so their roles are unknown. |
| Read current button table | no | no | no | no | Not available. No read-back command is present in the evidence. |
| Verify a write by read-back | no | no | no | no | Not implemented. Every firmware write remains unverified. |
| DPI values, stages, colours and active stage | yes | yes | yes (captures 18–64) | no | Implemented but not hardware verified. Uses `0x0b`, `0x10` index 1, `0x11` and `0x08`. Supports 100–24,000 DPI in 100-DPI steps. High-value aliases are unresolved; 32,000 DPI is rejected. |
| DPI switching via button action | yes | yes | yes (captures 15/16) | no | Implemented as a button-table action (`07 00 01 00` / `07 00 02 00`); the physical effect is not verified. |
| Polling-rate value | yes | yes | yes (captures 22–25) | no | Implemented but not hardware verified. Four rates: 125, 250, 500 and 1000 Hz. |
| Lighting on/off, modes and RGB | yes | yes | yes (captures 17, 33–58, 65–75) | no | Implemented but not hardware verified. All twelve modes and their parameters are exposed; the cycle palette is preserved and not rewritten. |
| Profile switching | yes | yes (local profiles only) | software; no onboard selector | no | Local profiles are implemented. Switching them writes nothing to the mouse. No onboard profile-selector command is established. |
| Factory reset | no | no | no | no | Not implemented. Local profile reset is not a hardware factory reset. |
| Debounce / key response | explanation only | no | no firmware command identified | no | Not implemented. Captures 91–93 show the vendor Key Response as a host-level setting; no USB field for it was found. |
| Lift-off / distance | explanation only | no | no command identified | no | Not implemented. No capture changes the vendor `Distance` setting. |
| 32,000 DPI | no | no | not demonstrated | no | Rejected. No capture contains it, and the vendor encoder range used by this project is 100–24,000 DPI. |
| Hardware macros | no | no | no macro capture | no | Not implemented. No macro upload, erase or playback command is present in the captures. |

## 3. Host settings

These are **not mouse firmware**. They are applied through the desktop session
and are not stored in a mouse profile. The GUI uses the **Performance** page's
Pointer section.

| Feature | Implementation | Verification |
|---|---|---|
| Mouse move speed | KWin `org.kde.KWin.InputDevice.pointerAcceleration` through `busctl` | Live-session change, read-back and restore were recorded for `pointerAcceleration`. |
| Enhance pointer precision | KWin acceleration-profile adaptive/flat properties | Implemented with read-back; covered by fake-command tests. |
| Mouse scroll speed | KWin `scrollFactor` using Plasma's preset values | Implemented with read-back; covered by fake-command tests. |
| Natural scrolling | KWin `naturalScroll` | Implemented with read-back; covered by fake-command tests. |
| Double-click speed | Global KDE `kdeglobals [KDE] DoubleClickInterval` via `kreadconfig6`/`kwriteconfig6`, followed by the KGlobalSettings notification | Implemented with read-back; covered by fake-command tests. |
| Scroll one page | No per-device KDE/KWin equivalent identified | Not implemented. Captures 84–87 show the vendor control produces no USB configuration change. |
| Key response | No captured USB field or command | Not implemented. |
| Lift-off / distance | No identified protocol field | Not implemented. |

The host settings are available only in a compatible KDE Plasma session with
the required helpers (`busctl`, `kreadconfig6`, `kwriteconfig6`). In `--mock`
mode they are disabled so a simulated device cannot alter the real desktop.
See [../gui/README.md](../gui/README.md) for the desktop integration details.

## 4. Button-table model

The table is 16 entries of 4 bytes. The application exposes one active table
(block 1) through 16 numbered physical buttons. The former Layer 1/Layer 2
selector was removed because the official driver only changes block 1 when a
button is reassigned.

- The physical button-to-slot mapping is derived from per-button captures, not
  read from the device. The Keys page shows the physical button number and a
  red marker on the embedded mouse photograph; the table slot remains an
  internal detail. The mapping, the button-4 caveat and the locked buttons
  12/13 are documented in
  [../usb-protocol/README.md](../usb-protocol/README.md).
- The entire 64-byte active table is written. The protocol has no per-entry
  write.
- The captured factory table from capture 19 is the application-side default,
  not a read-back from the mouse. Earlier Argus-reference defaults are migrated
  locally as described in the protocol record.
- Buttons 12 (Left Click) and 13 (Right Click) are locked. Validation rejects
  any save, import, reset or write that changes them, and the GUI shows them as
  locked.
- A table must retain at least one documented click and at least one
  left/right/middle click. This rule is stricter than the reference's “any byte
  `0x01`” check.
- A table write is refused before USB traffic if the table is unsafe, the
  profile is not active, the compatibility/write gate is closed, or the device
  identity has changed.

The action catalog includes mouse buttons, keyboard shortcuts, editing and
system shortcuts, media and browser actions, scroll, DPI/polling/lighting
button actions, rapid fire and disabled. The full action list is returned by
`/api/all`. Only some entries have direct target-capture evidence; the
per-action `evidence` strings in that response record the source. The web UI
shows the labels, not the evidence strings.

## 5. Linux permissions and compatibility gates

The write gate opens only when all of these hold:

1. A `04d9:a09f` device is selected.
2. The current user can read and write its USB device node. The bundled udev
   rule grants this via `uaccess` and also sets mode `0666` on the matching USB
   and hidraw devices; no root GUI or group membership is needed.
3. Interface 2 is not bound to a kernel driver and has no input endpoint.
4. Interface 2 declares a 28-byte HID report descriptor.
5. Interface 2 has an OUT endpoint at `0x03` with a maximum packet of at least
   32 bytes.
6. Opening and claiming interface 2 succeeds.
7. The 28-byte descriptor read from the device matches the documented
   descriptor byte-for-byte.

Failure of a check is reflected in the **Device** dialog's connection state.
The exact check names and details are returned by `--diagnostics` and the API.
A device with a matching VID/PID but a different layout is marked
`incompatible`; writes remain disabled.

The write function re-scans sysfs, re-checks the selected device identity and
re-reads the descriptor on the same open handle immediately before sending
configuration packets. A cached UI verification is a gate, not a substitute
for this live check.

## 6. Physical verification status

### Verified on the attached mouse

- USB enumeration and identity as `04d9:a09f` / Holtek.
- Manufacturer/product strings, bcdDevice, USB version/speed and power.
- Three interfaces, endpoints and HID report lengths.
- Interface 2 has no input endpoint and no kernel driver.
- Interfaces 0 and 1 are claimed by `usbhid`; interface 2 is free.
- Interface 0/1 HID report descriptors read from sysfs.
- The exact 28-byte interface-2 report descriptor read through USBFS; it
  matches the documented descriptor.
- Interface 2 can be opened and claimed by the local user through the
  `uaccess` ACL on the device node. The write gate reached `ready`.
- The read-only `0x83`/GET_REPORT read handshake was performed. It returned a
  live token and confirmed cipher key `FB1570`. The probe did not send the
  `0x03` echo or any configuration block.
- The GET_REPORT-only diagnostic returns zeros with the target key; it is not a
  configuration read.
- A KWin per-device `pointerAcceleration` change was applied, read back and
  restored through the live API. This is host-level evidence, not mouse
  firmware verification.

### Not verified on the attached mouse

- Any `0x03` token echo, `0x12` button-table block, interrupt-OUT
  configuration transfer or `0x08` commit.
- Any button-table write or button effect. The current table cannot be read and
  therefore cannot be backed up.
- Any DPI, polling-rate or lighting write, or their persistence after
  reconnect.
- Whether the target's factory table matches the captured SM809 table. The
  captured table is the application default, not a read-back.
- The physical button-to-slot mapping by pressing each button. It is
  capture-derived.

### Not applicable or not implemented

- The Beken `04f3:026e` SM809/SM809 Pro protocol is a different chip and is
  not used.
- DPI, polling and lighting writes are implemented from the captures but use a
  reduced feature-only transaction that the vendor captures never send. The
  controlled test procedure is in [verification.md](verification.md).
- The vendor high-range flag (`0x07`), vendor `0x04` and vendor `0x8b` appear
  only in the downloaded vendor application, not in any supplied capture. They
  are rejected by the protocol command allow-list.
- Debounce, lift-off, sleep, sensor and factory-reset writes are not
  implemented. No such firmware command is present in the captures. Captures
  76–93 show the vendor Mouse-page settings are host-level.
- Button-table read-back is not available by protocol. The read-only feature
  report diagnostic is not a table read.
- Onboard profile switching has no demonstrated selector command; captures
  63–64 switch the vendor application's profile 1→2→3 while `0x02` stays `01`.
- Key response and lift-off/distance have no established USB field. 32,000 DPI
  is not demonstrated.

The complete test procedures are in [verification.md](verification.md). The
automated test inventory is in
[../reference/testing.md](../reference/testing.md). This checkout contains no
claim of a physically verified configuration write.

## 7. Why the captured defaults are local-only

The application stores the SM809 Wired factory table captured from the
official Windows driver (capture 19) as its profile template. It is not the
mouse's current table. The mouse has no configuration read-back command in the
available evidence, and capture 19 is a reset-profile write, not a read. The
Argus reference defaults remain only as a migration marker for profiles
written by earlier builds.

The attached product string is “USB Gaming Mouse”, not “SM809 Wired”; the same
ID is used by several OEM mice. For that reason:

- the app does not identify the device solely by VID/PID;
- the app checks the interface and report descriptor;
- the app does not show a “current device table” that it cannot read;
- every write requires an explicit **Apply to mouse** action, and the app does
  not imply that the current table can be backed up from the mouse.

## 8. Maintaining this record

When a feature is implemented, verified, rejected or newly documented:

1. update the matching row here and in `internal/app/capabilities.go`;
2. update the protocol record if the wire behaviour changed;
3. add or update the test or verification record that supports it; and
4. keep the status vocabulary consistent:

   - **Implemented and hardware verified** — the effect was observed on the
     physical target;
   - **Implemented but not hardware verified** — code and tests exist, but no
     physical effect was observed;
   - **Partially implemented / low-level only** — reachable only from internal
     code, not a user flow;
   - **Not implemented** — no code or protocol path;
   - **Unknown / requires investigation** — no reliable evidence;
   - **Unsupported** — evidence shows the hardware does not provide it.

A successful USB transfer, a mock run or a unit test is not physical
verification.
