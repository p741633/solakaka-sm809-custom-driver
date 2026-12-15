//go:build linux

package macro

import (
	"os"
	"testing"
)

// TestUinputCreateDestroyWhenEnabled is opt-in because it creates a real
// virtual input device. It emits no events, so it cannot type or click into
// the desktop. Run with SM809_TEST_UINPUT=1.
func TestUinputCreateDestroyWhenEnabled(t *testing.T) {
	if os.Getenv("SM809_TEST_UINPUT") != "1" {
		t.Skip("set SM809_TEST_UINPUT=1 to create a real uinput device")
	}
	if err := CheckUinputAccess(); err != nil {
		t.Skipf("uinput is not accessible: %v", err)
	}
	u, err := OpenUinput("SM809 test software macro device")
	if err != nil {
		t.Fatal(err)
	}
	if err := u.Close(); err != nil {
		t.Fatal(err)
	}
}
