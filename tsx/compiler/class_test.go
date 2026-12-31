//go:build !js

package compiler_test

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestClassProp(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { Box, Text, Button } from "iuf";

export function App() {
  return (
    <Box class="gap-2">
      <Box testID="box" class="w-24 h-10" style={{ width: 50 }} />
      <Box testID="alias" className="w-20 h-10" />
      <Text class="text-sm text-muted">hi</Text>
      <Button class="p-2" onClick={() => {}}>Go</Button>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	r, ok := tt.Find("box")
	if !ok {
		t.Fatal("box not found")
	}
	if r.W != 50 || r.H != 40 {
		t.Fatalf("box = %+v, want width 50 (style overrides w-24=96), height 40 (h-10)", r)
	}
	r, ok = tt.Find("alias")
	if !ok {
		t.Fatal("alias not found")
	}
	if r.W != 80 || r.H != 40 {
		t.Fatalf("alias = %+v, want 80x40", r)
	}
	if !tt.HasExactText("hi") {
		t.Fatalf("texts = %q", tt.Texts())
	}
}

func TestDynamicClass(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Button } from "iuf";

export function App() {
  const wide = signal(false);
  return (
    <Box class="gap-2">
      <Box testID="box" class={wide() ? "w-40" : "w-20"} style={{ height: 10 }} />
      <Button onClick={() => wide.set(!wide())}>Toggle</Button>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	r, ok := tt.Find("box")
	if !ok {
		t.Fatal("box not found")
	}
	if r.W != 80 {
		t.Fatalf("initial width = %v, want 80", r.W)
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	r, _ = tt.Find("box")
	if r.W != 160 {
		t.Fatalf("width after Toggle = %v, want 160", r.W)
	}
}
