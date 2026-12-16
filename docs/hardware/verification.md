# Physical verification

This document records what was verified on the attached `04d9:a09f` target
and defines the controlled procedure for the remaining hardware tests. The
protocol itself is in [../usb-protocol/README.md](../usb-protocol/README.md);
the capability matrix is in [README.md](README.md).

## 1. Current status

As of the latest recorded session (2026-12-15):

- the target enumerated and was identified as `04d9:a09f`;
- the three-interface layout, endpoints and the interface 0/1 HID report
  descriptors were read;
- the interface-2 28-byte report descriptor was read through USBFS and matched
  the documented descriptor;
- the read-only `GET_REPORT` diagnostic and the observed `0x83`/GET_REPORT
  read handshake were performed;
- the cipher key `FB1570` was confirmed and the handshake returned a live
  token;
- the write gate reached `ready` and interface 2 could be opened and claimed by
  the local desktop user;
- the KDE/KWin per-device pointer-acceleration property was changed, read back
  and restored.

No configuration write was executed on the physical target. In particular, no
`0x03` token echo, `0x12` button-table block, interrupt-OUT configuration
transfer or `0x08` commit was sent to the physical mouse. The write paths are
covered by protocol, sequence and mock tests, but those tests are not physical
verification.

The button table was not written because its current contents cannot be read
or backed up. The DPI, polling-rate and lighting writes are implemented from
captures 19–94 but their reduced feature-only transaction is not present in
the vendor captures and has not been exercised on hardware.

## 2. Inspection record (2026-12-15)

### 2.1 Device identification

| Item | Value |
|---|---|
| USB VID:PID | `04d9:a09f` |
| Kernel sysfs path | `/sys/bus/usb/devices/2-2` (an earlier attach was `2-3.1`; a later run used `5-4`) |
| USB bus/device | bus 2, device 13 (`/dev/bus/usb/002/013`); other runs used bus 2/device 9 and bus 5/device 6 |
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

### 2.2 Interface and endpoint map

| Interface | Class / subclass / protocol | HID report length | Endpoint | Type | Max packet | Interval | Kernel driver |
|---|---|---|---|---|---|---|---|
| 0 | HID / 1 (boot) / 2 (mouse) | 71 bytes | `0x81` IN | interrupt | 16 | 1 | `usbhid` |
| 1 | HID / 0 / 0 | 117 bytes | `0x82` IN | interrupt | 32 | 2 | `usbhid` |
| 2 | HID / 0 / 0 (vendor usage page) | 28 bytes | `0x03` OUT | interrupt | 64 | 4 | none |

Interface 2 has no IN endpoint. Linux therefore does not create a
`/dev/hidraw` node for it, and the application must use USBFS directly.
Interfaces 0 and 1 remain owned by `usbhid`; no driver was detached.

The 64-byte maximum packet on the OUT endpoint is larger than the 32-byte
report declared by the report descriptor. The vendor driver writes the 64-byte
button table as two 32-byte interrupt-OUT transfers.

### 2.3 HID report descriptors

The kernel caches the descriptors for interfaces 0 and 1 because they have HID
drivers. The bytes read from sysfs are:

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
(report ID 6). The keyboard interface matches the firmware's key-combination
button actions; it does not establish macro support.

Interface 2 has no kernel HID device, so its descriptor cannot be read from
sysfs. It was read through a USBFS `GET_DESCRIPTOR(Report)` control transfer
and matches the documented 28-byte descriptor exactly:

```text
06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08 95 20 09 21 91 02
09 22 95 08 b1 02 c0
```

It declares a 32-byte output report and an 8-byte feature report, with no
report IDs. The same bytes are returned by the application's compatibility
gate and stored in diagnostics under
`device.compatibility.reportDescriptorHex`.

### 2.4 Legacy GET_REPORT-only diagnostic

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
An earlier `06 06 00 03 …` decoding used the Argus key `FB1313`, which is not
the target key. Without the `0x83` read request the reply is not
configuration data.

### 2.5 Observed 0x83/GET_REPORT read handshake

The application ran the observed read handshake on the attached device:

```text
SET_REPORT  0x83 00 00 00 00 00 00 (encrypted with FB1570)
GET_REPORT  0xA1/0x01, wValue 0x0300, wIndex 2, wLength 8
```

First run:

| Field | Value |
|---|---|
| Wire bytes | `27 28 f5 ff 04 fa f6 ee` |
| Decrypted with `FB1570` | `83 02 0f f2 00 00 00 00` |
| Length | 8 |
| Protocol checksum | invalid (expected for this reply) |
| State | `key-confirmed` |
| Cipher key | `FB1570` |
| Token | `02 0f f2 00 00 00` |

The official-driver capture `01-dpi-change-2500-to-2400.pcapng` frames 37–41
shows the same request shape with token `02 0f f2 40 00 00`. The live token
differed in one byte, consistent with the token being live device state.

A later read-only run of the same probe (same day, device at bus 5/device 6,
sysfs `5-4`) returned wire `25 28 f5 ff 04 fa f6 ee`, plaintext
`83 02 0f f2 40 00 00 00`, and token `02 0f f2 40 00 00`. Key `FB1570` was
confirmed again and the token now matched the capture. The two runs are direct
evidence that the six-byte token is live device state.

The probe did not send the `0x03` token echo, any `0x12` block or the `0x08`
commit. Recorded log excerpt:

```text
[USB] report descriptor interface=2 request=GET_DESCRIPTOR length=28 result=ok
[USB] SET_REPORT feature=button-table command=0x83 interface=2 reportId=0 payloadLength=8 result=ok
[USB] GET_REPORT feature=configuration interface=2 reportId=0 payloadLength=8 result=ok
[USB] handshake interface=2 result=key-confirmed cipherKey=FB1570 tokenLength=6
```

This excerpt is from the recorded session. Later logging-label cleanups changed
some field values; use the current command output when reproducing the probe.

### 2.6 OS-level interop

KDE/KWin exposed the target as pointer event `event10` with vendor `1241`
(`0x04d9`) and product `41119` (`0xa09f`). A `pointerAcceleration` change was
applied through `org.kde.KWin.InputDevice`, read back as the new value, and
restored to 0. The KWin property API is the same one Plasma's Mouse KCM uses.
This is a host pointer setting; it says nothing about mouse firmware DPI.

### 2.7 Safety record

- Normal user, no root, no interface/driver detach.
- Interface 2 was claimed only for the descriptor, GET_REPORT and the
  read-only handshake request; it was released afterwards.
- Interfaces 0 and 1 were left with `usbhid`; normal mouse movement and
  clicking were not interrupted.
- The only SET_REPORT sent was the observed `0x83` read request. No `0x03`
  echo, `0x12` block, `0x08` commit or interrupt-OUT configuration transfer
  was sent.
- No firmware flashing, factory reset or guessed memory write was performed.
- No unrelated USB devices were included in the report.

## 3. Read-only checks for a pre-flight

Run these as the normal desktop user. None sends the `0x03` token echo, a
`0x12` configuration block or an interrupt-OUT configuration transfer.

```bash
lsusb -t
lsusb -v -d 04d9:a09f
udevadm info -a -n /dev/bus/usb/002/013

./solakaka-sm809 --diagnostics > /tmp/sm809-diagnostics.json
./solakaka-sm809 --read-feature > /tmp/sm809-feature-probe.json
./solakaka-sm809 --probe-handshake > /tmp/sm809-handshake.json
```

Check the report:

- `device.writeGate` must be `ready`;
- `device.compatibility.state` must be `verified`;
- the 28-byte descriptor check must pass;
- the handshake probe must report `keyConfirmed: true` and cipher key
  `FB1570`;
- `udev.installed` should be true.

If the gate is not ready, stop and resolve the reported permission or layout
issue. Do not use root to force a write.

## 4. Safety rules before any write

The firmware has no configuration read-back command in the available
evidence. The application cannot capture the current table or settings. A
write may therefore overwrite a configuration the user considers working.

- The HTTP API requires `acknowledge: true`; the UI sets it when the user
  chooses **Apply to mouse**.
- There is no separate first-write warning dialog.
- The application never claims it read the current configuration.
- A tester who needs to preserve the current behaviour should use the vendor
  Windows software on a separate machine or avoid writing until the risk is
  accepted. This project does not use Windows or Wine.
- Use a recoverable test device when testing a minimal feature-only
  transaction or an interrupted transfer.
- Never use root, force a driver detach, or send an identifier outside the
  captured command allow-list.

The least invasive transport test is to write the active button table using
the captured SM809 factory defaults and then verify that the mouse still
behaves as expected. That is not a no-op if the mouse's actual table differs.
Record the decision and the exact table/profile used.

## 5. Button-table procedure

### Preconditions

1. Install udev access and reconnect the mouse:

   ```bash
   sudo ./packaging/install-udev.sh
   sudo udevadm control --reload-rules
   # unplug and reconnect the mouse
   ```

2. Confirm the target in `lsusb`. The ID may appear under a generic OEM name.
3. Confirm the diagnostic checks in section 3.
4. Start `./solakaka-sm809` on KDE Wayland and confirm that the header shows
   the selected device as connected.

### Steps

1. Open **Keys**. Select a physical button on the mouse photograph or in the
   tile list. Confirm that the red marker lands on the selected physical
   button for each selection, including locked Buttons 12/13, and stays on
   that button when the window is resized.
2. Buttons 12 and 13 must show as locked and must not offer alternative
   functions. Choose a reversible, non-essential assignment. A safe example is
   Button 5 (default `Button 5`) or Button 10 (default `Fire Click`).
3. Select a key/media assignment that is easy to observe and click **Apply to
   mouse**.
4. The API result must remain unverified and the UI must report only that the
   settings were sent. Any claim of verified success is a bug.
5. Test the mouse:
   - left, right, middle and scroll still work;
   - the changed button produces the selected action;
   - if the changed slot is not physically observable, do not label the slot
     test passed.
6. Unplug and reconnect the mouse. Re-test the changed action and record
   whether it persisted. The app must not claim that it read the mouse.
7. Restore a known-good table through the app (for example, reset the profile
   to the captured SM809 defaults, save and apply the button table). Verify
   that the mouse still works.
8. Test the locked-button guard: attempt to change Button 12/Left Click or
   Button 13/Right Click in the UI, through a profile export/import and
   through the API. The UI must not offer an editor and the API must reject
   the change. Confirm that the table still contains the click functions.
9. If a write is deliberately interrupted (only with a recoverable test
   device), confirm that the app reports the device state as unknown and does
   not retry automatically. Recover by reconnecting and writing known-good
   data.

### Expected verification after a successful run

- Active block-1 button-table write and persistence.
- Physical button behaviour for the tested buttons.
- Locked Button 12/13 behaviour after profile, import and reset workflows.
- Basic scroll/click functions after reconnect.

## 6. DPI procedure

1. Open **Performance**. The captured defaults are eight stages, active stage
   2, `1000 / 1600 / 2400 / 3200 / 4800 / 6400 / 12000 / 22800` DPI, and eight
   stage colours. The edges are 100 and 24,000 DPI in 100-DPI steps.
2. Set **Active stage** to 2, choose **Save**, then choose **Apply to mouse**.
   The API result must remain unverified; the UI reports only that the
   settings were sent.
3. Move the mouse slowly across the pad and compare cursor speed with the
   previous known speed. Optionally use an application that measures pointer
   movement over a fixed distance.
4. Press the mouse's DPI +/− buttons. The active stage must cycle among the
   configured stages. Record the indicator LED and compare it with the
   **DPI** table's colour.
5. Change one stage value (for example stage 2: 1600 → 1700), save and apply.
   Move the mouse and observe the speed change. A change of the expected small
   amount supports the 100-DPI encoder path.
6. Change the number of stages (for example 8 → 3), choose an active stage in
   the new range, save and apply. Press DPI +/− and check that the cycle
   respects the stage count. Restore eight stages afterwards.
7. Change one stage colour and apply. Press DPI +/− until that stage is active
   and check the LED colour.
8. Reconnect the mouse. Recheck the active stage, DPI values, stage count and
   colours. A value that survives reconnect means the `0x08` commit persisted
   it; the application still reports the result as unverified because it did
   not read it back.
9. High-DPI range tests:
   - The factory default stage 8 is 22,800 DPI. Change a stage to 16,000 and
     apply it; check that cursor speed changes as expected.
   - Change the same stage from 1,600 to 24,000 and back to 1,600, as in
     captures 59–62. The app accepts these transitions because the official
     driver's captured transactions contain no extra high-range command.
   - Test 8,000 DPI if a direct comparison is useful. It was not directly
     captured; the vendor table assigns it the same byte as 16,000 (`0x5f`).
   - Because 12,000 and 24,000 share the table byte `0x8f`, test whether the
     mouse responds differently at 12,000 and 24,000. Record the result; the
     protocol has no read-back with which to distinguish them.
   - Do not test 32,000 DPI as a supported value. No capture contains it, and
     the application rejects it.

## 7. Polling-rate procedure

The configured rate is the mouse's reporting rate, not the USB descriptor's
`bInterval`. Use a Linux evdev measurement tool on the mouse's event node.

1. Find the event node:

   ```bash
   libinput list-devices
   # or:
   grep -H . /sys/class/input/event*/device/name | grep -i 'mouse'
   ```

   Use the node that receives the mouse's motion events, not the keyboard
   interface of the same composite device.
2. Install or build a report-rate tool. `evhz` (AUR or upstream source) is one
   common choice:

   ```bash
   sudo evhz -d /dev/input/eventN
   ```

   `libinput debug-events --device /dev/input/eventN` or `evtest` can show
   motion events and timestamps but do not compute a rate as directly. The
   reading must be taken while the mouse is moving; an idle mouse reports no
   motion. Kernel/HID coalescing and the surface can affect the exact number.
3. In **Performance**, choose **125 Hz**, save, and choose **Apply to mouse**.
   The page applies its DPI and polling settings as separate feature
   transactions. Move the mouse continuously and record the measured rate. It
   should be approximately 125 Hz.
4. Repeat for **250**, **500** and **1000 Hz**. The capture-confirmed code
   mapping is `08`, `04`, `02`, `01` respectively.
5. Reconnect and repeat the 1000 Hz measurement. Check whether the setting
   persisted and that DPI, lighting and button behaviour were not changed by
   the polling write.
6. If the measured rate does not change, check:
   - the correct event node;
   - that the write result was not a failure (the log shows the transfer
     step);
   - that the mouse is wired and not in a power-saving/wireless mode.

## 8. Lighting procedure

For each mode, open **Lighting**, choose the effect, set the controls shown by
the UI, choose **Save**, then choose **Apply to mouse**. The UI hides
parameters that a mode does not transmit.

1. **Off**: mode 0. Write. All lighting should turn off.
2. **Standard**:
   - Fixed red (`#ff0000`), intensity high, cycle colours off. Write.
   - Change fixed colour to green and blue; each should change the LEDs.
   - Enable cycle colours; the LEDs should cycle.
   - Change intensity low/middle/high and compare brightness.
3. **Breathing**: set pulsation 0 (slow) and 4 (fast), with cycle colours.
   Verify the breathing rate and that the cycle uses the device palette.
4. **Neon**: pulsation 0/4 and intensity low/high. Verify both change the
   effect.
5. **Wave**: pulsation 0/4 and intensity low/high. These match captures
   33–36 and 45.
6. **Key reaction**: intensity and loop/fixed colour. Write `05 ff 02` for
   high/loop and `05 ff 00` for high/fixed, as in captures 46–49.
7. **Trailing** and **Drag back and forth**: length 0 (short) and 4 (long),
   loop/fixed colour. The wire length byte is `4 - length`.
8. **Slide**: intensity and loop colour. The wire byte for loop is `01`,
   fixed is `00` (capture 54).
9. **YO-YO**: intensity, speed/pulsation and loop/fixed colour. The vendor
   byte packs colour in the low nibble and `4 - pulsation` in the high nibble
   (captures 65–71). Verify both speed and colour.
10. **Marbles**: intensity and speed/pulsation, sent as `4 - pulsation` in
    data[2] (captures 72–75). Verify both.
11. **Flying star**: intensity and loop/fixed colour.
12. After each test, reconnect the mouse and confirm the mode, colour,
    intensity/speed/length and loop setting persist. The result is still
    reported as unverified by the application.

The eight-colour cycle palette is constant in all captures. This application
does not rewrite it. If the cycle colours on the mouse differ from
`red, green, blue, yellow, magenta, cyan, orange, white`, the palette was
likely set by another tool; record it rather than assuming it is wrong.

## 9. Mouse-page host settings (captures 76–93)

These are not firmware tests. Captures 76–93 show that changing the vendor
utility's move speed, pointer precision, scroll speed, scroll-one-page,
double-click speed or key response rewrites the identical profile
configuration. The application therefore implements host equivalents through
KDE/KWin where an equivalent exists and does not send a firmware value.

1. On KDE Plasma, open **Performance** and use the **Pointer** panel.
2. Change move speed (pointer acceleration) and choose **Apply pointer
   settings**. Confirm that the API reports a read-back and that pointer speed
   changes. The value is not expected to survive if KDE's own configuration is
   reset, because it is a host setting.
3. Toggle pointer acceleration (enhance pointer precision) and apply. Confirm
   that the KWin property is read back.
4. Change scroll speed and apply. Confirm the KWin `scrollFactor` read-back.
   The vendor's “Scroll one page” checkbox has no per-device KWin equivalent
   and is not offered.
5. Change the global double-click interval and apply. Confirm the
   `kdeglobals` read-back. This affects all applications.
6. Key response (1–100 ms) has no host equivalent here and is not
   implemented. Do not attempt to write it: captures 91–93 provide no USB field
   or command for it.
7. Lift-off/distance is not implemented. No capture changes the vendor
   `Distance` setting, and the vendor `0x04` condition remains unverified.

Record the KDE/KWin version and the read-back results. Do not label these tests
as mouse firmware validation.

## 10. Recording results

For each test, record:

- date, app version, KDE/Plasma/KWin and session type;
- `--diagnostics` JSON before and after;
- the profile values and the exact write action used;
- the USB transfer result and any failure step shown by the app;
- the observed physical behaviour (cursor speed, measured report rate, LED
  effect, persistence after reconnect);
- for failures, the full app log and whether reconnect restored normal
  behaviour.

Do not describe a hardware test as passed based on the mock backend, a unit
test or a successful USB transfer. A physical observation is required. A
completed transfer remains unverified because there is no read-back.

## 11. Evidence still needed

The remaining protocol questions are listed in
[../usb-protocol/README.md](../usb-protocol/README.md). In summary:

- acceptance of the minimal feature-only write transaction;
- the role of button-table blocks 2–4;
- when the vendor uses `0x04`, `0x07` and `0x8b`;
- the physical interpretation of aliased high-DPI codes;
- reconnect persistence for DPI, polling and lighting;
- lighting mode, colour, speed and brightness behaviour;
- key response and lift-off/distance, for which no firmware field is
  established.

## 12. Historical screenshot

![Read-only feature probe response](../screenshots/feature-probe.png)

*Headless-browser render of the earlier UI's Device page during the read-only
audit. It shows the legacy GET_REPORT-only diagnostic, not the 0x83 handshake.
The screenshot predates the current Profiles/Keys/Performance/Lighting UI and
the newer feature write pages.*
