//go:build iuf_noinspector

package automation

import "os"

// Builds without the inspector leave the plugin out, as they are the
// app's release: it says so rather than leave a test runner waiting.
func init() {
	if os.Getenv("IUF_AUTOMATION") != "" {
		os.Stderr.WriteString("iuf: IUF_AUTOMATION is ignored: this build leaves automation out (iuf_noinspector)\n")
	}
}
