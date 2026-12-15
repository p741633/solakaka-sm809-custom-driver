//go:build linux

// solakaka-sm809 is the Linux control application for the Holtek 04d9:a09f
// button protocol used by SOLAKAKA SM809 Wired and related OEM mice.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	webview "github.com/webview/webview_go"

	"solakaka-sm809/internal/app"
	"solakaka-sm809/internal/device"
	"solakaka-sm809/internal/gui"
	"solakaka-sm809/internal/platform"
	"solakaka-sm809/internal/store"
)

// version is overridden by the distribution build.
var version = "0.1.0"

func main() {
	os.Exit(run())
}

func run() int {
	var (
		showVersion    = flag.Bool("version", false, "print the application version")
		mockMode       = flag.Bool("mock", false, "use the explicit mock device (no hardware access)")
		diagnostics    = flag.Bool("diagnostics", false, "print a JSON diagnostic report and exit")
		readFeature    = flag.Bool("read-feature", false, "send one read-only HID GET_REPORT to the configuration interface and print the response as JSON")
		probeHandshake = flag.Bool("probe-handshake", false, "send the observed read-only 0x83/GET_REPORT handshake and print the cipher-key evidence as JSON")
		serveOnly      = flag.Bool("serve", false, "serve the UI on loopback without opening a native window")
		debugWeb       = flag.Bool("debug-webview", false, "enable WebKit developer extras")
	)
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), `SM809 Control (Wired) — Holtek 04d9:a09f

Usage:
  solakaka-sm809 [flags]

The application runs as a normal desktop user. Install the bundled udev rule
once to allow access to the configuration interface; never run the GUI as root.

Flags:
`)
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return 0
	}
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected arguments:", flag.Args())
		flag.Usage()
		return 2
	}

	// On X11/XWayland, WebKitGTK's DMABUF renderer can produce a blank surface
	// on some drivers (the WebKitGTK software fallback is not always reached).
	// A disabled DMABUF renderer makes the same page render on X11. Only apply
	// this when Wayland is not the active backend; the primary Wayland path is
	// left untouched.
	x11Workaround := configureX11WebKitWorkaround()

	paths, err := platform.NewPaths()
	if err != nil {
		fmt.Fprintln(os.Stderr, "SM809 Control:", err)
		return 1
	}
	if err := paths.Ensure(); err != nil {
		fmt.Fprintln(os.Stderr, "SM809 Control:", err)
		return 1
	}
	log, closeLog, logErr := platform.NewLogger(paths)
	if logErr != nil {
		fmt.Fprintln(os.Stderr, "SM809 Control: warning:", logErr)
	}
	if closeLog != nil {
		defer closeLog()
	}
	if x11Workaround {
		log.Info("X11 WebKit compatibility renderer enabled", "setting", "WEBKIT_DISABLE_DMABUF_RENDERER=1")
	}

	// The mock backend is used only when explicitly requested. The UI makes
	// this obvious and never presents mock operations as hardware results.
	useMock := *mockMode || os.Getenv("SM809_MOCK") == "1"
	var backend device.Backend = device.RealBackend{Log: log}
	if useMock {
		backend = &device.MockBackend{}
	}

	lockMode := !*diagnostics
	var lock *platform.InstanceLock
	if lockMode {
		lock, err = platform.AcquireInstanceLock(paths.LockFile)
		if err != nil {
			if errors.Is(err, platform.ErrAlreadyRunning) {
				fmt.Fprintln(os.Stderr, "SM809 Control is already running.")
				return 0
			}
			fmt.Fprintln(os.Stderr, "SM809 Control:", err)
			return 1
		}
		defer lock.Release()
	}

	st, err := store.Open(paths.StoreFile, paths.BackupDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "SM809 Control: cannot open profile store:", err)
		log.Error("cannot open profile store", "error", err)
		return 1
	}
	journal, err := store.OpenJournal(paths.JournalFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "SM809 Control: cannot open last-written journal:", err)
		log.Error("cannot open last-written journal", "error", err)
		return 1
	}
	selected := st.Snapshot().Settings.SelectedDevice
	mgr := device.NewManager(backend, log, selected)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Read-only first scan before constructing the server. This may verify the
	// descriptor, but never sends a configuration packet.
	if err := mgr.Rescan(ctx); err != nil {
		log.Warn("initial device scan failed", "error", err)
	}

	// A read-only protocol probe. It requires the same compatibility gate as a
	// write and claims interface 2 through USBFS, but sends only GET_REPORT.
	// It exists for hardware investigation; the response has no documented
	// read-back meaning and is printed as raw evidence, not as configuration.
	if *readFeature {
		probe, err := mgr.ReadFeature(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, "SM809 Control:", err)
			return 1
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(probe); err != nil {
			fmt.Fprintln(os.Stderr, "SM809 Control:", err)
			return 1
		}
		return 0
	}

	// Read-only configuration handshake probe. It sends the observed 0x83 read
	// request and GET_REPORT (never 0x03, 0x12 or 0x08) to identify which
	// firmware cipher key the attached device accepts.
	if *probeHandshake {
		probe, err := mgr.ProbeHandshake(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, "SM809 Control:", err)
			return 1
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(probe); err != nil {
			fmt.Fprintln(os.Stderr, "SM809 Control:", err)
			return 1
		}
		return 0
	}

	server, err := app.NewServer(app.Options{
		Store: st, Journal: journal, Manager: mgr, Paths: paths, Version: version, Log: log,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "SM809 Control:", err)
		log.Error("cannot start local server", "error", err)
		return 1
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = server.Close(shutdownCtx)
	}()

	if *diagnostics {
		report := server.Diagnostics()
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintln(os.Stderr, "SM809 Control:", err)
			return 1
		}
		return 0
	}

	server.Start()
	go mgr.Run(ctx, 2*time.Second)
	log.Info("SM809 Control started", "version", version, "mock", useMock, "api", "loopback")
	baseURL := server.URL()
	if i := strings.IndexByte(baseURL, '?'); i >= 0 {
		baseURL = baseURL[:i]
	}
	log.Info("UI served", "url", baseURL)

	if *serveOnly {
		fmt.Fprintln(os.Stderr, "SM809 Control UI:", server.URL())
		fmt.Fprintln(os.Stderr, "Press Ctrl-C to stop.")
		<-ctx.Done()
		return 0
	}

	// The GTK/WebKit window must be created after the loopback server exists.
	w := webview.New(*debugWeb)
	if w == nil {
		fmt.Fprintln(os.Stderr, "SM809 Control: cannot create a native window. Ensure a Wayland or X11 desktop session is available, or use --serve.")
		return 1
	}
	defer w.Destroy()
	w.SetTitle("SM809 Control — SOLAKAKA SM809 Wired")
	gui.SetIconName(w.Window(), "solakaka-sm809")
	w.SetSize(1240, 860, webview.HintNone)
	w.SetSize(1000, 640, webview.HintMin)
	if platform.NativeFileDialogs() {
		// These are called as Promises from the UI. The native KDE dialogs are
		// best-effort; the UI falls back to browser file input/download when
		// they are unavailable.
		_ = w.Bind("smSaveText", func(title, suggestedName, content string) (bool, error) {
			return platform.SaveText(title, suggestedName, content)
		})
		_ = w.Bind("smOpenText", func(title string) (string, error) {
			return platform.OpenText(title)
		})
	}

	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			w.Dispatch(func() { w.Terminate() })
		case <-done:
		}
	}()
	// Ask KDE/Wayland to present the window as soon as the main loop starts.
	// Without this, launching from a background shell can leave the new
	// window occluded and WebKitGTK may throttle its timers indefinitely.
	gui.PresentLater(w.Window())
	w.Navigate(server.URL())
	w.Run()
	close(done)
	return 0
}

func configureX11WebKitWorkaround() bool {
	if os.Getenv("WEBKIT_DISABLE_DMABUF_RENDERER") != "" {
		return false
	}
	forceX11 := strings.EqualFold(os.Getenv("GDK_BACKEND"), "x11") ||
		strings.EqualFold(os.Getenv("XDG_SESSION_TYPE"), "x11")
	waylandSocket := os.Getenv("WAYLAND_DISPLAY")
	waylandReady := false
	if waylandSocket != "" {
		path := waylandSocket
		if !filepath.IsAbs(path) {
			if runtime := os.Getenv("XDG_RUNTIME_DIR"); runtime != "" {
				path = filepath.Join(runtime, waylandSocket)
			}
		}
		if _, err := os.Stat(path); err == nil {
			waylandReady = true
		}
	}
	if forceX11 || !waylandReady {
		_ = os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
		return true
	}
	return false
}
