package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"src.solsynth.dev/islandui/iuf/licenses"
)

func TestReadModuleLicenseText(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "LICENSE.txt"), []byte("MIT License\n\nPermission is hereby granted"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "NOTICE"), []byte("Third-party notice."), 0o644); err != nil {
		t.Fatal(err)
	}
	got := readModuleLicenseText(dir)
	if !strings.Contains(got, "Permission is hereby granted") {
		t.Fatalf("missing license text: %q", got)
	}
	if !strings.Contains(got, "Third-party notice.") {
		t.Fatalf("missing notice text: %q", got)
	}
}

func TestReadModuleLicenseTextUnlicense(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "UNLICENSE"), []byte("This is free and unencumbered software released into the public domain."), 0o644); err != nil {
		t.Fatal(err)
	}
	got := readModuleLicenseText(dir)
	if !strings.Contains(got, "public domain") {
		t.Fatalf("missing unlicense text: %q", got)
	}
}

func TestLicenseTargetPairs(t *testing.T) {
	if got := licenseTargetPairs(nil); !slices.Equal(got, []licenseTarget{{}}) {
		t.Fatalf("nil targets = %+v", got)
	}
	got := licenseTargetPairs([]string{"darwin/universal", "web", "linux/amd64", "ios", "android"})
	want := []licenseTarget{
		{goos: "darwin", goarch: "arm64"},
		{goos: "darwin", goarch: "amd64"},
		{goos: "js", goarch: "wasm"},
		{goos: "linux", goarch: "amd64"},
		{goos: "ios", goarch: "arm64"},
		{goos: "android", goarch: "arm64"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestWriteLicensesIfChangedAndGenerateNoOp(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "assets", "licenses.json")
	entries := []licenses.Entry{{Name: "example.com/a", Version: "v1.0.0", License: "MIT"}}

	changed, err := writeLicensesIfChanged(out, entries)
	if err != nil || !changed {
		t.Fatalf("first write: changed=%v err=%v", changed, err)
	}
	changed, err = writeLicensesIfChanged(out, entries)
	if err != nil || changed {
		t.Fatalf("second write: changed=%v err=%v", changed, err)
	}
	entries[0].License = "Apache-2.0"
	changed, err = writeLicensesIfChanged(out, entries)
	if err != nil || !changed {
		t.Fatalf("updated write: changed=%v err=%v", changed, err)
	}

	if err := generateLicenses(&Config{root: dir}); err != nil {
		t.Fatalf("generateLicenses with empty path: %v", err)
	}
}

func TestMergeLicenseEntries(t *testing.T) {
	merged := mergeLicenseEntries(
		[]licenses.Entry{{Name: "example.com/a", Version: "v1.0.0"}},
		[]licenses.Entry{
			{Name: "example.com/a", License: "MIT", Text: "MIT text"},
			{Name: "example.com/b", License: "ISC"},
		},
	)
	if len(merged) != 2 {
		t.Fatalf("len = %d, want 2", len(merged))
	}
	if merged[0].License != "MIT" || merged[0].Version != "v1.0.0" || merged[0].Text != "MIT text" {
		t.Fatalf("merged[0] = %+v", merged[0])
	}
	if merged[1].Name != "example.com/b" || merged[1].License != "ISC" {
		t.Fatalf("merged[1] = %+v", merged[1])
	}
}

func TestLicenseListEnvMobileCGO(t *testing.T) {
	if got := licenseListEnv(nil, "", ""); got != nil {
		t.Fatalf("empty target env = %v, want nil", got)
	}
	iosEnv := licenseListEnv([]string{"FOO=1"}, "ios", "arm64")
	if !slices.Contains(iosEnv, "GOOS=ios") || !slices.Contains(iosEnv, "GOARCH=arm64") || !slices.Contains(iosEnv, "CGO_ENABLED=1") {
		t.Fatalf("ios env = %v", iosEnv)
	}
	linuxEnv := licenseListEnv(nil, "linux", "amd64")
	if slices.Contains(linuxEnv, "CGO_ENABLED=1") {
		t.Fatalf("linux env should not force CGO_ENABLED=1: %v", linuxEnv)
	}
}
