//go:build !iuf_devbrowser && !js

package core

import (
	"os"
	"os/exec"
	"testing"
)

// TestDevBrowserTagged runs the tests of the browser tabs of `iuf dev`
// (devbrowser_test.go), which only builds with its tag have, so that
// go test ./... covers them.
func TestDevBrowserTagged(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the package again with the tag")
	}
	cmd := exec.Command("go", "test", "-count=1", "-tags", "iuf_devbrowser", "-run", "DevBrowser", ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test -tags iuf_devbrowser: %v\n%s", err, out)
	}
}
