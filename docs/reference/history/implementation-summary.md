# Implementation summary — capture review

> Historical record of the capture review that was made when the supplied set
> was numbered 00–92. It has been archived under `reference/history/`. The
> filenames were later corrected to a unique sequential 00–94 set: the
> button-10 capture is now 94 and the three captures formerly numbered 78 are
> now 78–80. The file count and transaction count did not change. Capture
> numbers below use the current numbering, except where the historical 00–92
> state is described. The current implementation and verification status are
> summarised in
> [hardware support](../../hardware/README.md); the current protocol record is
> [usb-protocol/README.md](../../usb-protocol/README.md).

Date: 2026-12-15

This pass completed the full audit of the supplied USBPcap files (numbered
00–92 at the time) and closed the implementation/safety gaps that the new
evidence revealed. It did not add speculative firmware features.

## Evidence outcome

- All **95** files were readable and were parsed, not skipped. The complete
  per-file inventory is in
  [`usb-protocol/captures.md`](../../usb-protocol/captures.md).
- At the time of this pass, number **79** was missing, number **12** had two
  distinct files, and number **78** had three distinct files; none of the
  three was a byte-duplicate. The set has since been corrected to the unique
  sequential range 00–94: the button-10 file is now **94**, and the three
  former 78 files are now **78–80**.
- `00-initial-config.pcapng` is enumeration/descriptor traffic only.
- The other **94** files contain **96** complete vendor transactions (captures
  19 and 81 contain two each). Every transaction has the captured 15-command
  and 11-OUT-block sequence and decrypts with key `FB1570`.
- The only feature-report command identifiers in all 95 files are
  `01 02 03 08 0b 0c 0d 10 11 12 83`.
- `0x04`, `0x07` and `0x8b` are **not** command identifiers in any file.
  In the decrypted configuration payloads, `0x04` and `0x07` occur only as
  ordinary data and `0x8b` does not occur at all. No HID report ID or USB
  request code with those values exists in the captures.
- Captures **76–93** (Mouse move speed, Enhance pointer precision, Scroll
  speed, Scroll one page, Double-click speed, Key response) all contain the
  **byte-for-byte identical** configuration transaction of capture 76. They
  provide no new USB field. The vendor utility's Mouse-page controls are
  host/OS-level in the captured installation.
- The high-DPI captures confirm 12,000, 16,000 and 24,000 DPI through the
  `0x11` table alone. 8,000 DPI was not directly captured (the vendor table
  assigns it the same `0x5f` byte captured for 16,000). No 32,000 DPI capture
  exists, and the vendor table plus its above-12,000 halving path covers at
  most 24,000 DPI. The application therefore continues to accept 100–24,000
  and rejects values above 24,000.
- No configuration read-back, onboard profile selector, macro, key-response
  value or lift-off/distance command was found.
- The attached target was reachable for read-only checks: the 28-byte
  interface-2 report descriptor matched, the compatibility gate reached
  `verified`/`ready`, and the 0x83/GET_REPORT handshake confirmed key
  `FB1570` (live token `02 0f f2 40 00 00`). No configuration write was sent.

## Code changes

| File | Change |
|---|---|
| `internal/holtek/protocol.go` | Added the three uncaptured vendor identifiers as documentation constants, an explicit **captured-command allow-list**, `IsCapturedCommand`, and `ErrUnconfirmedCommand`. `Command`/`CommandWithKey` now refuse any identifier outside the captured set before building a packet. The existing command payloads and cipher are unchanged. |
| `internal/holtek/protocol_test.go` | Added `TestUncapturedVendorCommandsAreBlocked`, covering 0x04/0x07/0x8b and arbitrary unknown IDs, while confirming every captured ID remains constructible. |
| `internal/holtek/capture_test.go` | Extended the capture audit from a fixed 59–75 list to **all files in `usbpcap/`**: enumeration-only capture 00, all 94 action files and 96 transactions, the command allow-list, and decoded-transaction equality of captures 76–93 with capture 76. |
| `internal/app/capabilities.go` | Updated DPI, Mouse Speed, Scroll Speed, Double Click and Key Response notes with the 76–93 evidence. Added capabilities for Enhance pointer precision, Scroll one page, Distance/lift-off and 32,000 DPI, with honest implemented/host-only/unknown statuses. |
| `internal/app/ossettings_test.go` | Added assertions that the new capability rows remain host-only, unavailable or unknown as appropriate; the existing capability-vs-firmware separation test is preserved. |
| `web/app.js` | The Performance page now states that the vendor Mouse-page controls produced no USB configuration change (captures 76–90), labels the acceleration toggle as the enhance-precision equivalent, and explicitly marks key response, lift-off/distance, Scroll one page and 32,000 DPI as unavailable. The existing host-setting read-back flow is unchanged. |

No changes were made to the USBFS backend, device discovery/gating, the cipher,
the udev rule, the store schema, the supported VID/PID (`04d9:a09f`) or the
existing DPI/polling/lighting/button-table write sequences.

## Documentation changes

- Added the capture inventory (now part of
  [`usb-protocol/captures.md`](../../usb-protocol/captures.md)): all 95 files
  with size, PCAPNG packet count, target VID/PID, scenario, result and
  analysis status.
- Extended the protocol record (now
  [`usb-protocol/README.md`](../../usb-protocol/README.md)) to captures 00–94:
  the 76–93 negative result, the captured command/search result, the high-DPI
  evidence table (8,000/12,000/16,000/24,000/32,000), the Mouse-page evidence
  matrix and updated implementation/unknown lists.
- Updated the README, capture evidence, protocol record, hardware support,
  hardware verification, feature audit, testing and test-results documents so
  their capture ranges, Mouse-page status and physical-test checklists agree
  with the new evidence.
- Added the recorded test results (now
  [`reference/test-results.md`](../test-results.md)) with the automated results
  and the remaining physical-validation work.

## Safety decisions preserved

- Unconfirmed commands are blocked at the protocol command builder, not merely
  omitted by the UI.
- No firmware write was added for any Mouse-page control, key response,
  lift-off/distance or 32,000 DPI.
- Profiles remain host-local. No onboard profile selector is claimed; the
  vendor's `0x02` argument remained `01` in every capture.
- No configuration read-back command is known. Every firmware write result
  remains unverified.
- No physical mouse write was performed during this pass. The physical
  checklist remains required before claiming hardware validation.
