# USB protocol

This is the authoritative protocol record for the SOLAKAKA SM809 Wired target
(`04d9:a09f`, bcdDevice `03.01`) and compatible OEM mice that use the same
Holtek configuration interface.

The record is based on:

- 95 official Windows driver USBPcap files in `usbpcap/` (numbers 00–93; 79 is
  missing and 78 appears three times);
- the HID descriptors read from the attached target;
- the Argus reference project; and
- the tests in `internal/holtek`.

Where a finding is additionally supported by the installed official Windows
application, that is stated explicitly. Its `Data.ini` declares
`VID=04D9`, `PID=A09F`, `Sensor=3311`, `DPI=8` and `Password=FB1570`. The
vendor application is not part of the capture set and is used only as
supporting evidence; the command table was cross-checked against the
captured bytes.

The complete file inventory and the early 00–18 evidence are in
[captures.md](captures.md). Physical verification status is in
[../hardware/README.md](../hardware/README.md) and
[../hardware/verification.md](../hardware/verification.md).

The protocol record deliberately separates what was observed from what was
inferred. The confidence labels used below are:

- **Confirmed** — directly observed in the supplied captures, or reproduced by
  independent captured packets/tests.
- **Strongly suspected** — consistent with all captures and the vendor
  application, but not isolated by a labelled capture.
- **Unverified** — a vendor code path or UI value exists, but no supplied
  capture proves its wire behaviour.

The Beken `04f3:026e` SM809/SM809 Pro protocol is a different chip and is not
used by this project.

## 1. Target and interfaces

| Property | Value |
|---|---|
| USB ID | `04d9:a09f` |
| Manufacturer / product strings | `E-Signal` / `USB Gaming Mouse` |
| bcdDevice | `03.01` |
| Configuration interface | HID interface 2, vendor usage page |
| Feature report | report ID 0, 8 bytes, `SET_REPORT`/`GET_REPORT` |
| Output report | 32 bytes on interrupt OUT endpoint `0x03` |
| Input endpoint on interface 2 | none |
| Interface 2 endpoint | `0x03`, interrupt, 64-byte maximum packet, bInterval 4 |

The attached device has three HID interfaces:

| Interface | Purpose | Input endpoint | Kernel driver |
|---|---|---|---|
| 0 | Normal mouse (boot-compatible input report) | `0x81`, 16 bytes | `usbhid` |
| 1 | Keyboard, consumer and vendor input reports | `0x82`, 32 bytes | `usbhid` |
| 2 | Vendor configuration channel | none | none |

Because interface 2 has no input endpoint, Linux does not create a
`/dev/hidraw` node for it and `usbhid` does not bind it. This project opens
the USB device node through USBFS and claims interface 2. It never detaches or
claims interfaces 0 and 1.

The expected 28-byte interface-2 HID report descriptor is:

```text
06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08 95 20 09 21 91 02
09 22 95 08 b1 02 c0
```

It declares a 32-byte output report and an 8-byte feature report, with no
report IDs. The compatibility gate compares this descriptor byte-for-byte
after opening interface 2. A matching VID/PID alone is not sufficient: several
OEM mice share `04d9:a09f`. The target's HID class descriptor declares a
report-descriptor length of 28 for interface 2.

## 2. Transfers

### 2.1 Feature reports

The reference and all target captures use feature report 0:

```text
SET_REPORT  bmRequestType=0x21  bRequest=0x09
            wValue=0x0300  wIndex=2  wLength=8

GET_REPORT  bmRequestType=0xA1  bRequest=0x01
            wValue=0x0300  wIndex=2  wLength=8
```

`wValue` high byte `0x03` selects a Feature report; the low byte is report
ID 0. The 8-byte feature payload is the encrypted packet described below.
The reference waits about 30 ms between configuration transfers; the captured
driver shows a similar pace, and this project uses 30 ms.

### 2.2 Output reports

Endpoint `0x03` has a 64-byte maximum packet, but the official driver sends
32-byte transfers. A 64-byte button table is split into two consecutive
32-byte reports. Smaller blocks (24-byte colour tables and the 8-byte DPI
table) are sent as one 32-byte report with the remaining bytes zero-filled.
Output block data is not encrypted.

### 2.3 Read handshake

Before each configuration transaction the driver performs:

```text
SET_REPORT  packet 83 00 00 00 00 00 00 7c
GET_REPORT  -> wire 25 28 f5 ff 04 fa f6 ee
               plaintext 83 02 0f f2 40 00 00 00
SET_REPORT  packet 03 02 0f f2 40 00 00 b9
```

The handshake reply has an invalid protocol checksum (its last byte is
`0x00`). It carries a six-byte token, not configuration data. The vendor
driver echoes the token with command `0x03`.

The token is live device state. The attached target has been observed with
`02 0f f2 00 00 00` and, on a later read-only run, with
`02 0f f2 40 00 00`. The application therefore always echoes the token it just
read and never hardcodes the captured token. See
[../hardware/verification.md](../hardware/verification.md) for both runs.

This is the only read traffic in the captures. It is not a button-table or
settings read-back.

### 2.4 Read and write operations

- **Read-only operation:** HID `GET_REPORT` for report 0. After the `0x83`
  request it returns the cipher token; without that request the result is not
  configuration. The `0x83` request itself is transferred with `SET_REPORT`
  but is a read-request command, not a configuration write.
- **Write operation:** `SET_REPORT` with any configuration command after the
  handshake, and interrupt-OUT block transfers. The token echo (`0x03`), the
  configuration commands and the `0x08` commit are all writes.
- **No read-back:** there is no captured read command for the button table,
  DPI, polling or lighting state. GET_REPORT is not a configuration read.

Feature-report writes are configuration writes. This implementation only sends
commands in the captured allow-list and only through the explicit apply paths.
Do not send an undocumented `SET_REPORT` to a physical device, and do not treat
the `0x83` read request or `GET_REPORT` as a way to back up current settings.

## 3. Packet format and cipher

The 8-byte plaintext packet is:

```text
[cmd] [d1 d2 d3 d4 d5 d6] [checksum]
checksum = (0xFF - cmd - d1 - d2 - d3 - d4 - d5 - d6) & 0xFF
```

The cipher (ported from the Argus reference) is:

1. Permute bytes: `[b5, b4, b7, b6, b1, b0, b3, b2]`.
2. XOR bytes 1–6 with the six-byte ASCII key.
3. Treat the eight bytes as a big-endian 64-bit value and rotate left by 3
   bits.
4. Add (mod 256) `[25 f6 e4 76 47 54 e6 76]` bytewise.

The inverse is implemented for decoding captured responses:

1. Subtract the add constants.
2. Rotate the 64-bit value right by 3.
3. XOR bytes 1–6 with the key.
4. Undo the permutation.

### 3.1 Keys

- **Target key: `FB1570`** — recovered from the official-driver captures. Every
  15-command transaction in the 94 action captures decrypts with a valid
  checksum using this key.
- **Argus reference key: `FB1313`** — published for a different `04d9:a09f`
  firmware build. It decrypts the Argus test vectors but not the target
  packets. The application tries the target key first and uses the Argus key
  only as an explicit probe fallback when the read handshake shows that the
  device accepts it.

Target-key vectors:

```text
plain 83 00 00 00 00 00 00 7c    wire 27 27 d5 ff f4 f5 66 76
plain 03 02 0f f2 40 00 00 b9    wire 25 2d bd ff 00 fa f6 ee
plain 12 01 40 00 00 00 00 ac    wire 27 2d 55 ff e8 7d 68 76
plain 08 aa cc ee 00 00 00 93    wire 27 2c 6d 02 40 52 dc d6
```

Argus-key vectors (interoperability tests, not target evidence):

```text
plain 83 00 00 00 00 00 00 7c    wire 27 27 d5 ff e4 e5 7e 76
plain 03 e7 00 72 40 08 5c ff    wire 65 2b cf e4 e8 e6 ee 76
plain 00 aa dd 3b 62 00 00 db    wire 26 1a ad 02 10 dc 2c 5e
```

## 4. Vendor transaction order

The official driver writes the whole known configuration on every action. In
captures 19–93 it follows this order:

| Order | Command | Meaning |
|---:|---|---|
| 1 | `83` + GET_REPORT + `03` | read request, token read, token echo |
| 2 | `02 01` | begin/profile prefix (role unconfirmed) |
| 3 | `01 <rate>` | polling rate |
| 4 | `0b <stage>` | active DPI stage |
| 5 | `0c <R G B>` | fixed lighting colour |
| 6 | `0d <mode p1 p2>` | lighting |
| 7 | `10 00 18` + 24 bytes | cycle-colour palette |
| 8 | `10 01 18` + 24 bytes | DPI-stage colours |
| 9 | `11 <count> 08` + 8 bytes | DPI table |
| 10–13 | `12 01..04 40` + 64 bytes each | four button tables |
| 14 | `08 aa cc ee` | commit |

Every complete transaction therefore has 15 feature-report commands and 11
interrupt-OUT blocks. Captures 19 and 80 contain two transactions each; the
other action captures contain one. The early capture inventory is in
[captures.md](captures.md).

Capture 93 is the button-10 capture formerly numbered 12. Its content did not
change when it was renumbered; it contains the same 15-command transaction as
the other button captures.

The application deliberately writes only the blocks belonging to the selected
feature. Every such write still starts with the handshake and ends with the
`08 aa cc ee` commit, but it omits the vendor's `02` prefix and unrelated
blocks. Minimal-write acceptance is not established by the captures and has
not been tested on physical hardware.

## 5. Command map

| Command | Arguments observed | Meaning | Confidence |
|---|---|---|---|
| `0x83` | all zeros | read request; answer is read with GET_REPORT | Confirmed |
| `0x03` | six live token bytes | handshake echo | Confirmed |
| `0x02` | `01` in every captured transaction | begin/profile prefix; unchanged by profile switches and Mouse-page actions | Confirmed constant; role unconfirmed |
| `0x01` | `01`, `02`, `04`, `08` | polling rate | Confirmed |
| `0x0b` | `02`–`08` (permitted range 1–8) | active DPI stage, 1-based | Confirmed |
| `0x0c` | `R G B` | fixed lighting colour | Confirmed |
| `0x0d` | `mode p1 p2` | lighting mode and parameters | Confirmed |
| `0x10` | index, length `0x18`, then an OUT block | colour tables; index 0 is the cycle palette, index 1 the DPI-stage colours | Confirmed data; index roles strongly suspected |
| `0x11` | stage count, length `0x08`, then an OUT block | DPI table | Confirmed |
| `0x12` | index 1–4, length `0x40`, then two OUT blocks | button tables | Confirmed |
| `0x08` | `aa cc ee` | commit/persist | Confirmed |
| `0x8b` | none | exists in the vendor application's handshake routine; absent from every capture | Unverified |
| `0x04` | vendor-only | vendor encoder builds it from a profile field; gated by the vendor `Distance` setting; absent from every capture | Unverified |
| `0x07` | vendor-only | vendor encoder builds a mask of DPI stages above 12000; absent from every capture, including the 24000/16000 DPI captures 59–62 | Unverified |

The byte values `0x04` and `0x07` occur inside decrypted payloads as ordinary
data (for example lighting mode 4 and button-table bytes). `0x8b` does not
occur in the configuration payloads. None is established as a report ID.

No captured packet returns a configuration block, button table, DPI value,
lighting value or polling value. `0x83`/GET_REPORT returns only the six-byte
token.

The vendor encoder's `0x07` mask would have bit *i* set for a stage above the
sensor's native range (for sensor 3311, above 12,000 DPI). It is not sent by
this application, and no capture exercises it.

The target's only HID class requests are `SET_REPORT` and `GET_REPORT` on
report 0. No other report ID or vendor-specific control request appears.

## 6. Button table

### 6.1 Layout and blocks

The vendor writes four 64-byte blocks with `0x12` indices 1–4. Each block is
16 entries of 4 bytes:

```text
[function byte 0] [byte 1] [byte 2] [byte 3]
```

Per-button captures edit only block 1. Blocks 2–4 remain byte-identical in all
available captures, so their roles are not established by target evidence.
Their data is preserved in the protocol record but is not exposed by this
application.

The low-level writer accepts block indices 1 and 2 for legacy compatibility.
The application itself always writes block 1; there is no layer selector in
the UI, API or profile model. Blocks 3 and 4 have no application write path.

The application's button-table sequence is:

```text
0x83 read request -> GET_REPORT -> verify the token reply with the detected key
0x03 echo of the six token bytes
0x12 <block> 0x40 -> two 32-byte OUT transfers with the 64-byte table
0x08 aa cc ee commit
```

It does not send `0x02`, `0x01`, `0x0b`, `0x0c`, `0x0d`, `0x10`, `0x11` or the
other `0x12` blocks. The DPI, polling and lighting writers use their own
feature subsets and the same handshake and commit.

### 6.2 Physical button to block-1 slot mapping

The mapping is derived from per-button capture labels and the edited block-1
entries:

| Physical button | Block-1 slot |
|---:|---:|
| 12 (Left Click) | 1 |
| 13 (Right Click) | 2 |
| 14 (Middle Button) | 3 |
| 15 (DPI +) | 4 |
| 16 (DPI −) | 5 |
| 1 | 6 |
| 2 | 7 |
| 3 | 8 |
| 4 | 9 |
| 5 | 10 |
| 6 | 11 |
| 9 | 12 |
| 7 | 13 |
| 8 | 14 |
| 10 | 15 |
| 11 | 16 |

Buttons 1–3, 5–11 and 14–16 have a direct write difference in their own
captures. Button 4 is the exception: its capture already contains the new
action in slot 9, so its association relies on the capture label and the
untouched block-3 table. Buttons 12 and 13 have no per-button captures; they
are the locked Left/Right Click entries identified by the captured default
tables. This mapping is capture-derived; it was not established by pressing
those buttons through this application.

The target captures label physical button 4 as Forward with the untouched
value `01 00 f4`, and physical button 9 as Backward with `01 00 f3`. These are
the reverse of the Argus reference labels, so this project defines
`Forward = 01 00 f4 00` and `Back = 01 00 f3 00`.

### 6.3 Defaults and protected clicks

The application's default button table is the block-1 table from capture 19
(“reset profile”). That capture is a vendor write, not a read-back from the
mouse. The attached device cannot be read, so the table is an application-side
default.

| Button | Default function | Block-1 code |
|---:|---|---|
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

The `Button N` defaults for 2/3/5/6/7/8 are the keyboard-usage entries the
official driver labels that way.

Buttons 12 and 13 are enforced as fixed Left Click and Right Click assignments
by `holtek.ValidateForWrite`. Profile save, import, reset and the HTTP API
reject a table that changes them. Older local profiles are repaired when they
are loaded. The GUI marks both buttons as locked.

The table must also retain at least one documented click and at least one
left/right/middle click. This is stricter than the Argus reference's simpler
“any entry with first byte `0x01`” check.

Earlier builds stored the Argus reference defaults, which differ from this
target's factory table. Profiles from those builds are migrated on load: an
untouched Argus-era table is replaced by the captured SM809 table, while
user-modified tables are preserved.

### 6.4 Button function encodings

The following encodings are linked to concrete target captures or to the
captured factory table:

| Category | 4-byte code | Meaning |
|---|---|---|
| Mouse | `01 00 f0 00` | Left click |
| Mouse | `01 00 f1 00` | Right click |
| Mouse | `01 00 f2 00` | Middle click |
| Mouse | `01 00 f4 00` | Forward |
| Mouse | `01 00 f3 00` | Backward |
| Keyboard | `00 01 06 00` | Ctrl+C (copy) |
| Keyboard | `00 01 19 00` | Ctrl+V (paste) |
| Keyboard | `00 01 04 00` | Ctrl+A (select all) |
| Keyboard | `00 08 07 00` | Win+D (show desktop) |
| Keyboard | `00 00 1f 00` … `00 00 25 00` | Captured keyboard usages 2, 3, 5, 6, 7, 8 |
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
| Rapid fire | `0a f0 02 00` | One observed rapid-fire form |

The rest of the action catalog comes from the Argus function table. The
per-action evidence strings are returned by `/api/all` in the `evidence` field
of each action; the web UI currently displays only the labels. Entries whose
effect has not been exercised on this target must not be presented as verified
device behaviour.

The Argus-derived catalog also includes polling-rate cycle/+/- entries
(`05 00 03 00`, `05 00 01 00`, `05 00 02 00`) and lighting-mode cycle
(`0b 00 00 00`). Those encodings are not confirmed by a target capture and are
labelled as reference evidence.

Unknown entries in a profile are preserved and are not interpreted. The
action catalog does not offer unknown codes as new assignments.

## 7. DPI

### 7.1 Stage count and active stage

- `0x11` header data[0] is the DPI stage count. It is `03` in captures 01–17,
  21 and 93, and `08` in captures 18–20 and 22–92.
- `0x0b` data[0] is the active DPI stage, 1-based. Captures 26–32 change this
  byte to `03`, `04`, `05`, `06`, `07`, `08`, and then `04`. Capture 19's
  default profile has active stage `02`.
- The active stage must be within `1..stageCount`.
- The vendor profile has per-stage enable flags, but the sensor-3311 encoder
  does not send them in the `0x11` block, and this application does not expose
  them.

Captures 26–32 are the seven “DPI profile” transitions. They change the active
stage and captured labels identify the corresponding values (1600, 2400, 3200,
4800, 6400, 12000, 22800 DPI). The table itself stays at the default values.

### 7.2 DPI value encoding

The eight bytes of `0x11` are one code per stage. No independent X and Y
values appear in the block or the sensor-3311 vendor encoder. Capture 18
(3200 → 3300 DPI) changes byte 1 from `0x26` to `0x27`; the default capture 19
table is:

```text
0b 12 1b 26 39 4c 8f 88
```

The vendor application (sensor 3311 branch of its encoder) computes each byte
as follows:

1. `step = DPI / 100` (the UI uses 100-DPI steps, range 100–24,000).
2. If `step > 120` (`DPI > 12,000`), use `step = step / 2` (integer).
3. Look up the result in the vendor's 120-entry byte table.

The lookup values for steps 1–120 are:

```text
00 02 03 04 05 06 07 09 0a 0b 0c 0d 0e 10 11 12 13 14 16
17 18 19 1a 1b 1d 1e 1f 20 21 23 25 26 27 28 29 2a 2c 2d 2e
2f 30 32 33 34 35 36 38 39 3a 3b 3c 3e 3f 40 41 42 44 45 46
47 48 4a 4b 4c 4d 4e 50 51 52 53 54 56 57 58 59 5a 5c 5d 5e
5f 60 62 63 64 65 66 68 69 6a 6b 6c 6e 6f 70 71 72 74 75 76
77 78 7a 7b 7c 7d 7e 80 81 82 83 84 86 87 88 89 8a 8c 8d 8e
8f
```

The table was read from the official Windows application's encoder (file
offset `0x251e4`); no vendor binary is redistributed. The values reproduce
every observed pair, including `3200→0x26`, `3300→0x27`,
`12000→0x8f` and `22800→0x88`.

Captures 59–62 add direct evidence for the high path:

| Capture | Stage 2 DPI | Captured `0x11` block |
|---:|---:|---|
| 59 | 24,000 | `0b 8f 1b 26 39 4c 8f 88` |
| 60 | 16,000 | `0b 5f 1b 26 39 4c 8f 88` |
| 61 | 12,000 | `0b 8f 1b 26 39 4c 8f 88` |
| 62 | 1,600 | `0b 12 1b 26 39 4c 8f 88` |

Those transactions contain no `0x07` or `0x04` command. The application
therefore implements the 100–24,000 DPI range with the `0x11` table alone,
including changes that cross the 12,000 boundary. The vendor's separate
high-range mask command is not sent.

The encoding is ambiguous by itself: 12,000 and 24,000 both produce `0x8f`,
and 8,000 and 16,000 both produce `0x5f`. With no configuration read-back,
software reading one table byte could not distinguish the two. The vendor
sensor-3311 encoder is defined for this 100–24,000 range; 32,000 DPI is not
demonstrated by any capture and is rejected by this application.

| DPI | Evidence | Status |
|---:|---|---|
| 8,000 | no direct capture; the vendor table entry for step 80 is `0x5f`, the byte captured for 16,000 | Probable from the vendor encoder and the confirmed alias; accepted by the application |
| 12,000 | capture 61 | Confirmed wire byte; exact device behaviour needs a hardware test |
| 16,000 | capture 60 | Confirmed wire byte; exact device behaviour needs a hardware test |
| 24,000 | capture 59 | Confirmed wire byte; the alias with 12,000 needs a hardware test |
| 32,000 | no capture; outside the documented encoder range | Not supported; rejected |

### 7.3 DPI stage colours

`0x10` index 1 carries eight RGB triples (24 bytes). Capture 21 changed the
second triple from `00ff00` to `006d0e` while switching profile. Defaults:

```text
ff0000 00ff00 0000ff ff00ff ffff00 00ffff ff5300 ffffff
```

### 7.4 DPI write sequence

```text
handshake (0x83, GET_REPORT, 0x03 token echo)
0x0b <activeStage>
0x10 01 18 + 24-byte stage colours
0x11 <stageCount> 08 + 8-byte DPI codes
0x08 aa cc ee
```

The vendor's full transaction also writes a `0x02` prefix, polling, lighting,
the cycle palette and four button tables. Those are not part of the DPI
write. Minimal-write acceptance is unverified.

## 8. Polling rate

The `0x01` argument was captured for all four options:

| Capture | Change | `0x01` data |
|---:|---|---|
| 22 | 1000 → 125 Hz | `08` |
| 23 | 125 → 250 Hz | `04` |
| 24 | 250 → 500 Hz | `02` |
| 25 | 500 → 1000 Hz | `01` |

Mapping: **`08`=125 Hz, `04`=250 Hz, `02`=500 Hz, `01`=1000 Hz**. No capture
or vendor UI option exists for 2000/4000/8000 Hz, so those are not exposed.

The write sequence is the handshake, `0x01 <code>` and the `0x08` commit. The
configured rate is not the USB descriptor's `bInterval`.

## 9. Lighting

### 9.1 Fixed colour

`0x0c` carries `R G B`. Captures 47–49 change the command as:

| Capture | `0x0c` data |
|---:|---|
| 47 | `ff 00 00` |
| 48 | `00 ff 00` |
| 49 | `00 00 ff` |

Captures 71–75 repeat the command independently of the mode: the fixed colour
changes from red to green while YO-YO/Marbles are active. The three bytes are
0–255 RGB channels, not a packed colour or a per-zone array.

### 9.2 Modes and parameters

Mode names come from the vendor UI. The mode byte is `0x00`–`0x0b`:

| Mode | Name | Data[1] | Data[2] | Evidence |
|---:|---|---|---|---|
| 0 | Off | 0 | 0 | capture 37 `00 00 00` |
| 1 | Standard | intensity 0–255 | colour mode: `00` fixed, `02` cycle | captures 38–42, 58 |
| 2 | Breathing | pulsation 0–4 | colour mode | 17, 43 |
| 3 | Neon | pulsation 0–4 | intensity 0–255 | 44 |
| 4 | Wave | pulsation 0–4 | intensity 0–255 | 33–36, 45 |
| 5 | Key reaction | intensity | colour mode | 46–49 |
| 6 | Trailing | `4-length` (0 = long) | colour mode | 50–52 |
| 7 | Drag back and forth | `4-length` | colour mode | 53 |
| 8 | Slide | intensity | `01` if cycle colour, else `00` | 54 |
| 9 | YO-YO | intensity | low nibble colour mode (`00`/`02`), high nibble `4-pulsation` | 55, 65–71 |
| 10 | Marbles | intensity | `4-pulsation` | 56, 72–75 |
| 11 | Flying star | intensity | colour mode | 57 |

The mode/parameter table is the vendor encoder's switch. The vendor UI wiring
independently confirms the field meanings: `brightness_slider` writes the
0–255 field, `frequency_slider` writes the 0–4 pulsation field and
`length_slider` writes the 0–4 length field.

The capture labels confirm the values:

- capture 33, wave intensity high→low, gives `04 03 00`;
- capture 34 gives `04 03 ff`;
- capture 35, pulsation fast→slow, gives `04 00 ff`;
- capture 36 gives `04 04 ff`;
- capture 43, breathing pulsation fast with loop colour, gives `02 04 02`;
- capture 44, neon intensity high and pulsation fast, gives `03 04 ff`;
- capture 46, key reaction intensity high with loop colour, gives `05 ff 02`;
- capture 50, trailing length short, gives `06 04 00`; capture 51, length long,
  gives `06 00 00`; capture 52, loop colour, gives `06 00 02`;
- capture 54, slide intensity high with loop colour, gives `08 ff 01`;
- capture 55, YO-YO intensity high, pulsation fast, loop colour, gives
  `09 ff 02`;
- capture 56, marbles intensity high, pulsation fast, gives `0a ff 00`;
- capture 57, flying star intensity high, gives `0b ff 02`.

Captures 65–75 exercise pulsation for YO-YO and Marbles and confirm that both
modes read the pulsation field, not the hidden length field. Capture 65
switches Wave (speed 3, brightness 255) to YO-YO and sends `0d 09 ff 12`; the
high nibble `1` is `4 - 3`. Captures 66/68 (slow/fast) produce high nibbles
`4`/`0`. Captures 72–75 show Marbles sending the inverted pulsation directly
in data[2]: `0a ff 00` (fast high), `0a 00 00` (fast low), `0a 00 04` (slow
low), `0a ff 04` (slow high). Files 73–75 are named “yoyo” but their mode
byte is `0x0a`; the mode byte is authoritative.

The vendor UI exposes the pulsation control for these two modes and hides the
length control. This application shows a Speed control for modes 9 and 10 and
does not show or send a length field for them.

No direction or per-zone field appears in the captured `0x0d` command: it is
always three data bytes. The vendor UI's controls are brightness, pulsation,
length, loop/fixed colour and the fixed RGB value. Zones and direction are not
exposed.

### 9.3 Colour cycle palette

`0x10` index 0 carries the eight-colour cycle palette used by the cycle-colour
options. It is constant in every capture:

```text
ff0000 00ff00 0000ff ffff00 ff00ff 00ffff ff8000 ffffff
```

The vendor UI exposes eight fixed colour swatches matching this list; it does
not expose an editor for those entries. This application preserves the
device's palette by not sending the `0x10` index 0 block on a lighting write.

### 9.4 Lighting write sequence

```text
handshake (0x83, GET_REPORT, 0x03 token echo)
0x0c <R G B>
0x0d <mode p1 p2>
0x08 aa cc ee
```

The fixed-colour command is always sent, including for modes whose parameter
field does not use a fixed colour. The `0x0d` command transmits only the
parameters defined for the selected mode. The write does not include the
cycle palette, DPI blocks, polling or button tables. Minimal-write acceptance
is unverified.

## 10. Profiles and persistence

The captures exercise the vendor application's local profile operations:

- **19 reset profile** — writes the default configuration (polling 1000 Hz,
  active DPI stage 2, DPI table `0b 12 1b 26 39 4c 8f 88`, lighting
  `04 03 ff`, default cycle palette and default DPI colours).
- **20 create new profile** — writes the same default blocks.
- **21 switch profile** — writes a different stored profile: polling
  `01 02` (500 Hz), lighting `01 ff 02`, DPI colour table with the second
  stage changed to `006d0e`, DPI table `1b 26 32 4c 53 4c 8f 88`, header
  stage count `03`, and different button tables.
- **63 switch profile 1 → 2, DPI 1600 → 6400** — the full transaction is
  written again; compared with the capture-19 default, the only changed
  configuration byte is `0x0b 06`.
- **64 switch profile 2 → 3, DPI 6400 → 22800** — again only `0x0b` changes
  from the capture-19 default, to `08`.
- **80 reset profile and apply** — two identical decoded transactions, both
  matching the capture-76 configuration payload.
- **76–92 Mouse-page actions** — every action rewrites the same full
  transaction as capture 76.

The `0x02` prefix stayed `01` in every captured transaction, including the
profile-switch and Mouse-page captures. Switching the vendor application's
profile rewrites the selected profile's configuration; it does not expose a
separate onboard-profile selector. The device protocol therefore has no
demonstrated profile-bank command. The application's profiles are local and
switching them writes nothing until the user explicitly applies a feature or a
button table.

The vendor application builds the `0x02` argument from a profile-index field
(field `0x14c` plus 1). Because the captured argument never changes, its role
as a begin/config prefix is strongly suspected but not proven. This
application omits the command from feature writes so that it does not address
an unknown profile.

The captures demonstrate at least three host profiles (1, 2 and 3), but the
protocol exposes no profile count or read-back. This application imposes no
protocol limit on its local profiles. A vendor profile switch is one full
configuration transaction (15 feature commands and 11 OUT blocks), not a
single selector command. Every captured switch ends with the same
`0x08 aa cc ee` commit.

The `0x08` commit is the only persistence-related command observed. The
captures stop immediately after the commit; they do not include a power cycle
or reconnect. Persistence after reconnecting must be verified on hardware.

Lighting, DPI, polling and button tables all travel in the same full
transaction, so the vendor application treats them as one profile's
configuration. Captures 63–64 switch profiles but keep the same lighting and
DPI table, so they do not prove whether the mouse stores each profile's
lighting separately or applies it globally. The protocol has no read-back with
which to separate the two.

## 11. Device response format and read-back

- `SET_REPORT` has no data reply; only transfer completion is known.
- `GET_REPORT` after the `0x83` request returns the eight-byte token reply.
  Its plaintext is `83 <token[0..5]> 00`; the normal checksum is not valid and
  is not used as an acceptance test.
- No other response, acknowledgement or read-back appears in any capture.

No configuration read-back command has been identified. The handshake is not
a table or settings read. Every firmware write result is therefore reported
as unverified by `internal/app`; the API state is `unverified` and the outcome
is `transfer-complete-unverified`. The UI reports only that the settings were
sent. This is not proof that the firmware applied or persisted a value.

The application records its own last-written button table separately. That
journal is app-side state and is never presented as device state.

## 12. Evidence and confidence

| Finding | Capture evidence | Command / field | Confidence |
|---|---|---|---|
| Handshake and token echo | every transaction, e.g. 19 | `0x83`, GET_REPORT, `0x03` | Confirmed |
| Polling rate | 22–25 | `0x01` | Confirmed value map |
| Active DPI stage | 19–21, 26–32, 63–64 | `0x0b` | Confirmed |
| DPI stage count | 01–93 | `0x11` header | Confirmed (3 or 8) |
| DPI value coding | 18, 19, 59–62, vendor encoder | `0x11` | Confirmed at observed points; lookup table from vendor application |
| DPI stage colours | 19, 21 | `0x10` index 1 | Block confirmed; role strongly suspected |
| Cycle palette | constant in all action captures | `0x10` index 0 | Confirmed constant; no editor evidenced |
| Fixed lighting colour | 47–49, 65–75 | `0x0c` | Confirmed |
| Lighting modes and parameters | 17, 33–58, 65–75 | `0x0d` | Confirmed for captured combinations; vendor switch covers all 12 |
| Lighting on/off | 37 | `0x0d` mode 0 | Confirmed |
| YO-YO | 55, 65–71 | `0x0d` mode 9 | Confirmed brightness, speed and colour mode |
| Marbles | 56, 72–75 | `0x0d` mode 10 | Confirmed brightness and speed |
| Commit | every transaction | `0x08 aa cc ee` | Confirmed |
| Begin/profile prefix | every transaction | `0x02 01` | Confirmed constant; role unconfirmed |
| Button-table block 1 | 19, 04–16, 93 | `0x12` index 1 | Confirmed edits; physical effect unverified |
| Button-table blocks 2–4 | written by vendor but never edited | `0x12` indexes 2–4 | Roles unknown |
| Profile selector | none, including 63–64 | — | No selector demonstrated |
| High-DPI range flag | vendor application only | `0x07` | Unverified; absent from 59–62 and 76–92 |
| Vendor `0x04` | vendor application only | `0x04` | Unverified; gated by vendor `Distance` setting |
| Vendor `0x8b` | vendor application only | `0x8b` | Unverified; absent from every capture |
| Mouse move speed | 76–77 | no configuration change | Host-level in the captured vendor utility |
| Enhance pointer precision | 78 (three files) | no configuration change | Host-level in the captured vendor utility |
| Scroll speed | 81–82, 84–85 | no configuration change | Host-level in the captured vendor utility |
| Scroll one page | 83–86 | no configuration change | Host-level in the captured vendor utility |
| Double-click speed | 87–89 | no configuration change | Host-level in the captured vendor utility |
| Key response | 90–92 | no configuration change | Host-level in the captured vendor utility; no firmware command identified |
| Lift-off / distance | none | none | Unknown |
| Configuration read-back | none | — | Not available by protocol evidence |

The “Mouse-page” results are negative evidence: captures 76–92 change the
vendor application's move speed, pointer precision, scroll speed, scroll-one-
page, double-click speed and key response while rewriting the identical
configuration payload. Their KDE/KWin host equivalents and the lack of host
equivalents for key response, scroll-one-page and lift-off are covered in
[../gui/README.md](../gui/README.md) and
[../hardware/README.md](../hardware/README.md).

## 13. Open questions and required evidence

1. **Minimal feature-only writes.** A controlled capture in which the vendor
   driver, or a USB proxy, changes one polling, DPI or lighting value and
   sends only that feature's commands. This would establish whether the
   firmware accepts the reduced transaction and leaves unrelated blocks
   untouched.
2. **Vendor-only commands.** A capture with `Distance` set to a non-zero value
   to establish when the vendor's `0x04`/`0x07` paths are used. Captures
   59–62 already show high-DPI writes up to 24,000 without them, and 76–92
   show the Mouse-page settings without them.
3. **Vendor handshake step.** A capture of a vendor handshake containing
   `0x8b`, if that step is required by some firmware revisions.
4. **Block roles.** Edits in `0x12` blocks 2–4 to establish their roles and to
   verify that a single-block write preserves the others.
5. **High-DPI interpretation.** Physical tests at 8,000, 12,000, 16,000 and
   24,000 DPI, including whether 24,000 behaves differently from 12,000.
6. **Read-back.** Any tool or protocol capture that returns configuration
   values. None is present in the supplied set.
7. **Persistence and physical effects.** Reconnect persistence, DPI changes,
   polling rate measured from evdev, every lighting mode, YO-YO/Marbles speed,
   RGB/brightness/length, and button effects. The controlled procedure is in
   [../hardware/verification.md](../hardware/verification.md).

The command builders in `internal/holtek/protocol.go` enforce the captured
command set. `Command` and `CommandWithKey` reject any identifier outside the
allow-list with `ErrUnconfirmedCommand`; the low-level packet, cipher and
decryption helpers remain usable for tests and decoding. A future feature
that needs a new command must first add capture evidence and update the
allow-list.

## 14. Implementation references

- Packet, checksum, cipher and allow-list: `internal/holtek/protocol.go`
- Button table, safety validation, action catalog and physical-button mapping:
  `internal/holtek/table.go`, `internal/holtek/actions.go`
- DPI, polling and lighting encoders: `internal/holtek/features.go`
- Feature write sequences: `internal/holtek/feature_writer.go`
- Button-table sequence: `internal/holtek/writer.go`
- USBFS transport and live compatibility checks:
  `internal/device/backend.go`, `internal/usb/`
- Capture parsing and decryption tests: `internal/holtek/capture_test.go`

When changing the protocol, update this document, the relevant tests and the
hardware capability status together. See
[../development.md](../development.md) for the workflow.
