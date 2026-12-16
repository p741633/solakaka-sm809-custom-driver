# Building from source

This guide describes the Arch Linux build, the required dependencies and the
build options used by the project. Installation, udev setup and runtime
instructions are in [installation.md](installation.md). Common build failures
are covered in [troubleshooting.md](troubleshooting.md).

## Requirements

- Arch Linux on Linux (the command has a `linux` build constraint).
- Go 1.27 or newer. The module declares `go 1.27` in `go.mod`.
- `gcc` and `pkgconf`. The application uses cgo to link to GTK 3 and
  WebKitGTK 4.1, so the C compiler and pkg-config must be present.
- GTK 3 and WebKitGTK 4.1 development files. On Arch these are provided by the
  `gtk3` and `webkit2gtk-4.1` packages.
- Runtime libraries: GTK 3, WebKitGTK 4.1 and glibc.

Install the build packages:

```bash
sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1
```

The Arch Linux `go` package tracks the latest stable Go release. Install it
with the build packages above, or update an existing installation with a full
system upgrade (`sudo pacman -Syu`). Verify the toolchain with `go version`;
it must report Go 1.27 or newer. A manually downloaded Go tarball or a version
manager is not required.

Runtime and KDE integration packages (not needed to compile):

```bash
sudo pacman -S --needed libnotify kdialog kconfig
```

- `libnotify` supplies `notify-send` for best-effort desktop notifications.
  The Arch package recipe currently lists `libnotify` as a dependency; a
  source build can run without it.
- `kdialog` provides native save/open dialogs when the native window is used.
- `kconfig` provides `kreadconfig6`/`kwriteconfig6` for the global KDE
  double-click interval.
- Systemd's `busctl` is used for KWin pointer settings.

On current Arch packaging `kdialog` is its own package. `kde-cli-tools` is not
required by this application.

The build needs only `go`, `gcc`, `pkgconf`, `gtk3` and `webkit2gtk-4.1`.
None of `libnotify`, `kdialog` or `kconfig` is needed to compile the Go
packages.

## Build the executable

From the repository root:

```bash
go build -o solakaka-sm809 ./cmd/solakaka-sm809
```

This command:

1. compiles the main package in `./cmd/solakaka-sm809` and all packages it
   imports;
2. uses cgo to compile and link the vendored WebKitGTK wrapper in
   `third_party/webview_go` against GTK 3 and WebKitGTK 4.1;
3. embeds the files under `web/` into the binary; and
4. writes the executable to `./solakaka-sm809` in the repository root.

The executable is named `solakaka-sm809`. Verify it with:

```bash
./solakaka-sm809 --version
./solakaka-sm809 --help
```

`CGO_ENABLED=1` is required and is the default on a normal Arch Go
installation. Check it with:

```bash
go env CGO_ENABLED
```

If the output is `0`, export `CGO_ENABLED=1` before building.

The WebKitGTK wrapper is vendored at `third_party/webview_go` and is selected
by a `replace` directive in `go.mod`. `pkg-config` resolves the
`webkit2gtk-4.1` and GTK 3 build flags from the installed system packages, so
the Go module itself does not need to download dependencies from the network.

## Build options

The project has no Makefile or generated build configuration. The standard
build command above is sufficient for local use. The Arch package adds
reproducible-build and version-injection flags:

```bash
CGO_ENABLED=1 go build -trimpath -buildvcs=false \
  -ldflags "-s -w -X main.version=1.0.7" \
  -o solakaka-sm809 ./cmd/solakaka-sm809
```

- `-trimpath` and `-buildvcs=false` are used by the package for reproducible
  output.
- `-ldflags "-s -w"` strips symbol and debug information.
- `-X main.version=...` overrides the `version` variable in
  `cmd/solakaka-sm809/main.go`, which determines the output of `--version`.
  The package sets it from `pkgver` in `packaging/PKGBUILD`.

Cross-compiling to another architecture is not tested. The application links
native GTK/WebKitGTK libraries, so a working build needs the matching target
libraries. The package recipe lists `x86_64` and `aarch64`; only `x86_64` has
been exercised in this checkout.

## Build output and relocation

The output is a dynamically linked Linux executable, not a static binary:

```bash
file ./solakaka-sm809
ldd ./solakaka-sm809
```

It requires GTK 3, WebKitGTK 4.1, glibc and the shared libraries those
packages pull in at runtime. Go, GCC and pkgconf are not needed at runtime.

The web UI, its scripts, styles, icon and mouse photograph are embedded in the
binary. The binary therefore does not need the source directory to run and
can be copied to another location. It still needs the installed runtime
libraries and the udev rule for the mouse. The optional per-user launcher
script (`packaging/install-user.sh`) does use the source checkout and writes
the absolute binary path into the desktop entry.

The repository `.gitignore` excludes the local `/solakaka-sm809` build output,
`/dist/` and built packages, so a normal build does not dirty the Git working
tree.

## Package build

`packaging/build-package.sh` creates a local Arch package from this checkout.
It requires `makepkg` (provided by pacman) and the build dependencies above.
The script:

1. creates a temporary copy of the checkout, excluding `.git`, local
   development directories, `dist/` and build output;
2. runs `makepkg` with `packaging/PKGBUILD` and
   `packaging/solakaka-sm809.install`; and
3. copies any resulting `*.pkg.tar.*` file to `dist/`.

```bash
./packaging/build-package.sh
sudo pacman -U dist/solakaka-sm809-1.0.7-1-x86_64.pkg.tar.zst
```

The generated filename depends on the version and architecture. For a
published package, the PKGBUILD source should be a tagged release archive with
a pinned `sha256sums` value; the local checkout build uses the local archive
and `SKIP`.

## Verification

The automated test suite can be run without a mouse, display, root access or
network:

```bash
go test ./...
go vet ./...
```

The tests still need the build dependencies because `go test ./...` compiles
the desktop entry point. See [reference/testing.md](reference/testing.md) for
the test inventory and [development.md](development.md) for the development
workflow. A successful build does not verify firmware behaviour; see
[hardware/README.md](hardware/README.md)
for what has actually been checked on hardware.
