package web

import (
	"bytes"
	"io/fs"
	"strconv"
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

// The Keys page must not reintroduce the removed Layer 1 / Layer 2 selector.
// The button table is a single active table in the profile and API model.
func TestEmbeddedUIHasNoLayerSelection(t *testing.T) {
	for _, path := range []string{"app.js", "keys.js", "style.css", "index.html"} {
		data, err := Files.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, forbidden := range []string{"Layer 1", "Layer 2", "data-layer", "selLayer", "Button layer", "resetLayer"} {
			if strings.Contains(text, forbidden) {
				t.Errorf("embedded UI asset %s still references the removed layer selection (%q)", path, forbidden)
			}
		}
	}
	app, err := Files.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{"mouse-photo", "mouse-marker", "mouse-hotspot", "data-slot", "lockedButtonForSlot", "Reset buttons"} {
		if !strings.Contains(string(app), required) {
			t.Errorf("Keys UI is missing %q", required)
		}
	}
	for _, forbidden := range []string{"mouse-svg", "mouse-body", "mouse-view-label", "SM809_MOUSE_SPOTS"} {
		if strings.Contains(string(app), forbidden) {
			t.Errorf("Keys UI still contains the removed drawn mouse illustration (%q)", forbidden)
		}
	}
}

// The Keys page must show the real SM809 photograph from a local embedded
// asset, not a runtime network request or a drawn mouse illustration. The
// marker mapping must cover every physical button number so every selectable
// button has a destination for the red indicator.
func TestEmbeddedKeysMousePhotoAndMarkerMapping(t *testing.T) {
	photo, err := Files.ReadFile("assets/sm809-mouse.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(photo, []byte{0xff, 0xd8}) {
		t.Fatal("embedded mouse asset is not a JPEG")
	}
	if len(photo) < 10_000 {
		t.Fatalf("embedded mouse photo is unexpectedly small (%d bytes)", len(photo))
	}
	darkPhoto, err := Files.ReadFile("assets/sm809-mouse-dark.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(darkPhoto, []byte{0xff, 0xd8}) {
		t.Fatal("embedded dark mouse asset is not a JPEG")
	}
	if len(darkPhoto) < 10_000 {
		t.Fatalf("embedded dark mouse photo is unexpectedly small (%d bytes)", len(darkPhoto))
	}

	keys, err := Files.ReadFile("keys.js")
	if err != nil {
		t.Fatal(err)
	}
	keyText := string(keys)
	if !strings.Contains(keyText, "const SM809_MOUSE_PHOTO = 'assets/sm809-mouse.jpg'") {
		t.Error("keys.js does not reference the embedded mouse photo")
	}
	if !strings.Contains(keyText, "const SM809_MOUSE_PHOTO_DARK = 'assets/sm809-mouse-dark.jpg'") {
		t.Error("keys.js does not reference the embedded dark mouse photo")
	}
	for number := 1; number <= 16; number++ {
		if !strings.Contains(keyText, "\n  "+strconv.Itoa(number)+": { x:") {
			t.Errorf("SM809_MOUSE_BUTTONS has no coordinates for physical button %d", number)
		}
	}

	app, err := Files.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), `src="${SM809_MOUSE_PHOTO}"`) {
		t.Error("Keys UI does not render the local mouse photograph")
	}
	for _, required := range []string{"function mousePhotoForTheme", "function syncMousePhoto", "syncMousePhoto()"} {
		if !strings.Contains(string(app), required) {
			t.Errorf("Keys UI mouse photograph does not follow the active theme (%q missing)", required)
		}
	}
	all := keyText + string(app)
	for _, forbidden := range []string{"images-na.ssl-images-amazon.com", "61uTXVPziJL"} {
		if strings.Contains(all, forbidden) {
			t.Errorf("Keys UI depends on the remote product image (%q)", forbidden)
		}
	}
}

// The profile selector is part of the shared header, not of an individual
// page. It must be rendered by the UI script and switch profiles through the
// same single active-profile state used by the Profiles page.
func TestEmbeddedUIHasGlobalProfileSelector(t *testing.T) {
	index, err := Files.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	idx := string(index)
	header := strings.Index(idx, `<header id="top">`)
	layout := strings.Index(idx, `<div class="layout">`)
	button := strings.Index(idx, `id="profileBtn"`)
	if header < 0 || layout < 0 || button < 0 || button < header || button > layout {
		t.Fatal("the profile selector is not in the shared header before the page layout")
	}
	for _, required := range []string{`aria-haspopup="menu"`, `aria-expanded="false"`} {
		if !strings.Contains(idx, required) {
			t.Errorf("header profile button is missing %q", required)
		}
	}

	app, err := Files.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(app)
	for _, required := range []string{
		"function openProfileMenu",
		"function switchProfile",
		"data-profile-option",
		"Manage profiles",
		"switchRequestPending",
		"switchingProfile",
		"busyNow",
	} {
		if !strings.Contains(js, required) {
			t.Errorf("global profile selector is missing %q", required)
		}
	}
	for _, stale := range []string{"openProfilePicker", "pick-row", "pick-name"} {
		if strings.Contains(js, stale) {
			t.Errorf("global profile selector still uses the removed modal picker (%q)", stale)
		}
	}
	if strings.Contains(js, "function openProfileMenu") && strings.Count(js, "function openProfileMenu") != 1 {
		t.Error("global profile selector is implemented more than once")
	}
}
