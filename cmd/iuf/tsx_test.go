//go:build !js

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTSXApp(t *testing.T, dir string) {
	t.Helper()
	src := `export function App() { return null; }`
	if err := os.WriteFile(filepath.Join(dir, "App.tsx"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTSXWritesBundleAndChecksIt(t *testing.T) {
	dir := t.TempDir()
	writeTSXApp(t, dir)
	outDir := t.TempDir()
	out := filepath.Join(outDir, "app.bundle.js")

	if err := runTSX([]string{"-o", out, dir}); err != nil {
		t.Fatalf("compile: %v", err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "__iuf_exports") {
		t.Fatalf("bundle does not look like a compiled app: %q", b)
	}
	if err := runTSX([]string{"-check", "-o", out, dir}); err != nil {
		t.Fatalf("check fresh bundle: %v", err)
	}
	if err := os.WriteFile(out, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runTSX([]string{"-check", "-o", out, dir}); err == nil {
		t.Fatal("check passed for a stale bundle")
	}
}

func TestTSXCompileError(t *testing.T) {
	dir := t.TempDir()
	src := `export function App() {`
	if err := os.WriteFile(filepath.Join(dir, "App.tsx"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runTSX([]string{"-o", filepath.Join(t.TempDir(), "b.js"), dir}); err == nil {
		t.Fatal("compile error not reported")
	}
	if err := runTSX([]string{"-check", dir}); err == nil {
		t.Fatal("-check without -o accepted")
	}
}

func TestTSXExampleBundleUpToDate(t *testing.T) {
	for _, name := range []string{"tsx-counter", "tsx-iui"} {
		dir := filepath.Join("..", "..", "examples", name)
		out := filepath.Join(dir, "app.bundle.js")
		if err := runTSX([]string{"-check", "-o", out, dir}); err != nil {
			t.Fatalf("examples/%s bundle: %v", name, err)
		}
	}
}
