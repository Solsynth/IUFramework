package main

import (
	"slices"
	"testing"
)

func TestParseVersion(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []int
	}{
		{"0.16.0", []int{0, 16, 0}},
		{"0.16.0-dev.123", []int{0, 16, 0}},
		{"0.15.2", []int{0, 15, 2}},
		{"x", nil},
	} {
		if got := parseVersion(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("parseVersion(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestFindTarget(t *testing.T) {
	tt, ok := findTarget("darwin-arm64")
	if !ok || tt.goos != "darwin" || tt.goarch != "arm64" || tt.name != "libghostty-vt.dylib" {
		t.Errorf("findTarget(darwin-arm64) = %+v, %v", tt, ok)
	}
	if _, ok := findTarget("plan9-riscv64"); ok {
		t.Error("findTarget found plan9-riscv64")
	}
}
