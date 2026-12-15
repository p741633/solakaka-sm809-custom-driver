# Physical verification workflow — DPI, polling rate and lighting

**Status: read-only checks passed; configuration writes not executed.** The
latest session reached the target at `/dev/bus/usb/005/006` (bus 5, device 6),
read and matched the 28-byte interface-2 report descriptor, and confirmed key
`FB1570` with the read-only `0x83`/GET_REPORT handshake. No configuration
write was attempted because the current configuration cannot be read back or
backed up. Everything below is the controlled procedure for the remaining
write tests. The protocol and mock tests pass, but they do not prove that the
firmware accepts the feature-only write transaction.

Read [`usb-protocol.md`](usb-protocol.md) first. In particular:

- every write is **transfer completed — unverified**; there is no read-back;
- the vendor always writes every configuration block, while this application
  sends only the selected feature's blocks plus the `0x08` commit;
- captures 59–62 show high-DPI writes up to 24000 DPI using only the `0x11`
  table, with no vendor high-range flag command, so the app now supports the
  full 100–24000 range and range crossings; the exact high-value
  interpretation still needs a physical check;
- the lighting cycle palette (`0x10` index 0) is not rewritten by the lighting
  write, so loop-colour modes use the palette already stored on the mouse.
- captures 76–92 show that the vendor Mouse-page move speed, pointer
  precision, scroll speed, scroll-one-page, double-click speed and key
  response controls do not change the USB configuration. Their host
  equivalents are tested in KDE, not on the mouse. Key response (1–100 ms)
  and lift-off/distance have no established USB command and no host value
  implemented here.

## Preconditions

1. Install udev access and reconnect the mouse:

   ```bash
   sudo ./packaging/install-udev.sh
   sudo udevadm control --reload-rules
   # unplug and reconnect
   ```

2. Run as the normal desktop user. Use the read-only diagnostics to confirm
   that the write gate is `ready`, the descriptor is verified, and the
   handshake probe reports `FB1570`:

   ```bash
   solakaka-sm809 --diagnostics > /tmp/sm809-before.json
   solakaka-sm809 --probe-handshake > /tmp/sm809-handshake.json
   ```

   The normal **Device** dialog shows the simplified connection state; the
   compatibility checks and handshake evidence are in the diagnostic JSON.
3. Save a copy of the current profile. The diagnostics report from step 2 is
   the reference. The application's profile store is backed up before every
   feature write. The mouse's previous configuration cannot be backed up
   because it cannot be read.
4. Keep the official Windows driver/software available on a separate machine
   as a recovery path. Do not use Wine or the Windows software in this Linux
   process. If a feature write fails mid-sequence, reconnect the mouse and
   review the setting before retrying. The application never retries
   automatically.

## DPI

1. Open **Performance**. The captured defaults are: 8 stages, active stage 2,
   `1000 / 1600 / 2400 / 3200 / 4800 / 6400 / 12000 / 22800` DPI, and eight
   stage colours. The edge labels are 100 and 24,000 DPI in 100 steps.
2. Set **Active stage** to 2, choose **Save**, then choose **Apply to mouse**.
   The API result must remain **transfer completed — unverified** (or the mock
   wording in `--mock`); the UI reports only that the settings were sent.
3. Move the mouse slowly across the pad. Compare cursor speed with the
   previous known speed. Optionally use an application that reports pointer
   movement (for example a small X/Y capture window) and move the mouse by a
   fixed distance.
4. Press the mouse's DPI +/− buttons. The active stage must cycle among the
   configured stages. Record the active stage indicator LED and compare it
   with the colour in the **DPI** table.
5. Change one stage value (for example stage 2: 1600 → 1700), save, and apply
   it to the mouse.
   Move the mouse and observe the speed change. If the speed changes by the
   expected small amount, the 100-DPI encoder path is working.
6. Change the number of stages (for example 8 → 3) and set **Active stage** to
   a value in the new range. Save and apply. Press DPI +/− and check that the
   cycle respects the stage count. Restore 8 stages afterwards.
7. Change one stage colour and apply. Press DPI +/− until that stage is active
   and check the LED colour.
8. Reconnect the mouse. Recheck the active stage, DPI values, stage count and
   colours. A value that survives reconnect means the `0x08` commit persisted
   it; the application still reports the result as unverified because it did
   not read it back.
9. High-DPI range test:
   - The factory default stage 8 is 22,800 DPI. Change a stage to 16,000 and
     apply it; check that the cursor speed changes as expected.
   - Change the same stage from 1,600 to 24,000 and back to 1,600, following
     captures 59–62. The app now accepts these transitions because the official
     driver's captured transactions contain no extra high-range command.
   - Test 8,000 DPI if a direct comparison is useful. It was not directly
     captured; the vendor table assigns it the same byte as 16,000 (`0x5f`).
   - Because 12,000 and 24,000 share the same table byte (`0x8f`), also test
     whether the mouse responds differently at 12,000 and 24,000. Record the
     result; the protocol has no read-back with which to distinguish them.
   - Do not test 32,000 DPI as a supported value: no capture contains it, the
     captured vendor table plus its halving path covers at most 24,000, and
     the application rejects it.

## Polling rate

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
2. Install/build a report-rate tool. `evhz` (AUR or its upstream source) is the
   small standard tool for this:

   ```bash
   sudo evhz -d /dev/input/eventN
   ```

   `libinput debug-events --device /dev/input/eventN` or `evtest` can also be
   used to see motion events and timestamps, but they do not compute a rate as
   directly. The reading must be taken while the mouse is moving; an idle
   mouse reports no motion. Kernel/HID coalescing and the surface can affect
   the exact number.
3. In **Performance**, choose **125 Hz**, save, and choose **Apply to mouse**.
   The page applies its DPI and polling settings as separate feature
   transactions. Move the mouse continuously and record the measured rate. It
   should be approximately 125 Hz (not exactly 125 on every sample).
4. Repeat for **250**, **500** and **1000 Hz**. The capture-confirmed code
   mapping is `08`, `04`, `02`, `01` respectively. Record the observed rate
   and any deviation.
5. Reconnect and repeat the 1000 Hz measurement. Check whether the last
   setting persisted. Also verify that DPI, lighting and button behaviour were
   not changed by the polling write.
6. If the measured rate does not change, check:
   - the correct event node;
   - that the write result was not a failure (the log shows the transfer
     step);
   - that the mouse is wired and not in a power-saving/wireless mode. The
     supplied captures are from the wired target.

## Lighting

For each mode, open **Lighting**, choose the effect, set the controls shown by
the UI, choose **Save**, then choose **Apply to mouse**. The UI hides
parameters that a mode does not transmit.

1. **Off**: mode 0. Write. All lighting should turn off.
2. **Standard**:
   - Fixed red (`#ff0000`), intensity high, loop colours off. Write.
   - Change fixed colour to green and blue; each should change the LEDs.
   - Enable loop colours; the LEDs should cycle.
   - Change intensity low/middle/high (the captured range is 0–255) and
     compare brightness.
3. **Breathing**: set pulsation 0 (slow) and 4 (fast), with loop colours.
   Verify the breathing rate and that the cycle uses the device palette.
4. **Neon**: pulsation 0/4 and intensity low/high. Verify both change the
   effect.
5. **Wave**: pulsation 0/4 and intensity low/high. These match captures
   33–36 and 45.
6. **Key reaction**: intensity and loop/fixed colour. Write `05 ff 02` for
   high/loop and `05 ff 00` for high/fixed, as in captures 46–49.
7. **Trailing** and **Drag back and forth**: length 0 (short) and 4 (long),
   loop/fixed colour. Compare captures 50–53. The wire length byte is
   `4 - length`.
8. **Slide**: intensity and loop colour. The wire byte for loop is `01`,
   fixed is `00` (capture 54).
9. **YO-YO**: intensity, speed/pulsation and loop/fixed colour. The vendor byte
   packs colour in the low nibble and `4 - pulsation` in the high nibble
   (captures 65–71). Verify both the speed and colour.
10. **Marbles**: intensity and speed/pulsation, sent as `4 - pulsation` in
    data[2] (captures 72–75). Verify both.
11. **Flying star**: intensity and loop/fixed colour.
12. After each test, reconnect the mouse and confirm the mode, colour,
    intensity/speed/length and loop setting persist. The result is still
    reported as unverified by the application.

The eight-colour cycle palette is constant in all captures. This application
does not rewrite it. If the loop colours on the mouse differ from
`red, green, blue, yellow, magenta, cyan, orange, white`, the palette was
likely set by another tool; record it rather than assuming it is wrong.

## Mouse-page host settings (captures 76–92)

These are **not firmware tests**. Captures 76–92 show that changing the
vendor utility's move speed, pointer precision, scroll speed, scroll-one-page,
double-click speed or key response rewrites the identical profile
configuration. The application therefore implements host equivalents through
KDE/KWin and does not send a firmware value.

1. On KDE Plasma, open **Performance** and use the **Pointer** panel.
2. Change move speed (pointer acceleration) and choose **Apply pointer
   settings**. Confirm the API reports a read-back and that the pointer speed
   changes. The value is not expected to survive if KDE's own configuration is
   reset, because it is a host setting.
3. Toggle pointer acceleration (enhance pointer precision) and choose **Apply
   pointer settings**. Confirm the KWin property is read back.
4. Change scroll speed and choose **Apply pointer settings**. Confirm the KWin
   `scrollFactor` read-back. The vendor's "Scroll one page" checkbox has no
   per-device KWin equivalent and is not offered.
5. Change the global double-click interval and choose **Apply pointer
   settings**. Confirm the `kdeglobals` read-back. This affects all
   applications, not only the mouse.
6. Key response (1–100 ms) has no host equivalent here and is not
   implemented. Do not attempt to write it: captures 90–92 provide no USB
   field or command for it.
7. Lift-off/distance is not implemented. It has no capture with the vendor
   `Distance` setting changed, and the vendor `0x04` condition remains
   unverified.

Record the KDE/KWin version and the read-back results. Do not label these
tests as mouse firmware validation.

## Recording results

For each test, record:

- date, app version, KDE/Plasma/KWin and session type;
- `--diagnostics` JSON before and after;
- the profile values (DPI stages, active stage, polling rate, lighting mode
  and parameters, fixed colour) and the exact write button used;
- the USB transfer result and any failure step shown by the app;
- the observed physical behaviour (cursor speed, measured report rate, LED
  effect, persistence after reconnect);
- for failures, the full app log and whether reconnect restored normal
  behaviour.

Do not describe a hardware test as passed based on the mock backend, a unit
test, or a successful USB transfer. A physical observation is required.
