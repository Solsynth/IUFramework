//go:build !js

package main

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/dialect/tsx"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestCounter(t *testing.T) {
	tt := ui.NewTester(tsx.Run(bundle), 360, 260)
	if !tt.HasExactText("0") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("1") {
		t.Fatalf("after + texts = %q", tt.Texts())
	}
	if err := tt.Click("−"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("0") {
		t.Fatalf("after − texts = %q", tt.Texts())
	}
}
