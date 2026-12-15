# Holtek `04d9:a09f` protocol notes

This file records what is supported by the official Windows driver captures
(`docs/PROTOCOL_CAPTURES.md` for 00–18 and `docs/usb-protocol.md` for 19–92),
the USB descriptors measured on the attached target, the Argus reference
repository and the known-vector tests in this project. Unknowns are kept
unknown. The current implementation-level protocol record for DPI, polling
rate and lighting is `docs/usb-protocol.md`.

## 1. Device and interfaces

Target: SOLAKAKA SM809 Wired, USB `04d9:a09f`, bcdDevice `03.01`,
manufacturer `E-Signal`, product `USB Gaming Mouse`.

The attached device is enumerated as:

- a Full-Speed USB device with three HID interfaces;
- interfaces 0 and 1: ordinary HID, claimed by `usbhid`, with interrupt IN
  endpoints `0x81` (16-byte) and `0x82` (32-byte);
- interface 2: vendor HID collection with a 32-byte output report and an
  8-byte feature report, **no input endpoint**, no kernel driver, and one
  interrupt OUT endpoint `0x03` (64-byte maximum packet, `bInterval` 4).

Interface 2 expected report descriptor (28 bytes):

```text
06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08 95 20 09 21 91 02 09 22 95 08 b1 02 c0
```

The target's HID class descriptor declares a report-descriptor length of 28
for interface 2. The report-descriptor content can only be read through an
open USB handle; the application claims interface 2 through USBFS and compares
the content byte-for-byte before enabling a write. It never detaches
interfaces 0 or 1.

The kernel does not create a `hidraw` node for interface 2.

## 2. Transfers

### 2.1 Feature reports (8 bytes)

The reference and the target captures use report number 0:

```text
SET_REPORT  bmRequestType=0x21  bRequest=0x09
            wValue=0x0300  wIndex=2  wLength=8

GET_REPORT  bmRequestType=0xA1  bRequest=0x01
            wValue=0x0300  wIndex=2  wLength=8
```

`wValue` high byte `0x03` means Feature report; the low byte is report ID 0.
The 8-byte feature payload is exactly the encrypted packet described below.
The reference waits 30 ms between configurator transfers; the official target
captures show a similar pace.

### 2.2 Output report (32 bytes, interrupt OUT)

Endpoint `0x03` has a 64-byte maximum packet, but the official driver uses
32-byte transfers. A 64-byte button table is split into two consecutive
32-byte OUT reports. Smaller blocks (the 24-byte colour tables and the
8-byte DPI table) are sent as one 32-byte OUT URB with the remaining bytes
zero-filled. The block data is not encrypted.

### 2.3 Read handshake (observed in every action capture)

Before a configuration write the driver performs:

```text
SET_REPORT  packet 83 00 00 00 00 00 00 7c
GET_REPORT  -> wire 25 28 f5 ff 04 fa f6 ee (target)
               plaintext 83 02 0f f2 40 00 00 00
SET_REPORT  packet 03 02 0f f2 40 00 00 b9    (echo of the six token bytes)
```

The handshake reply has an invalid protocol checksum (its last byte is
`0x00`). It carries a six-byte token, not configuration data. The vendor
driver echoes the token with command `0x03`. This is the only "read" traffic
in the captures; it is not a button-table or settings read-back.

## 3. Packet format and cipher

The 8-byte plaintext packet is:

```text
[cmd] [d1 d2 d3 d4 d5 d6] [checksum]
checksum = (0xFF - cmd - d1 - d2 - d3 - d4 - d5 - d6) & 0xFF
```

The cipher (ported from `argus_proto.py`) is:

1. Permute bytes: `[b5, b4, b7, b6, b1, b0, b3, b2]`.
2. XOR bytes 1..6 with the six-byte ASCII key.
3. Treat the 8 bytes as a big-endian 64-bit value and rotate left by 3 bits.
4. Add (mod 256) `[25 F6 E4 76 47 54 E6 76]` bytewise.

The inverse is implemented for decoding captured responses:

1. Subtract the add constants.
2. Rotate the 64-bit value right by 3.
3. XOR bytes 1..6 with the key.
4. Undo the permutation: `[b5, b4, b7, b6, b1, b0, b3, b2]`.

### 3.1 Keys

- **Target SM809 Wired key: `FB1570`** — recovered from the official driver
  captures of the attached device. Every 15-packet feature-report sequence in
  all 18 action captures decrypts with a valid checksum using this key.
- **Argus reference key: `FB1313`** — the published key for a different
  `04d9:a09f` firmware build. It decrypts the Argus test vectors but not the
  target packets. The application uses it only as an explicit probe fallback
  if the read handshake proves that the device accepts it.

Target-key vectors:

```text
plain 83 00 00 00 00 00 00 7c    wire 27 27 d5 ff f4 f5 66 76
plain 03 02 0f f2 40 00 00 b9    wire 25 2d bd ff 00 fa f6 ee
plain 12 01 40 00 00 00 00 ac    wire 27 2d 55 ff e8 7d 68 76
plain 08 aa cc ee 00 00 00 93    wire 27 2c 6d 02 40 52 dc d6
```

Argus-key vectors (kept as an interoperability test, not as target evidence):

```text
plain 83 00 00 00 00 00 00 7c    wire 27 27 d5 ff e4 e5 7e 76
plain 03 e7 00 72 40 08 5c ff    wire 65 2b cf e4 e8 e6 ee 76
plain 00 aa dd 3b 62 00 00 db    wire 26 1a ad 02 10 dc 2c 5e
```

## 4. Configuration transaction

The official driver writes the whole known configuration on every action.
For a button-table write, the application deliberately emits only the
handshake, the selected button table block and the commit, because the rest of
the configuration cannot be read back and must not be overwritten from a
guessed state. The separate DPI, polling and lighting writers use their own
feature subset and the same commit; they are documented in
`docs/usb-protocol.md`.

Captured order (capture 01 frame numbers):

```text
37       0x83 read request
39-40    GET_REPORT token
41       0x03 token echo
43       0x02 01
45       0x01 <01 or 02>          (hypothesis: polling-rate code)
47       0x0b 02
49       0x0c ff
51       0x0d <3 bytes>           (partial lighting evidence)
53/55    0x10 index 00, length 18 + 24-byte colour table
57/59    0x10 index 01, length 18 + 24-byte colour table
61/63    0x11 index 03 (or 08), length 08 + 8-byte DPI table
65/67-69 0x12 index 01, length 40 + 64-byte button table
71/73-75 0x12 index 02, length 40 + 64-byte button table
77/79-81 0x12 index 03, length 40 + 64-byte button table
83/85-87 0x12 index 04, length 40 + 64-byte button table
89       0x08 aa cc ee            (commit)
```

The application's low-level `WriteLayer` performs the active block sequence:

```text
0x83 read request -> GET_REPORT -> verify the 0x83 plaintext with the target key
0x03 echo of the six token bytes
0x12 <block> 0x40 -> two 32-byte output transfers with the 64-byte table
0x08 aa cc ee commit
```

The protocol functions still take a block index because the vendor writes
indices 1–4; the application itself always uses block 1 (`ActiveButtonBlock`).

The button-table writer does not send `0x02`, `0x01`, `0x0b`, `0x0c`, `0x0d`,
`0x10`, `0x11` or the other `0x12` blocks. The DPI, polling and lighting
writers send only the commands for their feature, as listed in
`docs/usb-protocol.md`; they do not send the `0x02` prefix or unrelated
blocks. Commands without capture evidence were not added speculatively. There
is no automatic retry after a partial sequence.

## 5. Button table

### 5.1 Layout

- Four 64-byte blocks are written by the vendor driver with `0x12` indices
  1–4. Each is 16 entries of 4 bytes.
- Per-button captures edit only block 1. Blocks 2–4 are unchanged in all
  available captures. Their roles are not fully established by the target
  captures. This is documented in `docs/PROTOCOL_CAPTURES.md`.
- The application no longer exposes a Layer 1/Layer 2 selector. It stores one
  active button table for block 1, matching the only block the official driver
  edits for button reassignment. Each write is still a complete 64-byte table;
  the protocol offers no per-entry write.

### 5.2 Physical button → slot mapping (capture-derived)

The official driver's physical button numbers map to the 16 table slots as:

```text
slot 1  = button 12 (left)      slot 9  = button 4
slot 2  = button 13 (right)     slot 10 = button 5
slot 3  = button 14 (middle)    slot 11 = button 6
slot 4  = button 15 (DPI+)      slot 12 = button 9
slot 5  = button 16 (DPI−)      slot 13 = button 7
slot 6  = button 1              slot 14 = button 8
slot 7  = button 2              slot 15 = button 10
slot 8  = button 3              slot 16 = button 11
```

Buttons 1–3, 5–8, 10–16 are supported by direct write differences in their
own captures. Buttons 4 and 9 are supported by the capture labels and the
untouched block-3 table; see `docs/PROTOCOL_CAPTURES.md` §5.3.

### 5.3 Defaults

The application's `DefaultButtonTable` is the **captured SM809 Wired factory
table** from capture 19 (reset profile), confirmed by captures 01/03 and the
untouched block-3 table. The mouse cannot be read back, so it is explicitly an
application-side default, not device state. Buttons 12 (Left Click) and 13
(Right Click) are fixed in validation; no profile, import, reset or GUI
operation may reassign them.

Earlier builds stored the **Argus reference** defaults instead. Those tables
are not this mouse's factory layout. Profiles from that build are migrated on
load: an untouched legacy default is replaced by the captured SM809 table,
while user-modified tables are preserved and the two locked click slots are
repaired locally.

The verified factory mapping for the 16 physical buttons is:

| Button | Default function | Block-1 code |
|---|---|---|
| 1 | Show Desktop | `00 08 07 00` |
| 2 | Button 2 | `00 00 1f 00` |
| 3 | Button 3 | `00 00 20 00` |
| 4 | Forward | `01 00 f4 00` |
| 5 | Button 5 | `00 00 22 00` |
| 6 | Button 6 | `00 00 23 00` |
| 7 | Button 7 | `00 00 24 00` |
| 8 | Button 8 | `00 00 25 00` |
| 9 | Backward | `01 00 f3 00` |
| 10 | Fire Click | `0a f0 02 00` |
| 11 | My Computer | `03 00 94 01` |
| 12 | Left Click (locked) | `01 00 f0 00` |
| 13 | Right Click (locked) | `01 00 f1 00` |
| 14 | Middle Button | `01 00 f2 00` |
| 15 | DPI + | `07 00 01 00` |
| 16 | DPI − | `07 00 02 00` |

Buttons 12 and 13 are enforced in `holtek.ValidateForWrite`, so profile save,
import, reset, the HTTP API and the GUI cannot replace them. The `Button N`
defaults for 2/3/5/6/7/8 are the captured keyboard-usage entries the official
driver labels that way.

### 5.4 Button function encodings

The following codes were linked to concrete target captures (full list and
frame references in `docs/PROTOCOL_CAPTURES.md` §5.4):

| Category | 4-byte code | Meaning |
|---|---|---|
| Mouse | `01 00 f0 00` | Left click (present in the captured table) |
| Mouse | `01 00 f1 00` | Right click (present in the captured table) |
| Mouse | `01 00 f2 00` | Middle click (button 14 capture) |
| Mouse | `01 00 f4 00` | Forward (button 4 label + untouched block table) |
| Mouse | `01 00 f3 00` | Backward (button 9 label + untouched block table) |
| Keyboard | `00 01 06 00` | Ctrl+C (copy) |
| Keyboard | `00 01 19 00` | Ctrl+V (paste) |
| Keyboard | `00 01 04 00` | Ctrl+A (select all) |
| Keyboard | `00 08 07 00` | Win+D (show desktop) |
| Keyboard | `00 00 1f 00` … `00 00 25 00` | Captured keyboard usages `2`, `3`, `5`, `6`, `7`, `8` |
| Media | `03 00 e2 00` | Mute |
| Media | `03 00 8a 01` | E-mail |
| Media | `03 00 94 01` | My Computer / file manager |
| Browser | `03 00 23 02` | Home |
| Browser | `03 00 2a 02` | Favourites |
| Browser | `03 00 25 02` | Forward |
| Browser | `03 00 24 02` | Back |
| Browser | `03 00 26 02` | Stop |
| Browser | `03 00 27 02` | Refresh |
| Browser | `03 00 21 02` | Search |
| DPI | `07 00 01 00` | DPI + |
| DPI | `07 00 02 00` | DPI − |
| Rapid fire | `0a f0 02 00` | One observed rapid-fire form; field semantics not tested |

The rest of the action catalog still comes from the Argus function table and
is marked as such in the UI tooltips and diagnostics. In particular, the
Argus and target firmware disagree on the f3/f4 forward/back labels; this
application follows the target capture labels.

Unknown entries in a profile (for example `0c 00 00 00`, preserved from the
former Argus layer-2 defaults) are preserved, not interpreted.

## 6. Other configuration commands

Captures 00–18 only exposed partial evidence for the commands below. Captures
19–92 later established enough of the encodings to implement them; the full
evidence, payload meanings and write sequences are in
`docs/usb-protocol.md`.

- `0x01 <byte>`: polling rate. Captures 22–25 map `08`=125 Hz, `04`=250 Hz,
  `02`=500 Hz and `01`=1000 Hz. **Implemented** as a feature write.
- `0x0b <stage>`: active DPI stage, 1-based. **Implemented** with the DPI
  feature write.
- `0x0c <R G B>`: fixed lighting colour. **Implemented** with the lighting
  feature write.
- `0x0d <mode> <param1> <param2>`: lighting mode and mode-dependent
  parameters. Captures 33–58 and 65–75 establish all twelve modes, including
  the YO-YO/Marbles speed field. **Implemented** as a feature write.
- `0x10 <index> <18>`: two 8×RGB colour tables. Index 0 is the cycle palette,
  constant in every capture and not rewritten by this application. Index 1 is
  the eight DPI-stage indicator colours, **implemented** with the DPI write.
- `0x11 <count> <08>`: DPI stage count and eight one-byte DPI codes. Captures
  18 and 19–62 plus the vendor encoder establish the encoding; **implemented**
  for 100–24,000 DPI.
- `0x02 01`: constant in every captured full transaction; semantics remain
  unconfirmed. **Not sent** by the feature writes.

The vendor-only `0x04`, `0x07` and `0x8b` identifiers appear in the installed
vendor application but in no supplied capture. They remain unverified and are
rejected by the protocol command allow-list. The Beken `04f3:026e`
SM809-Control commands are a different chip and protocol and are not used
here.

## 7. Read-back and limits

The target firmware has no configuration read-back command in any available
capture. The 0x83/GET_REPORT handshake returns only a cipher token. The
application therefore:

- never treats the handshake as a table or settings read;
- labels every configuration write "transfer completed — unverified";
- stores its own last-written record separately and labels it app-side;
- backs up local profiles and write records before a write;
- refuses to claim "applied" or "verified".

## 8. Hardware verification status

### 8.1 Physically confirmed (read-only and descriptor level)

- USB enumeration, interface layout, bcdDevice, endpoint layout and the
  interface 0/1 HID report descriptors were read from the attached device.
- The interface 2 HID report descriptor was read through USBFS and matched
  byte-for-byte; it is exactly:

  ```text
  06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08 95 20
  09 21 91 02 09 22 95 08 b1 02 c0
  ```

- A read-only `GET_REPORT` without the 0x83 request returns zeros with the
  target key. That is not a configuration read.
- The target captures provide the cipher key and handshake evidence; every
  feature-report packet in the action captures decrypts with a valid checksum
  using `FB1570`.
- The read-only `--probe-handshake` CLI/API probe was used to confirm the key
  on the attached device without sending 0x03 or any configuration block. See
  `docs/HARDWARE_INVESTIGATION.md` for the recorded result.

### 8.2 Deliberately not attempted

- No button-table write to the physical device was performed in this
  session. The write path is covered by protocol, sequence and mock tests,
  but the result cannot be read back from the mouse.
- No DPI, lighting, polling, performance or factory-reset write was
  attempted on the physical target. Those feature writes were implemented
  later from captures 19–92 (see [usb-protocol.md](usb-protocol.md)) but are
  still not physical-write verified.
- No firmware flashing or destructive operation exists in this application.

### 8.3 Still unknown

- The role of the four `0x12` blocks and whether a single-block write leaves
  the other three untouched on the device.
- Whether the omitted `0x02` prefix or the reduced feature-only transaction is
  accepted by a given firmware revision.
- The complete DPI encoding, lighting parameters and polling-rate mapping are
  documented in [usb-protocol.md](usb-protocol.md). Captures 59–62 add
  high-DPI writes (up to 24000 DPI) without any extra range command. The
  vendor 0x07 high-range mask, vendor 0x04 and vendor 0x8b remain uncaptured
  in every file 00–92. Captures 76–92 show that the vendor Mouse-page
  performance settings do not alter the USB configuration payload; key
  response and lift-off/distance remain unknown as firmware values.
- The meaning of the eight-byte `0x11` DPI table and the two colour tables.
- The physical button-to-slot mapping for the blocks beyond the active block 1
  (the mapping itself is derived from the active block's captures).

See `docs/PROTOCOL_CAPTURES.md` for the full capture evidence, confidence
levels and the additional captures needed to close each gap.
