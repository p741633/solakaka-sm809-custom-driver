package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// UdevStatus reports whether a rule granting the active session access to a
// 04d9:a09f device appears to be installed.
type UdevStatus struct {
	Installed bool     `json:"installed"`
	Sources   []string `json:"sources"`
	Dirs      []string `json:"dirs"`
	Advice    string   `json:"advice"`
}

// CheckUdev inspects the standard rule directories. A rule qualifies when an
// active line mentions both USB IDs and grants uaccess. The Argus project's
// rule qualifies as well; the application does not require its own filename.
func CheckUdev() UdevStatus {
	st := UdevStatus{Dirs: UdevRuleDirs()}
	for _, dir := range st.Dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".rules") {
				continue
			}
			path := filepath.Join(dir, e.Name())
			info, err := e.Info()
			if err != nil || info.Size() > 1<<20 {
				continue
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			if ruleGrantsAccess(string(raw)) {
				st.Installed = true
				st.Sources = append(st.Sources, path)
			}
		}
	}
	if st.Installed {
		st.Advice = "A udev rule for 04d9:a09f is installed. If access is still denied, run: sudo udevadm control --reload-rules && sudo udevadm trigger --subsystem-match=usb --attr-match=idVendor=04d9 --attr-match=idProduct=a09f, then unplug and reconnect the mouse."
	} else {
		st.Advice = "No uaccess rule for 04d9:a09f was found. Install the bundled 70-solakaka-sm809.rules (or packaging/install-udev.sh), reload udev, then unplug and reconnect the mouse."
	}
	return st
}

func ruleGrantsAccess(text string) bool {
	var active strings.Builder
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		active.WriteString(strings.ToLower(trimmed))
		active.WriteByte('\n')
	}
	s := active.String()
	return strings.Contains(s, "04d9") && strings.Contains(s, "a09f") && strings.Contains(s, "uaccess")
}
