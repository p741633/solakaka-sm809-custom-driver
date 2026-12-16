# Documentation

This is the entry point for the documentation of `solakaka-sm809`, a Linux
configuration application for SOLAKAKA SM809 Wired and compatible OEM mice
using the Holtek `04d9:a09f` configuration protocol. The project README is
[../README.md](../README.md).

## 1. Status at a glance

- **Read-only hardware checks completed:** device detection, the
  three-interface compatibility gate, the interface-2 report descriptor check,
  the legacy `GET_REPORT` diagnostic and the `0x83`/GET_REPORT cipher
  handshake were performed on the attached target.
- **Configuration writes implemented but not hardware verified:** button-table
  block 1, DPI stages and colours, polling rate and lighting. They are covered
  by protocol, sequence and mock tests, but no configuration write has been
  executed on the physical mouse.
- **Host settings implemented:** KDE/KWin pointer acceleration, acceleration
  profile, scroll factor, natural scrolling and the global double-click
  interval. The KDE pointer-acceleration change was exercised on the live
  session and read back; the other host paths have automated read-back tests.
- **No configuration read-back:** no read-back command has been identified in
  the captures or vendor encoder. A completed firmware transfer is reported as
  unverified.
- **Not implemented or not demonstrated:** onboard profile switching, hardware
  factory reset, hardware macros, 32,000 DPI, key response, scroll-one-page,
  lift-off/distance, and the vendor-only commands `0x04`, `0x07` and `0x8b`.

The full capability and verification record is
[hardware/README.md](hardware/README.md). The physical procedures are in
[hardware/verification.md](hardware/verification.md).

## 2. Reading paths

### Using the application

1. [installation.md](installation.md) — build/install, udev permissions,
   updates, removal and file locations.
2. [gui/README.md](gui/README.md) — interface behaviour, profile files and
   KDE Plasma/Wayland integration.
3. [troubleshooting.md](troubleshooting.md) — common failures and diagnostic
   commands.

Building from source is covered in [build.md](build.md).

### Developing the application

1. [architecture.md](architecture.md) — process structure, components, data
   flow, write paths, storage, API and security boundaries.
2. [development.md](development.md) — repository layout, design rules and
   workflows for adding devices, commands and GUI features.
3. [reference/testing.md](reference/testing.md) — automated tests, mock
   scenarios and test coverage.

### Working on the protocol

1. [usb-protocol/README.md](usb-protocol/README.md) — the authoritative protocol
   and command specification.
2. [usb-protocol/captures.md](usb-protocol/captures.md) — the complete USBPcap
   inventory and byte-level evidence.
3. [hardware/verification.md](hardware/verification.md) — read-only hardware
   evidence and the controlled physical test procedure.

## 3. Documentation map

### User and operator guides

- [build.md](build.md) — Arch Linux build dependencies, build command, build
  options and package builds.
- [installation.md](installation.md) — package and source installation, udev
  rules, updates, uninstall and XDG paths.
- [troubleshooting.md](troubleshooting.md) — build, startup, device, permission,
  write, KDE and logging problems.
- [gui/README.md](gui/README.md) — pages, dialogs, Save/Apply behaviour,
  profile import/export and desktop integration.

### Architecture and development

- [architecture.md](architecture.md) — components, startup, discovery and
  compatibility gate, write sequences, storage, API and security.
- [development.md](development.md) — environment, repository layout,
  development modes, design rules, contribution notes and documentation
  workflow.
- [reference/testing.md](reference/testing.md) — test packages, capture audit,
  mock integration scenarios and limitations.
- [reference/test-results.md](reference/test-results.md) — dated automated,
  desktop and read-only hardware results.

### Protocol and hardware

- [usb-protocol/README.md](usb-protocol/README.md) — transport, cipher,
  handshake, transaction order, command map, button table, DPI, polling,
  lighting, profiles, confidence and open questions.
- [usb-protocol/captures.md](usb-protocol/captures.md) — the 95 supplied USBPcap
  files, early capture analysis and evidence status.
- [hardware/README.md](hardware/README.md) — supported target, firmware and
  host capability matrices, compatibility gates and limitations.
- [hardware/verification.md](hardware/verification.md) — dated inspection
  record, read-only results and physical verification procedures.

### Historical material

These documents are retained for provenance. They describe earlier states of
the project and must not be used as current protocol evidence:

- [reference/history/phase1-analysis.md](reference/history/phase1-analysis.md)
  — early repository, reference-project and Windows-dependency analysis.
- [reference/history/feature-audit.md](reference/history/feature-audit.md) —
  pre-capture feature and architecture audit.
- [reference/history/implementation-summary.md](reference/history/implementation-summary.md)
  — record of the capture review.

Current UI screenshots are `screenshots/buttons-dark.png` and
`screenshots/buttons-light.png`. The files
`screenshots/device-real-permission.png`, `screenshots/feature-probe.png`,
`screenshots/performance-os.png` and `screenshots/wayland-native.png` are
earlier UI captures kept for provenance; they do not show all current pages or
current feature status.

## 4. Terminology

- **Target** — a device matching `04d9:a09f` with the documented interface
  layout and 28-byte configuration report descriptor.
- **Capture** — an official Windows driver USBPcap recording under `usbpcap/`.
- **Firmware setting** — a value sent to the mouse, subject to the no-read-back
  limit.
- **Host setting** — a KDE/KWin or KDE configuration value applied to the
  desktop session, not stored on the mouse.
- **Verified (firmware)** — an effect was observed on the physical target. A
  completed USB transfer, a mock run or a unit test is not verification.
- **Verified (host)** — a KDE/KWin property or KDE configuration value was
  read back after the change. This is not mouse firmware verification.
- **Unverified** — the transfer completed but the device state cannot be
  proven.

## 5. Maintaining the documentation

Keep one authoritative document per subject and link to it from summaries. When
behaviour changes, update the protocol/hardware record, the relevant tests and
the user-facing text together. Follow the workflow in
[development.md](development.md), and verify relative links after moving or
renaming a document.

The project is MIT licensed. See [../LICENSE](../LICENSE) and
[../THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md).
