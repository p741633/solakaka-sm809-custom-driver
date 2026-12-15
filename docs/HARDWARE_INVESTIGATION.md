# Physical hardware investigation — 2026-12-15

This is the inspection record for the attached `04d9:a09f` device. It was
produced as a normal desktop user (uid 1000) with the udev `uaccess` ACL. No
root was used, no USB interfaces were detached and no configuration packet
was written.

This is a dated, read-only record from 2026-12-15. The later capture analysis
of files 19–92 supplied the protocol evidence for DPI, polling rate and
lighting (see [usb-protocol.md](usb-protocol.md)); the physical write
verification status remains as recorded below and in
[HARDWARE_SUPPORT.md](HARDWARE_SUPPORT.md).

## 1. Device identification

| Item | Value |
|---|---|
| USB VID:PID | `04d9:a09f` |
| Kernel sysfs path | `/sys/bus/usb/devices/2-2` (re-enumerated during the 2026-12-15 session; an earlier attach was `2-3.1`) |
| USB bus/device | bus 2, device 13 (`/dev/bus/usb/002/013`) |
| Manufacturer string | `E-Signal` |
| Product string | `USB Gaming Mouse` |
| Serial string | none |
| bcdDevice | `3.01` |
| USB version / speed | 2.00 / Full Speed (12 Mbps) |
| Configuration | one, 100 mA, remote wakeup |
| Interfaces | 3 |

The kernel's `usb.ids` name for this ID is “E-Signal LUOM G10 Mechanical
Gaming Mouse”. The device's own iProduct string is generic. Neither the USB
ID nor the strings prove a specific retail model or firmware feature set.

## 2. Interface and endpoint map

| Interface | Class / subclass / protocol | HID report length | Endpoint | Type | Max packet | Interval | Kernel driver |
|---|---|---|---|---|---|---|---|
| 0 | HID / 1 (boot) / 2 (mouse) | 71 bytes | `0x81` IN | interrupt | 16 | 1 | `usbhid` |
| 1 | HID / 0 / 0 | 117 bytes | `0x82` IN | interrupt | 32 | 2 | `usbhid` |
| 2 | HID / 0 / 0 (vendor usage page) | 28 bytes | `0x03` OUT | interrupt | 64 | 4 | none |

Interface 2 has no IN endpoint. Linux therefore does not create a
`/dev/hidraw` node for it, and the application must use USBFS directly.
Interfaces 0 and 1 remain owned by `usbhid`; no driver was detached.

The 64-byte maximum packet on the OUT endpoint is larger than the 32-byte
report declared by the report descriptor. The reference writes the 64-byte
button table as two 32-byte interrupt OUT transfers.

## 3. HID report descriptor analysis

The kernel caches the descriptors for interfaces 0 and 1 because they have
HID drivers. The actual bytes read from sysfs are:

```text
Interface 0 (71 bytes)
05 01 09 02 a1 01 09 01 a1 00 05 09 15 00 25 01 19 01 29 05
75 01 95 05 81 02 95 03 81 01 05 01 16 01 80 26 ff 7f 09 30
09 31 75 10 95 02 81 06 15 81 25 7f 09 38 75 08 95 01 81 06
05 0c 0a 38 02 95 01 81 06 c0 c0

Interface 1 (117 bytes)
05 01 09 06 a1 01 85 01 05 07 19 e0 29 e7 15 00 25 01 75 01
95 08 81 02 19 00 2a ff 00 15 00 26 ff 00 75 08 95 0e 81 00
c0 05 01 09 80 a1 01 85 02 19 81 29 83 15 00 25 01 75 01 95
03 81 02 95 05 81 01 c0 05 0c 09 01 a1 01 85 03 19 00 2a ff
02 15 00 26 ff 02 75 10 95 01 81 00 c0 06 01 ff 0a 01 ff a1
01 85 06 15 00 26 ff 00 09 2f 75 08 95 03 81 00 c0
```

Interface 0 is a normal boot-compatible mouse report with five buttons,
relative X/Y, wheel and AC Pan. Interface 1 exposes a keyboard report
(report ID 1, 8 modifier bits + 14 key bytes), three buttons (report ID 2), a
16-bit consumer usage (report ID 3) and a 3-byte vendor-defined input
(report ID 6). The presence of a keyboard interface matches the firmware's
key-combination button actions. It does not establish macro support.

Interface 2 has no kernel HID device, so its descriptor cannot be read from
sysfs. It was read through a USBFS `GET_DESCRIPTOR(Report)` control transfer
and matches the documented descriptor exactly:

```text
06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08 95 20 09 21 91 02
09 22 95 08 b1 02 c0
```

It declares a 32-byte output report and an 8-byte feature report, no report
IDs. The same bytes are returned by the application's compatibility gate and
stored in the diagnostics report under
`device.compatibility.reportDescriptorHex`.

## 4. Actual read-only communication

Two read-only diagnostics exist. Neither is a configuration read-back.

### 4.1 Legacy GET_REPORT-only diagnostic

After the compatibility gate reached `verified`, the application opened
interface 2 and sent one HID `GET_REPORT`:

```text
Control-IN: bmRequestType=0xA1 bRequest=0x01
            wValue=0x0300 (feature report 0)
            wIndex=2 (interface 2)
            wLength=8
```

This was repeated three times. Each reply was:

| Field | Value |
|---|---|
| Wire bytes | `27 28 f5 ff f0 0d 66 76` |
| Decrypted with the target key `FB1570` | `00 00 00 00 00 00 00 00` |
| Length | 8 |
| Protocol checksum | invalid |

The same request through the live application API returned the same bytes.
The earlier `06 06 00 03 ...` decoding used the Argus key `FB1313`, which is
not the target key. Without the 0x83 read request the reply is all zeros and
is not configuration.

### 4.2 Observed 0x83/GET_REPORT read handshake

On 2026-12-15 the application ran the observed read handshake on the attached
device:

```text
SET_REPORT  0x83 00 00 00 00 00 00 (encrypted with FB1570)
GET_REPORT  0xA1/0x01, wValue 0x0300, wIndex 2, wLength 8
```

Result:

| Field | Value |
|---|---|
| Wire bytes | `27 28 f5 ff 04 fa f6 ee` |
| Decrypted with `FB1570` | `83 02 0f f2 00 00 00 00` |
| Length | 8 |
| Protocol checksum | invalid (expected for this reply) |
| State | `key-confirmed` |
| Cipher key | `FB1570` |
| Token (would be echoed by the driver with 0x03) | `02 0f f2 00 00 00` |

The official-driver capture `01-dpi-change-2500-to-2400.pcapng` frames 37–41
shows the same request and a token `02 0f f2 40 00 00` (plaintext
`83 02 0f f2 40 00 00 00`). The live token differs in one byte. That is
consistent with the token being live device state rather than a constant.
The application must therefore always echo the token it just read; it does not
hardcode the captured token.

A later read-only run of the same probe (same day, device now at bus 5/device
6, sysfs `5-4`) returned wire `25 28 f5 ff 04 fa f6 ee`, plaintext
`83 02 0f f2 40 00 00 00`, and token `02 0f f2 40 00 00`. Key `FB1570` was
confirmed again, and the token now matched the capture. The change between
the two runs is direct evidence that the six-byte token is live device state.

This probe did **not** send the 0x03 token echo, any 0x12 block or the 0x08
commit. No configuration was written. Logs from the run:

```text
[USB] report descriptor interface=2 request=GET_DESCRIPTOR length=28 result=ok
[USB] SET_REPORT feature=button-table command=0x83 interface=2 reportId=0 payloadLength=8 result=ok
[USB] GET_REPORT feature=configuration interface=2 reportId=0 payloadLength=8 result=ok
[USB] handshake interface=2 result=key-confirmed cipherKey=FB1570 tokenLength=6
```

### 4.3 Earlier screenshot

![Read-only feature probe response](screenshots/feature-probe.png)

*Headless-browser render of the earlier UI's Device page during the audit. It
shows the legacy GET_REPORT-only diagnostic, not the 0x83 handshake. This
screenshot predates the current Profiles/Keys/Performance/Lighting UI.*

## 5. What was not sent

The read-only handshake probe sent `SET_REPORT 0x83` and `GET_REPORT`. It did
not send the 0x03 token echo, any `0x12` block or the `0x08` commit. No
interrupt OUT transfer and no DPI, lighting, polling, performance or macro
data was sent to the mouse during this session's hardware validation. A
button-table write command is implemented, but no write was triggered.

The earlier GET_REPORT-only audit sent no `SET_REPORT` at all. Its result is
recorded in §4.1. The mouse's configuration is unchanged by the validation.

## 6. DPI, lighting and polling evidence from the captures

The before/after comparison requested earlier is now available as the USBPcap
files in `./usbpcap/`. The full analysis, with file names, frame numbers and
confidence levels, is in [PROTOCOL_CAPTURES.md](PROTOCOL_CAPTURES.md). In
summary:

- Every action capture writes the complete configuration with the same
  command order; the only changes between captures are in the setting being
  exercised. This gives a clean byte-level differential.
- The per-button captures establish the physical button→slot mapping and many
  button function encodings. They also show that the target uses
  `01 00 f4` for forward and `01 00 f3` for back, the reverse of the Argus
  labels.
- Capture 18 (DPI 3200→3300) changed one byte of the 0x11 block (`0x26`→
  `0x27`) and the 0x11 header argument (`03`→`08`). Captures 19–58 and the
  vendor encoder later established the full DPI table, stage count, active
  stage, stage colours and transaction; captures 59–62 added the high-DPI
  values 24000/16000/12000 and showed they use no extra command; see
  [usb-protocol.md](usb-protocol.md).
- Captures 03 and 17 showed the 0x0d lighting payload changing with the mode
  label. Captures 33–58 later established all twelve modes and their
  parameters, the fixed RGB command and the colour blocks; captures 65–75
  established that YO-YO and Marbles use the speed/pulsation field; see
  [usb-protocol.md](usb-protocol.md).
- Capture 02 correlated the 0x01 argument with 1000/500 Hz. Captures 22–25
  later established all four rates (125/250/500/1000 Hz).
- No capture contains macro upload or playback traffic. The observed
  official-driver macro feature therefore has no host implementation or UI.

These captures are protocol evidence, not physical verification of the
application's write path. The 0x83/GET_REPORT handshake was physically
performed and confirmed the cipher key; no configuration write was performed.
The DPI, polling-rate and lighting editors were added later from captures
19–92; they are still not physical-write verified. Captures 76–92 show the
vendor Mouse-page performance controls do not alter the USB configuration,
so their equivalents remain host-level KDE settings.

## 7. OS-level interop checked in the same session

KDE/KWin exposed the target as pointer event `event10` with vendor `1241`
(`0x04d9`) and product `41119` (`0xa09f`). A
`pointerAcceleration` change was applied through
`org.kde.KWin.InputDevice`, read back as the new value, and restored to 0.
The KWin property API is the same one Plasma's Mouse KCM uses. This is a
host pointer setting; it says nothing about mouse firmware DPI.

## 8. Safety record

- Normal user, no root, no interface/driver detach.
- Interface 2 claimed only for the descriptor, GET_REPORT and the read-only
  0x83 handshake request; released afterwards.
- Interfaces 0 and 1 left with `usbhid`; normal mouse movement and clicking
  were not interrupted.
- The only SET_REPORT sent was the observed 0x83 read request. No 0x03 echo,
  0x12 block, 0x08 commit or interrupt OUT configuration transfer was sent.
- No firmware flashing, no factory reset, no guessed memory writes.
- No unrelated USB devices included in the report.

The configuration-write protocol for DPI, lighting and polling rate was later
recovered from captures 19–92; the evidence and remaining questions are in
[usb-protocol.md](usb-protocol.md). Physical write verification is still
outstanding, and debounce/lift-off remain unidentified. See
[HARDWARE_VERIFICATION.md](HARDWARE_VERIFICATION.md).
