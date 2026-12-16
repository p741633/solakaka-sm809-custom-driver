# Development

This guide describes the development environment, repository layout, design
rules and workflows for changing the project. Build steps are in
[build.md](build.md); test documentation is in
[reference/testing.md](reference/testing.md); the application design is in
[architecture.md](architecture.md).

## 1. Environment

The development environment is the same Arch Linux setup used for building:

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1
sudo pacman -S --needed libnotify kdialog kconfig
```

- Go 1.27 or newer is required. Install it from the Arch Linux repositories
  as described in [build.md](build.md#requirements).
- The tests need the same build dependencies because `go test ./...` compiles
  the desktop entry point and the cgo WebKitGTK wrapper.
- A mouse, udev access, a display server and root are not needed for the
  automated tests.
- A KDE Plasma Wayland session is needed to exercise the KDE/KWin host
  integration and the native window manually.
- The USBPcap files under `usbpcap/` are test fixtures. Keep them in the
  checkout when running the protocol and capture tests.

Build and test from the repository root:

```bash
go build -o solakaka-sm809 ./cmd/solakaka-sm809
go test ./...
go vet ./...
```

The race detector can be run with:

```bash
go test -race ./...
```

The suite normally needs no network, mouse or display. If the default Go build
cache is read-only in a sandbox, use a writable cache:

```bash
GOCACHE="$(mktemp -d)" go test ./...
```

## 2. Repository layout

| Path | Responsibility |
|---|---|
| `cmd/solakaka-sm809/main.go` | Entry point, command-line flags, XDG paths, logging, single-instance lock, store and journal setup, device manager, loopback server and WebKitGTK window. |
| `internal/app/` | Loopback HTTP server, token authentication, API handlers, state views, profile and feature apply workflows, capability matrix, diagnostics and KDE OS-settings endpoints. |
| `internal/device/` | Device backend interface, device manager, compatibility gate, real USBFS backend and explicit mock backend. |
| `internal/holtek/` | The `04d9:a09f` protocol: cipher, packet and command builders, captured-command allow-list, button table and action catalog, DPI/polling/lighting encoders and writers, and capture-audit tests. |
| `internal/usb/` | Read-only sysfs enumeration, USB descriptor parsing and the Linux USBFS transport. |
| `internal/store/` | Versioned local profile store, exports, backups, legacy migration and the app-side last-written journal. |
| `internal/platform/` | XDG paths, logging, single-instance lock, udev check, notifications, `kdialog` file dialogs, KWin/KConfig integration and system information. |
| `internal/gui/` | The small amount of GTK integration needed to present the window and set its icon. |
| `web/` | Embedded UI: `index.html`, `app.js`, `keys.js`, `style.css`, icon and both mouse photographs. |
| `packaging/` | Arch `PKGBUILD`, package build script, udev rule, install/remove scripts, desktop entry, icons and post-install message. |
| `docs/` | User, build, architecture, protocol, hardware, GUI and test documentation (see [README.md](README.md)). |
| `usbpcap/` | Official Windows driver USBPcap evidence (00–94, unique and sequential) used by protocol tests and docs. |
| `third_party/webview_go/` | Vendored MIT WebKitGTK wrapper, patched for the `webkit2gtk-4.1` pkg-config name. |

The embedded UI lives in `web/`. Its files are compiled into the binary by
`web/embed.go`; the source tree is not needed to run the built executable.

## 3. Development modes

```bash
./solakaka-sm809 --mock               # no hardware access; UI shows Demo mode
./solakaka-sm809 --serve              # local UI without the native window
./solakaka-sm809 --debug-webview      # enable WebKit developer extras
./solakaka-sm809 --diagnostics        # read-only JSON report
./solakaka-sm809 --read-feature       # legacy GET_REPORT-only read probe
./solakaka-sm809 --probe-handshake    # read-only 0x83/GET_REPORT handshake
```

- `--mock` and the environment variable `SM809_MOCK=1` select the explicit
  mock backend. It is never chosen automatically by a normal run.
- `--serve` prints a random-token loopback URL. The token is required by the
  API and should not be copied into logs or issue reports.
- `--diagnostics`, `--read-feature` and `--probe-handshake` are read-only with
  respect to mouse configuration. They never send a configuration block.
- `--debug-webview` enables WebKit developer extras. It is a development aid,
  not a normal user mode.

The local web UI can be exercised with a browser against `--serve`. The mock
backend is useful for UI work because it validates inputs and exercises the
protocol encoders in memory without touching a mouse; the complete command and
OUT sequences are covered by fake-transport tests in `internal/holtek`.

## 4. Testing workflow

The automated suite separates protocol logic, mocked USB integration, desktop
integration and physical hardware evidence. Read
[reference/testing.md](reference/testing.md) for the package-by-package test
inventory. Physical procedures are in
[hardware/verification.md](hardware/verification.md). Record results in
[reference/test-results.md](reference/test-results.md) with the date,
environment and commands; do not turn a mock test or a completed USB transfer
into a hardware-verification claim.

Key points:

- `internal/holtek` contains the cipher, packet, button-table, DPI, polling
  and lighting tests, including direct parsing of the USBPcap files.
- `internal/device` tests the manager, compatibility gates, write gating,
  cancellation and read-only probes with fakes.
- `internal/app` tests the API, token authentication, profile lifecycle,
  apply flows, capability matrix and OS-settings endpoints.
- `internal/store`, `internal/usb`, `internal/platform` and `web` have their
  own focused tests.
- Physical write behaviour requires the procedure in
  [hardware/verification.md](hardware/verification.md). A physically observed
  effect is required for a “verified” claim.

## 5. Design rules

These rules are part of the project's behaviour and should be preserved when
changing code or documentation:

1. **Never write configuration at startup, during scanning, on profile
   selection, on profile switching or on a button edit.** A firmware write is
   an explicit **Apply to mouse** action.
2. **Never claim a write is verified.** No configuration read-back command is
   known. A successful transfer is reported as unverified. Only KDE/KWin host
   settings can be reported as applied after a read-back.
3. **Keep firmware and host layers separate.** DPI, polling and lighting are
   firmware settings. Pointer acceleration, scroll factor, natural scrolling
   and the double-click interval are KDE/KWin host settings. Label them as
   such.
4. **Do not detach kernel drivers or run the GUI as root.** The application
   uses USBFS on interface 2 and leaves interfaces 0 and 1 with `usbhid`.
5. **Do not send uncaptured commands.** `internal/holtek/protocol.go` enforces
   the captured-command allow-list and rejects `0x04`, `0x07`, `0x8b` and any
   other uncaptured identifier. A new command requires capture evidence and an
   allow-list update in the same change.
6. **Keep the reduced write transaction intentional.** The vendor driver
   writes every configuration block. This application writes only the selected
   feature's blocks plus the commit. The reduced transaction is not
   hardware-verified; do not remove the warning or overstate the result.
7. **Do not invent features.** A product-page claim, another chip's protocol
   or an advertising specification is not protocol evidence. Keep unknowns
   unknown.
8. **Preserve unknown and legacy data.** Unknown button entries are retained;
   old profiles are migrated rather than silently rewritten.
9. **Do not detach or replace the vendored WebKitGTK wrapper unless needed.**
   Its only intentional change is the `webkit2gtk-4.0` to `webkit2gtk-4.1`
   pkg-config name.
10. **Use one vocabulary in the UI and documentation.** Use **Profiles**,
    **Keys**, **Performance**, **Lighting**, **Device**, **Save** and **Apply to
    mouse**.

## 6. Adding support for a device or firmware

Support for another device or firmware revision is a code and evidence change,
not a documentation-only change. The current target is hard-coded to
`04d9:a09f`; the compatibility gate additionally requires the three-interface
layout and exact interface-2 report descriptor.

1. Capture the new device's enumeration, descriptors and vendor traffic.
   Identify the exact VID/PID, product string, bcdDevice, interface layout,
   endpoints and HID report descriptors.
2. Confirm which firmware key and handshake the device actually accepts using
   a read-only probe. Do not assume the key from another `04d9:a09f` build.
3. Decide whether the existing protocol applies byte-for-byte. Do not relax the
   HID descriptor or layout gate just because the VID/PID matches.
4. Add a distinct compatibility check if the layout genuinely differs. Keep
   the write gate closed until the new layout and protocol are proven.
5. If the USB ID changes, update the identification constants, sysfs scan
   filter, udev rule, install scripts and the udev check. Do not broadly match
   unrelated devices just to make the new device appear.
6. Add protocol, sequence and mock tests for every new command or encoding.
7. Update [hardware/README.md](hardware/README.md), the protocol record, the
   supported-device wording in the README and the capture inventory with the
   evidence. Do not list a variant as supported until the gate accepts it and
   the relevant tests pass.
8. Physical writes still require the controlled procedure and explicit
   consent. A successful mock test is not hardware verification.

Another chip's protocol (for example the Beken `04f3:026e` SM809/SM809 Pro) is
not a substitute for capture evidence.

## 7. Investigating and documenting USB commands

Protocol work should follow the same evidence path used for the existing
record:

1. **Capture the vendor traffic.** Record one labelled action per capture
   with USBPcap, including the full enumeration. Do not edit the original
   capture contents; keep them under `usbpcap/`, preserving the sequential
   numbering and descriptive suffixes described in the capture inventory.
2. **Identify the target.** Locate the device by its `0x83` handshake or
   descriptor, not by a fixed USB address, because addresses change between
   sessions.
3. **Decode the transport.** Check the interface, report ID, request type,
   lengths and endpoint. Feature reports are encrypted; interrupt-OUT blocks
   are not.
4. **Decrypt and check the checksum.** Use the cipher and key in
   [usb-protocol/README.md](usb-protocol/README.md). The handshake reply is a
   special case with an invalid checksum; do not discard it because of that.
5. **Compare transactions.** The vendor writes the entire configuration on
   each action. Look for the one changed command or block and corroborate it
   with a second labelled capture.
6. **Do not infer a command from payload bytes.** For example, `0x04` and
   `0x07` occur as ordinary data inside configuration payloads; that does not
   make them command identifiers.
7. **Update the allow-list and the writer together.** `Command` and
   `CommandWithKey` reject identifiers outside the captured allow-list. Add a
   new command only with capture evidence, a writer, tests and documentation.
8. **Document confidence.** State whether a finding is confirmed, strongly
   suspected or unverified and cite the capture/test. Add the file to
   [usb-protocol/captures.md](usb-protocol/captures.md).
9. **Validate safely.** Treat a new write sequence as unverified until the
   physical procedure in [hardware/verification.md](hardware/verification.md)
   is performed on a recoverable device. Never send undocumented commands to
   a device in normal use.

The protocol record is [usb-protocol/README.md](usb-protocol/README.md). Keep
command specifications there rather than duplicating them in the GUI or
installation guides.

## 8. Adding or changing GUI features

- The UI is static, dependency-free JavaScript under `web/`. It must not load
  remote scripts, fonts, images or other runtime network resources.
- The initial state comes from `/api/all`; the page polls `/api/state` every
  two seconds. Add data to the server view rather than embedding configuration
  values in the page.
- A new feature needs a server-side capability and validation path. Do not
  offer controls for a feature whose protocol or write path is not
  established.
- Keep device writes behind the explicit **Apply to mouse** path. Profile
  switches, page navigation, selection changes and state polling must remain
  write-free.
- Preserve the firmware/host distinction. KDE settings belong in the Pointer
  panel and must not be presented as mouse settings.
- Keep the shared header selector and the UI vocabulary consistent. The UI
  should state when a result is unverified.
- Update the embedded-UI tests in `web/embed_test.go`, the API/state tests and
  the relevant screenshot or GUI documentation. See
  [gui/README.md](gui/README.md).

## 9. Updating supported-device information

- [hardware/README.md](hardware/README.md) is the authoritative capability and
  verification record.
- `internal/app/capabilities.go` is the machine-readable matrix returned by
  diagnostics and the API. Keep its status vocabulary and feature notes in
  sync with the documentation.
- Add capture evidence to [usb-protocol/captures.md](usb-protocol/captures.md)
  and protocol details to [usb-protocol/README.md](usb-protocol/README.md).
- Distinguish implemented, verified, partially implemented, not implemented,
  unsupported and unknown. Do not use product advertising as protocol
  evidence.

## 10. Documentation workflow

The documentation is organised by subject. Each subject has one authoritative
document:

- [README.md](README.md) — documentation index, project overview and reading
  paths.
- [architecture.md](architecture.md) — process structure, components, data
  flow, API, storage and security boundaries.
- [build.md](build.md), [installation.md](installation.md) and
  [troubleshooting.md](troubleshooting.md) — practical setup, operation and
  support.
- [gui/README.md](gui/README.md) — interface behaviour and KDE Plasma/Wayland
  integration.
- [usb-protocol/README.md](usb-protocol/README.md) — protocol and command
  specifications.
- [usb-protocol/captures.md](usb-protocol/captures.md) — capture evidence and
  complete inventory.
- [hardware/README.md](hardware/README.md) — capability and verification
  matrix; [hardware/verification.md](hardware/verification.md) — physical
  verification record and procedure.
- [reference/testing.md](reference/testing.md) — automated test inventory;
  [reference/test-results.md](reference/test-results.md) — recorded results.
- `reference/history/` — dated pre-capture analysis and implementation
  records. Keep them for provenance; do not use their superseded protocol
  statements as current evidence.

When adding a technical finding:

1. put the detailed evidence in the capture, protocol or verification
   document that owns it;
2. link to that document from user or summary guides instead of copying the
   detail;
3. state whether it is confirmed, strongly suspected or unverified and point
   to the capture, test or physical observation;
4. update the capability matrix if the implementation or verification status
   changed; and
5. check relative links after moving or renaming any file.

Use relative links between documents. Update source comments that point to a
moved document, and keep references to the documentation tree in the package
recipe correct. Do not use a source file as a protocol specification; the
protocol record is the authoritative human-readable document.

## 11. Contribution notes

- Work on the `develop` branch unless the change is intended for another
  branch.
- Run `go test ./...` and `go vet ./...` before sending a change. Run
  `go test -race ./...` when concurrency, device management or the store is
  touched.
- Do not change Go behaviour in a documentation-only change. If source and
  documentation disagree, resolve it in a separate code change unless the
  correction is documentation-only.
- Physical hardware testing is separate from the automated suite. Follow
  [hardware/verification.md](hardware/verification.md) and look for prior
  results in [reference/test-results.md](reference/test-results.md).
- The project is MIT licensed. See [../LICENSE](../LICENSE) and
  [../THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md).
