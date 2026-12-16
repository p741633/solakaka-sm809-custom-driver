# Third-party notices

This project is MIT licensed. See [LICENSE](LICENSE). The following source
projects and components are included or adapted. Their licence texts are
reproduced below and remain in force for their respective portions.

## SM809-Control

- Repository: <https://github.com/maxim4ik163/SM809-Control>
- Copyright: 2026 maxim4ik163
- Licence: MIT

Reused/adapted portions:

- `web/style.css` — the visual language and component styles.
- `web/keys.js` — the HID key table and keyboard-picker labels/code.
- `web/icon.png` — application/product art, also used as the source for the
  package icon.
- The layout and interaction concepts of the profile bar, button editor, cards,
  status chips, modals and keyboard picker.

The original `web/mouse.png` was deliberately not included: its printed
physical button numbering belongs to the SM809 Pro UI and does not describe
the Holtek button-table slots used by this firmware.

The Keys page uses two theme variants of a separate product photograph,
`web/assets/sm809-mouse.jpg` and `web/assets/sm809-mouse-dark.jpg`, supplied
from <https://images-na.ssl-images-amazon.com/images/I/61uTXVPziJL.jpg>. They
are embedded locally and are not covered by this project's MIT licence.

## pcyes-argus-mouse-linux

- Repository: <https://github.com/JConradoN/pcyes-argus-mouse-linux>
- Copyright: 2026 Conrado Nogueira
- Licence: MIT

The Holtek `04d9:a09f` packet cipher, checksum, 64-byte table layout, two-layer
write sequence, function-code table, reference defaults and udev/uaccess
approach were studied from this project and reimplemented in Go. No code from
this project is copied as Python; the protocol constants and the documented
write sequence are interoperability facts. The original project's licence and
warnings apply to its own source.

## webview_go

- Repository: <https://github.com/webview/webview_go>
- Copyright: 2017 Serge Zaitsev, 2020 webview contributors
- Licence: MIT (see `third_party/webview_go/LICENSE`)

A vendored copy is under `third_party/webview_go`. The only source change is
the pkg-config dependency `webkit2gtk-4.0` → `webkit2gtk-4.1`, required by the
WebKitGTK 4.1 runtime used on Arch Linux. The upstream project and its bundled
`webview.h` are otherwise unchanged.

## MIT licence text

The MIT licence text for the third-party projects is the same as the text in
[LICENSE](LICENSE), with their respective copyright holders as listed above.
The `third_party/webview_go/LICENSE` file is included with the vendored copy.
