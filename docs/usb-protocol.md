# SM809 Wired — USB protocol (captures 19–58)

This document is the protocol record for the SOLAKAKA SM809 Wired
(`04d9:a09f`, bcdDevice `03.01`, interface 2). It extends
[`PROTOCOL_CAPTURES.md`](PROTOCOL_CAPTURES.md), which covers captures 00–18,
with a systematic analysis of captures 19–58.

The USBPcap files were analysed with TShark 5.0.0. Feature-report traffic was
decrypted with the target key `FB1570` and the cipher documented in
[`PROTOCOL_HOLTEK.md`](PROTOCOL_HOLTEK.md). Every 8-byte `SET_REPORT` packet
in captures 19–58 decrypts with a valid checksum using **`FB1570`**. The
interrupt-OUT blocks are not encrypted.

Where a finding is additionally supported by the installed official Windows
application (its `Data.ini` declares `VID=04D9`, `PID=A09F`, `Sensor=3311`,
`DPI=8`, `Password=FB1570`), that is stated explicitly. The application is not
part of the capture set and is used only as supporting evidence; the code
table and command rules below were cross-checked against the captured bytes.

Confidence labels used below:

- **Confirmed** — directly observed in the supplied captures (and, where
  applicable, reproduced by independent packets).
- **Strongly suspected** — consistent with every capture and the vendor
  encoder, but not isolated by a labelled capture.
- **Unverified** — a vendor code path or UI value exists, but no supplied
  capture exercises it.

## 1. Device identification

| Property | Value | Evidence |
|---|---|---|
| VID:PID | `04d9:a09f` | `00-initial-config.pcapng`, all action captures |
| Manufacturer / product | `E-Signal` / `USB Gaming Mouse` | descriptor capture |
| bcdDevice | `03.01` | descriptor capture / app probe |
| Configuration interface | interface 2, vendor HID collection | descriptors; `ExpectedReportDescriptor` |
| Feature report | report ID 0, 8 bytes, `SET_REPORT`/`GET_REPORT` | every capture |
| Output report | 32 bytes on interrupt OUT `0x03` | `usb.capdata` of the OUT URBs |
| Input report on interface 2 | none | descriptor |
| Endpoint 2 IN | none | descriptor |
| Endpoint 2 OUT | `0x03`, interrupt, 64-byte max packet, bInterval 4 | descriptor |

Interfaces 0 and 1 are ordinary HID interfaces with interrupt IN endpoints
`0x81` (16-byte) and `0x82` (32-byte). The configuration interface has no
input endpoint and no kernel HID driver. It is accessed through USBFS, not
hidraw.

The interface-2 report descriptor is the 28-byte vendor descriptor:

```text
06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08 95 20 09 21 91 02
09 22 95 08 b1 02 c0
```

## 2. Transfer formats

```text
SET_REPORT  bmRequestType=0x21  bRequest=0x09
            wValue=0x0300 (Feature, report ID 0)  wIndex=2  wLength=8
GET_REPORT  bmRequestType=0xA1  bRequest=0x01
            wValue=0x0300  wIndex=2  wLength=8
OUT          endpoint 0x03, 32-byte interrupt OUT URB
```

The feature packet is the 8-byte plaintext packet after the cipher:

```text
[cmd] [d1 d2 d3 d4 d5 d6] [checksum]
checksum = (0xFF - cmd - d1 - d2 - d3 - d4 - d5 - d6) & 0xFF
```

The cipher (same permutation/XOR/rotate/add as the Argus reference, with the
target key) is in `docs/PROTOCOL_HOLTEK.md` and `internal/holtek/protocol.go`.
The 0x83/GET_REPORT **reply** has no valid protocol checksum in any capture:
its last byte is `0x00`, and it carries a live six-byte token, not
configuration. Do not run the normal checksum test on that reply.

Block data is sent on interrupt OUT without encryption. The vendor sends 64
bytes as two 32-byte OUT URBs, 24 bytes as one 32-byte OUT URB plus 8 zero
bytes, and 8 bytes as one 32-byte OUT URB plus 24 zero bytes.

## 3. Read handshake and transaction order

Every action in captures 19–58 starts with the same handshake:

| Step | Capture 19 frame | Packet / transfer | Meaning |
|---:|---:|---|---|
| 1 | 55 | SET `83 00 00 00 00 00 00 7c` | read request |
| 2 | 57/58 | GET_REPORT request/response | token `02 0f f2 40 00 00` |
| 3 | 59 | SET `03 02 0f f2 40 00 00 b9` | echo the live token |

The token is live device state; the application always echoes the token just
read. The reply in capture 19 decrypts to `83 02 0f f2 40 00 00 00`.

The full vendor transaction then writes every known block and commits
(capture 19, frames 55–107; capture 19 contains a second identical sequence at
frames 109–161):

| Order | Frame | Command | Meaning |
|---:|---:|---|---|
| 1 | 61 | `02 01` | begin/profile index (see §9) |
| 2 | 63 | `01 <rate>` | polling rate |
| 3 | 65 | `0b <stage>` | active DPI stage |
| 4 | 67 | `0c <R G B>` | fixed lighting colour |
| 5 | 69 | `0d <mode p1 p2>` | lighting |
| 6 | 71 + 73 | `10 00 18` + 24 bytes | cycle-colour palette |
| 7 | 75 + 77 | `10 01 18` + 24 bytes | DPI-stage colours |
| 8 | 79 + 81 | `11 <count> 08` + 8 bytes | DPI table |
| 9–12 | 83/89/95/101 | `12 01..04 40` + 64 bytes each | four button tables |
| 13 | 107 | `08 aa cc ee` | commit |

Frame numbers are the common case. Capture 37 (`lighting wave→off`) and 43
(`standard→breathing`) are offset by +10; capture 56 (`yoyo→marbles`) is offset
by +2. Capture 19 has two transactions.

The official driver writes **every** block even when one setting changed.
The application writes only the blocks for the feature being edited and then
sends the same `08 aa cc ee` commit. Whether the firmware accepts this
feature-only transaction is **not established by the captures**; it must be
verified on hardware. The button-table write already follows the
handshake/selected-block/commit shape from the Argus reference.

## 4. Command map

| Command | Arguments observed | Meaning | Confidence |
|---|---|---|---|
| `0x83` | none (zeros) | read request; answer is read with GET_REPORT | Confirmed |
| `0x03` | six live token bytes | handshake echo | Confirmed |
| `0x02` | `01` in every capture | begin/profile prefix; vendor encoder builds it as profile index+1 | Strongly suspected |
| `0x01` | `01`,`02`,`04`,`08` | polling rate | Confirmed |
| `0x0b` | `01`..`08` | active DPI stage, 1-based | Confirmed |
| `0x0c` | `R G B` | fixed lighting colour | Confirmed |
| `0x0d` | `mode p1 p2` | lighting mode and parameters | Confirmed |
| `0x10` | index, length `0x18`, then OUT block | colour table (index 0 = cycle palette, index 1 = DPI stage colours) | Confirmed (indexes and data), index roles strongly suspected |
| `0x11` | stage count, length `0x08`, then OUT block | DPI table | Confirmed |
| `0x12` | index 1..4, length `0x40`, then two OUT blocks | button tables | Confirmed |
| `0x08` | `aa cc ee` | commit/persist | Confirmed |
| `0x8b` | none | exists in the vendor application's handshake routine; **absent from every supplied capture** | Unverified |
| `0x04` | vendor-only | vendor encoder builds it from a profile field; absent from captures (gated by the vendor `Distance` setting) | Unverified |
| `0x07` | vendor-only | vendor encoder builds a bitmask of DPI stages above 12000; absent from captures (gated by the vendor `Distance` setting) | Unverified |

No captured packet returns a configuration block, button table, DPI value,
lighting value or polling value. `0x83`/GET_REPORT returns only the six-byte
handshake token. There is no configuration read-back command in these
captures.

### 4.1 Protocol mapping table

| Feature | Command | Payload offset | Data type | Encoding | Evidence |
|---|---|---|---|---|---|
| Polling rate | `0x01` | data[0] | uint8 | `08`=125, `04`=250, `02`=500, `01`=1000 Hz | captures 22–25; vendor encoder |
| Active DPI stage | `0x0b` | data[0] | uint8 | 1-based stage, 1..stage count | captures 26–32 (03..08, then 04); capture 19 (02) |
| DPI stage count | `0x11` | data[0] | uint8 | 1..8 (3 and 8 captured) | captures 01–17 (03), 19–20 and 22–58 (08), 21 (03) |
| DPI table | `0x11` | data[1]=`08`, OUT block bytes 0..7 | uint8 per stage | DPI/100 through the 120-entry vendor table; values >12000 use the table at `step/2` and require the uncaptured high-range flag | capture 19 default `0b 12 1b 26 39 4c 8f 88`; capture 18 `26`→`27` for 3200→3300 |
| DPI stage colours | `0x10` index `01`, length `18` | header data[0]=`01`, data[1]=`18`; OUT block bytes 0..23 | 8 × 3 uint8 RGB | RGB triples, stage 1..8 in order | capture 19 default palette; capture 21 changed stage 2 `00ff00`→`006d0e` |
| Cycle-colour palette | `0x10` index `00`, length `18` | header data[0]=`00`, data[1]=`18`; OUT block bytes 0..23 | 8 × 3 uint8 RGB | fixed page palette; constant in all captures | every capture 19–58, e.g. 19 frames 71–73 |
| Fixed lighting colour | `0x0c` | data[0..2] | 3 × uint8 RGB | R, G, B, 0..255 | captures 47–49 (`ff0000`→`00ff00`→`0000ff`) |
| Lighting mode | `0x0d` | data[0] | uint8 | 0..11 = Off, Standard, Breathing, Neon, Wave, Key reaction, Trailing, Drag, Slide, YO-YO, Marbles, Flying star | captures 17, 33–58; vendor mode names |
| Lighting parameter 1 | `0x0d` | data[1] | uint8 | mode-dependent: intensity, pulsation, length, or inverted length | see §7.2 and captures 33–58 |
| Lighting parameter 2 | `0x0d` | data[2] | uint8 | mode-dependent: colour mode, intensity, inverted length, or packed colour+length | see §7.2 and captures 33–58 |
| Commit/persist | `0x08` | data[0..2]=`aa cc ee` | 3 bytes | fixed commit | every capture, last command (capture 19 frame 107) |
| Handshake read request | `0x83` | all data zero | — | 8-byte encrypted packet | every capture, e.g. 19 frame 55 |
| Handshake token echo | `0x03` | data[0..5]=token | 6 bytes | echoes the GET_REPORT token | every capture, e.g. 19 frame 59; reply frame 58 |
| Begin/profile prefix | `0x02` | data[0] | uint8 | vendor encoder uses profile index+1; always `01` in captures | captures 19–58; semantics unconfirmed |
| Button layer | `0x12` | data[0]=index 1..4, data[1]=`40`; two OUT blocks of 32 bytes | 16 × 4 bytes | 4-byte function entries | captures 19–58; per-button captures 04–16 |
| Vendor high-DPI masks | `0x07` (vendor only) | vendor-defined | uint8 bitmask | bit i set for a DPI stage above 12000 (vendor encoder) | **no capture**; not implemented |

## 5. Polling rate — `0x01`

The one-byte argument was captured for all four vendor options:

| Action capture | Change | `0x01` data |
|---|---|---|
| 22 | 1000 → 125 Hz | `08` |
| 23 | 125 → 250 Hz | `04` |
| 24 | 250 → 500 Hz | `02` |
| 25 | 500 → 1000 Hz | `01` |

Mapping: **`08`=125 Hz, `04`=250 Hz, `02`=500 Hz, `01`=1000 Hz**. The vendor
encoder stores a 0..3 index and emits exactly these values. No capture or
vendor UI option exists for 2000/4000/8000 Hz, so those are not exposed.
Capture 18 and the button/lighting captures also contain `0x01 0x01`; they are
consistent with the 1000 Hz default.

The polling rate is persisted by the `0x08` commit. It is not the USB
descriptor's `bInterval` (interface 2's interrupt OUT endpoint reports 4; the
HID input interfaces have their own intervals).

## 6. DPI — `0x0b`, `0x10` index 1, `0x11`

### 6.1 Stage count and active stage

- `0x11` header data[0] is the **DPI stage count**. Captures 01–17 and 21 use
  `03`; captures 19–20 and 22–58 use `08`. The vendor encoder's header is
  `11 <DPI count> 08`. The stage count is a profile field (`DPI=8` in the
  vendor `Data.ini`).
- `0x0b` data[0] is the **active DPI stage**, 1-based. Captures 26–32 change
  only this byte: `03,04,05,06,07,08,04`, matching the active profile selected
  in the UI. Capture 19's default profile has active stage `02`.
- The active stage must be in `1..stageCount`.
- The vendor profile also has per-stage enable flags, but the sensor-3311
  encoder does not send them in the `0x11` block; per-stage enable is not
  exposed by this application.

Captures 26–32 are the eight matching "DPI profile" transitions. They do not
change the DPI value table; they change the active-stage command and the
captured labels identify the corresponding values (1600, 2400, 3200, 4800,
6400, 12000, 22800). The table itself stays default.

### 6.2 DPI value encoding

The eight data bytes of `0x11` are one code per stage; no independent X and Y
values appear in the block or the sensor-3311 vendor encoder. Capture 18
(3200 → 3300 DPI) changed byte 1 from `0x26` to `0x27`; the default capture 19
table is:

```text
0b 12 1b 26 39 4c 8f 88
```

The vendor application (sensor 3311 branch of its encoder) computes each byte
from the DPI value as follows:

1. `step = DPI / 100` (the UI is a 100-DPI-step control, range 100–24000).
2. If `step > 120` (`DPI > 12000`), use `step = step / 2` (integer).
3. Look up the result in the vendor's 120-entry byte table.

The lookup values for steps 1..120 are:

```text
00 02 03 04 05 06 07 09 0a 0b 0c 0d 0e 10 11 12 13 14 16
17 18 19 1a 1b 1d 1e 1f 20 21 23 25 26 27 28 29 2a 2c 2d 2e
2f 30 32 33 34 35 36 38 39 3a 3b 3c 3e 3f 40 41 42 44 45 46
47 48 4a 4b 4c 4d 4e 50 51 52 53 54 56 57 58 59 5a 5c 5d 5e
5f 60 62 63 64 65 66 68 69 6a 6b 6c 6e 6f 70 71 72 74 75 76
77 78 7a 7b 7c 7d 7e 80 81 82 83 84 86 87 88 89 8a 8c 8d 8e
8f
```

This table was read from the official Windows application's encoder (file
offset `0x251e4`); no vendor binary is redistributed by this project. The
values reproduce every observed pair, including `3200→0x26`,
`3300→0x27`, `12000→0x8f` and `22800→0x88`. The high path is ambiguous by
itself: `11400` and `22800` both encode to `0x88`, because 22800 uses
`step 114` after halving. The vendor application contains a separate command
that sends an eight-bit "high range" mask (stages above 12000), but that
command does not appear in any supplied capture and the captured configuration
sequence does not send it. The application therefore:

- encodes the full range using the vendor table,
- **blocks changing a stage across the 12000 boundary** (the device-side flag
  cannot be changed with the captured commands),
- does not send the uncaptured high-range command.

Physical testing is required before claiming that changing a stage between
e.g. 22800 and 16000 works. Moving an already-high stage within the high range
preserves the device-side flag; moving a low stage within the low range does
too.

### 6.3 DPI stage colours

`0x10` index 1 carries eight RGB triples (24 bytes). Capture 21 changed the
second triple from `00ff00` to `006d0e` while switching profile; the vendor
profile data contains the same eight colours. Defaults:

`ff0000 00ff00 0000ff ff00ff ffff00 00ffff ff5300 ffffff`.

### 6.4 DPI write sequence used by this application

```text
handshake (0x83, GET_REPORT, 0x03 token echo)
0x0b <activeStage>
0x10 01 18 + 24-byte stage colours
0x11 <stageCount> 08 + 8-byte DPI codes
0x08 aa cc ee
```

The vendor's full transaction also writes a `0x02` prefix, polling, lighting,
the cycle palette and four button tables. Those are not part of the DPI write.
Minimal-write acceptance is unverified.

## 7. Lighting — `0x0c`, `0x0d`

### 7.1 Fixed colour

`0x0c` carries `R G B`. Captures 47–49 ("key reaction fix color red → green →
blue") change the command exactly as:

| Capture | `0x0c` data |
|---|---|
| 47 | `ff 00 00` |
| 48 | `00 ff 00` |
| 49 | `00 00 ff` |

The same command is written by every full configuration sequence, even when
only lighting mode is changed.

### 7.2 Lighting modes and parameters

Mode names come from the vendor UI (`light_mode_1_text` = Off ... 
`light_mode_12_text` = Flying star). The mode byte is `0x00`..`0x0b`:

| Mode | Name | Data[1] | Data[2] | Evidence |
|---:|---|---|---|---|
| 0 | Off | 0 | 0 | capture 37 `00 00 00` |
| 1 | Standard | intensity 0–255 | colour mode: `00` fixed, `02` cycle | captures 38–42, 58 |
| 2 | Breathing | pulsation 0–4 | colour mode | 17, 43 |
| 3 | Neon | pulsation 0–4 | intensity 0–255 | 44 |
| 4 | Wave | pulsation 0–4 | intensity 0–255 | 17, 33–36, 45 |
| 5 | Key reaction | intensity | colour mode | 46–49 |
| 6 | Trailing | `4-length` (0 = long) | colour mode | 50–52 |
| 7 | Drag back and forth | `4-length` | colour mode | 53 |
| 8 | Slide | intensity | `01` if cycle colour, else `00` | 54 |
| 9 | YO-YO | intensity | low nibble colour mode (`00`/`02`), high nibble `4-length` | 55 |
| 10 | Marbles | intensity | `4-length` | 56 |
| 11 | Flying star | intensity | colour mode | 57 |

The mode/parameter table is the vendor encoder's switch. The vendor UI wiring
independently confirms the field meanings: `brightness_slider` writes the
0..255 field, `frequency_slider` writes the 0..4 pulsation field and
`length_slider` writes the 0..4 length field. The capture labels confirm the
captured values:

- capture 33 `wave ... intensive high→low` gives `04 03 00`;
- capture 34 gives `04 03 ff`;
- capture 35 `pulsation fast→slow` gives `04 00 ff`;
- capture 36 gives `04 04 ff`;
- capture 43 `breathing ... pulsation fast loop colour` gives `02 04 02`;
- capture 44 `neon ... intensity high pulsation fast` gives `03 04 ff`;
- capture 46 `key reaction ... intensity high loop colour` gives `05 ff 02`;
- capture 50 `trailing length short` gives `06 04 00`, capture 51
  `length long` gives `06 00 00`, capture 52 `loop colour` gives `06 00 02`;
- capture 54 `slide ... intensity high, loop colour` gives `08 ff 01`;
- capture 55 `yoyo ... intensity high, pulsation fast, loop colour` gives
  `09 ff 02`; the encoder puts the inverted length in the high nibble, and
  the captured value corresponds to length 4 (long). The UI's pulsation
  slider is not transmitted for YO-YO in this encoder.
- capture 56 `marbles ... intensity high, pulsation fast` gives `0a ff 00`;
  the encoder uses data[2] for inverted length, not pulsation.
- capture 57 `flying star ... intensity high` gives `0b ff 02`.

Capture labels for YO-YO/Marbles mention pulsation, but the vendor encoder
and the captured bytes map those modes to the length field. The vendor UI's
visibility function also shows the pulsation control for those two modes and
hides the length control, even though the encoder transmits the length field.
The application follows the encoder (and therefore the wire bytes) and exposes
only the parameters each mode transmits; this discrepancy should be checked
on physical hardware.

No direction or per-zone field appears in the captured `0x0d` command: it is
always three data bytes, and the vendor UI's controls are brightness,
pulsation, length, loop/fixed colour and the fixed RGB value. Zones/direction
are not exposed.

### 7.3 Colour cycle palette

`0x10` index 0 carries the eight-colour cycle palette used by the "loop/cycle
colour" options. It is constant in every capture:

`ff0000 00ff00 0000ff ffff00 ff00ff 00ffff ff8000 ffffff`.

The vendor UI exposes eight fixed colour swatches matching this list; it does
not expose an editor for those eight entries. The application preserves the
device's palette by **not** sending the `0x10` index 0 block on a lighting
write.

### 7.4 Lighting write sequence used by this application

```text
handshake (0x83, GET_REPORT, 0x03 token echo)
0x0c <R G B>
0x0d <mode p1 p2>
0x08 aa cc ee
```

The vendor's full transaction also writes both `0x10` colour blocks, the DPI
blocks, the polling block and the button tables. Those are not part of the
lighting write. Minimal-write acceptance is unverified.

## 8. Other commands

- **`0x08 aa cc ee`** — captured after the last block of every full
  transaction (capture 19 frame 107). The vendor application sends it as the
  final command. The application uses it as the commit for every feature
  write. Whether a configuration is visible before the commit is not tested.
- **`0x02`** — always `01` in every capture. The vendor application builds its
  argument from a profile index field (`profile field 0x14c + 1`). Captures 19
  (reset), 20 (create profile) and 21 (switch profile) do not change the
  argument. It is therefore strongly suspected to be a profile/begin prefix,
  but a distinct onboard profile selector was not demonstrated. This
  application omits `0x02` from feature writes so it does not address an
  unknown profile. This is one of the reasons the feature-only transaction
  remains unverified.
- **`0x04` and `0x07`** appear in the installed official application's encoder
  but not in any capture. The application reads its `Distance` setting; with
  the captured installation (`Distance=0`) those paths are skipped. `0x07` in
  the vendor code builds a mask of DPI stages above the sensor's native range
  (for sensor 3311, above 12000 DPI). It is not sent by this application. A
  capture with `Distance!=0` or a controlled high-DPI edit is required before
  this can be implemented.
- **`0x8b`** appears in the downloaded vendor application's handshake routine
  but not in any supplied capture. No implementation or claim is made for it.
- No debounce, lift-off, sleep, sensor, motion, macro or factory-reset command
  is present in captures 19–58.

## 9. Profiles and persistence

Captures 19–21 exercise the vendor software's local profile operations:

- **19 reset profile** — the written configuration is the default state
  (polling 1000, active DPI stage 2, DPI table
  `0b 12 1b 26 39 4c 8f 88`, lighting `04 03 ff`, default cycle palette,
  default DPI colours).
- **20 create new profile** — writes the same default blocks.
- **21 switch profile** — writes a different stored profile: polling `01 02`
  (500 Hz), lighting `01 ff 02`, DPI colour table with second stage
  `006d0e`, DPI table `1b 26 32 4c 53 4c 8f 88`, header stage count `03`, and
  different button tables.

The `0x02` prefix stayed `01` in all three. The captures do not identify an
onboard profile-selection value; they show local software profiles whose
contents are written to the device. The mouse itself has no configuration
read-back. The application's profiles are local, and switching them writes
nothing until the user explicitly applies a feature or a button table.

The `0x08` commit is the only persistence-related command observed. The
captures stop immediately after the commit; they do not include a power cycle
or reconnect. Persistence after reconnecting must be verified on hardware.

## 10. Device response format

- `SET_REPORT` has no data reply; only transfer completion is known.
- `GET_REPORT` after the `0x83` request returns the eight-byte token reply.
  Its plaintext is `83 <token[0..5]> 00`; the normal checksum is not valid.
- No other response, acknowledgement or read-back appears in captures 19–58.
- The application labels every successful feature write as **transfer
  completed — unverified**. A successful USB transfer is not proof that the
  mouse accepted or persisted a value.

## 11. Evidence and confidence matrix

| Feature | Capture evidence | Command | Confidence | Implementation |
|---|---|---|---|---|
| Polling rate | 22–25 (all four options) | `0x01` | Confirmed (value map) | feature write implemented; hardware not tested |
| Active DPI stage | 19, 26–32, 32 | `0x0b` | Confirmed | implemented |
| DPI value coding | 18 (3200→3300), 19 default table | `0x11` | Confirmed at observed points; full lookup table from vendor app | implemented with high-range restriction |
| DPI stage count | 01–17, 19–21, 22–58 | `0x11` header data[0] | Confirmed (3/8) | implemented |
| DPI stage colours | 19, 21; vendor profile data | `0x10` index 1 | Confirmed block; role strongly suspected | implemented |
| Cycle palette | all captures constant | `0x10` index 0 | Confirmed constant; editor not evidenced | preserved, not written |
| Fixed lighting colour | 47–49 | `0x0c` | Confirmed | implemented |
| Lighting modes and parameters | 17, 33–58 | `0x0d` | Confirmed for captured combinations; vendor switch for all 12 | implemented |
| Commit | every transaction | `0x08 aa cc ee` | Confirmed | used by all writes |
| Begin/profile prefix | every transaction | `0x02 01` | Strongly suspected | omitted by feature writes |
| High-DPI range flag | vendor app only | `0x07` (vendor) | Unverified | not implemented; crossing blocked |
| Other vendor commands | vendor app only | `0x04`, `0x8b` | Unverified | not implemented |
| Configuration read-back | none | — | Absent | not implemented; explicitly reported unavailable |

## 12. What is still needed for full confidence

1. A controlled capture in which the official driver or a USB proxy changes
   one polling-rate, DPI or lighting value and sends only that feature's
   commands, proving whether the minimal transaction is accepted.
2. A capture with `Distance` set to a non-zero value (or a high-DPI value
   crossing 12,000) to capture the vendor's `0x04`/`0x07` behaviour.
3. A capture of the vendor handshake that includes `0x8b` if that command is
   required by some firmware revisions.
4. Physical tests: DPI cursor sensitivity at several stages, DPI +/−
   behaviour after writing a stage, polling rate measured from evdev, every
   lighting mode, RGB/brightness/speed/length, and reconnect persistence.
5. A configuration read-back capture, if one exists; none is present in the
   supplied set.

The implementation and test fixtures are in `internal/holtek/features.go`,
`internal/holtek/feature_writer.go`, `internal/holtek/features_test.go`,
`internal/store`, `internal/device` and `internal/app`.
