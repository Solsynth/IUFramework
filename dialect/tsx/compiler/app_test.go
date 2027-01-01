//go:build !js

package compiler_test

import (
	"testing"
	"testing/fstest"

	"src.solsynth.dev/islandui/iuf/dialect/tsx/compiler"
	"src.solsynth.dev/islandui/iuf/ui"
)

func app(t *testing.T, files map[string]string, entry string) func() {
	t.Helper()
	fsys := fstest.MapFS{}
	for name, src := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(src)}
	}
	return compiler.App(fsys, entry)
}

func TestCounter(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Text, Button } from "iuf";

export function App() {
  const count = signal(0);
  return (
    <Box style={{ padding: 16, gap: 8 }}>
      <Text>{count()}</Text>
      <Button onClick={() => count.set(count() + 1)}>Increment</Button>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("0") {
		t.Fatalf("initial texts = %q, want 0", tt.Texts())
	}
	if err := tt.Click("Increment"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("1") {
		t.Fatalf("after click texts = %q, want 1", tt.Texts())
	}
	if err := tt.Click("Increment"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("2") {
		t.Fatalf("after second click texts = %q, want 2", tt.Texts())
	}
}

func TestComputedAndEffect(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, computed, Box, Text, Button } from "iuf";

export function App() {
  const n = signal(2);
  const dbl = computed(() => n() * 2);
  return (
    <Box>
      <Text>{"n=" + n()}</Text>
      <Text>{"d=" + dbl()}</Text>
      <Button onClick={() => n.update((v: number) => v + 1)}>Add</Button>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("n=2") || !tt.HasExactText("d=4") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("Add"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("n=3") || !tt.HasExactText("d=6") {
		t.Fatalf("after Add texts = %q", tt.Texts())
	}
}

func TestIfAndEach(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Text, Button } from "iuf";

type Item = { id: number; name: string };

export function App() {
  const items = signal<Item[]>([{ id: 1, name: "one" }, { id: 2, name: "two" }]);
  const show = signal(true);
  let next = 3;
  const add = () => {
    items.update((list) => [...list, { id: next, name: "item" + next }]);
    next += 1;
  };
  return (
    <Box>
      <Button onClick={() => show.set(!show())}>Toggle</Button>
      <Button onClick={add}>Append</Button>
      <If when={show()}>
        <Text>shown</Text>
      </If>
      <Each of={items()} key={(it) => it.id}>
        {(it) => <Text>{it.name}</Text>}
      </Each>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 320)
	if !tt.HasExactText("shown") || !tt.HasExactText("one") || !tt.HasExactText("two") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	if tt.HasExactText("shown") {
		t.Fatalf("after Toggle texts = %q, shown should be gone", tt.Texts())
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("shown") {
		t.Fatalf("after second Toggle texts = %q, shown should be back", tt.Texts())
	}
	if err := tt.Click("Append"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("item3") {
		t.Fatalf("after Append texts = %q", tt.Texts())
	}
}

func TestComponentWithReactiveProp(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Text, Button } from "iuf";

function Label(props: { text: string }) {
  return <Text>{props.text}</Text>;
}

export function App() {
  const n = signal(0);
  return (
    <Box>
      <Label text={"count: " + n()} />
      <Button onClick={() => n.set(n() + 1)}>Go</Button>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("count: 0") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("Go"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("count: 1") {
		t.Fatalf("after Go texts = %q", tt.Texts())
	}
}
