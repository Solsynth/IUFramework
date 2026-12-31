//go:build !js

package preferences

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"src.solsynth.dev/islandui/iuf"
)

// shared tells that others may write the preferences while the app runs.
const shared = false

func path() string {
	dir, err := iuf.App.Path(iuf.PathUserData)
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "preferences.json")
}

func readFile() ([]byte, error) { return os.ReadFile(path()) }

func writeFile(data []byte) error {
	p := path()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".preferences-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}
