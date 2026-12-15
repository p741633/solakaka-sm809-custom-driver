#!/bin/sh
# Install the USB and HIDRAW rules for the 04d9:a09f mouse.
# Run with sudo. The GUI itself must run as the normal desktop user.
set -eu

if [ "${1:-}" = "--help" ] || [ "${1:-}" = "-h" ]; then
    echo "Usage: sudo $0"
    echo "Installs /etc/udev/rules.d/70-solakaka-sm809.rules with USB and HIDRAW permissions for 04d9:a09f, then reloads udev."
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

if ! install -Dm644 "$src" "$dst"; then
    echo "Error: could not install $dst. Re-run with sudo." >&2
    exit 1
fi
echo "Installed $dst (mode 0644)."

if command -v udevadm >/dev/null 2>&1; then
    if ! udevadm control --reload-rules; then
        echo "Error: installed $dst, but udev rules could not be reloaded." >&2
        echo "Run: sudo udevadm control --reload-rules" >&2
        exit 1
    fi
    echo "Reloaded udev rules."

    if ! udevadm trigger --subsystem-match=usb --attr-match=idVendor=04d9 --attr-match=idProduct=a09f; then
        echo "Warning: could not trigger the specific USB IDs." >&2
        echo "Run: sudo udevadm trigger --subsystem-match=usb --attr-match=idVendor=04d9 --attr-match=idProduct=a09f" >&2
    fi
    if ! udevadm trigger --subsystem-match=hidraw; then
        echo "Warning: could not trigger HIDRAW devices." >&2
        echo "Run: sudo udevadm trigger --subsystem-match=hidraw" >&2
    fi
else
    echo "Warning: udevadm not found; rules were installed but not reloaded." >&2
    echo "Reconnect the mouse, reboot, or reload udev manually." >&2
fi

cat <<'MSG'
Installed USB and HIDRAW permissions for 04d9:a09f.

If the mouse is currently connected and access is still denied, unplug and
reconnect it so the rules are applied to its device nodes.
Do not run SM809 Control with sudo; the uaccess tag grants the active local
desktop session access, and the USB/HIDRAW modes grant read/write access.
MSG
