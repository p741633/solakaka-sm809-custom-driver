# SM809 Wired — USBPcap evidence and protocol findings

> Captures 00–18 are analysed here. Captures 19–92 (DPI, polling rate,
> lighting, profile operations and the Mouse-page performance controls) are
> analysed in [`usb-protocol.md`](usb-protocol.md). The complete file
> inventory, including duplicate and missing numbers, is in
> [`CAPTURE_INVENTORY.md`](CAPTURE_INVENTORY.md).

This document is the primary evidence record for the SOLAKAKA SM809 Wired
target (`04d9:a09f`, bcdDevice `03.01`, manufacturer `E-Signal`, product
`USB Gaming Mouse`). It records what the official Windows driver actually sent
in the attached captures, with file names and frame numbers, and separates
facts from hypotheses. It does not use the Beken `04f3:026e` protocol.

Captures were analysed on 2026-12-15 with TShark 5.0.0. All action captures
were filtered to USB device address 11 (bus 2), which is the `04d9:a09f`
device. The feature-report packets were decrypted with the cipher described in
`docs/PROTOCOL_HOLTEK.md`. Every 8-byte `SET_REPORT` packet in the 18 action
captures decrypts with a valid protocol checksum using the six-byte key
`FB1570` (see §3).

To reproduce a packet view, use a display filter on `usb.device_address==11`.
For control transfers the setup fields are `usbhid.setup.bRequest`,
`usbhid.setup.wValue`, `usbhid.setup.wIndex` and `usbhid.setup.wLength`; the
8-byte feature payload is `usbhid.data`. For the interrupt OUT transfers the
32-byte payload is available in the URB's `usb.capdata`/`usbhid.data` field.
The OUT data is unencrypted. The 0x83 response is a GET_REPORT completion
frame; its 8 bytes are in `usb.capdata`. Example:

```bash
tshark -r usbpcap/01-dpi-change-2500-to-2400.pcapng \
  -Y 'usb.device_address==11' -T fields \
  -e frame.number -e usb.endpoint_address -e usb.transfer_type \
  -e usbhid.setup.bRequest -e usbhid.setup.wValue -e usbhid.setup.wIndex \
  -e usbhid.setup.wLength -e usbhid.data -e usb.capdata
```

## 1. Capture inventory

| File | Action recorded | Target frames | Result |
|---|---|---|---|
| `00-initial-config.pcapng` | Initial enumeration / descriptor capture | 13–18 (address 11) | Device and configuration descriptors only. No feature reports, no output blocks. The file also contains enumeration of other devices at addresses 5, 7, 6, 4 and 1. |
| `01-dpi-change-2500-to-2400.pcapng` | DPI value 2500 → 2400 | 37–90 | Complete configuration write. The written blocks do not show a DPI value change relative to capture 02; only the 0x01 argument differs later. |
| `02-polling-rate-change-1000-to-500.pcapng` | Polling rate 1000 → 500 Hz | 37–90 | Complete configuration write. The 0x01 argument is `02` (capture 01 has `01`). |
| `03-lighting-change-off-to-standard.pcapng` | Lighting off → standard | 45–98 | Complete configuration write. The 0x0d payload becomes `01 ff 02`. Frames 37–44 are unrelated traffic to another device (address 7). |
| `04-button4-change-forward-to-copy.pcapng` | Button 4: forward → copy | 37–90 | Block 1 (0x12 index 1) slot 9 is `00 01 06` (Ctrl+C, copy). The only table difference from capture 03 is slot 12 changing paste → `01 00 f3`. See §5.4 for the caveat. |
| `05-button9-change-backward-to-paste.pcapng` | Button 9: backward → paste | 37–90 | Block 1 slot 12 changes `01 00 f3` → `00 01 19` (Ctrl+V, paste). |
| `06-button1-change-showdesktop-to-selectall.pcapng` | Button 1: show desktop → select all | 37–90 | Block 1 slot 6 changes `00 08 07 00` → `00 01 04 00`. |
| `07-button2-change-2-to-browserhome.pcapng` | Button 2: `2` → browser home | 37–90 | Block 1 slot 7 changes `00 00 1f 00` → `03 00 23 02`. |
| `08-button3-change-3-to-browserfavorite.pcapng` | Button 3: `3` → browser favourites | 37–90 | Block 1 slot 8 changes `00 00 20 00` → `03 00 2a 02`. |
| `09-button5-change-5-to-browserforward.pcapng` | Button 5: `5` → browser forward | 37–90 | Block 1 slot 10 changes `00 00 22 00` → `03 00 25 02`. |
| `10-button6-change-6-to-browserbackward.pcapng` | Button 6: `6` → browser back | 37–90 | Block 1 slot 11 changes `00 00 23 00` → `03 00 24 02`. |
| `11-button7-change-7-to-browserstop.pcapng` | Button 7: `7` → browser stop | 37–90 | Block 1 slot 13 changes `00 00 24 00` → `03 00 26 02`. |
| `12-button8-change-8-to-browserrefresh.pcapng` | Button 8: `8` → browser refresh | 37–90 | Chronologically before the button-10 capture. Block 1 slot 14 changes `00 00 25 00` → `03 00 27 02`. |
| `12-button10-change-fireclick-to-browsersearch.pcapng` | Button 10: rapid fire → browser search | 37–90 | Block 1 slot 15 changes `0a f0 02 00` → `03 00 21 02`. |
| `13-button11-change-mycomputer-to-email.pcapng` | Button 11: My Computer → e-mail | 37–90 | Block 1 slot 16 changes `03 00 94 01` → `03 00 8a 01`. |
| `14-button14-change-middlemouse-to-mute.pcapng` | Button 14: middle click → mute | 37–90 | Block 1 slot 3 changes `01 00 f2 00` → `03 00 e2 00`. |
| `15-button15-change-dpiplus-to-dpiminus.pcapng` | Button 15: DPI+ → DPI− | 37–90 | Block 1 slot 4 changes `07 00 01 00` → `07 00 02 00`. |
| `16-button16-change-dpiminus-to-dpiplus.pcapng` | Button 16: DPI− → DPI+ | 37–90 | Block 1 slot 5 changes `07 00 02 00` → `07 00 01 00`. |
| `17-lighting-change-wave-to-breath.pcapng` | Lighting wave → breath | 37–90 | Only the 0x0d payload changes, `04 03 ff` → `02 03 02`. No table changes. |
| `18-dpi-change-3200-to-3300.pcapng` | DPI 3200 → 3300 | 37–90 | The 0x11 block changes byte 1 from `0x26` to `0x27`; the 0x11 header index argument changes `03` → `08`. No table changes. |

The chronological order of the action captures is 01, 02, 03, 04, 05, 06,
07, 08, 09, 10, 11, 12-button8, 12-button10, 13, 14, 15, 16, 17, 18. (The two
files named `12-…` were captured at different times; their absolute frame
timestamps confirm this order.)

## 2. Device, interface and endpoints

The configuration descriptor response in `00-initial-config.pcapng` frame 16
shows:

- three HID interfaces;
- interface 2 has one endpoint, `0x03` OUT, interrupt, `wMaxPacketSize` 64,
  `bInterval` 4;
- interface 2's HID descriptor declares a 28-byte report descriptor;
- interfaces 0 and 1 have interrupt IN endpoints (`0x81` 16-byte, `0x82`
  32-byte).

Interface 2 has no IN endpoint and no kernel HID driver. The configuration
channel is:

- 8-byte feature report via control transfer (report 0, `wValue 0x0300`,
  `wIndex 2`);
- 32-byte output reports sent to interrupt OUT endpoint `0x03` even though the
  endpoint maximum packet size is 64. The vendor driver always writes 32 bytes
  per OUT URB.

The report descriptor content was read through USBFS by this application and
matches the 28-byte descriptor in `docs/PROTOCOL_HOLTEK.md`.

## 3. Cipher key recovered from the official driver

The Argus reference published key `FB1313` for a different `04d9:a09f`
firmware. The SM809 Wired captures use a different six-byte key:

```text
plaintext  -> wire (target key FB1570)
83 00 00 00 00 00 00 7c -> 27 27 d5 ff f4 f5 66 76   (capture 01, frame 37)
03 02 0f f2 40 00 00 b9 -> 25 2d bd ff 00 fa f6 ee   (capture 01, frame 41)
12 01 40 00 00 00 00 ac -> 27 2d 55 ff e8 7d 68 76   (capture 01, frame 65)
08 aa cc ee 00 00 00 93 -> 27 2c 6d 02 40 52 dc d6   (capture 01, frame 89)
```

The rest of the cipher (permutation, fixed add vector, checksum) is the same
as documented for the Argus reference. Using `FB1313` produces the Argus
wire vectors but not the target packets. Every one of the 15 feature-report
`SET_REPORT` packets in each action capture decrypts to a valid checksum with
`FB1570`; this is a strong cross-check, not a single-packet guess.

## 4. Standard configuration transaction

Every action capture, in every file from 01 to 18, writes the *entire*
known configuration with the same command order. The action captures contain
no read of the configuration. The sequence (frame numbers are the common
case; capture 03 is offset by eight frames because of unrelated traffic) is:

| Step | Frames (capture 01) | Transfer | Decrypted meaning |
|---|---|---|---|
| 1 | 37 | SET_REPORT, 8 bytes | `83 00 00 00 00 00 00 7c` — 0x83 read request |
| 2 | 39–40 | GET_REPORT request/response | response wire `25 28 f5 ff 04 fa f6 ee`, plaintext `83 02 0f f2 40 00 00 00` (checksum invalid, last byte 0) |
| 3 | 41 | SET_REPORT, 8 bytes | `03 02 0f f2 40 00 00 b9` — echo of the six token bytes |
| 4 | 43 | SET_REPORT | `02 01 00 00 00 00 00` |
| 5 | 45 | SET_REPORT | `01 01 00 00 00 00 00` (capture 02: `01 02 …`) |
| 6 | 47 | SET_REPORT | `0b 02 00 00 00 00 00` |
| 7 | 49 | SET_REPORT | `0c ff 00 00 00 00 00` |
| 8 | 51 | SET_REPORT | `0d <3 bytes>` — lighting-related payload |
| 9 | 53 → 55 | SET_REPORT + one 32-byte OUT | `10 00 18 …` then 24 meaningful bytes + 8 zero bytes |
| 10 | 57 → 59 | SET_REPORT + one 32-byte OUT | `10 01 18 …` then 24 meaningful bytes + 8 zero bytes |
| 11 | 61 → 63 | SET_REPORT + one 32-byte OUT | `11 03 08 …` then 8 meaningful bytes + 24 zero bytes |
| 12 | 65 → 67–69 | SET_REPORT + two 32-byte OUTs | `12 01 40 …` then 64-byte table (index 1) |
| 13 | 71 → 73–75 | same | table index 2 |
| 14 | 77 → 79–81 | same | table index 3 |
| 15 | 83 → 85–87 | same | table index 4 |
| 16 | 89 | SET_REPORT | `08 aa cc ee 00 00 00 93` — commit |

Other observations:

- The 0x83 response has an invalid checksum (`0x00` last byte) and must not be
  tested with the normal checksum rule. The 0x83 request, the 0x03 echo and
  the configuration packets all have valid checksums.
- A read-only probe of the attached device on 2026-12-15 returned the same
  request shape but token `02 0f f2 00 00 00` (wire `27 28 f5 ff 04 fa f6 ee`)
  instead of the capture's `02 0f f2 40 00 00`. The token is live device state;
  the application must echo the token it just read and must not hardcode the
  captured value. The key `FB1570` was confirmed by that probe.
- The driver writes all four 64-byte `0x12` blocks and both 24-byte `0x10`
  blocks on every action, even when only one setting changed. This is why the
  action captures can be compared byte-for-byte.
- OUT transfers occur one URB at a time; the transfer pair shows the data
  frame followed by a completion frame. The `usb.capdata`/`usbhid.data` length
  of each OUT URB is 32 bytes.
- Transfers are paced by roughly 30 ms. The commit follows the last block.
- There is no command in any capture that returns a configuration block, a
  button table, DPI value, lighting value or polling value. The only
  "read" is the 0x83/GET_REPORT handshake, which returns a six-byte token.
- `00-initial-config.pcapng` contains only enumeration/descriptor traffic. It
  does not contain the startup handshake or a configuration read.

## 5. Byte-level differentials by feature

The following are facts directly visible in the captures. "Block 1" means
`0x12` index 1 (the 64-byte table whose bytes 0–63 are written by the two
32-byte OUT transfers). The byte offsets in this section are zero-based.

### 5.1 Cipher key and handshake (confirmed)

- Capture 01 frames 37–41 show the 0x83 read request, GET_REPORT token and
  0x03 echo. All 18 action captures repeat this handshake.
- The token differs between firmware builds (`02 0f f2 40 00 00` here;
  `00 0f f2 08 00 00` in the Argus reference). The application must not assume
  the token or the key from the reference.

### 5.2 Button table location (confirmed)

- Capture 01 frames 65–87 write four 64-byte blocks with `0x12` index 1–4.
- Per-button captures 06–16 change only bytes in block 1. Blocks 2, 3 and 4
  remain byte-identical across all button edits.
- Capture 03 (lighting) and capture 17 also leave the tables unchanged.
- The edited table is block 1. The other three blocks are written by the
  vendor driver but were never edited in these captures, so their role is not
  established (see §6).

### 5.3 Physical button → block-1 slot mapping

The mapping is derived from the captured per-button changes. Slot numbers are
1-based as counted by the 64-byte table (slot = byteOffset/4 + 1).

| Physical button | Block-1 slot | Capture | Change observed |
|---|---:|---|---|
| 12 | 1 | (not edited in captures) | left click, present in the untouched block-3 table |
| 13 | 2 | (not edited) | right click, present in block 3 |
| 14 | 3 | 14 | middle click → mute |
| 15 | 4 | 15 | DPI+ → DPI− |
| 16 | 5 | 16 | DPI− → DPI+ |
| 1 | 6 | 06 | Win+D → Ctrl+A |
| 2 | 7 | 07 | keyboard `2` → browser home |
| 3 | 8 | 08 | keyboard `3` → browser favourites |
| 4 | 9 | 04 | copy is present in the target table; see caveat below |
| 5 | 10 | 09 | keyboard `5` → browser forward |
| 6 | 11 | 10 | keyboard `6` → browser back |
| 7 | 13 | 11 | keyboard `7` → browser stop |
| 8 | 14 | 12-button8 | keyboard `8` → browser refresh |
| 9 | 12 | 05 | backward (`01 00 f3`) → paste |
| 10 | 15 | 12-button10 | rapid fire (`0a f0 02 00`) → browser search |
| 11 | 16 | 13 | My Computer (`03 00 94 01`) → e-mail |

Confidence: the mappings for buttons 1–3, 5–8 and 10–16 are supported by a
direct write difference in their own capture. Buttons 4 and 9 are supported by
the capture labels and by the untouched block-3 table, which has `01 00 f4`
in slot 9 and `01 00 f3` in slot 12. The `04-button4` capture itself already
contains copy in slot 9, so its diff from capture 03 is slot 12; the label and
block-3 table are what associate button 4 with slot 9 and button 9 with slot
12. The application marks this mapping as capture-derived, not as a
manufacturer-published table.

The untouched block-3 table also gives the evidence for the forward/back
codes: the driver labels physical button 4 "forward" and its untouched slot 9
contains `01 00 f4`; it labels button 9 "backward" and its untouched slot 12
contains `01 00 f3`. This is the reverse of the Argus reference's f3/f4
labels and is why this application defines `Forward = 01 00 f4` and
`Back = 01 00 f3`.

### 5.4 Button function encodings

The per-button captures confirm the following four-byte encodings:

- `00 01 06 00` Ctrl+C (capture 04 target; slot 9)
- `00 01 19 00` Ctrl+V (capture 05; slot 12)
- `00 01 04 00` Ctrl+A (capture 06; slot 6)
- `03 00 23 02` browser home (capture 07)
- `03 00 2a 02` browser favourites (capture 08)
- `03 00 25 02` browser forward (capture 09)
- `03 00 24 02` browser back (capture 10)
- `03 00 26 02` browser stop (capture 11)
- `03 00 27 02` browser refresh (capture 12-button8)
- `03 00 21 02` browser search (capture 12-button10)
- `03 00 8a 01` e-mail (capture 13)
- `03 00 e2 00` mute (capture 14)
- `07 00 01 00` DPI+ (captures 15/16)
- `07 00 02 00` DPI− (captures 15/16)
- `03 00 94 01` My Computer / file manager (capture 13 original value)
- `00 08 07 00` Win+D / show desktop (capture 06 original value)
- `00 00 1f 00`, `00 00 20 00`, `00 00 22 00`, `00 00 23 00`,
  `00 00 24 00`, `00 00 25 00` keyboard usages `2`, `3`, `5`, `6`, `7`, `8`
  (the "before" values in captures 07–12)
- `0a f0 02 00` one rapid-fire form (capture 12-button10 original). The
  meaning of the last two bytes as interval/count is not tested here.

The remaining codes in the application's action catalog still come from the
Argus function table and are labelled as such.

### 5.5 DPI block (0x11) and DPI colour blocks (0x10) — partial

- The `0x11` block is 8 meaningful bytes. Values observed:
  - captures 01–03: `1b 26 32 4c 53 4c 8f 88`
  - captures 04–17: `1b 26 32 26 39 4c 8f 88`
  - capture 18:       `1b 27 32 26 39 4c 8f 88`
- The only labelled DPI-value capture (18, 3200 → 3300) changes byte 1 from
  `0x26` to `0x27`. The 0x11 header argument changes from `03` to `08`.
- Because capture 01 is labelled 2500 → 2400 but its written blocks are the
  same as capture 02, the 2500 → 2400 change is not visible in the captured
  configuration write. This is a real gap in the evidence, not something to
  explain away.
- Hypothesis (not verified): the eight bytes are eight per-stage DPI codes,
  and the scale is one code unit per 100 DPI at the observed point. There is
  no basis for a complete minimum/maximum, stage count, enable mask or
  active-stage encoding.
- The `0x10` index 0 block is constant in all 19 captures and decodes as eight
  RGB triples: red, green, blue, yellow, magenta, cyan, orange, white.
- The `0x10` index 1 block changed between capture 03 and capture 04 at the
  first three RGB entries; no capture labels a colour action. It is not safe
  to assign this block to "lighting colour", "DPI-stage colour" or anything
  else from this evidence.

### 5.6 Lighting command (0x0d) — partial

The three data bytes of `0x0d` by capture:

| Captures | 0x0d payload | Label evidence |
|---|---|---|
| 01–02 | `00 00 00` | no lighting label |
| 03 | `01 ff 02` | "lighting change off-to-standard" |
| 04–16 | `04 03 ff` | no lighting label; likely wave, because capture 17 changes away from it |
| 17–18 | `02 03 02` | "lighting change wave-to-breath" |

Hypothesis: the first byte is a mode code (0 off, 1 standard, 2 breath, 4
wave) and the remaining two bytes are mode parameters. The labels do not tell
which parameter is brightness, speed, direction or colour. The writes were
never isolated: the vendor driver writes every block and setting together, so
the capture does not prove that a 0x0d-only write is sufficient or that it
preserves everything else.

### 5.7 Polling-rate command (0x01) — hypothesis

- Capture 02, labelled 1000 → 500 Hz, has `01 02` in the 0x01 command.
- Capture 01, labelled DPI 2500 → 2400, has `01 01`.
- Capture 03 (lighting) still has `01 02`; captures 04–18 have `01 01`.
- This is consistent with `01` = 1000 Hz and `02` = 500 Hz, but no capture
  labels a rate for `01`, and no other rates were captured. Treat as a
  hypothesis, not as a command table.

### 5.8 Other commands

`0x02 01`, `0x0b 02` and `0x0c ff` appear in every capture. Their arguments
never change in the labelled captures, so their semantics are unknown. They
must not be described as performance, debounce or sensor settings.

### 5.9 Macros

There is no file in `./usbpcap` whose name refers to macro creation, and no
capture contains a macro upload/erase/playback command. The 18 action captures
show only the configuration transaction above. This supports (but does not by
itself prove) the user's observation that the official Windows macro feature
did not generate configuration traffic. The application does not expose macro
configuration and makes no onboard-macro claim.

## 6. Evidence matrix

| Feature | Capture evidence | Command | Read/Write observed | Implementation status |
|---|---|---|---|---|
| Device detection / descriptors | `00` frames 13–18; all action captures frames 1–36 | USB standard descriptors | Read | Implemented; interface/descriptor gate |
| Cipher key / handshake | All action captures, e.g. 01 frames 37–41 | 0x83 read request, GET_REPORT, 0x03 echo | Transfer observed; no config read | Implemented; read-only probe and write preflight |
| Button table | 01 frames 65–87; 06–16 table diffs | 0x12 index 1–4, 64-byte block, 0x08 commit | Write observed; no read | Implemented for the selected block; unverified result |
| Physical button→slot | 06–16 | (table edits) | Write observed | Implemented; confidence notes in §5.3 |
| Button function codes | 04–16 | (table edits) | Write observed | Implemented for the confirmed set; others from Argus |
| DPI values | 18; `0x11` block | 0x11 index/count + block | Write observed; encoding completed by 19–62 and vendor table | Implemented for 100–24000 DPI; not hardware verified |
| DPI stage colours | 0x10 index 1 changes | 0x10 index/count + block | Write observed; role established by 19–58 | Implemented; not hardware verified |
| Lighting mode / parameters | 03, 17; `0x0d` | 0x0d + 3 bytes | Write observed; 33–58 establish modes/parameters, 65–75 the YO-YO/Marbles speed field | Implemented; not hardware verified |
| Polling rate | 02; `0x01` | 0x01 + 1 byte | Write observed; 22–25 establish all four rates | Implemented from 22–25; not hardware verified |
| Performance / debounce / sensor | 76–92 (Mouse-page controls) | no differing command or payload | negative result: the vendor utility rewrites the identical profile configuration; these are host settings | Host equivalents only where an OS API exists; key response, scroll-one-page and lift-off remain unimplemented |
| Hardware macros | none | none | none | Not implemented |
| Configuration read-back | none | 0x83 returns only a token | Read transfer observed, no config | Not implemented |

## 7. Unknowns and what additional evidence is needed

Captures 19–92 and [`usb-protocol.md`](usb-protocol.md) resolve the DPI,
lighting and polling-rate items below. The list is retained as the 00–18
record of what was missing at that point. The high-DPI flag command, vendor
`0x04`, vendor `0x8b`, minimal-write acceptance, onboard profiles and
read-back remain open. Captures 76–92 resolve the vendor Mouse-page
performance controls as host-level in the captured utility.

To safely implement more host-side hardware controls, the following evidence
would be required:

1. **DPI**: captures that change one stage value at a time, including the
   minimum/maximum, stage count, enable mask and active-stage selection, with
   the exact table state before and after each edit.
2. **Lighting**: labelled captures for every mode, brightness, speed,
   direction, colour and zone setting, showing the 0x0d payload and the 0x10
   blocks together.
3. **Polling**: captures for each supported rate (125/250/500/1000 Hz or more)
   with the exact 0x01 argument and the current-rate read path if one exists.
4. **Performance**: labelled captures for any sensor, lift-off, debounce or
   power settings that the vendor driver actually writes.
5. **Button table blocks**: edits in table blocks 2–4, to establish their
   roles and to verify that a single-block write preserves the others. The
   application intentionally writes only block 1, matching the only block the
   vendor driver edits on button reassignment.
6. **Read-back**: any tool or protocol capture that returns the current table
   or setting values. A 0x83 token is not a read-back.
7. **Minimal write acceptance**: a capture in which the vendor driver (or a
   controlled USB proxy) sends only one block and then commits, to confirm
   that the omitted 0x02/0x01/0x0b/0x0c/0x0d commands are not required and
   that omitted blocks are untouched.

## 8. Safety decisions based on this evidence

- The application uses the target key `FB1570`, verifies it with a read-only
  0x83/GET_REPORT handshake before a write, and falls back to the Argus key
  only if the handshake proves it.
- The button-table write sends only the handshake, the selected 0x12 block,
  and the 0x08 commit. It does not send the other configuration blocks or the
  unknown commands. This is the smallest sequence supported by the Argus
  reference's button-table write and by the target captures.
- Captures 19–92 added the DPI, polling-rate and lighting commands. The
  application now has feature-only writes for those settings, documented in
  [`usb-protocol.md`](usb-protocol.md). They use the same handshake and also
  end with 0x08; they omit unrelated blocks. Their acceptance on the physical
  mouse is not proven.
- No performance/sensor/debounce or macro bytes are written. The vendor
  high-range flag (0x07), vendor 0x04 and vendor 0x8b commands are absent from
  all captures, including the high-DPI writes in 59–62, and are not sent.
- Every result is reported as "transfer completed — unverified"; the mouse
  cannot be read back.
