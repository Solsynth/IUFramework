package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"src.solsynth.dev/islandui/iuf/dialect/tsx/bundler"
)

// dialectBundleEnv is dialect.DevBundleEnv: the CLI names it here so it
// links no native UI or dialect host.
const dialectBundleEnv = "IUF_DIALECT_BUNDLE"

// tsxDev compiles a TSX app's sources into a bundle the running app
// watches and swaps in, without rebuilding the Go binary.
type tsxDev struct {
	root  string
	entry string
	out   string
}

// tsxEntry returns the app's TSX entry, relative to the project with
// slashes, defaulting to App.tsx.
func tsxEntry(c *Config) string {
	if c.TsxEntry == "" {
		return "App.tsx"
	}
	return filepath.ToSlash(filepath.Clean(c.TsxEntry))
}

// newTSXDev prepares the bundle path and entry of a TSX app.
func newTSXDev(c *Config) *tsxDev {
	root := c.root
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	return &tsxDev{
		root:  root,
		entry: tsxEntry(c),
		out:   filepath.Join(root, ".iuf", "dev", "tsx", "bundle.js"),
	}
}

// compile builds the entry and writes the bundle when it changed. It
// leaves the previous bundle in place on an error.
func (t *tsxDev) compile() (changed bool, err error) {
	bundle, err := bundler.Compile(os.DirFS(t.root), t.entry)
	if err != nil {
		return false, err
	}
	if old, err := os.ReadFile(t.out); err == nil && string(old) == bundle {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(t.out), 0o755); err != nil {
		return false, err
	}
	f, err := os.CreateTemp(filepath.Dir(t.out), ".bundle-*.tmp")
	if err != nil {
		return false, err
	}
	tmp := f.Name()
	_, werr := f.WriteString(bundle)
	cerr := f.Close()
	if werr != nil || cerr != nil {
		os.Remove(tmp)
		if werr != nil {
			return false, werr
		}
		return false, cerr
	}
	var renameErr error
	for range 5 {
		if renameErr = os.Rename(tmp, t.out); renameErr == nil {
			return true, nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	os.Remove(tmp)
	return false, renameErr
}

// skipDir reports whether a directory name is outside the TSX app's
// sources.
func tsxSkipDir(name string) bool {
	switch name {
	case ".iuf", "node_modules", ".git", "dist", "build", "resources":
		return true
	}
	return strings.HasPrefix(name, ".")
}

// ignores reports whether path is one of the TSX dialect's source files,
// which editing does not rebuild the Go app.
func (t *tsxDev) ignores(path string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(t.root, abs)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) == 0 || tsxSkipDir(parts[0]) {
		return false
	}
	if abs == filepath.Join(t.root, filepath.FromSlash(t.entry)) {
		return true
	}
	switch strings.ToLower(filepath.Ext(abs)) {
	case ".tsx", ".ts", ".jsx", ".js", ".mjs":
		return true
	}
	return false
}

// snapshot stamps the TSX sources and JSON data under the project, as
// the watcher stamps build inputs.
func (t *tsxDev) snapshot() map[string]string {
	s := map[string]string{}
	var walk func(dir string)
	walk = func(dir string) {
		entries, _ := readDir(dir)
		for _, e := range entries {
			path := filepath.Join(dir, e.Name())
			if e.IsDir() {
				if !tsxSkipDir(e.Name()) {
					walk(path)
				}
				continue
			}
			switch strings.ToLower(filepath.Ext(e.Name())) {
			case ".tsx", ".ts", ".jsx", ".js", ".mjs", ".json":
				if info, err := os.Lstat(path); err == nil {
					s[path] = fmt.Sprintf("%v %d %d", info.Mode(), info.Size(), info.ModTime().UnixNano())
				}
			}
		}
	}
	walk(t.root)
	return s
}

// watch polls the TSX sources and sends the paths changed since initial
// or the last tick.
func (t *tsxDev) watch(ctx context.Context, initial map[string]string) <-chan []string {
	ch := make(chan []string, 1)
	go func() {
		tick := time.NewTicker(250 * time.Millisecond)
		defer tick.Stop()
		last := initial
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			cur := t.snapshot()
			if maps.Equal(cur, last) {
				continue
			}
			var changed []string
			for p, v := range cur {
				if last[p] != v {
					changed = append(changed, p)
				}
			}
			for p := range last {
				if _, ok := cur[p]; !ok {
					changed = append(changed, p)
				}
			}
			last = cur
			// Along with those not taken yet.
			select {
			case prev := <-ch:
				changed = append(prev, changed...)
			default:
			}
			slices.Sort(changed)
			ch <- slices.Compact(changed)
		}
	}()
	return ch
}
