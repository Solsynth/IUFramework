// Package library finds libghostty-vt for the terminal plugin: next to
// the app, in the user's cache, built from Ghostty's sources, or
// downloaded there, as iuf-plugin.json names it.
package library

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"src.solsynth.dev/islandui/iuf"
	fetch "src.solsynth.dev/islandui/iuf/internal/download"
	"src.solsynth.dev/islandui/iuf/internal/nativelib"
)

// nativeLibraries is the format of iuf-plugin.json.
type nativeLibraries struct {
	Libraries []struct {
		Name  string                `json:"name"`
		Files map[string]nativeFile `json:"files"`
	} `json:"libraries"`
}

type nativeFile struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// library returns the build of libghostty-vt for this platform that the
// manifest names.
func library(manifest []byte) (nativeFile, error) {
	var n nativeLibraries
	if err := json.Unmarshal(manifest, &n); err != nil {
		return nativeFile{}, err
	}
	target := runtime.GOOS + "-" + runtime.GOARCH
	for _, l := range n.Libraries {
		if f, ok := l.Files[target]; ok && l.Name == "libghostty-vt" {
			return f, nil
		}
	}
	return nativeFile{}, fmt.Errorf("terminal: libghostty-vt has no build for %s", target)
}

// Find returns the libghostty-vt that manifest names for this platform,
// the first of:
//
//   - the file $IUF_GHOSTTY_VT names;
//   - the one among the app's resources (iuf.PathResources), where `iuf
//     build` and `iuf dev` put it, signed with the app on macOS;
//   - the one next to the executable;
//   - in programs that are not packaged apps, the one the CLI built from
//     sources, in .iuf/native/<goos>-<goarch> of the module, where `go run`
//     and `go test` find it too;
//   - the one in the user's cache, where the CLI downloads it
//     (<cache>/iuf/natives/<sha256>/), which programs that are not
//     packaged apps, as under `go run` and `go test`, download there when
//     it is missing, checking its SHA-256; when it is not published or the
//     download fails, they build it from Ghostty's sources with Zig instead
//     (<cache>/iuf/ghostty-vt/<sha256>/<goos>-<goarch>/).
//
// Packaged apps never download or build it: build them with the CLI.
func Find(manifest []byte) (string, error) {
	if p := os.Getenv("IUF_GHOSTTY_VT"); p != "" {
		return p, nil
	}
	f, err := library(manifest)
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "android" {
		// On Android, native libraries are packaged into jniLibs/<abi>/ and
		// resolved directly by soname through the dynamic linker.
		return f.Name, nil
	}
	packaged := iuf.App.IsPackaged()
	var dirs []string
	if dir, err := iuf.App.Path(iuf.PathResources); err == nil {
		dirs = append(dirs, dir)
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		if runtime.GOOS == "ios" {
			// App Store builds ship dynamic libraries wrapped as .framework
			// bundles inside Frameworks/ (e.g. Frameworks/libghostty-vt.framework/libghostty-vt).
			stem := strings.TrimSuffix(f.Name, ".dylib")
			fwBin := filepath.Join(exeDir, "Frameworks", stem+".framework", stem)
			if _, err := os.Stat(fwBin); err == nil {
				return fwBin, nil
			}
		}
		dirs = append(dirs, exeDir)
	}
	if !packaged {
		dirs = append(dirs, localDirs()...)
	}
	cached, err := cachePath(f)
	if err == nil {
		dirs = append(dirs, filepath.Dir(cached))
	}
	for _, dir := range dirs {
		p := filepath.Join(dir, f.Name)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	if packaged {
		return "", fmt.Errorf("terminal: %s is missing from the app: build it with iuf build", f.Name)
	}
	built, err := buildCachePath(f)
	if err == nil {
		if _, statErr := os.Stat(built); statErr == nil {
			return built, nil
		}
	}
	if cached == "" {
		return "", err
	}
	if err := download(f, cached); err != nil {
		if built == "" {
			return "", err
		}
		if buildErr := build(f, built); buildErr != nil {
			return "", fmt.Errorf("%w; building it from source: %v", err, buildErr)
		}
		return built, nil
	}
	return cached, nil
}

// cachePath returns where the CLI and this package keep a downloaded
// library.
func cachePath(f nativeFile) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "iuf", "natives", f.SHA256, f.Name), nil
}

// buildCachePath returns where this package keeps a library it built from
// Ghostty's sources with Zig.
func buildCachePath(f nativeFile) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "iuf", "ghostty-vt", f.SHA256, runtime.GOOS+"-"+runtime.GOARCH, f.Name), nil
}

// localDirs returns where the CLI puts the libraries it builds from sources
// in the module of the working directory and of this package, where `go run`
// and `go test` find them too.
func localDirs() []string {
	var dirs []string
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, localDirsFrom(wd)...)
	}
	if dir, ok := pluginDir(); ok {
		dirs = append(dirs, localDirsFrom(dir)...)
	}
	return dirs
}

// localDirsFrom returns where the CLI puts the libraries it builds in the
// module of dir, and of the directories above it up to that module's root.
func localDirsFrom(dir string) []string {
	var dirs []string
	for {
		dirs = append(dirs, nativelib.LocalDir(dir, runtime.GOOS, runtime.GOARCH))
		parent := filepath.Dir(dir)
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil || parent == dir {
			return dirs
		}
		dir = parent
	}
}

// pluginDir returns the terminal plugin's directory, whose
// internal/libbuild builds libghostty-vt from source.
func pluginDir() (string, bool) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", false
	}
	dir := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	if _, err := os.Stat(filepath.Join(dir, "internal", "libbuild", "main.go")); err != nil {
		return "", false
	}
	return dir, true
}

// build builds f from Ghostty's sources into path with the terminal
// plugin's libbuild, which fetches Ghostty and uses Zig 0.16.0 or later.
func build(f nativeFile, path string) error {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		return fmt.Errorf("cannot build %s from source on %s/%s", f.Name, runtime.GOOS, runtime.GOARCH)
	}
	dir, ok := pluginDir()
	if !ok {
		return fmt.Errorf("the terminal plugin's sources are not available")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	unlock, err := fetch.Lock(filepath.Join(filepath.Dir(path), ".lock"), func() {})
	if err != nil {
		return err
	}
	defer unlock()
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".build-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	tmp.Close()
	os.Remove(tmpPath)
	defer os.Remove(tmpPath)
	log.Printf("terminal: building %s from source into %s", f.Name, filepath.Dir(path))
	cmd := exec.Command("go", "run", "./internal/libbuild", "-target", runtime.GOOS+"-"+runtime.GOARCH, "-out", tmpPath)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("building %s with ./internal/libbuild: %w", f.Name, err)
	}
	if _, err := os.Stat(tmpPath); err != nil {
		return fmt.Errorf("building %s with ./internal/libbuild: %w", f.Name, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	return nil
}

// download downloads f to path, checking its SHA-256, once among the
// processes that need it at the same time.
func download(f nativeFile, path string) error {
	if f.URL == "" || f.SHA256 == "" {
		return fmt.Errorf("terminal: no download of %s for %s/%s", f.Name, runtime.GOOS, runtime.GOARCH)
	}
	log.Printf("terminal: downloading %s into %s", f.URL, filepath.Dir(path))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := fetch.Cached(ctx, fetch.File{URL: f.URL, SHA256: f.SHA256}, path); err != nil {
		return fmt.Errorf("terminal: downloading %s: %w", f.Name, err)
	}
	return nil
}
