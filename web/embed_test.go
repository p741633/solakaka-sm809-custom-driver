package web

import (
	"io/fs"
	"strings"
	"testing"
)

// The removed Macro feature must not creep back into the embedded UI through
// a stale bundle, navigation entry or hidden configuration panel. The test
// inspects the same text assets that the application serves to WebKitGTK.
func TestEmbeddedUITextAssetsHaveNoMacroFeature(t *testing.T) {
	err := fs.WalkDir(Files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		switch {
		case strings.HasSuffix(path, ".js"),
			strings.HasSuffix(path, ".html"),
			strings.HasSuffix(path, ".css"):
			data, err := Files.ReadFile(path)
			if err != nil {
				return err
			}
			if strings.Contains(strings.ToLower(string(data)), "macro") {
				t.Errorf("embedded UI asset %s still references the removed Macro feature", path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
