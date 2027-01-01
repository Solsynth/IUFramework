package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestUpToDate checks that material_gen.go was generated from the fonts as
// they are: go generate ./icons.
func TestUpToDate(t *testing.T) {
	outlined, err := os.ReadFile(filepath.Join("..", "..", outlinedPath))
	if err != nil {
		t.Fatal(err)
	}
	filled, err := os.ReadFile(filepath.Join("..", "..", filledPath))
	if err != nil {
		t.Fatal(err)
	}
	want, err := generate(outlined, filled)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join("..", "..", outputPath))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("material_gen.go is out of date: run go generate ./icons")
	}
}

func TestIconIdent(t *testing.T) {
	for name, want := range map[string]string{
		"search":            "MaterialSearch",
		"arrow_left":        "MaterialArrowLeft",
		"location_on":       "MaterialLocationOn",
		"format_color_fill": "MaterialFormatColorFill",
		"3d_rotation":       "Material3dRotation",
		"18_up_rating":      "Material18UpRating",
	} {
		if got := iconIdent(name); got != want {
			t.Errorf("iconIdent(%q) = %q, want %q", name, got, want)
		}
	}
}
