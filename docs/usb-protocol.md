# SM809 Wired — USB protocol (captures 00–92)

This document is the protocol record for the SOLAKAKA SM809 Wired
(`04d9:a09f`, bcdDevice `03.01`, interface 2). It extends
[`PROTOCOL_CAPTURES.md`](PROTOCOL_CAPTURES.md), which covers captures 00–18,
with a systematic analysis of captures 19–92. Captures 59–75 cover high-DPI
values, profile switching and YO-YO/Marbles lighting (§3.1). Captures 76–92
change the vendor application's Mouse-page performance controls and are a
**negative result**: they add no USB configuration field (§3.2). The complete
file list, including the duplicated numbers 12 and 78 and the missing number
79, is in [`CAPTURE_INVENTORY.md`](CAPTURE_INVENTORY.md).

The USBPcap files were analysed with TShark 5.0.0. Feature-report traffic was
decrypted with the target key `FB1570` and the cipher documented in
[`PROTOCOL_HOLTEK.md`](PROTOCOL_HOLTEK.md). Every 8-byte configuration
`SET_REPORT` packet in captures 01–92 (96 vendor transactions) decrypts with a
valid checksum using **`FB1570`**. The interrupt-OUT blocks are not encrypted.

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

Every action in captures 19–92 starts with the same handshake:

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

### 3.1 Captures 59–75: high DPI, profile switching and YO-YO/Marbles

All 17 files have the same transaction as captures 19–58: fifteen decrypted
feature commands in the order
`83, 03, 02, 01, 0b, 0c, 0d, 10, 10, 11, 12, 12, 12, 12, 08`, and eleven
interrupt-OUT blocks (two 24-byte colour blocks, one 8-byte DPI block and
eight 32-byte halves of the four `0x12` blocks). No capture contains `0x07`,
`0x04` or `0x8b`. The `0x02` argument is `01` in every one. The device is the
same `04d9:a09f`, bcdDevice `03.01`, interface 2, report 0; the new captures
enumerate at bus 3, address 2. The many input reports on endpoints `0x81` and
`0x82` belong to the mouse/keyboard HID interfaces and are unrelated
configuration traffic. For the target device the only class control requests
are the 15 `SET_REPORT`s (`wValue 0x0300`, `wIndex 2`, 8 bytes) and the one
`GET_REPORT` of the same report; there is no feature report on another report
ID or interface and no vendor-specific control request.

| File | Labelled change | Decrypted commands / OUT blocks |
|---|---|---|
| `59-dpi[2]-1500-to-24000[max].pcapng` | DPI stage 2: 1500 → 24000 | `0x11` block `0b 8f 1b 26 39 4c 8f 88`; `0x0b 02`; no `0x07` |
| `60-dpi[2]-24000[max]-to-16000.pcapng` | DPI stage 2: 24000 → 16000 | `0x11` block `0b 5f 1b 26 39 4c 8f 88` |
| `61-dpi[2]-16000-to-12000.pcapng` | DPI stage 2: 16000 → 12000 | `0x11` block `0b 8f 1b 26 39 4c 8f 88` (the same byte as 24000) |
| `62-dpi[2]-16000-to-1600.pcapng` | DPI stage 2: 16000 → 1600 | `0x11` block `0b 12 1b 26 39 4c 8f 88` |
| `63-change-profile-1-to-2-dpi-1600-to-6400.pcapng` | Profile 1 → 2, DPI 1600 → 6400 | `0x0b 06`; `0x02 01`; full transaction; DPI table `0b 12 …` |
| `64-change-profile-2-to-3-dpi-6400-to-22800.pcapng` | Profile 2 → 3, DPI 6400 → 22800 | `0x0b 08`; `0x02 01`; full transaction; DPI table `0b 12 …` |
| `65-lighting-wave-to-yoyo.pcapng` | Wave → YO-YO | `0x0d 09 ff 12`; `0x0c ff 00 00`; `0x0b 02` |
| `66-lighting-yoyo-intensity[low]-pulsation[slow]-fixcolor[red].pcapng` | YO-YO low, slow, fixed red | `0x0d 09 00 40`; `0x0c ff 00 00` |
| `67-lighting-yoyo-intensity[high]-pulsation[slow]-fixcolor[red].pcapng` | YO-YO high, slow, fixed red | `0x0d 09 ff 40` |
| `68-lighting-yoyo-intensity[low]-pulsation[fast]-fixcolor[red].pcapng` | YO-YO low, fast, fixed red | `0x0d 09 00 00` |
| `69-lighting-yoyo-intensity[high]-pulsation[fast]-loopcolor.pcapng` | YO-YO high, fast, loop colour | `0x0d 09 ff 02` |
| `70-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[red].pcapng` | YO-YO high, fast, fixed red | `0x0d 09 ff 00` |
| `71-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[green].pcapng` | YO-YO fixed colour → green | `0x0c 00 ff 00`; `0x0d 09 ff 00` |
| `72-lighting-yoyo-to-marbles-intensity[high]-pulsation[fast].pcapng` | YO-YO → Marbles high, fast | `0x0d 0a ff 00`; `0x0c 00 ff 00` |
| `73-lighting-yoyo-intensity[low]-pulsation[fast].pcapng` | Marbles low, fast (file name says yoyo) | `0x0d 0a 00 00` |
| `74-lighting-yoyo-intensity[low]-pulsation[slow].pcapng` | Marbles low, slow (file name says yoyo) | `0x0d 0a 00 04` |
| `75-lighting-yoyo-intensity[high]-pulsation[slow].pcapng` | Marbles high, slow (file name says yoyo) | `0x0d 0a ff 04` |

The `0x11` header stays `11 08 08` (eight stages, 8-byte table). The active
stage returns to `0x0b 02` for captures 65–75. Captures 63–64 are the only
profile-switch captures after 19–21; the only configuration byte that changes
relative to the default transaction is `0x0b` (`06`, then `08`). See §6.2,
§7.2 and §9 for the conclusions.

### 3.2 Captures 76–92: vendor Mouse-page settings (negative result)

Captures 76–92 change the controls on the official utility's **Mouse** page:

| Captures | Vendor control exercised | USB configuration result |
|---|---|---|
| 76–77 | Mouse move speed 6 → 1, then 1 → 11 | identical to capture 76 |
| 78 (three files) | Enhance pointer precision checked/unchecked, with move speed 11/6 | identical to capture 76 |
| 80 | Reset profile and apply | two transactions, both identical to capture 76 |
| 81–82 | Scroll speed 3 → 11, then 11 → 1 | identical to capture 76 |
| 83–86 | Scroll one page checked/unchecked, with scroll speed 1/9/3 | identical to capture 76 |
| 87–89 | Double-click speed 5 → 10, 10 → 0, 0 → 5 | identical to capture 76 |
| 90–92 | Key response 4 ms → 100 ms, 100 ms → 1 ms, 1 ms → 4 ms | identical to capture 76 |

Every listed action capture contains one complete 15-command vendor
transaction (capture 80 contains two), with the same 11 OUT blocks as capture
76. The feature reports and OUT blocks are **byte-for-byte identical** to
capture 76 across all 18 files. The only changes in the files are the labels
you supplied and unrelated HID input traffic on interfaces 0/1. The files
numbered 78 are three separate experiments; number 79 is absent. The full
per-file inventory is in [`CAPTURE_INVENTORY.md`](CAPTURE_INVENTORY.md).

Consequences:

- None of Mouse move speed, Enhance pointer precision, Scroll speed, Scroll
  one page, Double-click speed or Key response is carried on the USB
  configuration channel in these captures. In this vendor utility they are
  host/OS settings (or values the USB capture does not expose). The utility
  still rewrites the whole profile configuration when Apply is clicked, which
  is why a full transaction appears.
- No new command identifier appears: the command set is still
  `01 02 03 08 0b 0c 0d 10 11 12 83`. In particular these captures do **not**
  provide evidence for `0x04`, `0x07` or `0x8b`, and do not support the
  hypothesis that those identifiers encode mouse speed, scroll speed,
  double-click speed, key response or lift-off.
- The host equivalents already in the application are therefore correctly
  separated from firmware: KDE/KWin pointer acceleration (move speed),
  acceleration profile (enhance pointer precision), scroll factor (scroll
  speed) and the global double-click interval. They are not presented as
  mouse firmware and are not stored in a mouse profile.
- Scroll one page has no per-device KDE/KWin equivalent and remains
  unimplemented. Key response (1–100 ms) and lift-off/distance remain
  unimplemented because no USB command or payload is established for them.

## 4. Command map

| Command | Arguments observed | Meaning | Confidence |
|---|---|---|---|
| `0x83` | none (zeros) | read request; answer is read with GET_REPORT | Confirmed |
| `0x03` | six live token bytes | handshake echo | Confirmed |
| `0x02` | `01` in every action capture 01–92 | begin/profile prefix; still constant across profile switches 63–64 and all Mouse-page captures 76–92 | Confirmed constant; role unconfirmed |
| `0x01` | `01`,`02`,`04`,`08` | polling rate | Confirmed |
| `0x0b` | `01`..`08` | active DPI stage, 1-based | Confirmed |
| `0x0c` | `R G B` | fixed lighting colour | Confirmed |
| `0x0d` | `mode p1 p2` | lighting mode and parameters | Confirmed |
| `0x10` | index, length `0x18`, then OUT block | colour table (index 0 = cycle palette, index 1 = DPI stage colours) | Confirmed (indexes and data), index roles strongly suspected |
| `0x11` | stage count, length `0x08`, then OUT block | DPI table | Confirmed |
| `0x12` | index 1..4, length `0x40`, then two OUT blocks | button tables | Confirmed |
| `0x08` | `aa cc ee` | commit/persist | Confirmed |
| `0x8b` | none | exists in the vendor application's handshake routine; **absent as a command from every file 00–92** | Unverified |
| `0x04` | vendor-only | vendor encoder builds it from a profile field; absent as a command from every capture (gated by the vendor `Distance` setting). The byte value `04` does occur as payload data (for example lighting mode 4 and button-table bytes), which is unrelated to a command identifier | Unverified |
| `0x07` | vendor-only | vendor encoder builds a bitmask of DPI stages above 12000; absent as a command from every capture, including the 24000/16000 DPI captures 59–62 and the Mouse-page captures 76–92. The byte value `07` also occurs as ordinary payload data | Unverified |

No captured packet returns a configuration block, button table, DPI value,
lighting value or polling value. `0x83`/GET_REPORT returns only the six-byte
handshake token. There is no configuration read-back command in these
captures.

The target's only HID class requests are `SET_REPORT` (`bRequest 0x09`,
`wValue 0x0300`, report ID 0) and `GET_REPORT` (`bRequest 0x01`, same
`wValue`). No USB request code, HID report ID or feature command byte `0x04`,
`0x07` or `0x8b` appears in any of the 95 files. The byte values `0x04` and
`0x07` occur in the decrypted configuration payloads only as ordinary data
(for example lighting mode 4 and button-table bytes); `0x8b` does not occur
in those payloads at all. They are therefore not established as Report IDs,
and their use as vendor command identifiers remains unproven.

### 4.1 Protocol mapping table

| Feature | Command | Payload offset | Data type | Encoding | Evidence |
|---|---|---|---|---|---|
| Polling rate | `0x01` | data[0] | uint8 | `08`=125, `04`=250, `02`=500, `01`=1000 Hz | captures 22–25; vendor encoder |
| Active DPI stage | `0x0b` | data[0] | uint8 | 1-based stage, 1..stage count | captures 26–32 (03..08, then 04); capture 19 (02) |
| DPI stage count | `0x11` | data[0] | uint8 | 1..8 (3 and 8 captured) | captures 01–17 (03), 19–20 and 22–58 (08), 21 (03) |
| DPI table | `0x11` | data[1]=`08`, OUT block bytes 0..7 | uint8 per stage | DPI/100 through the 120-entry vendor table; values >12000 use the table at `step/2` | capture 19 default `0b 12 1b 26 39 4c 8f 88`; capture 18 `26`→`27` for 3200→3300; captures 59–62 `24000→8f`, `16000→5f`, `12000→8f`, `1600→12` |
| DPI stage colours | `0x10` index `01`, length `18` | header data[0]=`01`, data[1]=`18`; OUT block bytes 0..23 | 8 × 3 uint8 RGB | RGB triples, stage 1..8 in order | capture 19 default palette; capture 21 changed stage 2 `00ff00`→`006d0e` |
| Cycle-colour palette | `0x10` index `00`, length `18` | header data[0]=`00`, data[1]=`18`; OUT block bytes 0..23 | 8 × 3 uint8 RGB | fixed page palette; constant in all captures | every action capture 19–92, e.g. 19 frames 71–73 |
| Fixed lighting colour | `0x0c` | data[0..2] | 3 × uint8 RGB | R, G, B, 0..255 | captures 47–49 (`ff0000`→`00ff00`→`0000ff`) |
| Lighting mode | `0x0d` | data[0] | uint8 | 0..11 = Off, Standard, Breathing, Neon, Wave, Key reaction, Trailing, Drag, Slide, YO-YO, Marbles, Flying star | captures 17, 33–58, 65–75; vendor mode names |
| Lighting parameter 1 | `0x0d` | data[1] | uint8 | mode-dependent: intensity, pulsation, length, or inverted value | see §7.2 and captures 33–58, 65–75 |
| Lighting parameter 2 | `0x0d` | data[2] | uint8 | mode-dependent: colour mode, intensity, inverted length, inverted pulsation (high nibble + colour for YO-YO, byte for Marbles) | see §7.2 and captures 33–58, 65–75 |
| Commit/persist | `0x08` | data[0..2]=`aa cc ee` | 3 bytes | fixed commit | every capture, last command (capture 19 frame 107) |
| Handshake read request | `0x83` | all data zero | — | 8-byte encrypted packet | every capture, e.g. 19 frame 55 |
| Handshake token echo | `0x03` | data[0..5]=token | 6 bytes | echoes the GET_REPORT token | every capture, e.g. 19 frame 59; reply frame 58 |
| Begin/profile prefix | `0x02` | data[0] | uint8 | always `01`; unchanged by profile switches and Mouse-page actions | captures 19–92; semantics unconfirmed |
| Button table block | `0x12` | data[0]=index 1..4, data[1]=`40`; two OUT blocks of 32 bytes | 16 × 4 bytes | 4-byte function entries | captures 19–92; per-button captures 04–16. The app writes only block 1 and has no layer selector; buttons 12/13 are locked. |
| Vendor high-DPI masks | `0x07` (vendor only) | vendor-defined | uint8 bitmask | bit i set for a DPI stage above 12000 (vendor encoder) | **no capture**; not implemented; captures 59–62 high-DPI writes do not send it |

### 4.2 Captures 59–75 feature mapping

Report ID is 0 on interface 2 for every feature command
(`wValue=0x0300`, `wIndex=2`, 8-byte feature report). "Confirmed" below means
the byte interpretation is fixed by the captures; it does not mean the
physical mouse was tested with this application's write.

| Feature | Capture | Command / report ID | Payload changes | Interpretation | Confidence |
|---|---|---|---|---|---|
| High DPI value | 59–62 | `0x11`, report 0 | Stage 2 OUT byte: `8f`, `5f`, `8f`, `12` for 24000, 16000, 12000, 1600 | DPI/100 lookup, halved above 12000; full 100–24000 range; no extra command | Confirmed wire bytes; exact device interpretation needs hardware test |
| DPI stage selection | 59–64 | `0x0b`, report 0 | data[0] `02`, `02`, `02`, `02`, `06`, `08` | 1-based active DPI stage; profile switches 63–64 select the profile's stage | Confirmed |
| DPI stage count | 59–75 | `0x11` data[0] | `08` in every capture | Stage count 8 | Confirmed |
| Fixed lighting colour | 65–75 | `0x0c`, report 0 | `ff 00 00` in 65–70, `00 ff 00` in 71–75 | R, G, B | Confirmed |
| YO-YO effect | 65–71 | `0x0d` mode `09`, report 0 | `09 00 40` (66), `09 ff 40` (67), `09 00 00` (68), `09 ff 02` (69), `09 ff 00` (70, 71) | data[1]=brightness; data[2]=(4−speed)<<4 \| colour mode | Confirmed |
| Marbles effect | 72–75 | `0x0d` mode `0a`, report 0 | `0a ff 00` (72), `0a 00 00` (73), `0a 00 04` (74), `0a ff 04` (75) | data[1]=brightness; data[2]=4−speed | Confirmed |
| Profile switching | 63–64 | Full 15-command vendor transaction; `0x02 01` unchanged | Only `0x0b` changes (`06`, `08`); DPI table and all other blocks stay default | Vendor profile switch rewrites the profile configuration; no onboard selector demonstrated | Confirmed transaction; no selector |
| Profile configuration | 63–64 | Full transaction (`0x02`, `0x01`, `0x0b`, `0x0c`, `0x0d`, `0x10`×2, `0x11`, `0x12`×4, `0x08`) | Complete profile written; only the active stage differs | Profile contents are written as configuration; the mouse has no read-back | Confirmed write; persistence unverified |
| High-DPI mask | none 59–62 | `0x07` absent | No additional command | Not used by the official driver for the captured high-DPI writes | Confirmed absent; role of 0x07 still unknown |
| Onboard profile selector | none 19–92 | No such command | `0x02` stays `01` | No selector value demonstrated | Unknown / not demonstrated |

### 4.3 Vendor Mouse-page settings (76–92)

All captures 76–92 send the same full transaction as capture 76. There is no
payload field, report ID or command that varies with the named Mouse-page
setting:

| Vendor control | Captures | USB request / report ID | Payload mapping | Confidence |
|---|---|---|---|---|
| Mouse move speed | 76–77 | same configuration transaction; report 0 | none; bytes identical | Confirmed absent from the USB configuration channel |
| Enhance pointer precision | 78 (three files) | same configuration transaction; report 0 | none; bytes identical | Confirmed absent |
| Scroll speed | 81–82, 84, 86 | same configuration transaction; report 0 | none; bytes identical | Confirmed absent |
| Scroll one page | 83–86 | same configuration transaction; report 0 | none; bytes identical | Confirmed absent |
| Double-click speed | 87–89 | same configuration transaction; report 0 | none; bytes identical | Confirmed absent |
| Key response (1–100 ms) | 90–92 | same configuration transaction; report 0 | none; bytes identical | Confirmed absent |
| Lift-off / distance | none | none captured | unknown | Unknown; the vendor `Distance` setting was 0 throughout |

The values are therefore host/OS settings in this vendor utility, not firmware
fields. The application exposes KDE/KWin equivalents for move speed, pointer
acceleration, scroll speed and double-click interval, clearly separated from
firmware. It does not invent firmware writes for any of them.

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
`3300→0x27`, `12000→0x8f` and `22800→0x88`. Captures 59–62 add direct
evidence for the high path:

| Capture | Stage 2 DPI | Captured `0x11` block |
|---:|---:|---|
| 59 | 24000 | `0b 8f 1b 26 39 4c 8f 88` |
| 60 | 16000 | `0b 5f 1b 26 39 4c 8f 88` |
| 61 | 12000 | `0b 8f 1b 26 39 4c 8f 88` |
| 62 | 1600 | `0b 12 1b 26 39 4c 8f 88` |

The official driver's 1500→24000 and 16000→1600 transitions use exactly the
same fifteen commands and eleven OUT blocks as every other action. **No
`0x07` (or `0x04`) command is sent** in captures 59–62. The vendor
application's separate high-range mask command therefore does not participate
in the captured high-DPI transitions, and this application implements the
full 100–24000 DPI range using the `0x11` table alone, including changes that
cross the 12000 boundary.

The encoding is still ambiguous by itself: `12000` and `24000` both produce
`0x8f`, and `8000` and `16000` both produce `0x5f`, because the value above
12000 is halved before the lookup. A software read of one table byte could
not distinguish the two, but the firmware offers no configuration read-back,
so the application does not attempt to. The `0x07` mask remains absent from
every capture and is not sent. Whether the mouse applies the exact requested
high value (rather than the aliased low value) must still be checked on
physical hardware.

The requested high-DPI values are covered as follows:

| DPI | Evidence | Status |
|---:|---|---|
| 8,000 | no direct capture; vendor table entry 80 is `0x5f`, the byte directly captured for 16,000 | Probable, from the vendor encoder and the confirmed alias; the application accepts it |
| 12,000 | captures 59–61 | Confirmed wire byte; exact device behavior needs a hardware test |
| 16,000 | capture 60 | Confirmed wire byte; exact device behavior needs a hardware test |
| 24,000 | capture 59 | Confirmed wire byte; the alias with 12,000 needs a hardware test |
| 32,000 | no capture; after the vendor's halving step the index would be outside the 120-entry table | **Not supported/demonstrated**; the application rejects values above 24,000 |

Extending the encoder to 32,000 DPI would require a separate capture or vendor
code path showing the additional field. The captured protocol and the vendor
table do not provide one, so the application does not extrapolate.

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

Captures 71–75 repeat this command independently of the mode: the fixed
colour changes from `ff 00 00` to `00 ff 00` while YO-YO/Marbles are active.
The RGB bytes are three 0–255 channels, not a packed colour or a per-zone
array.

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
| 9 | YO-YO | intensity | low nibble colour mode (`00`/`02`), high nibble `4-pulsation` | 55, 65–72 |
| 10 | Marbles | intensity | `4-pulsation` | 56, 72–75 |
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
  `09 ff 02`; the encoder puts the inverted pulsation in the high nibble
  (`4 - 4 = 0`) and the colour mode in the low nibble.
- capture 56 `marbles ... intensity high, pulsation fast` gives `0a ff 00`;
  the encoder uses data[2] for the inverted pulsation (`4 - 4 = 0`).
- capture 57 `flying star ... intensity high` gives `0b ff 02`.
- captures 65–75 exercise the pulsation control for YO-YO and Marbles and
  confirm the field: capture 65 switches Wave (speed 3, brightness 255) to
  YO-YO and sends `0d 09 ff 12`. The high nibble `1` is `4 - 3`, so YO-YO
  reads the **pulsation** field, not the hidden length field (which was 2 and
  would have produced `22`). Captures 66/68 (slow/fast) produce high nibbles
  `4`/`0`; captures 69–71 show the low nibble and fixed colour; captures
  72–75 show Marbles sending the same inverted pulsation directly in data[2]:
  `0a ff 00` (fast high), `0a 00 00` (fast low), `0a 00 04` (slow low),
  `0a ff 04` (slow high). Files 73–75 are named "yoyo" but their mode byte is
  `0x0a` (Marbles); the mode byte is authoritative.

In captures 35/36 the Wave pulsation field itself is `0` at the "slow" end and
`4` at the "fast" end. YO-YO and Marbles therefore transmit `4 - pulsation`.
The vendor UI exposes the pulsation control for these two modes and hides the
length control; the wire evidence now agrees with the UI. The application
shows the speed control for modes 9 and 10 and does not show or send a length
field for them.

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
  (reset), 20 (create profile), 21 (switch profile), 63 and 64 (profile
  1→2→3) do not change the argument. It is therefore strongly suspected to be
  a begin/config prefix, but a distinct onboard profile selector was not
  demonstrated and the argument is not treated as a selector. This
  application omits `0x02` from feature writes so it does not address an
  unknown profile. This is one of the reasons the feature-only transaction
  remains unverified.
- **`0x04` and `0x07`** appear in the installed official application's encoder
  but as commands in no capture, including the high-DPI captures 59–62 and the
  Mouse-page captures 76–92. The application reads its `Distance` setting;
  with the captured installation
  (`Distance=0`) those paths are skipped in the vendor application. `0x07` in
  the vendor code builds a mask of DPI stages above the sensor's native range
  (for sensor 3311, above 12000 DPI). It is not sent by this application. The
  24000/16000/12000 DPI captures show that the official driver's observed
  high-value transitions do not use it; a capture with `Distance!=0` would be
  needed to establish when the vendor does use it.
- **`0x8b`** appears in the downloaded vendor application's handshake routine
  but as a command in no supplied capture (00–92). It also does not appear as
  a byte in the decrypted configuration payloads. No implementation or claim
  is made for it.
- No debounce, lift-off, sleep, sensor, motion, macro or factory-reset command
  is present in captures 00–92. Captures 90–92 change the vendor's Key
  Response setting and still contain no such command or payload change.

The application enforces the captured command set in
`internal/holtek/protocol.go`: `Command`/`CommandWithKey` reject any
identifier outside the capture allow-list with `ErrUnconfirmedCommand`. The
low-level `BuildPacket`/`Encrypt` helpers remain usable for decoding and
known-vector tests. A future feature that needs a new command must first add
capture evidence and update the allow-list.

## 9. Profiles and persistence

Captures 19–21 and 63–64 exercise the vendor software's local profile
operations:

- **19 reset profile** — the written configuration is the default state
  (polling 1000, active DPI stage 2, DPI table
  `0b 12 1b 26 39 4c 8f 88`, lighting `04 03 ff`, default cycle palette,
  default DPI colours).
- **20 create new profile** — writes the same default blocks.
- **21 switch profile** — writes a different stored profile: polling `01 02`
  (500 Hz), lighting `01 ff 02`, DPI colour table with second stage
  `006d0e`, DPI table `1b 26 32 4c 53 4c 8f 88`, header stage count `03`, and
  different button tables.
- **63 switch profile 1 → 2, DPI 1600 → 6400** — the full transaction is
  written again; the only changed configuration byte is `0x0b 06` (the
  profile's active DPI stage). The DPI table stays
  `0b 12 1b 26 39 4c 8f 88`.
- **64 switch profile 2 → 3, DPI 6400 → 22800** — again only `0x0b` changes,
  to `08`; the DPI table and every other block stay the same.
- **80 reset profile and apply** — two identical full transactions, both
  byte-identical to capture 76. No profile selector or extra command appears.
- **76–92 Mouse-page actions** — every action rewrites the same full
  transaction as capture 76. The vendor's `0x02` argument stays `01`; no
  profile index, profile bank or Mouse-page value is transmitted.

The `0x02` prefix stayed `01` in all five original profile captures and in all
Mouse-page captures. Captures 63–64 add no command and
no selector byte: switching the vendor application's profile causes it to
rewrite the selected profile's configuration, and the captured profiles
differed only in the active DPI stage. The device protocol therefore still
has no demonstrated onboard-profile selector or profile-bank index. The
mouse itself has no configuration read-back. The application's profiles are
local, and switching them writes nothing until the user explicitly applies a
feature or a button table. This is why a profile switch cannot be represented
as a single device command and why the application never rewrites unrelated
profiles as a side effect of editing one.

The captures demonstrate at least three host profiles (1, 2 and 3), but the
protocol exposes no profile count or read-back. The application therefore does
not claim a device-side profile count and imposes no protocol limit on its
local profiles. A vendor profile switch is one full configuration transaction
(15 feature commands and 11 OUT blocks), not a single selector command.
Every captured switch ends with the same `0x08 aa cc ee` commit; there is no
separate "save profile" command in the protocol.

The `0x08` commit is the only persistence-related command observed. The
captures stop immediately after the commit; they do not include a power cycle
or reconnect. Persistence after reconnecting must be verified on hardware.

Lighting (`0x0c`, `0x0d`), DPI (`0x0b`, `0x10`, `0x11`), polling (`0x01`) and
the button tables all travel in the same full transaction, so the vendor
application treats them as one profile's configuration. Captures 63–64 switch
profiles but keep the same lighting and DPI table, so they do not prove
whether the mouse stores each profile's lighting separately or applies it
globally; the protocol has no read-back with which to separate the two. The
application stores all of these fields per local profile and writes only the
selected feature's blocks when the user applies it.

## 10. Device response format

- `SET_REPORT` has no data reply; only transfer completion is known.
- `GET_REPORT` after the `0x83` request returns the eight-byte token reply.
  Its plaintext is `83 <token[0..5]> 00`; the normal checksum is not valid.
- No other response, acknowledgement or read-back appears in captures 19–92.
- The application labels every successful feature write as **transfer
  completed — unverified**. A successful USB transfer is not proof that the
  mouse accepted or persisted a value.

## 11. Evidence and confidence matrix

| Feature | Capture evidence | Command | Confidence | Implementation |
|---|---|---|---|---|
| Polling rate | 22–25 (all four options) | `0x01` | Confirmed (value map) | feature write implemented; hardware not tested |
| Active DPI stage | 19, 26–32, 32 | `0x0b` | Confirmed | implemented |
| DPI value coding | 18 (3200→3300), 19 default table, 59–62 (high values) | `0x11` | Confirmed at observed points; full lookup table from vendor app | implemented for the full 100–24000 range; range crossing allowed |
| DPI stage count | 01–17, 19–21, 22–92 | `0x11` header data[0] | Confirmed (3/8) | implemented |
| DPI stage colours | 19, 21; vendor profile data | `0x10` index 1 | Confirmed block; role strongly suspected | implemented |
| Cycle palette | all captures constant | `0x10` index 0 | Confirmed constant; editor not evidenced | preserved, not written |
| Fixed lighting colour | 47–49 | `0x0c` | Confirmed | implemented |
| Lighting modes and parameters | 17, 33–58, 65–75 | `0x0d` | Confirmed for captured combinations; vendor switch for all 12 | implemented; YO-YO/Marbles use the speed/pulsation field |
| Lighting on/off | 37 (mode 0) | `0x0d` | Confirmed | implemented |
| Lighting speed / pulsation | 33–36, 43–45, 55, 65–75 | `0x0d` data[1] or data[2] | Confirmed per mode | implemented; YO-YO and Marbles invert the 0–4 speed field |
| YO-YO | 55, 65–71 | `0x0d` mode 9 | Confirmed brightness, speed, colour mode | implemented |
| Marbles | 56, 72–75 | `0x0d` mode 10 | Confirmed brightness and speed | implemented |
| Commit | every transaction | `0x08 aa cc ee` | Confirmed | used by all writes |
| Begin/profile prefix | every transaction 19–92 | `0x02 01` | Confirmed constant; semantics unconfirmed | omitted by feature writes |
| High-DPI range flag | vendor app only | `0x07` (vendor) | Unverified; absent from 59–62 and 76–92 | not implemented; high DPI uses the standard table |
| Profile selector | none; 63–64 still send `0x02 01` | — | No selector demonstrated | local profiles only; no onboard selector |
| Other vendor commands | vendor app only | `0x04`, `0x8b` | Unverified; absent from 00–92 | not implemented; blocked by the command allow-list |
| Mouse move speed | 76–77 | none: configuration byte-identical to 76 | Confirmed host-level in the vendor utility | KDE/KWin pointer acceleration; not firmware |
| Enhance pointer precision | 78 (three files) | none: configuration byte-identical to 76 | Confirmed host-level | KDE/KWin acceleration profile; not firmware |
| Scroll speed | 81–82, 84, 86 | none: configuration byte-identical to 76 | Confirmed host-level | KDE/KWin scrollFactor; not firmware |
| Scroll one page | 83–86 | none: configuration byte-identical to 76 | Confirmed host-level | not implemented; no per-device KDE/KWin equivalent |
| Double-click speed | 87–89 | none: configuration byte-identical to 76 | Confirmed host-level | KDE global DoubleClickInterval; not firmware |
| Key response | 90–92 | none: configuration byte-identical to 76 | Unknown as a firmware value; host-level in the vendor utility | not implemented |
| Lift-off / distance | none | none | Unknown | not implemented; vendor `Distance` was 0 |
| 32,000 DPI | none | none | Not demonstrated | rejected; the vendor table plus halving covers at most 24,000 |
| Configuration read-back | none | — | Absent | not implemented; explicitly reported unavailable |

## 12. What is still needed for full confidence

1. A controlled capture in which the official driver or a USB proxy changes
   one polling-rate, DPI or lighting value and sends only that feature's
   commands, proving whether the minimal transaction is accepted.
2. A capture with `Distance` set to a non-zero value to establish when the
   vendor's `0x04`/`0x07` commands are used. Captures 59–62 already show
   that the observed high-DPI writes (up to 24000 DPI) do not use them, and
   captures 76–92 show that the Mouse-page settings do not use them either.
3. A capture of the vendor handshake that includes `0x8b` if that command is
   required by some firmware revisions.
4. Physical tests: DPI cursor sensitivity at several stages including values
   8,000, 12,000, 16,000 and 24,000 DPI (and an explicit test of whether 24,000
   differs from 12,000), DPI +/− behaviour after writing a stage, polling rate
   measured from evdev, every lighting mode, the YO-YO/Marbles speed field,
   RGB/brightness/length, and reconnect persistence. 32,000 DPI is not
   supported by the captured encoder and is not a test target.
5. A configuration read-back capture, if one exists; none is present in the
   supplied set.
6. The Mouse-page controls are already resolved as host-level by captures
   76–92. No further capture is needed for them unless the vendor utility is
   shown to store one of them in the mouse through a different firmware path.

The implementation and test fixtures are in `internal/holtek/features.go`,
`internal/holtek/feature_writer.go`, `internal/holtek/features_test.go`,
`internal/holtek/capture_test.go`, `internal/store`, `internal/device` and
`internal/app`. The capture test decrypts the actual USBPcap files in
`./usbpcap` and compares the captured `0x0d`/`0x11` payloads with the
implementation.
