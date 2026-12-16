# Recorded test results

> Historical test log from the December 2026 capture and UI passes. The
> current automated test inventory is in [testing.md](testing.md); the current
> capability and verification status is in
> [../hardware/README.md](../hardware/README.md); physical procedures are in
> [../hardware/verification.md](../hardware/verification.md).
>
> At the time of the capture pass, the button-10 capture was still numbered
> 12, three captures shared number 78, and number 79 was absent. The filenames
> have since been corrected to a unique sequential 00–94 set: the button-10
> capture is now `94-button10-change-fireclick-to-browsersearch.pcapng`, and
> the three former 78 captures are now 78–80. The set still has 95 files, 94
> action files and 96 transactions; only filenames changed.

Date: 2026-12-15

Environment: Linux, Go `go1.24.5 linux/amd64`, TShark 5.0.0 for the capture
inspection. The supplied USBPcap files are in `usbpcap/`.

The default `~/.cache/go-build` path was read-only in this environment, so the
Go build cache was placed in a writable temporary directory:

```bash
GOCACHE="$(mktemp -d)" go test ./...
```

## Automated results

| Command                                                | Result                  |
| ------------------------------------------------------ | ----------------------- |
| `go test ./...`                                        | **pass** — all packages |
| `go test -race ./...`                                  | **pass** — all packages |
| `go vet ./...`                                         | **pass**                |
| `go build -o /tmp/solakaka-sm809 ./cmd/solakaka-sm809` | **pass**                |

## New capture-audit tests

| Test                                                   | Result | What it proves                                                                                                                                                                                |
| ------------------------------------------------------ | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TestCapture00IsEnumerationOnly`                       | pass   | Capture 00 contains the target device descriptor (`04d9:a09f`, bcdDevice `03.01`) and no configuration `SET_REPORT`.                                                                          |
| `TestAllCaptureTransactionsUseOnlyCapturedCommands`    | pass   | All 94 action files and 96 transactions use the captured 15-command/11-OUT-block sequence and only the captured command allow-list. Captures 19 and 81 contain exactly two transactions each. |
| `TestCaptures76To93DoNotChangeTheConfigurationPayload` | pass   | The decoded configuration transactions in all 18 files numbered 76–93 match the capture-76 transaction. The vendor Mouse-page settings do not reach the USB configuration channel.            |
| `TestUncapturedVendorCommandsAreBlocked`               | pass   | The command builders reject `0x04`, `0x07`, `0x8b`, `0x00`, `0x05`, `0x99`; every captured command ID remains constructible.                                                                  |

The existing cipher, payload, DPI, polling, lighting, button-table, profile,
store, USB descriptor, device-gating, mock, API, OS-settings and capability
tests also pass as part of `go test ./...`.

## Capture audit summary

- 95 files present at the time, numbered 00–92; 79 absent; 12 had two files
  (button 8 and button 10) and 78 appeared three times. These issues were
  later corrected: the button-10 file is now 94 and the three former 78 files
  are now 78–80, giving a unique sequential 00–94 set.
- 00 enumeration/descriptors only; 94 action files; 96 full transactions.
- Every configuration feature report decrypts with `FB1570` and a valid
  checksum.
- Command IDs found: `01 02 03 08 0b 0c 0d 10 11 12 83` only.
- `0x04`, `0x07`, `0x8b` are absent as command IDs in every file.
- All 18 files in 76–93 have identical feature reports and OUT blocks to
  capture 76.

## Tests not performed

### Physical hardware

None of the configuration writes were run on a physical SM809 Wired in this
pass.

The target was physically reachable and passed the read-only checks in this
pass:

- `lsusb -d 04d9:a09f` reported bus 5, device 6.
- `--diagnostics` resolved the sysfs device `5-4`, manufacturer `E-Signal`,
  product `USB Gaming Mouse`, bcdDevice `03.01`, and the USBFS node
  `/dev/bus/usb/005/006`. It read the **28-byte interface-2 report
  descriptor** through USBFS (`06 00 ff 0a 00 ff a1 01 15 00 26 ff 00 75 08
95 20 09 21 91 02 09 22 95 08 b1 02 c0`) and reported compatibility
  `verified`, udev installed, and `writeGate: ready` with the note that future
  writes still require confirmation.
- `--read-feature` completed a **GET_REPORT-only** diagnostic. Wire
  `2728f5fff00d6676` decrypts to all zeros with `FB1570`; its checksum is
  invalid and it is not interpreted as configuration.
- `--probe-handshake` sent the **read-only** `0x83` request followed by
  GET_REPORT. Wire `2528f5ff04faf6ee` decrypts to `83 02 0f f2 40 00 00 00`;
  the service reported `state: key-confirmed`, key `FB1570`, token
  `020ff2400000`, and `transferCompleted: true`. It did **not** send the `0x03`
  token echo, any configuration block, the `0x02` prefix or the `0x08` commit.

No configuration write was attempted after these checks, because the mouse's
current configuration cannot be read back or backed up and the feature-only
write sequence is exactly the untested behaviour. The device was left
untouched. The list below is therefore still open:

- Button-table writes and reconnection persistence.
- DPI value writes, including 8,000, 12,000, 16,000 and 24,000 DPI, and
  whether 24,000 behaves differently from 12,000.
- Minimal feature-only DPI, polling-rate and lighting writes (the vendor
  captures always write every block).
- Polling-rate value effect measured from evdev.
- Lighting modes, YO-YO/Marbles speed, brightness and colour effects.
- Persistence of any setting after unplug/reconnect.
- Key response and lift-off/distance: no USB command is established; they
  cannot be tested as firmware values.
- Configuration read-back: no command exists; it cannot be tested.

The exact procedure and recording requirements are in
[`../hardware/verification.md`](../hardware/verification.md). Do not mark these
tests passed on the basis of a USB transfer completing or a mock backend.

### Interactive GUI

The embedded web assets were built and their automated tests passed. For this
capture-audit pass, an interactive KDE session was not used; the new UI text
and the capability matrix are covered by source/automated checks, not by a new
screenshot or pointer-behaviour measurement.

## Failed tests

None in the automated suite. The only environment note is the read-only
default Go build cache, which was replaced with a checkout-local cache as
shown above.

## Keys GUI, factory defaults, protected clicks and layer removal (2026-12-16)

The Keys page now uses the captured SM809 factory table (capture 19), a
clickable mouse illustration mapped through the server's physical-button
list, and locked Buttons 12/13. The Layer 1/Layer 2 selector and its UI state
were removed; profiles now carry one active button table, with a local
migration for the older two-layer format.

| Command / check                     | Result                                                                                                                                                                                                                                                                           |
| ----------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `go test ./...`                     | **pass**                                                                                                                                                                                                                                                                         |
| `go test -race ./...`               | **pass**                                                                                                                                                                                                                                                                         |
| `go vet ./...`                      | **pass**                                                                                                                                                                                                                                                                         |
| `go build ./cmd/solakaka-sm809`     | **pass**                                                                                                                                                                                                                                                                         |
| New Go tests                        | **pass** — all 16 factory button mappings, locked-button validation, rejected protected saves/imports, legacy `layers` migration, reset defaults and API state                                                                                                                   |
| Embedded UI checks                  | **pass** — no Layer 1/Layer 2 controls, `selLayer`, `data-layer` or reset-layer code; mouse illustration, `data-slot` clicks and lock handling present                                                                                                                           |
| Headless UI interaction (mock mode) | **pass** — initial selection is Button 1; selecting the mouse illustration or a tile updates the panel immediately; locked spots and tiles are visually distinct; selecting Button 12 shows the lock explanation and no action controls; a configurable button can be reassigned |

No USB protocol command was changed and no configuration write was sent to the
physical mouse. The factory table is an application-side captured default, not
a read-back from the device.

## Keys photograph and red selected-button marker (2026-12-16)

The Keys page now displays the embedded 1600x1600 SM809 product photograph,
with a transparent selection hotspot over each physical button and one red
marker positioned by the selected button's physical number. The marker
coordinates live in `SM809_MOUSE_BUTTONS` as percentages of the original
image and were taken from the official SM809 web driver's numbered mouse
diagram, then registered onto the photograph. The former drawn SVG mouse
illustration was removed.

| Command / check                     | Result                                                                                                                                                                                                                 |
| ----------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `go test ./...`                     | **pass**                                                                                                                                                                                                               |
| `go test -race ./...`               | **pass**                                                                                                                                                                                                               |
| `go vet ./...`                      | **pass**                                                                                                                                                                                                               |
| `go build ./cmd/solakaka-sm809`     | **pass**                                                                                                                                                                                                               |
| Embedded UI checks                  | **pass** — the local `assets/sm809-mouse.jpg` is a 1600x1600 JPEG, marker coordinates exist for all 16 physical buttons, and no remote image URL or drawn-SVG marker remains                                           |
| Headless UI interaction (mock mode) | **pass** — selecting Buttons 1 through 16 moves the single red marker to the mapped physical button, updates the selected-button label immediately, and leaves locked Buttons 12/13 selectable with the marker visible |
| Resize check                        | **pass** — the marker stays at the same percentage position over its button at 900x1000, 1400x1000 and 1240x860, and the photograph keeps its 1:1 aspect ratio                                                         |
| Documentation                       | `docs/screenshots/buttons-dark.png` and `buttons-light.png` regenerated from the headless mock-mode UI                                                                                                                 |

No USB protocol command was changed and no configuration write was sent to the
physical mouse.

## Documentation audit and validation (2026-12-16)

The documentation tree was reorganised and reviewed against the current
source, tests and capture files. No USB protocol command, write sequence or
device-detection behaviour was changed. Documentation-only corrections were
made to capability/diagnostic text, source comment references and packaging
metadata.

The default Go cache was read-only in this environment, so the checks again
used a writable temporary cache:

| Command / check                                              | Result                  |
| ------------------------------------------------------------ | ----------------------- |
| `GOCACHE="$(mktemp -d)" go test ./...`                       | **pass** — all packages |
| `GOCACHE="$(mktemp -d)" go test -race ./...`                 | **pass** — all packages |
| `GOCACHE="$(mktemp -d)" go vet ./...`                        | **pass**                |
| `GOCACHE="$(mktemp -d)" go build -o /tmp/solakaka-sm809 ...` | **pass**                |
| Relative Markdown links, anchors and images                  | **pass** — all resolved |
| `bash -n packaging/PKGBUILD` and install-script syntax       | **pass**                |
| `git diff --check`                                           | **pass**                |

No configuration write was sent to the physical mouse during this pass.

## Go 1.27.5 upgrade validation (2026-12-16)

The module's Go directive was upgraded from Go 1.24 to Go 1.27 and validated
with Go `go1.27.5 linux/amd64`. No USB protocol command, HID report structure,
packet format, device-identification rule or write sequence was changed.

Environment: Arch Linux, Linux x86_64, Go `go1.27.5`, GCC 16.2.1, GTK 3.24.52,
WebKitGTK 4.1 (2.54.5). The default Go module cache was read-only, so the
toolchain and build cache were placed in writable checkout-local directories.

| Command / check                                             | Result                                                                                                                            |
| ----------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- | --------- | ----------------------------------------------------------------------------------------------------------------------- |
| `go mod tidy`                                               | **pass** — no changes after the `go 1.27` directive update                                                                        |
| `go mod verify`                                             | **pass** — all modules verified; the only requirement is the local `third_party/webview_go` replacement                           |
| `gofmt -l cmd internal web`                                 | **pass** — no files reported                                                                                                      |
| `go vet ./...`                                              | **pass**                                                                                                                          |
| `go test ./...`                                             | **pass** — all packages                                                                                                           |
| `go test -race ./...`                                       | **pass** — all packages                                                                                                           |
| `go build ./...`                                            | **pass**                                                                                                                          |
| `go build -o solakaka-sm809 ./cmd/solakaka-sm809`           | **pass**                                                                                                                          |
| `./packaging/build-package.sh`                              | **pass** — built `solakaka-sm809-1.0.7-1-x86_64.pkg.tar.zst` after creating the documentation directory before installing it      |
| `./solakaka-sm809 --version` and `--help`                   | **pass**                                                                                                                          |
| `./solakaka-sm809 --mock --serve`                           | **pass** — loopback UI returned HTTP 200 with the embedded page and shut down cleanly on SIGTERM                                  |
| `./solakaka-sm809 --mock` (native window)                   | **pass** — the GTK/WebKitGTK window ran until the test timeout without startup errors; no interactive UI assertion was made       |
| `./solakaka-sm809 --diagnostics` (attached mouse v5/dev 11) | **pass (read-only)** — target detected as `5-4                                                                                    | 04d9:a09f | 0301`; the interface-2 28-byte report descriptor was read and compatibility was `verified`; the udev rule was installed |
| `./solakaka-sm809 --probe-handshake`                        | **pass (read-only)** — `key-confirmed`, cipher key `FB1570`, token `020ff2000000`; no `0x03` echo or configuration block was sent |
| `./solakaka-sm809 --read-feature`                           | **pass (read-only)** — GET_REPORT completed and was reported as `unverified` with an invalid checksum, as expected                |

The executable is dynamically linked to the system GTK 3 and WebKitGTK 4.1
libraries. Physical firmware writes (button table, DPI, polling rate and
lighting) and their observable effects were not tested in this pass; only the
read-only checks above were performed on the attached mouse.
