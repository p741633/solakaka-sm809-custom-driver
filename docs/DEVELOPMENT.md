# Development

This guide describes the development environment, repository layout and
working rules for the project. Build steps are in [BUILD.md](BUILD.md), the
test inventory and test procedures are in [TESTING.md](TESTING.md), and the
internal design is in [ARCHITECTURE.md](ARCHITECTURE.md).

## Environment

The development environment is the same Arch Linux setup used for building:

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify kde-cli-tools kconfig
```

- Go 1.24 or newer is required.
- The tests need the same build dependencies because `go test ./...` compiles
  the desktop entry point and the cgo WebKitGTK wrapper.
- A mouse, udev access, a display server and root are not needed for the
  automated tests.
- A KDE Plasma Wayland session is needed to exercise the KDE/KWin host
  integration and the native window manually.
- The USBPcap files under `usbpcap/` are test fixtures for the capture audit.
  Keep them in the checkout when running the protocol tests.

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

## Repository layout

| Path | Responsibility |
|---|---|
| `cmd/solakaka-sm809/main.go` | Entry point, command-line flags, paths, logging, single-instance lock, store and journal setup, device manager, server and WebKitGTK window. |
| `internal/app/` | Loopback HTTP server, token authentication, API handlers, state views, profile and feature apply workflows, capability matrix, diagnostics and KDE OS-settings endpoints. |
| `internal/device/` | Device backend interface, device manager, compatibility gate, real USBFS backend and explicit mock backend. |
| `internal/holtek/` | The `04d9:a09f` protocol: cipher, packet and command builders, captured-command allow-list, button table and action catalog, DPI/polling/lighting encoders and writers, and capture-audit tests. |
| `internal/usb/` | Read-only sysfs enumeration, USB descriptor parsing and the Linux USBFS transport. |
| `internal/store/` | Versioned local profile store, exports, backups, legacy migration and the app-side last-written journal. |
| `internal/platform/` | XDG paths, logging, single-instance lock, udev check, notifications, `kdialog` file dialogs, KWin/KConfig integration and system information. |
| `internal/gui/` | The small amount of GTK integration needed to present the window and set its icon. |
| `web/` | Embedded UI: `index.html`, `app.js`, `keys.js`, `style.css`, icon and mouse photograph. |
| `packaging/` | Arch `PKGBUILD`, package build script, udev rule, install/remove scripts, desktop entry, icons and post-install message. |
| `docs/` | User, build, architecture, protocol, evidence and test documentation. |
| `usbpcap/` | Official Windows driver USBPcap evidence (00–92) used by protocol tests and documentation. |
| `third_party/webview_go/` | Vendored MIT WebKitGTK wrapper, patched for the `webkit2gtk-4.1` pkg-config name. |

The embedded UI lives in `web/`. Its files are compiled into the binary by
`web/embed.go`; the source tree is not needed to run the built executable.

## Development modes

The application has several explicit modes for development and hardware
investigation:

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

The local web UI can also be exercised with a browser against `--serve`. The
mock backend is useful for UI work because it exercises the protocol encoders
and write sequences in memory without touching a mouse.

## Testing workflow

The automated suite separates protocol logic, mocked USB integration,
desktop integration and physical hardware evidence. Read
[TESTING.md](TESTING.md) for the package-by-package test inventory and the
physical procedures. Record results in [TEST_RESULTS.md](TEST_RESULTS.md) with
the date, environment and commands; do not turn a mock test or a completed USB
transfer into a hardware-verification claim.

Key points:

- `internal/holtek` contains the cipher, packet, button-table, DPI, polling
  and lighting tests, including direct parsing of the USBPcap files.
- `internal/device` tests the manager, compatibility gates, write gating,
  cancellation and read-only probes with fakes.
- `internal/app` tests the API, token authentication, profile lifecycle,
  apply flows, capability matrix and OS-settings endpoints.
- `internal/store`, `internal/usb` and `internal/platform` have their own
  focused tests.
- Physical write behavior is tested with the procedure in
  [HARDWARE_VERIFICATION.md](HARDWARE_VERIFICATION.md). A physically observed
  effect is required for a "verified" claim.

The capture tests read `usbpcap/*.pcapng` and decrypt the feature reports with
the target key `FB1570` and the cipher documented in
[PROTOCOL_HOLTEK.md](PROTOCOL_HOLTEK.md). They require the capture files to be
present and unchanged.

## Design rules

The following rules are part of the project's behavior and should be kept when
changing code or documentation:

1. **Never write configuration at startup, during scanning, on profile
   selection, on profile switching or on a button edit.** A firmware write is
   an explicit **Apply to mouse** action.
2. **Never claim a write is verified.** The firmware has no configuration
   read-back. A successful transfer is reported as **transfer completed —
   unverified**. Only KDE/KWin host settings can be reported as applied after a
   read-back.
3. **Keep the firmware and host layers separate.** DPI, polling and lighting
   are firmware settings; pointer acceleration, scroll factor, natural
   scrolling and the double-click interval are KDE/KWin host settings. Label
   them as such.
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
7. **Do not invent features.** A product-page claim, another chip's protocol or
   an advertising specification is not protocol evidence. Keep unknowns
   unknown.
8. **Preserve unknown and legacy data.** Unknown button entries are retained;
   old profiles are migrated rather than silently rewritten.
9. **Do not detach or replace the vendored WebKitGTK wrapper unless needed.**
   Its only intentional change is the `webkit2gtk-4.0` to `webkit2gtk-4.1`
   pkg-config name.
10. **The UI and documentation must use the same terminology.** Use **Keys**,
    **Performance**, **Lighting**, **Profiles**, **Device**, **Save** and
    **Apply to mouse** for the current interface.

## Documentation workflow

- `README.md` is the user entry point: overview, quick build/run steps and the
  documentation index.
- [BUILD.md](BUILD.md), [INSTALLATION.md](INSTALLATION.md) and
  [TROUBLESHOOTING.md](TROUBLESHOOTING.md) hold the practical build, install
  and support details.
- [ARCHITECTURE.md](ARCHITECTURE.md) describes the components and data flow.
- [usb-protocol.md](usb-protocol.md) and
  [PROTOCOL_HOLTEK.md](PROTOCOL_HOLTEK.md) hold the protocol record;
  [PROTOCOL_CAPTURES.md](PROTOCOL_CAPTURES.md) and
  [CAPTURE_INVENTORY.md](CAPTURE_INVENTORY.md) hold the capture evidence.
- [HARDWARE_SUPPORT.md](HARDWARE_SUPPORT.md) is the capability and
  verification matrix. Update it when a feature is implemented, verified,
  rejected or newly documented.
- [HARDWARE_VERIFICATION.md](HARDWARE_VERIFICATION.md) holds the physical test
  procedure. [TESTING.md](TESTING.md) holds the automated and mock test
  inventory, and [TEST_RESULTS.md](TEST_RESULTS.md) holds recorded results.
- [FEATURE_AUDIT.md](FEATURE_AUDIT.md), [PHASE1_ANALYSIS.md](PHASE1_ANALYSIS.md)
  and [IMPLEMENTATION_SUMMARY.md](IMPLEMENTATION_SUMMARY.md) are historical
  analysis records. Keep them for provenance, but do not use their old
  pre-capture statements in place of the current protocol record.

When adding a technical finding, state whether it was directly observed
(confirmed), only consistent with the evidence (strongly suspected) or
unexercised (unverified), and point to the capture file and frame or the test
that supports it. Do not turn an assumption into a confirmed fact.

Use relative links between Markdown documents. After changing documentation,
check that every linked file exists. Keep the README concise; put detailed
procedures and protocol evidence in the appropriate document.

## Contribution notes

- Work on the `develop` branch unless the change is intended for another
  branch.
- Run `go test ./...` and `go vet ./...` before sending a change. Run
  `go test -race ./...` when concurrency, device management or the store is
  touched.
- Do not change Go behavior in a documentation-only change. If the source and
  the documentation disagree, report the disagreement and resolve it in a
  separate code change unless the correction is clearly documentation-only.
- Physical hardware testing is separate from the automated suite. Follow
  [HARDWARE_VERIFICATION.md](HARDWARE_VERIFICATION.md) and record the result.
- The project is MIT licensed. See [LICENSE](../LICENSE) and
  [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md).
