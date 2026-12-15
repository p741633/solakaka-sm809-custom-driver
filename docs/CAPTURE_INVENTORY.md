# USBPcap capture inventory — SM809 Wired, captures 00–92

This is the complete inventory of the supplied USBPcap files. It was generated
from the files themselves, not from the capture names alone: file sizes,
PCAPNG record counts and decoded USB traffic were checked, and every action
capture was parsed and decrypted with the target key `FB1570`.

## Summary

| Property | Value |
|---|---|
| Files present | **95** |
| Numbered range | 00–92 |
| Format | PCAPNG (USBPcap link type) for every file |
| Missing number | **79** (no file) |
| Duplicated numbers | **12** (two distinct experiments) and **78** (three distinct experiments) |
| Unreadable/corrupt files | none |
| Enumeration-only file | `00-initial-config.pcapng` (36 packets, no SET_REPORT) |
| Action files | 94, containing 96 full vendor transactions (captures 19 and 80 contain two each) |
| Target device | `04d9:a09f`, bcdDevice `03.01`, in every action file and present in file 00 |
| Decryption | every configuration SET_REPORT decrypts with `FB1570` and a valid checksum |
| Command set found | `01 02 03 08 0b 0c 0d 10 11 12 83` only |
| `0x04`, `0x07`, `0x8b` | never a feature-report command in any file; see [usb-protocol.md](usb-protocol.md) |

`Packets` is the total number of PCAPNG packet records in the file, including
zero-length URB completions. It is not the number of configuration commands.
The repeated packet numbers 12 and 78 are separate experiments with different
capture names; the content was not duplicated. File 79 is absent. The three 78
files may include the experiment intended for 79, but the capture content does
not establish that, so no file was renumbered.

The analysis and confidence labels for the traffic are in
[usb-protocol.md](usb-protocol.md). The 00–18 button and descriptor record is
in [PROTOCOL_CAPTURES.md](PROTOCOL_CAPTURES.md). All files are marked
**Analyzed**: the per-file result below records what was found, including the
negative result for the vendor Mouse-page settings in 76–92.

## Complete inventory

| # | Filename | Scenario from capture name | Format | Size (bytes) | Packets | USB device (VID:PID) | Result | Analysis status |
|---|---|---|---|---:|---:|---|---|---|
| 00 | `00-initial-config.pcapng` | Initial config | PCAPNG | 3692 | 36 | 04d9:a09f (target; other devices also enumerated) | Enumeration/descriptors only; no configuration SET_REPORT | Analyzed |
| 01 | `01-dpi-change-2500-to-2400.pcapng` | DPI change 2500 to 2400 | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 02 | `02-polling-rate-change-1000-to-500.pcapng` | Polling rate change 1000 to 500 | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 03 | `03-lighting-change-off-to-standard.pcapng` | Lighting change off to standard | PCAPNG | 8068 | 98 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 04 | `04-button4-change-forward-to-copy.pcapng` | Button 4 change forward to copy | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 05 | `05-button9-change-backward-to-paste.pcapng` | Button 9 change backward to paste | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 06 | `06-button1-change-showdesktop-to-selectall.pcapng` | Button 1 change showdesktop to selectall | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 07 | `07-button2-change-2-to-browserhome.pcapng` | Button 2 change 2 to browserhome | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 08 | `08-button3-change-3-to-browserfavorite.pcapng` | Button 3 change 3 to browserfavorite | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 09 | `09-button5-change-5-to-browserforward.pcapng` | Button 5 change 5 to browserforward | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 10 | `10-button6-change-6-to-browserbackward.pcapng` | Button 6 change 6 to browserbackward | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 11 | `11-button7-change-7-to-browserstop.pcapng` | Button 7 change 7 to browserstop | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 12 | `12-button10-change-fireclick-to-browsersearch.pcapng` | Button 10 change fireclick to browsersearch | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 12 | `12-button8-change-8-to-browserrefresh.pcapng` | Button 8 change 8 to browserrefresh | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 13 | `13-button11-change-mycomputer-to-email.pcapng` | Button 11 change mycomputer to email | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 14 | `14-button14-change-middlemouse-to-mute.pcapng` | Button 14 change middlemouse to mute | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 15 | `15-button15-change-dpiplus-to-dpiminus.pcapng` | Button 15 change dpiplus to dpiminus | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 16 | `16-button16-change-dpiminus-to-dpiplus.pcapng` | Button 16 change dpiminus to dpiplus | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 17 | `17-lighting-change-wave-to-breath.pcapng` | Lighting change wave to breath | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 18 | `18-dpi-change-3200-to-3300.pcapng` | DPI change 3200 to 3300 | PCAPNG | 7540 | 90 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 19 | `19-reset-profile.pcapng` | Reset profile | PCAPNG | 13092 | 162 | 04d9:a09f | Two full vendor transactions (30 feature commands, 22 OUT blocks) | Analyzed |
| 20 | `20-create-new-profile.pcapng` | Create new profile | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 21 | `21-switch-profile.pcapng` | Switch profile | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 22 | `22-polling-rate-change-1000-to-125.pcapng` | Polling rate change 1000 to 125 | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 23 | `23-polling-rate-change-125-to-250.pcapng` | Polling rate change 125 to 250 | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 24 | `24-polling-rate-change-250-to-500.pcapng` | Polling rate change 250 to 500 | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 25 | `25-polling-rate-change-500-to-1000.pcapng` | Polling rate change 500 to 1000 | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 26 | `26-dpi-profile2[1600][green]-to-profile3[2400][blue].pcapng` | DPI profile2 (1600) (green) to profile3 (2400) (blue) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 27 | `27-dpi-profile3[2400][blue]-to-profile4[3200][pink].pcapng` | DPI profile3 (2400) (blue) to profile4 (3200) (pink) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 28 | `28-dpi-profile4[3200][pink]-to-profile5[4800][yellow].pcapng` | DPI profile4 (3200) (pink) to profile5 (4800) (yellow) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 29 | `29-dpi-profile5[4800][yellow]-to-profile6[6400][lightblue].pcapng` | DPI profile5 (4800) (yellow) to profile6 (6400) (lightblue) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 30 | `30-dpi-profile6[6400][lightblue]-to-profile7[12000][orange].pcapng` | DPI profile6 (6400) (lightblue) to profile7 (12000) (orange) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 31 | `31-dpi-profile7[12000][orange]-to-profile8[22800][white].pcapng` | DPI profile7 (12000) (orange) to profile8 (22800) (white) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 32 | `32-dpi-profile8[22800][white]-profile4[3200][pink].pcapng` | DPI profile8 (22800) (white) profile4 (3200) (pink) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 33 | `33-lighting-change-wave-intensive-high-to-low.pcapng` | Lighting change wave intensive high to low | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 34 | `34-lighting-change-wave-intensive-low-to-high.pcapng` | Lighting change wave intensive low to high | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 35 | `35-lighting-change-wave-pulsation-fast-to-slow.pcapng` | Lighting change wave pulsation fast to slow | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 36 | `36-lighting-change-wave-pulsation-low-to-fast.pcapng` | Lighting change wave pulsation low to fast | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 37 | `37-lighting-change-wave-to-off.pcapng` | Lighting change wave to off | PCAPNG | 9908 | 118 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 38 | `38-lighting-change-off-to-standard-intensive[high]-loopcolor.pcapng` | Lighting change off to standard intensive (high) loopcolor | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 39 | `39-lighting-change-standard-loopcolor-to-fixcolor[red]-intensive[high].pcapng` | Lighting change standard loopcolor to fixcolor (red) intensive (high) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 40 | `40-lighting-change-standard-intensive-high-to-low-fixcolor[red].pcapng` | Lighting change standard intensive high to low fixcolor (red) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 41 | `41-lighting-change-standard-fixcolor-to-loopcolor-intensive[low].pcapng` | Lighting change standard fixcolor to loopcolor intensive (low) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 42 | `42-lighting-change-standard-intensive-low-to-high-[loopcolor].pcapng` | Lighting change standard intensive low to high (loopcolor) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 43 | `43-lighting-change-standard-to-breathing-pulsation[fast]-loopcolor.pcapng` | Lighting change standard to breathing pulsation (fast) loopcolor | PCAPNG | 9908 | 118 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 44 | `44-lighting-change-breathing-to-neon-intensity[high]-pulsation[fast].pcapng` | Lighting change breathing to neon intensity (high) pulsation (fast) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 45 | `45-lighting-change-neon-to-wave-intensity[high]-pulsation[fast].pcapng` | Lighting change neon to wave intensity (high) pulsation (fast) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 46 | `46-lighting-change-wave-to-keyreaction-intensity[high]-loopcolor.pcapng` | Lighting change wave to keyreaction intensity (high) loopcolor | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 47 | `47-lighting-change-keyreaction-loopcolor-to-fixcolor[red].pcapng` | Lighting change keyreaction loopcolor to fixcolor (red) | PCAPNG | 9908 | 118 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 48 | `48-lighting-change-keyreaction-fixcolor[red]-to-fixcolor[green].pcapng` | Lighting change keyreaction fixcolor (red) to fixcolor (green) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 49 | `49-lighting-change-keyreaction-fixcolor[green]-to-fixcolor[blue].pcapng` | Lighting change keyreaction fixcolor (green) to fixcolor (blue) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 50 | `50-lighting-change-keyreaction-to-trailing-length[short]-fixcolor[blue].pcapng` | Lighting change keyreaction to trailing length (short) fixcolor (blue) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 51 | `51-lighting-change-trailing-length[short]-to-length[long]-fixcolor[blue].pcapng` | Lighting change trailing length (short) to length (long) fixcolor (blue) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 52 | `52-lighting-change-trailing-fixcolor[blue]-to-loopcolor-length[long].pcapng` | Lighting change trailing fixcolor (blue) to loopcolor length (long) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 53 | `53-lighting-change-trailing-to-dragbackandforth-loopcolor-length[long].pcapng` | Lighting change trailing to dragbackandforth loopcolor length (long) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 54 | `54-lighting-change-dragbackandforth-to-slide-loopcolor-intensity[high].pcapng` | Lighting change dragbackandforth to slide loopcolor intensity (high) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 55 | `55-lighting-change-slide-to-yoyo-intensity[high]-pulsation[fast]-loopcolor.pcapng` | Lighting change slide to yoyo intensity (high) pulsation (fast) loopcolor | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 56 | `56-lighting-change-yoyo-to-marbles-intensity[high]-pulsation[fast].pcapng` | Lighting change yoyo to marbles intensity (high) pulsation (fast) | PCAPNG | 9372 | 110 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 57 | `57-lighting-change-marbles-to-flyingstar-intensity[high].pcapng` | Lighting change marbles to flyingstar intensity (high) | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 58 | `58-lighting-change-flyingstar-to-standard-intensity[middle]-loopcolor.pcapng` | Lighting change flyingstar to standard intensity (middle) loopcolor | PCAPNG | 9244 | 108 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 59 | `59-dpi[2]-1500-to-24000[max].pcapng` | DPI (2) 1500 to 24000 (max) | PCAPNG | 172996 | 2688 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 60 | `60-dpi[2]-24000[max]-to-16000.pcapng` | DPI (2) 24000 (max) to 16000 | PCAPNG | 183620 | 2854 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 61 | `61-dpi[2]-16000-to-12000.pcapng` | DPI (2) 16000 to 12000 | PCAPNG | 193604 | 3010 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 62 | `62-dpi[2]-16000-to-1600.pcapng` | DPI (2) 16000 to 1600 | PCAPNG | 172996 | 2688 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 63 | `63-change-profile-1-to-2-dpi-1600-to-6400.pcapng` | Change profile 1 to 2 DPI 1600 to 6400 | PCAPNG | 152644 | 2370 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 64 | `64-change-profile-2-to-3-dpi-6400-to-22800.pcapng` | Change profile 2 to 3 DPI 6400 to 22800 | PCAPNG | 117572 | 1822 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 65 | `65-lighting-wave-to-yoyo.pcapng` | Lighting wave to yoyo | PCAPNG | 142916 | 2218 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 66 | `66-lighting-yoyo-intensity[low]-pulsation[slow]-fixcolor[red].pcapng` | Lighting yoyo intensity (low) pulsation (slow) fixcolor (red) | PCAPNG | 169668 | 2636 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 67 | `67-lighting-yoyo-intensity[high]-pulsation[slow]-fixcolor[red].pcapng` | Lighting yoyo intensity (high) pulsation (slow) fixcolor (red) | PCAPNG | 146756 | 2278 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 68 | `68-lighting-yoyo-intensity[low]-pulsation[fast]-fixcolor[red].pcapng` | Lighting yoyo intensity (low) pulsation (fast) fixcolor (red) | PCAPNG | 165060 | 2564 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 69 | `69-lighting-yoyo-intensity[high]-pulsation[fast]-loopcolor.pcapng` | Lighting yoyo intensity (high) pulsation (fast) loopcolor | PCAPNG | 150980 | 2344 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 70 | `70-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[red].pcapng` | Lighting yoyo intensity (high) pulsation (fast) fixcolor (red) | PCAPNG | 117256 | 1817 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 71 | `71-lighting-yoyo-intensity[high]-pulsation[fast]-fixcolor[green].pcapng` | Lighting yoyo intensity (high) pulsation (fast) fixcolor (green) | PCAPNG | 217796 | 3388 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 72 | `72-lighting-yoyo-to-marbles-intensity[high]-pulsation[fast].pcapng` | Lighting yoyo to marbles intensity (high) pulsation (fast) | PCAPNG | 93252 | 1442 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 73 | `73-lighting-yoyo-intensity[low]-pulsation[fast].pcapng` | Lighting yoyo intensity (low) pulsation (fast) | PCAPNG | 108996 | 1688 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 74 | `74-lighting-yoyo-intensity[low]-pulsation[slow].pcapng` | Lighting yoyo intensity (low) pulsation (slow) | PCAPNG | 113476 | 1758 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 75 | `75-lighting-yoyo-intensity[high]-pulsation[slow].pcapng` | Lighting yoyo intensity (high) pulsation (slow) | PCAPNG | 129604 | 2010 | 04d9:a09f | One full vendor transaction (15 feature commands, 11 OUT blocks) | Analyzed |
| 76 | `76-mouse-move-speed-6-to-1[low].pcapng` | Mouse move speed 6 to 1 (low) | PCAPNG | 134596 | 2088 | 04d9:a09f | Baseline for captures 77-92; one full vendor transaction | Analyzed |
| 77 | `77-mouse-move-speed-1[low]-11[max].pcapng` | Mouse move speed 1 (low) 11 (max) | PCAPNG | 191556 | 2978 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 78 | `78-mouse-move-speed-11[max]-enhance-pointer-precision[checked].pcapng` | Mouse move speed 11 (max) enhance pointer precision (checked) | PCAPNG | 112964 | 1750 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 78 | `78-mouse-move-speed-11[max]-to-6-enhance-pointer-precision[unchecked].pcapng` | Mouse move speed 11 (max) to 6 enhance pointer precision (unchecked) | PCAPNG | 142276 | 2208 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 78 | `78-mouse-move-speed-6-enhance-pointer-precision[checked].pcapng` | Mouse move speed 6 enhance pointer precision (checked) | PCAPNG | 113732 | 1762 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 80 | `80-mouse-reset-profile-and-apply.pcapng` | Mouse reset profile and apply | PCAPNG | 152140 | 2356 | 04d9:a09f | Two full vendor transactions; both byte-identical to capture 76 | Analyzed |
| 81 | `81-mouse-scroll-speed-3-to-11[max].pcapng` | Mouse scroll speed 3 to 11 (max) | PCAPNG | 133060 | 2064 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 82 | `82-mouse-scroll-speed-11[max]-1[low].pcapng` | Mouse scroll speed 11 (max) 1 (low) | PCAPNG | 129220 | 2004 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 83 | `83-mouse-scroll-speed-1[low]-scroll-one-page[checked].pcapng` | Mouse scroll speed 1 (low) scroll one page (checked) | PCAPNG | 118468 | 1836 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 84 | `84-mouse-scroll-speed-1[low]-to-9-scroll-one-page[unchecked].pcapng` | Mouse scroll speed 1 (low) to 9 scroll one page (unchecked) | PCAPNG | 136132 | 2112 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 85 | `85-mouse-scroll-speed-9-to-3-scroll-one-page[checked].pcapng` | Mouse scroll speed 9 to 3 scroll one page (checked) | PCAPNG | 151364 | 2350 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 86 | `86-mouse-scroll-speed-3-scroll-one-page[unchecked].pcapng` | Mouse scroll speed 3 scroll one page (unchecked) | PCAPNG | 107204 | 1660 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 87 | `87-mouse-double-click-speed-5-to-10[max].pcapng` | Mouse double click speed 5 to 10 (max) | PCAPNG | 122436 | 1898 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 88 | `88-mouse-double-click-speed-10[max]-to-0[low].pcapng` | Mouse double click speed 10 (max) to 0 (low) | PCAPNG | 133444 | 2070 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 89 | `89-mouse-double-click-speed-0[low]-to-5.pcapng` | Mouse double click speed 0 (low) to 5 | PCAPNG | 107716 | 1668 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 90 | `90-mouse-key-response-4ms-to-100ms[max].pcapng` | Mouse key response 4ms to 100ms (max) | PCAPNG | 119492 | 1852 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 91 | `91-mouse-key-response-100ms[max]-1ms[low].pcapng` | Mouse key response 100ms (max) 1ms (low) | PCAPNG | 107716 | 1668 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |
| 92 | `92-mouse-key-response-1ms[low]-to-4ms.pcapng` | Mouse key response 1ms (low) to 4ms | PCAPNG | 107204 | 1660 | 04d9:a09f | One full vendor transaction; configuration byte-identical to capture 76 | Analyzed |

## Reproducing the checks

From a checkout with the captures in `usbpcap/`:

```bash
go test ./internal/holtek -run 'TestCapture|TestAllCapture|TestCaptures'
```

The tests read every `*.pcapng` in `usbpcap/`, resolve the device by its
`0x83` handshake, decrypt the feature reports with `FB1570`, require the
captured 15-command/11-OUT-block transaction, and verify that the Mouse-page
captures 76–92 contain no changed configuration byte. They also require that
only the captured command identifiers are constructed by the protocol package.

