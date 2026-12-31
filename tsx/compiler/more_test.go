//go:build !js

package compiler_test

import (
	"slices"
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestReactiveStyle(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Text, Button } from "iuf";

export function App() {
  const w = signal(100);
  return (
    <Box style={{ gap: 8 }}>
      <Box testID="box" style={{ width: w(), height: 20 }} />
      <Button onClick={() => w.set(160)}>Grow</Button>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	r, ok := tt.Find("box")
	if !ok {
		t.Fatalf("box not found; texts = %q", tt.Texts())
	}
	if r.W < 99 || r.W > 101 {
		t.Fatalf("initial width = %v, want 100", r.W)
	}
	if err := tt.Click("Grow"); err != nil {
		t.Fatal(err)
	}
	r, ok = tt.Find("box")
	if !ok {
		t.Fatal("box not found after Grow")
	}
	if r.W < 159 || r.W > 161 {
		t.Fatalf("width after Grow = %v, want 160", r.W)
	}
}

func TestEffectCleanup(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, effect, Box, Text, Button } from "iuf";

export function App() {
  const n = signal(0);
  const log = signal("start");
  effect(() => {
    const v = n();
    log.update((s: string) => s + "," + v);
    return () => log.update((s: string) => s + "!");
  });
  return (
    <Box>
      <Text>{log()}</Text>
      <Button onClick={() => n.set(n() + 1)}>Next</Button>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("start,0") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("start,0!,1") {
		t.Fatalf("after Next texts = %q", tt.Texts())
	}
}

func TestEachRemoveAndReverse(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Text, Button } from "iuf";

type Item = { id: number; name: string };

export function App() {
  const items = signal<Item[]>([
    { id: 1, name: "a" },
    { id: 2, name: "b" },
    { id: 3, name: "c" },
  ]);
  return (
    <Box>
      <Button onClick={() => items.set(items().filter((it) => it.id !== 2))}>Drop</Button>
      <Button onClick={() => items.set([...items()].reverse())}>Flip</Button>
      <Each of={items()} key={(it) => it.id}>
        {(it) => <Text>{it.name}</Text>}
      </Each>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 320)
	texts := tt.Texts()
	if !slices.Contains(texts, "a") || !slices.Contains(texts, "b") || !slices.Contains(texts, "c") {
		t.Fatalf("initial texts = %q", texts)
	}
	if err := tt.Click("Drop"); err != nil {
		t.Fatal(err)
	}
	texts = tt.Texts()
	if slices.Contains(texts, "b") || !slices.Contains(texts, "a") || !slices.Contains(texts, "c") {
		t.Fatalf("after Drop texts = %q", texts)
	}
	if err := tt.Click("Flip"); err != nil {
		t.Fatal(err)
	}
	texts = tt.Texts()
	ia, ic := slices.Index(texts, "a"), slices.Index(texts, "c")
	if ia < 0 || ic < 0 || ic > ia {
		t.Fatalf("after Flip texts = %q, want c before a", texts)
	}
}

func TestFragmentAndArrayChildren(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Text } from "iuf";

export function App() {
  const names = signal(["x", "y"]);
  return (
    <Box>
      <><Text>head</Text><Text>foot</Text></>
      {names().map((n) => <Text>{"item " + n}</Text>)}
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	for _, want := range []string{"head", "foot", "item x", "item y"} {
		if !tt.HasExactText(want) {
			t.Fatalf("texts = %q, missing %q", tt.Texts(), want)
		}
	}
}

func TestTestIDAndUnicodeText(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { Box, Text } from "iuf";

export function App() {
  return (
    <Box>
      <Text testID="greeting">héllo · 世界</Text>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("héllo · 世界") {
		t.Fatalf("texts = %q", tt.Texts())
	}
	if _, ok := tt.Find("greeting"); !ok {
		t.Fatalf("testID greeting not found")
	}
}
