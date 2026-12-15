#!/bin/sh
# Remove the manually installed uaccess rule. Package installations keep
# their rule under /usr/lib/udev/rules.d and must be removed with pacman.
set -eu

if [ "${1:-}" = "--help" ] || [ "${1:-}" = "-h" ]; then
    echo "Usage: sudo $0"
    echo "Removes /etc/udev/rules.d/70-solakaka-sm809.rules and reloads udev."
    exit 0
fi

if [ "$(id -u)" -ne 0 ]; then
    echo "Run with sudo: sudo $0" >&2
    exit 1
fi

dst=/etc/udev/rules.d/70-solakaka-sm809.rules
if [ -f "$dst" ]; then
    rm -f "$dst"
else
    echo "No manually installed rule at $dst."
fi

if command -v udevadm >/dev/null 2>&1; then
    udevadm control --reload-rules
    udevadm trigger --subsystem-match=usb --attr-match=idVendor=04d9 --attr-match=idProduct=a09f || true
fi

echo "The /etc rule was removed. A package-managed rule under /usr/lib/udev/rules.d, if present, is not removed."
echo "Reconnect the mouse after removal if its permissions need to be reset."
