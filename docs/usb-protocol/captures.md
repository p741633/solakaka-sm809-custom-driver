# USB capture evidence and inventory

This document records the USBPcap evidence for the Holtek `04d9:a09f` target
and provides the complete file inventory. The protocol conclusions and
command specifications are in [README.md](README.md).

The captures were recorded from the official Windows driver. The feature
reports were analysed with TShark 5.0.0 and decrypted with the cipher and key
documented in [README.md](README.md). The tests in
`internal/holtek/capture_test.go` parse the same files directly.

## 1. Capture set

| Property | Value |
|---|---|
| Files present | 95 |
| Numbered range | 00–94 |
| Numbering | Unique and sequential; no gaps or duplicates |
| Format | PCAPNG with the USBPcap link type |
| Enumeration-only file | `00-initial-config.pcapng` |
| Action files | 94 |
| Full vendor transactions | 96 (captures 19 and 81 contain two each) |
| Target device | `04d9:a09f`, bcdDevice `03.01` |
| Feature-report decryption | every configuration `SET_REPORT` decrypts with `FB1570` and a valid checksum |
| Command identifiers found | `01 02 03 08 0b 0c 0d 10 11 12 83` |
| Absent command identifiers | `0x04`, `0x07`, `0x8b` |

The button-10 capture was originally numbered 12. It is kept at the end of the
sequence, now as `94-button10-change-fireclick-to-browsersearch.pcapng`; its
content did not change. The three captures that shared number 78 are separate
experiments. Their order follows their PCAPNG packet timestamps and recorded
labels: speed 11 with enhance pointer precision checked, speed 11→6 with
enhance unchecked, and speed 6 with enhance checked. They are now 78–80, and
all later captures were shifted by one to make room. The numbering is
therefore not a strict chronological index: the button-10 capture was recorded
during the early button series but remains at the end of the sequence.

`Packets` counts every PCAPNG packet record, including zero-length URB
completions. It is not a count of configuration commands.

## 2. Complete inventory

| # | File | Size (bytes) | Packets |
|---:|---|---:|---:|
| 00 | `00-initial-config.pcapng` | 3692 | 36 |
| 01 | `01-dpi-change-2500-to-2400.pcapng` | 7540 | 90 |
| 02 | `02-polling-rate-change-1000-to-500.pcapng` | 7540 | 90 |
| 03 | `03-lighting-change-off-to-standard.pcapng` | 8068 | 98 |
| 04 | `04-button4-change-forward-to-copy.pcapng` | 7540 | 90 |
| 05 | `05-button9-change-backward-to-paste.pcapng` | 7540 | 90 |
| 06 | `06-button1-change-showdesktop-to-selectall.pcapng` | 7540 | 90 |
| 07 | `07-button2-change-2-to-browserhome.pcapng` | 7540 | 90 |
| 08 | `08-button3-change-3-to-browserfavorite.pcapng` | 7540 | 90 |
| 09 | `09-button5-change-5-to-browserforward.pcapng` | 7540 | 90 |
| 10 | `10-button6-change-6-to-browserbackward.pcapng` | 7540 | 90 |
| 11 | `11-button7-change-7-to-browserstop.pcapng` | 7540 | 90 |
| 12 | `12-button8-change-8-to-browserrefresh.pcapng` | 7540 | 90 |
| 13 | `13-button11-change-mycomputer-to-email.pcapng` | 7540 | 90 |
| 14 | `14-button14-change-middlemouse-to-mute.pcapng` | 7540 | 90 |
| 15 | `15-button15-change-dpiplus-to-dpiminus.pcapng` | 7540 | 90 |
| 16 | `16-button16-change-dpiminus-to-dpiplus.pcapng` | 7540 | 90 |
| 17 | `17-lighting-change-wave-to-breath.pcapng` | 7540 | 90 |
| 18 | `18-dpi-change-3200-to-3300.pcapng` | 7540 | 90 |
| 19 | `19-reset-profile.pcapng` | 13092 | 162 |
| 20 | `20-create-new-profile.pcapng` | 9244 | 108 |
| 21 | `21-switch-profile.pcapng` | 9244 | 108 |
| 22 | `22-polling-rate-change-1000-to-125.pcapng` | 9244 | 108 |
| 23 | `23-polling-rate-change-125-to-250.pcapng` | 9244 | 108 |
| 24 | `24-polling-rate-change-250-to-500.pcapng` | 9244 | 108 |
| 25 | `25-polling-rate-change-500-to-1000.pcapng` | 9244 | 108 |
| 26 | `26-dpi-profile2[1600][green]-to-profile3[2400][blue].pcapng` | 9244 | 108 |
| 27 | `27-dpi-profile3[2400][blue]-to-profile4[3200][pink].pcapng` | 9244 | 108 |
| 28 | `28-dpi-profile4[3200][pink]-to-profile5[4800][yellow].pcapng` | 9244 | 108 |
| 29 | `29-dpi-profile5[4800][yellow]-to-profile6[6400][lightblue].pcapng` | 9244 | 108 |
| 30 | `30-dpi-profile6[6400][lightblue]-to-profile7[12000][orange].pcapng` | 9244 | 108 |
| 31 | `31-dpi-profile7[12000][orange]-to-profile8[22800][white].pcapng` | 9244 | 108 |
| 32 | `32-dpi-profile8[22800][white]-profile4[3200][pink].pcapng` | 9244 | 108 |
| 33 | `33-lighting-change-wave-intensive-high-to-low.pcapng` | 9244 | 108 |
| 34 | `34-lighting-change-wave-intensive-low-to-high.pcapng` | 9244 | 108 |
| 35 | `35-lighting-change-wave-pulsation-fast-to-slow.pcapng` | 9244 | 108 |
| 36 | `36-lighting-change-wave-pulsation-low-to-fast.pcapng` | 9244 | 108 |
| 37 | `37-lighting-change-wave-to-off.pcapng` | 9908 | 118 |
| 38 | `38-lighting-change-off-to-standard-intensive[high]-loopcolor.pcapng` | 9244 | 108 |
| 39 | `39-lighting-change-standard-loopcolor-to-fixcolor[red]-intensive[high].pcapng` | 9244 | 108 |
| 40 | `40-lighting-change-standard-intensive-high-to-low-fixcolor[red].pcapng` | 9244 | 108 |
| 41 | `41-lighting-change-standard-fixcolor-to-loopcolor-intensive[low].pcapng` | 9244 | 108 |
| 42 | `42-lighting-change-standard-intensive-low-to-high-[loopcolor].pcapng` | 9244 | 108 |
| 43 | `43-lighting-change-standard-to-breathing-pulsation[fast]-loopcolor.pcapng` | 9908 | 118 |
| 44 | `44-lighting-change-breathing-to-neon-intensity[high]-pulsation[fast].pcapng` | 9244 | 108 |
| 45 | `45-lighting-change-neon-to-wave-intensity[high]-pulsation[fast].pcapng` | 9244 | 108 |
| 46 | `46-lighting-change-wave-to-keyreaction-intensity[high]-loopcolor.pcapng` | 9244 | 108 |
| 47 | `47-lighting-change-keyreaction-loopcolor-to-fixcolor[red].pcapng` | 9908 | 118 |
| 48 | `48-lighting-change-keyreaction-fixcolor[red]-to-fixcolor[green].pcapng` | 9244 | 108 |
| 49 | `49-lighting-change-keyreaction-fixcolor[green]-to-fixcolor[blue].pcapng` | 9244 | 108 |
| 50 | `50-lighting-change-keyreaction-to-trailing-length[short]-fixcolor[blue].pcapng` | 9244 | 108 |
| 51 | `51-lighting-change-trailing-length[short]-to-length[long]-fixcolor[blue].pcapng` | 9244 | 108 |
| 52 | `52-lighting-change-trailing-fixcolor[blue]-to-loopcolor-length[long].pcapng` | 9244 | 108 |
| 53 | `53-lighting-change-trailing-to-dragbackandforth-loopcolor-length[long].pcapng` | 9244 | 108 |
| 54 | `54-lighting-change-dragbackandforth-to-slide-loopcolor-intensity[high].pcapng` | 9244 | 108 |
| 55 | `55-lighting-change-slide-to-yoyo-intensity[high]-pulsation[fast]-loopcolor.pcapng` | 9244 | 108 |
| 56 | `56-lighting-change-yoyo-to-marbles-intensity[high]-pulsation[fast].pcapng` | 9372 | 110 |
| 57 | `57-lighting-change-marbles-to-flyingstar-intensity[high].pcapng` | 9244 | 108 |
| 58 | `58-lighting-change-flyingstar-to-standard-intensity[middle]-loopcolor.pcapng` | 9244 | 108 |
| 59 | `59-dpi[2]-1500-to-24000[max].pcapng` | 172996 | 2688 |
| 60 | `60-dpi[2]-24000[max]-to-16000.pcapng` | 183620 | 2854 |
| 61 | `61-dpi[2]-16000-to-12000.pcapng` | 193604 | 3010 |
| 62 | `62-dpi[2]-16000-to-1600.pcapng` | 172996 | 2688 |
| 63 | `63-change-profile-1-to-2-dpi-1600-to-6400.pcapng` | 152644 | 2370 |
| 64 | `64-change-profile-2-to-3-dpi-6400-to-22800.pcapng` | 117572 | 1822 |
| 65 | `65-lighting-wave-to-yoyo.pcapng` | 142916 | 2218 |
| 66 | `66-lighting-yoyo-intensity[low]-pulsation[slow]-fixcolor[red].pcapng` | 169668 | 2636 |
| 67 | `67-lighting-yoyo-intensity[high]-pulsation[slow]-fixcolor[red].pcapng` | 146756 | 2278 |
| 68 | `68-lighting-yoyo-intensity[low]-pulsation[fast]-fixcolor[red].pcapng` | 165060 | 2564 |
| 69 | `69-lighting-yoyo-intensity[high]-pulsation[fast]-loopcolor.pcapng` | 150980 | 2344 |
| 70 | `70-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[red].pcapng` | 117256 | 1817 |
| 71 | `71-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[green].pcapng` | 217796 | 3388 |
| 72 | `72-lighting-yoyo-to-marbles-intensity[high]-pulsation[fast].pcapng` | 93252 | 1442 |
| 73 | `73-lighting-yoyo-intensity[low]-pulsation[fast].pcapng` | 108996 | 1688 |
| 74 | `74-lighting-yoyo-intensity[low]-pulsation[slow].pcapng` | 113476 | 1758 |
| 75 | `75-lighting-yoyo-intensity[high]-pulsation[slow].pcapng` | 129604 | 2010 |
| 76 | `76-mouse-move-speed-6-to-1[low].pcapng` | 134596 | 2088 |
| 77 | `77-mouse-move-speed-1[low]-11[max].pcapng` | 191556 | 2978 |
| 78 | `78-mouse-move-speed-11[max]-enhance-pointer-precision[checked].pcapng` | 112964 | 1750 |
| 79 | `79-mouse-move-speed-11[max]-to-6-enhance-pointer-precision[unchecked].pcapng` | 142276 | 2208 |
| 80 | `80-mouse-move-speed-6-enhance-pointer-precision[checked].pcapng` | 113732 | 1762 |
| 81 | `81-mouse-reset-profile-and-apply.pcapng` | 152140 | 2356 |
| 82 | `82-mouse-scroll-speed-3-to-11[max].pcapng` | 133060 | 2064 |
| 83 | `83-mouse-scroll-speed-11[max]-1[low].pcapng` | 129220 | 2004 |
| 84 | `84-mouse-scroll-speed-1[low]-scroll-one-page[checked].pcapng` | 118468 | 1836 |
| 85 | `85-mouse-scroll-speed-1[low]-to-9-scroll-one-page[unchecked].pcapng` | 136132 | 2112 |
| 86 | `86-mouse-scroll-speed-9-to-3-scroll-one-page[checked].pcapng` | 151364 | 2350 |
| 87 | `87-mouse-scroll-speed-3-scroll-one-page[unchecked].pcapng` | 107204 | 1660 |
| 88 | `88-mouse-double-click-speed-5-to-10[max].pcapng` | 122436 | 1898 |
| 89 | `89-mouse-double-click-speed-10[max]-to-0[low].pcapng` | 133444 | 2070 |
| 90 | `90-mouse-double-click-speed-0[low]-to-5.pcapng` | 107716 | 1668 |
| 91 | `91-mouse-key-response-4ms-to-100ms[max].pcapng` | 119492 | 1852 |
| 92 | `92-mouse-key-response-100ms[max]-1ms[low].pcapng` | 107716 | 1668 |
| 93 | `93-mouse-key-response-1ms[low]-to-4ms.pcapng` | 107204 | 1660 |
| 94 | `94-button10-change-fireclick-to-browsersearch.pcapng` | 7540 | 90 |

All action files except 19 and 81 contain one complete 15-command,
11-OUT-block vendor transaction.

Capture 00 contains enumeration and descriptor traffic only. Captures 76–93
all contain the same configuration transaction as capture 76; the only
differences are their labels and unrelated HID input traffic. Capture 94 is
the button-10 capture formerly numbered 12 and belongs to the early button
series.

## 3. Reproducing the checks

To inspect a capture with TShark:

```bash
tshark -r usbpcap/01-dpi-change-2500-to-2400.pcapng \
  -Y 'usb.device_address==11' -T fields \
  -e frame.number -e usb.endpoint_address -e usb.transfer_type \
  -e usbhid.setup.bRequest -e usbhid.setup.wValue -e usbhid.setup.wIndex \
  -e usbhid.setup.wLength -e usbhid.data -e usb.capdata
```

For control transfers the setup fields are `usbhid.setup.*`; the 8-byte
feature payload is `usbhid.data`. Interrupt OUT payloads use
`usb.capdata`/`usbhid.data`. The output data is unencrypted. The target
captures were filtered by `usb.device_address==11`; other captures use
different addresses, which change between sessions.

The automated audit reads every capture in `usbpcap/`:

```bash
go test ./internal/holtek -run 'TestCapture|TestAllCapture|TestCaptures'
```

The tests identify the target by its `0x83` handshake rather than a fixed USB
address, decrypt every feature report with `FB1570`, require the captured
15-command/11-OUT-block transaction, enforce the capture command allow-list,
and compare captures 76–93 with the capture-76 baseline.

## 4. Early captures (00–18 and 94)

### 4.1 Device, interface and endpoints

`00-initial-config.pcapng` contains the target device descriptor and
descriptors of three HID interfaces. Interface 2 has one OUT endpoint, `0x03`,
interrupt, 64-byte maximum packet, `bInterval` 4. Its HID descriptor declares
a 28-byte report descriptor. Interfaces 0 and 1 have interrupt IN endpoints
`0x81` (16 bytes) and `0x82` (32 bytes).

The interface-2 report descriptor read through USBFS by this application
matches the documented 28-byte descriptor in [README.md](README.md).

The early captures (00–18 and 94) were originally filtered to USB device
address 11 (bus 2). The other addresses in the files are unrelated devices.

### 4.2 Capture list for the early group

| File | Action recorded |
|---|---|
| `01-dpi-change-2500-to-2400.pcapng` | DPI 2500 → 2400 |
| `02-polling-rate-change-1000-to-500.pcapng` | Polling 1000 → 500 Hz |
| `03-lighting-change-off-to-standard.pcapng` | Lighting off → standard |
| `04-button4-change-forward-to-copy.pcapng` | Button 4: forward → copy |
| `05-button9-change-backward-to-paste.pcapng` | Button 9: backward → paste |
| `06-button1-change-showdesktop-to-selectall.pcapng` | Button 1: show desktop → select all |
| `07-button2-change-2-to-browserhome.pcapng` | Button 2: 2 → browser home |
| `08-button3-change-3-to-browserfavorite.pcapng` | Button 3: 3 → browser favourites |
| `09-button5-change-5-to-browserforward.pcapng` | Button 5: 5 → browser forward |
| `10-button6-change-6-to-browserbackward.pcapng` | Button 6: 6 → browser back |
| `11-button7-change-7-to-browserstop.pcapng` | Button 7: 7 → browser stop |
| `12-button8-change-8-to-browserrefresh.pcapng` | Button 8: 8 → browser refresh |
| `13-button11-change-mycomputer-to-email.pcapng` | Button 11: My Computer → e-mail |
| `14-button14-change-middlemouse-to-mute.pcapng` | Button 14: middle click → mute |
| `15-button15-change-dpiplus-to-dpiminus.pcapng` | Button 15: DPI+ → DPI− |
| `16-button16-change-dpiminus-to-dpiplus.pcapng` | Button 16: DPI− → DPI+ |
| `17-lighting-change-wave-to-breath.pcapng` | Lighting wave → breath |
| `18-dpi-change-3200-to-3300.pcapng` | DPI 3200 → 3300 |
| `94-button10-change-fireclick-to-browsersearch.pcapng` | Button 10: rapid fire → browser search (formerly capture 12) |

Capture 00 contains only enumeration/descriptor traffic. The 19 early action
captures each contain one complete vendor transaction.

### 4.3 Standard transaction and frame references

Every action capture writes the entire known configuration in the same
command order. Frame numbers below are the common case for the 00–18 group
(capture 01); capture 03 is offset by eight frames because of unrelated
traffic:

| Step | Frames (capture 01) | Transfer | Decrypted meaning |
|---:|---:|---|---|
| 1 | 37 | SET_REPORT, 8 bytes | `83 00 00 00 00 00 00 7c` — read request |
| 2 | 39–40 | GET_REPORT request/response | response wire `25 28 f5 ff 04 fa f6 ee`, plaintext `83 02 0f f2 40 00 00 00` |
| 3 | 41 | SET_REPORT | `03 02 0f f2 40 00 00 b9` — token echo |
| 4 | 43 | SET_REPORT | `02 01 00 00 00 00 00` |
| 5 | 45 | SET_REPORT | `01 01 00 00 00 00 00` (capture 02: `01 02 …`) |
| 6 | 47 | SET_REPORT | `0b 02 00 00 00 00 00` |
| 7 | 49 | SET_REPORT | `0c ff 00 00 00 00 00` |
| 8 | 51 | SET_REPORT | `0d <3 bytes>` |
| 9 | 53 → 55 | SET_REPORT + one 32-byte OUT | `10 00 18 …`, 24 meaningful bytes + 8 zero bytes |
| 10 | 57 → 59 | SET_REPORT + one 32-byte OUT | `10 01 18 …`, 24 meaningful bytes + 8 zero bytes |
| 11 | 61 → 63 | SET_REPORT + one 32-byte OUT | `11 03 08 …`, 8 meaningful bytes + 24 zero bytes |
| 12 | 65 → 67–69 | SET_REPORT + two 32-byte OUTs | `12 01 40 …`, 64-byte table |
| 13 | 71 → 73–75 | same | table index 2 |
| 14 | 77 → 79–81 | same | table index 3 |
| 15 | 83 → 85–87 | same | table index 4 |
| 16 | 89 | SET_REPORT | `08 aa cc ee 00 00 00 93` — commit |

The handshake response has an invalid checksum (`0x00` last byte); the
configuration requests have valid checksums. The request shape, token echo and
the fact that the token is live device state are documented in
[README.md](README.md).

The driver writes all four 64-byte `0x12` blocks and both 24-byte `0x10`
blocks on every action, even when one setting changed. OUT transfers occur one
URB at a time, 32 bytes each, with roughly 30 ms pacing.

No capture contains a command that returns a configuration block, button
table, DPI value, lighting value or polling value. The only read is the
`0x83`/GET_REPORT handshake, which returns a token.

### 4.4 Button-table evidence

Capture 01 frames 65–87 write four 64-byte blocks with `0x12` indices 1–4.
Per-button captures 04–16 change only block 1; blocks 2–4 remain
byte-identical. Capture 94 is the button-10 edit from this series.

Capture labels and the untouched block-3 table establish the physical-button
mapping and the forward/back labels. The full mapping and default table are in
[README.md](README.md). The key caveat is that the `04-button4` capture already
contains copy in slot 9, so its diff from capture 03 is slot 12. Button 4 is
associated with slot 9 by the capture label and the untouched block-3 table.
Capture 05 directly changes slot 12 from backward to paste, supporting the
button-9 mapping.

The per-button captures confirm these encodings:

- `00 01 06 00` Ctrl+C (capture 04 target; slot 9)
- `00 01 19 00` Ctrl+V (capture 05; slot 12)
- `00 01 04 00` Ctrl+A (capture 06; slot 6)
- `03 00 23 02` browser home (capture 07)
- `03 00 2a 02` browser favourites (capture 08)
- `03 00 25 02` browser forward (capture 09)
- `03 00 24 02` browser back (capture 10)
- `03 00 26 02` browser stop (capture 11)
- `03 00 27 02` browser refresh (capture 12)
- `03 00 21 02` browser search (capture 94; formerly 12)
- `03 00 8a 01` e-mail (capture 13)
- `03 00 e2 00` mute (capture 14)
- `07 00 01 00` DPI+ (captures 15/16)
- `07 00 02 00` DPI− (captures 15/16)
- `03 00 94 01` My Computer / file manager (capture 13 original value)
- `00 08 07 00` Win+D / show desktop (capture 06 original value)
- `00 00 1f 00`, `00 00 20 00`, `00 00 22 00`, `00 00 23 00`,
  `00 00 24 00`, `00 00 25 00` keyboard usages 2, 3, 5, 6, 7, 8
- `0a f0 02 00` one rapid-fire form (capture 94 original value)

### 4.5 DPI, lighting and polling evidence in the early group

The `0x11` table is eight bytes. Early observed values:

- captures 01–03: `1b 26 32 4c 53 4c 8f 88`
- captures 04–17: `1b 26 32 26 39 4c 8f 88`
- capture 18: `1b 27 32 26 39 4c 8f 88`
- capture 94: `1b 26 32 26 39 4c 8f 88`

Capture 18 changes `0x11` byte 1 from `0x26` to `0x27` and changes the
stage-count argument from `03` to `08`. Capture 01 is labelled 2500 → 2400 but
its written blocks do not show a DPI value change relative to capture 02; this
is a real evidence gap and is not explained away. The full DPI encoding was
later completed by captures 19–62 and the vendor encoder.

The `0x10` index-0 palette is constant in the action captures and decodes as
eight RGB triples:

```text
ff0000 00ff00 0000ff ffff00 ff00ff 00ffff ff8000 ffffff
```

The `0x10` index-1 DPI colours change between capture 03 and capture 04 at the
first three entries; no early capture labels a colour action. Captures 19–58
establish the index-1 role as DPI-stage colours.

The early `0x0d` payloads:

| Captures | `0x0d` payload | Label evidence |
|---|---|---|
| 01–02 | `00 00 00` | no lighting label |
| 03 | `01 ff 02` | lighting off → standard |
| 04–16 | `04 03 ff` | no lighting label; likely wave |
| 17–18 | `02 03 02` | wave → breath |
| 93 | `04 03 ff` | button capture |

The early polling evidence is consistent with `01` = 1000 Hz and `02` = 500 Hz.
Captures 22–25 later establish all four rates. The early `0x02 01`, `0x0b 02`
and `0x0c ff` arguments do not change in the labelled early captures; later
captures establish their roles.

There is no macro upload/erase/playback capture. The Windows utility's macro
feature produced no configuration traffic in the supplied set; this is
supporting evidence, not proof about every firmware path. This project does
not implement macros.

### 4.6 Early group limitations

The early group alone did not establish:

- the complete DPI value encoding, stage count and active-stage semantics;
- all four polling rates;
- all twelve lighting modes and their parameters;
- the cycle-colour block's role and DPI-colour block's role;
- whether a single-block or feature-only write preserves the other blocks;
- configuration read-back.

Captures 19–94 and the vendor application later supplied most of this
information. The remaining open questions are listed in
[README.md](README.md).

## 5. Capture groups after the early series

The detailed command analysis is in [README.md](README.md). The groups are:

| Captures | Topic |
|---|---|
| 19–21 | Reset, create and switch profile |
| 22–25 | Polling rates 125/250/500/1000 Hz |
| 26–32 | DPI profile/stage transitions |
| 33–58 | Lighting modes and parameters |
| 59–62 | High DPI values up to 24,000 |
| 63–64 | Profile switching with DPI changes |
| 65–75 | YO-YO/Marbles parameters |
| 76–93 | Vendor Mouse-page controls; negative result (identical configuration payload) |

### Capture 19 frame reference

Capture 19 is the common later-series reference. Its first transaction runs
from frame 55 to 107; its second identical transaction runs from frame 109 to
161.

| Step | Frame | Transfer | Meaning |
|---:|---:|---|---|
| 1 | 55 | SET_REPORT | `83` read request |
| 2 | 57/58 | GET_REPORT request/response | token `02 0f f2 40 00 00` |
| 3 | 59 | SET_REPORT | `03` echo of the live token |
| 4 | 61 | SET_REPORT | `02 01` begin/profile prefix |
| 5 | 63 | SET_REPORT | `01 <rate>` polling |
| 6 | 65 | SET_REPORT | `0b <stage>` active DPI stage |
| 7 | 67 | SET_REPORT | `0c <R G B>` fixed colour |
| 8 | 69 | SET_REPORT | `0d <mode p1 p2>` lighting |
| 9 | 71 + 73 | SET_REPORT + 32-byte OUT | `10 00 18` cycle palette |
| 10 | 75 + 77 | SET_REPORT + 32-byte OUT | `10 01 18` DPI colours |
| 11 | 79 + 81 | SET_REPORT + 32-byte OUT | `11 <count> 08` DPI table |
| 12 | 83, 89, 95, 101 | SET_REPORT + two 32-byte OUTs each | `12 01..04 40` button tables |
| 13 | 107 | SET_REPORT | `08 aa cc ee` commit |

Frame numbers vary with the amount of unrelated input traffic. Captures 37
and 43 are offset by +10; capture 56 is offset by +2. The test suite identifies
the target by its handshake and does not rely on these frame numbers.

Captures 76–93 are the evidence that the vendor utility's Mouse-page controls
are host-level in the captured installation: the configuration payload is
byte-identical to capture 76 for every action. The same group does not contain
`0x04`, `0x07` or `0x8b`, and neither do captures 59–62.

## 6. Evidence status summary

| Claim | Evidence |
|---|---|
| Target identity and descriptor | Capture 00; USBFS reads on the attached target |
| Cipher key `FB1570` | All action captures; known-vector and hardware probe tests |
| Handshake and live token | Every action capture; read-only physical probe |
| Full vendor transaction order | All 96 transactions |
| Button-table edits only block 1 | Captures 04–16 and 94 |
| Blocks 2–4 roles | Unknown; they are written but never edited |
| DPI encoding | Captures 18, 19, 59–62; vendor encoder |
| Polling mapping | Captures 22–25 |
| Lighting modes/parameters | Captures 17, 33–58, 65–75 |
| Mouse-page controls are host-level | Captures 76–93 |
| Minimal feature-only write acceptance | Not present in captures; not hardware-verified |
| Configuration read-back | Not present in captures |

The capture set is evidence of the vendor driver's behaviour. It does not
prove that this application's reduced write sequences are accepted by the
firmware. That requires the physical verification procedure in
[../hardware/verification.md](../hardware/verification.md).
