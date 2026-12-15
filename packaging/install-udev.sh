#!/bin/sh
# Install the uaccess rule for the 04d9:a09f configuration interface.
# Run with sudo. The GUI itself must run as the normal desktop user.
set -eu

if [ "${1:-}" = "--help" ] || [ "${1:-}" = "-h" ]; then
    echo "Usage: sudo $0"
    echo "Installs /etc/udev/rules.d/70-solakaka-sm809.rules and reloads udev."
    exit 0
fi

if [ "$(id -u)" -ne 0 ]; then
    echo "Run with sudo: sudo $0" >&2
    exit 1
fi

here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
src="$here/udev/70-solakaka-sm809.rules"
dst=/etc/udev/rules.d/70-solakaka-sm809.rules
if [ ! -f "$src" ]; then
    echo "Rule file not found: $src" >&2
    exit 1
fi

install -Dm644 "$src" "$dst"

if command -v udevadm >/dev/null 2>&1; then
    udevadm control --reload-rules
    if ! udevadm trigger --subsystem-match=usb --attr-match=idVendor=04d9 --attr-match=idProduct=a09f; then
        echo "Could not trigger the specific USB IDs. Run: sudo udevadm trigger --subsystem-match=usb" >&2
    fi
fi

cat <<'MSG'
Installed /etc/udev/rules.d/70-solakaka-sm809.rules.

If the mouse is currently connected, unplug and reconnect it (or run the
udev trigger command shown above) so the rule is applied to its device node.
Do not run SM809 Control with sudo; the uaccess tag grants the active local
desktop session access to the configuration interface.
MSG
