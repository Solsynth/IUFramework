package main

import "testing"

func TestCargoRustFlags(t *testing.T) {
	cases := []struct {
		target, flags, want string
	}{
		{"x86_64-pc-windows-msvc", "", "-C target-feature=+crt-static"},
		{"x86_64-pc-windows-msvc", "-C opt-level=2", "-C opt-level=2 -C target-feature=+crt-static"},
		{"x86_64-pc-windows-msvc", "-C target-feature=+crt-static", "-C target-feature=+crt-static"},
		{"aarch64-pc-windows-msvc", "", "-C target-feature=+crt-static"},
		{"x86_64-pc-windows-gnu", "", ""},
		{"arm64-apple-darwin", "", ""},
	}
	for _, c := range cases {
		if got := cargoRustFlags(c.target, c.flags); got != c.want {
			t.Errorf("cargoRustFlags(%q, %q) = %q, want %q", c.target, c.flags, got, c.want)
		}
	}
}
