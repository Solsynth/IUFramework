//go:build !js

package compiler_test

import (
	"sync/atomic"
	"testing"

	"src.solsynth.dev/islandui/iuf/dialect/tsx"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestIfDisposesBranch(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, effect, Box, Text, Button } from "iuf";

function Branch(props: { n: () => number; log: any }) {
  effect(() => {
    const v = props.n();
    props.log.update((s: string) => s + "R" + v);
    return () => props.log.update((s: string) => s + "!");
  });
  return <Text>branch</Text>;
}

export function App() {
  const show = signal(true);
  const n = signal(0);
  const log = signal("");
  return (
    <Box>
      <Button onClick={() => show.set(!show())}>Toggle</Button>
      <Button onClick={() => n.set(n() + 1)}>Bump</Button>
      <Text testID="log">{log()}</Text>
      <If when={show()}>
        <Branch n={n} log={log} />
      </If>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("R0") {
		t.Fatalf("initial texts = %q, want R0", tt.Texts())
	}
	if err := tt.Click("Bump"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("R0!R1") {
		t.Fatalf("after Bump texts = %q, want R0!R1", tt.Texts())
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("R0!R1!") {
		t.Fatalf("after Toggle off texts = %q, want cleanup", tt.Texts())
	}
	if tt.HasExactText("branch") {
		t.Fatalf("branch still shown")
	}
	// The disposed branch's effect must not rerun or clean up again.
	if err := tt.Click("Bump"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("R0!R1!") {
		t.Fatalf("after Bump while hidden texts = %q, want unchanged", tt.Texts())
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("R0!R1!R2") {
		t.Fatalf("after Toggle on texts = %q, want R2", tt.Texts())
	}
	if err := tt.Click("Toggle"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("R0!R1!R2!") {
		t.Fatalf("after second Toggle off texts = %q, want cleanup", tt.Texts())
	}
}

func TestEachDisposesRows(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, effect, Box, Text, Button } from "iuf";

type Item = { id: number; label: string };

function RowItem(props: { id: number; label: string; n: () => number; log: any }) {
  effect(() => {
    const v = props.n();
    props.log.update((s: string) => s + "+" + props.id + ":" + v);
    return () => props.log.update((s: string) => s + "-" + props.id);
  });
  return <Text>{props.label}</Text>;
}

export function App() {
  const items = signal<Item[]>([
    { id: 1, label: "a" },
    { id: 2, label: "b" },
  ]);
  const n = signal(0);
  const log = signal("");
  return (
    <Box>
      <Button onClick={() => items.set(items().filter((it) => it.id !== 2))}>Drop</Button>
      <Button onClick={() => items.set([...items(), { id: 2, label: "b" }])}>Add</Button>
      <Button onClick={() => n.set(n() + 1)}>Bump</Button>
      <Text testID="log">{log()}</Text>
      <Each of={items()} key={(it) => it.id}>
        {(it) => <RowItem id={it.id} label={it.label} n={n} log={log} />}
      </Each>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("+1:0+2:0") {
		t.Fatalf("initial texts = %q, want both rows mounted", tt.Texts())
	}
	if err := tt.Click("Bump"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("+1:0+2:0-1+1:1-2+2:1") {
		t.Fatalf("after Bump texts = %q", tt.Texts())
	}
	if err := tt.Click("Drop"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("+1:0+2:0-1+1:1-2+2:1-2") {
		t.Fatalf("after Drop texts = %q, want row 2 cleanup", tt.Texts())
	}
	if tt.HasExactText("b") {
		t.Fatalf("dropped row still shown")
	}
	// Row 2's effect must be gone: only row 1 reacts now.
	if err := tt.Click("Bump"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("+1:0+2:0-1+1:1-2+2:1-2-1+1:2") {
		t.Fatalf("after Bump with row 2 dropped texts = %q", tt.Texts())
	}
	// Keyed re-add mounts a fresh row with a fresh effect.
	if err := tt.Click("Add"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("+1:0+2:0-1+1:1-2+2:1-2-1+1:2+2:2") {
		t.Fatalf("after Add texts = %q", tt.Texts())
	}
}

func TestUnmountDisposesEffects(t *testing.T) {
	var cleanups atomic.Int32
	tsx.Register("app/native-dispose", map[string]any{
		"onCleanup": tsx.GoFunc(func(args ...any) any {
			cleanups.Add(1)
			return nil
		}),
	})
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, effect, Text } from "iuf";
import { onCleanup } from "app/native-dispose";

export function App() {
  const n = signal(0);
  effect(() => {
    n();
    return () => onCleanup();
  });
  return <Text>mounted</Text>;
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("mounted") {
		t.Fatalf("texts = %q", tt.Texts())
	}
	if cleanups.Load() != 0 {
		t.Fatalf("cleanups before close = %d, want 0", cleanups.Load())
	}
	tt.Close()
	if cleanups.Load() != 1 {
		t.Fatalf("cleanups after close = %d, want 1", cleanups.Load())
	}
}
