#!/bin/sh
# Install a per-user desktop launcher and hicolor icons for a source checkout.
# This does not install the udev rule (that needs root) and does not install
# the binary system-wide. Run it as your normal desktop user.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
data="${XDG_DATA_HOME:-$HOME/.local/share}"
appdir="$data/applications"
desktop="$appdir/solakaka-sm809.desktop"
icons="$data/icons/hicolor"

if [ "${1:-}" = "--uninstall" ]; then
    rm -f "$desktop"
    for s in 16 22 24 32 48 64 128 256; do
        rm -f "$icons/${s}x${s}/apps/solakaka-sm809.png"
    done
    command -v kbuildsycoca6 >/dev/null 2>&1 && kbuildsycoca6 --noincremental >/dev/null 2>&1 || true
    echo "Removed the per-user SM809 Control launcher and icons."
    echo "The udev rule and system package are unchanged."
    exit 0
fi

bin="${SM809_BIN:-}"
if [ -z "$bin" ] && [ -x "$root/solakaka-sm809" ]; then
    bin="$root/solakaka-sm809"
fi
if [ -z "$bin" ] && command -v solakaka-sm809 >/dev/null 2>&1; then
    bin=$(command -v solakaka-sm809)
fi
if [ -z "$bin" ]; then
    echo "No solakaka-sm809 binary found. Build it first:" >&2
    echo "  go build -o solakaka-sm809 ./cmd/solakaka-sm809" >&2
    echo "Or set SM809_BIN=/path/to/solakaka-sm809." >&2
    exit 1
fi

mkdir -p "$appdir"
for s in 16 22 24 32 48 64 128 256; do
    src="$root/packaging/icons/hicolor/${s}x${s}/apps/solakaka-sm809.png"
    dst="$icons/${s}x${s}/apps/solakaka-sm809.png"
    if [ -f "$src" ]; then
        mkdir -p "$(dirname "$dst")"
        install -m644 "$src" "$dst"
    fi
done

# A user-level source installation needs the absolute path to its binary.
# Desktop Entry Exec quoting follows the spec's double-quote form.
escaped=$(printf '%s' "$bin" | sed 's/\\/\\\\/g; s/"/\\"/g')
sed "s|^Exec=.*|Exec=\"$escaped\"|" "$root/packaging/solakaka-sm809.desktop" > "$desktop"
chmod 644 "$desktop"

if command -v kbuildsycoca6 >/dev/null 2>&1; then
    kbuildsycoca6 --noincremental >/dev/null 2>&1 || true
fi
echo "Installed per-user launcher: $desktop"
echo "Application icons: $icons"
echo "This is a source-checkout launcher. For a system package use the PKGBUILD."
