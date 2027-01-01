//go:build !js

package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"src.solsynth.dev/islandui/iuf/internal/wait"
)

const tsxValidApp = `import { Text } from "iuf";
export function App() { return <Text>one</Text>; }
`

func writeTSX(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTSXDevCompilesWritesAndKeepsOldOnError(t *testing.T) {
	dir := t.TempDir()
	writeTSX(t, filepath.Join(dir, "App.tsx"), tsxValidApp)
	dev := newTSXDev(&Config{root: dir})
	changed, err := dev.compile()
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("first compile reported no change")
	}
	first, err := os.ReadFile(dev.out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(first, []byte("__iuf_exports")) {
		t.Fatalf("bundle = %q", first)
	}
	if again, err := dev.compile(); err != nil || again {
		t.Fatalf("recompile unchanged = %v, %v", again, err)
	}

	writeTSX(t, filepath.Join(dir, "App.tsx"), strings.Replace(tsxValidApp, "one", "two", 1))
	if changed, err := dev.compile(); err != nil || !changed {
		t.Fatalf("recompile edited = %v, %v", changed, err)
	}
	second, err := os.ReadFile(dev.out)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, second) {
		t.Fatal("bundle did not change")
	}

	writeTSX(t, filepath.Join(dir, "App.tsx"), `import { Text } from "iuf"; export function App() { return <Text>bad; }`)
	if changed, err := dev.compile(); err == nil {
		t.Fatal("compile error not reported")
	} else if !strings.Contains(err.Error(), "App.tsx:") {
		t.Fatalf("compile error = %v", err)
	} else if changed {
		t.Fatal("failed compile reported a change")
	}
	after, err := os.ReadFile(dev.out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(second, after) {
		t.Fatal("failed compile replaced the bundle")
	}
}

func TestTSXDevIgnores(t *testing.T) {
	dir := t.TempDir()
	dev := newTSXDev(&Config{root: dir, TsxEntry: "ui/Main.tsx"})
	for _, tc := range []struct {
		path string
		want bool
	}{
		{filepath.Join(dir, "ui", "Main.tsx"), true},
		{filepath.Join(dir, "ui", "Comp.tsx"), true},
		{filepath.Join(dir, "lib.ts"), true},
		{filepath.Join(dir, "app.js"), true},
		{filepath.Join(dir, "main.go"), false},
		{filepath.Join(dir, "iuf.json"), false},
		{filepath.Join(dir, "resources", "x.js"), false},
		{filepath.Join(dir, "dist", "x.js"), false},
		{filepath.Join(dir, "node_modules", "a", "x.js"), false},
		{filepath.Join(dir, ".iuf", "dev", "tsx", "bundle.js"), false},
		{filepath.Join(filepath.Dir(dir), "outside.tsx"), false},
	} {
		if got := dev.ignores(tc.path); got != tc.want {
			t.Errorf("ignores(%s) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestTSXDevWatch(t *testing.T) {
	dir := t.TempDir()
	app := filepath.Join(dir, "App.tsx")
	writeTSX(t, app, tsxValidApp)
	dev := newTSXDev(&Config{root: dir})
	initial := dev.snapshot()
	if _, err := dev.compile(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	changes := dev.watch(ctx, initial)

	writeTSX(t, app, strings.Replace(tsxValidApp, "one", "changed text", 1))
	paths := wait.For(t, "the TSX source change", changes)
	found := false
	for _, p := range paths {
		if p == app {
			found = true
		}
	}
	if !found {
		t.Fatalf("changed paths %q, want %s", paths, app)
	}
	if changed, err := dev.compile(); err != nil || !changed {
		t.Fatalf("recompile = %v, %v", changed, err)
	}

	if err := os.Remove(app); err != nil {
		t.Fatal(err)
	}
	paths = wait.For(t, "the TSX source removal", changes)
	found = false
	for _, p := range paths {
		if p == app {
			found = true
		}
	}
	if !found {
		t.Fatalf("removed paths %q, want %s", paths, app)
	}
}

func TestTSXEntryValidation(t *testing.T) {
	if got := tsxEntry(&Config{}); got != "App.tsx" {
		t.Errorf("default tsxEntry = %q", got)
	}
	if got := tsxEntry(&Config{TsxEntry: "ui/App.tsx"}); got != "ui/App.tsx" {
		t.Errorf("tsxEntry = %q", got)
	}
	for _, bad := range []string{
		filepath.Join("..", "App.tsx"),
		filepath.Join(string(filepath.Separator), "App.tsx"),
	} {
		dir := t.TempDir()
		conf := fmt.Sprintf(`{"name": "App", "tsxEntry": %s}`, strconv.Quote(bad))
		writeTSX(t, filepath.Join(dir, "iuf.json"), conf)
		if _, err := loadConfig(dir); err == nil || !strings.Contains(err.Error(), "tsxEntry") {
			t.Errorf("tsxEntry %q: err = %v", bad, err)
		}
	}
	dir := t.TempDir()
	writeTSX(t, filepath.Join(dir, "iuf.json"), `{"name": "App", "tsxEntry": "ui/App.tsx"}`)
	c, err := loadConfig(dir)
	if err != nil {
		t.Fatalf("valid tsxEntry: %v", err)
	}
	if c.TsxEntry != "ui/App.tsx" {
		t.Errorf("loaded tsxEntry = %q", c.TsxEntry)
	}
}
