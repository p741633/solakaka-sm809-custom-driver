package platform

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPathsRespectXDGDefaults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	p, err := NewPaths()
	if err != nil {
		t.Fatal(err)
	}
	if p.ConfigDir != filepath.Join(home, ".config", AppID) {
		t.Fatalf("config dir = %q", p.ConfigDir)
	}
	if p.StateDir != filepath.Join(home, ".local", "state", AppID) {
		t.Fatalf("state dir = %q", p.StateDir)
	}
	if p.BackupDir != filepath.Join(home, ".local", "share", AppID, "backups") {
		t.Fatalf("backup dir = %q", p.BackupDir)
	}
	if err := p.Ensure(); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{p.ConfigDir, p.StateDir, p.BackupDir} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			t.Fatalf("directory %s was not created: %v", dir, err)
		}
	}
}

func TestPathsRespectXDGOverrides(t *testing.T) {
	home := t.TempDir()
	cfg := filepath.Join(home, "cfg")
	state := filepath.Join(home, "st")
	data := filepath.Join(home, "data")
	runtime := filepath.Join(home, "run")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	p, err := NewPaths()
	if err != nil {
		t.Fatal(err)
	}
	if p.ConfigDir != filepath.Join(cfg, AppID) || p.StateDir != filepath.Join(state, AppID) || p.DataDir != filepath.Join(data, AppID) {
		t.Fatalf("XDG overrides not applied: %+v", p)
	}
	if p.LockFile != filepath.Join(runtime, AppID+".lock") {
		t.Fatalf("lock path = %q", p.LockFile)
	}
}

func TestUdevRuleGrantsAccessRequiresActiveUaccessLine(t *testing.T) {
	good := "# comment\nSUBSYSTEM==\"usb\", ATTR{idVendor}==\"04d9\", ATTR{idProduct}==\"a09f\", TAG+=\"uaccess\""
	if !ruleGrantsAccess(good) {
		t.Fatal("valid uaccess rule was not recognized")
	}
	commented := `# SUBSYSTEM=="usb", ATTR{idVendor}=="04d9", ATTR{idProduct}=="a09f", TAG+="uaccess"`
	if ruleGrantsAccess(commented) {
		t.Fatal("commented-out rule was treated as active")
	}
	if ruleGrantsAccess(`SUBSYSTEM=="usb", ATTR{idVendor}=="04d9", ATTR{idProduct}=="a09f"`) {
		t.Fatal("rule without uaccess was accepted")
	}
}

func TestInstanceLockPreventsConcurrentWriters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.lock")
	lock, err := AcquireInstanceLock(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AcquireInstanceLock(path); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second lock error = %v, want ErrAlreadyRunning", err)
	}
	if err := lock.Release(); err != nil {
		t.Fatal(err)
	}
	again, err := AcquireInstanceLock(path)
	if err != nil {
		t.Fatalf("lock was not released: %v", err)
	}
	_ = again.Release()
}
