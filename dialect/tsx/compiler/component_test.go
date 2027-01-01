//go:build !js

package compiler_test

import (
	"testing"
	"testing/fstest"

	_ "src.solsynth.dev/islandui/iuf/blueprints/iui/tsx"
	"src.solsynth.dev/islandui/iuf/dialect/tsx"
	"src.solsynth.dev/islandui/iuf/dialect/tsx/bundler"
	"src.solsynth.dev/islandui/iuf/dialect/tsx/compiler"
	"src.solsynth.dev/islandui/iuf/ui"
)

func compile(t *testing.T, src string) string {
	t.Helper()
	bundle, err := bundler.Compile(fstest.MapFS{
		"App.tsx": &fstest.MapFile{Data: []byte(src)},
	}, "App.tsx")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	return bundle
}

func TestGoComponentPropsStyleAndEvents(t *testing.T) {
	tsx.Register("test/component", map[string]any{
		"Badge": tsx.Component(func(p *tsx.Props) ui.Element {
			el := ui.Text(p.String("label")).Label(p.String("label")).Style(p.Style()...)
			if click := p.Func("onClick"); click != nil {
				el = el.OnClick(click)
			}
			return el
		}),
		"Panel": tsx.Component(func(p *tsx.Props) ui.Element {
			box := ui.Column().Style(p.Style()...)
			box.Children(p.Children())
			return box
		}),
	})
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Text } from "iuf";
import { Badge, Panel } from "test/component";

export function App() {
  const n = signal(0);
  return (
    <Box style={{ gap: 8 }}>
      <Badge label={"count: " + n()} onClick={() => n.set(n() + 1)} />
      <Panel>
        <Text>inside panel</Text>
      </Panel>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("count: 0") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if !tt.HasExactText("inside panel") {
		t.Fatalf("component children missing: %q", tt.Texts())
	}
	if err := tt.Click("count: 0"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("count: 1") {
		t.Fatalf("after click texts = %q", tt.Texts())
	}
}

func TestRunEntryPropsAndGoSignals(t *testing.T) {
	tsx.Register("test/entry", nil)
	bundle := compile(t, `
import { Text, Button, Column } from "iuf";

export function Counter(props: { count: () => number; onClick: () => void }) {
  return (
    <Column>
      <Text>{"count=" + props.count()}</Text>
      <Button onClick={props.onClick}>Add</Button>
    </Column>
  );
}
`)
	s := ui.NewSignal(0)
	view := tsx.RunEntry(bundle, "Counter", map[string]any{
		"count":   tsx.GoFunc(func(args ...any) any { return s.Get() }),
		"onClick": tsx.GoFunc(func(args ...any) any { s.Set(s.Peek() + 1); return nil }),
	})
	tt := ui.NewTester(view, 320, 240)
	if !tt.HasExactText("count=0") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("Add"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("count=1") {
		t.Fatalf("after Add texts = %q", tt.Texts())
	}
}

func TestIUIBlueprintModule(t *testing.T) {
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Text } from "iuf";
import { Button, EmptyState, Icon, ScrollView } from "iui";

export function App() {
  const n = signal(0);
  return (
    <ScrollView extent={24} color="base100" style={{ background: "base100" }}>
      <Box style={{ padding: 12, gapX: 8, background: "cardBg", borderRadius: 20 }}>
        <Icon name="sun" size={20} />
        <Button label={"pressed " + n()} variant="primary" size="small" onClick={() => n.set(n() + 1)} />
        <EmptyState icon="sun" title="Nothing here" body="No posts yet." />
        <Text>{"n=" + n()}</Text>
      </Box>
    </ScrollView>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 480, 480)
	if !tt.HasExactText("pressed 0") || !tt.HasExactText("Nothing here") || !tt.HasExactText("No posts yet.") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("pressed 0"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("pressed 1") || !tt.HasExactText("n=1") {
		t.Fatalf("after click texts = %q", tt.Texts())
	}
}

func TestCompilerAppStillMounts(t *testing.T) {
	view := compiler.App(fstest.MapFS{
		"App.tsx": &fstest.MapFile{Data: []byte(`
import { Text } from "iuf";
export function App() { return <Text>entry</Text>; }
`)},
	}, "App.tsx")
	tt := ui.NewTester(view, 200, 100)
	if !tt.HasExactText("entry") {
		t.Fatalf("texts = %q", tt.Texts())
	}
}
