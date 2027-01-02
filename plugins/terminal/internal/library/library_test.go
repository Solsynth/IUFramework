package library

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"src.solsynth.dev/islandui/iuf/internal/nativelib"
)

func TestLibrary(t *testing.T) {
	manifest, err := json.Marshal(map[string]any{
		"libraries": []any{map[string]any{
			"name": "libghostty-vt",
			"files": map[string]any{
				runtime.GOOS + "-" + runtime.GOARCH: map[string]string{
					"name":   "libghostty-vt.dylib",
					"url":    "https://example.com/libghostty-vt.dylib",
					"sha256": "00",
				},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	f, err := library(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "libghostty-vt.dylib" || f.URL != "https://example.com/libghostty-vt.dylib" {
		t.Errorf("library = %+v", f)
	}
	if _, err := library([]byte(`{"libraries": []}`)); err == nil {
		t.Error("library found one for another platform")
	}
}

func TestLocalDirsFrom(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	got := localDirsFrom(nested)
	want := []string{
		nativelib.LocalDir(nested, runtime.GOOS, runtime.GOARCH),
		nativelib.LocalDir(filepath.Join(root, "a"), runtime.GOOS, runtime.GOARCH),
		nativelib.LocalDir(root, runtime.GOOS, runtime.GOARCH),
	}
	if len(got) != len(want) {
		t.Fatalf("localDirsFrom = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("localDirsFrom[%d] = %s, want %s", i, got[i], want[i])
		}
	}
}

func TestBuildCachePath(t *testing.T) {
	f := nativeFile{Name: "libghostty-vt.dylib", SHA256: "abc"}
	path, err := buildCachePath(f)
	if err != nil {
		t.Fatal(err)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(cache, "iuf", "ghostty-vt", "abc", runtime.GOOS+"-"+runtime.GOARCH, f.Name)
	if path != want {
		t.Errorf("buildCachePath = %s, want %s", path, want)
	}
}
