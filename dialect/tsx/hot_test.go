//go:build !js

package tsx_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"src.solsynth.dev/islandui/iuf/dialect"
	"src.solsynth.dev/islandui/iuf/dialect/tsx"
	"src.solsynth.dev/islandui/iuf/dialect/tsx/bundler"
	"src.solsynth.dev/islandui/iuf/dialect/tsx/compiler"
	"src.solsynth.dev/islandui/iuf/internal/wait"
	"src.solsynth.dev/islandui/iuf/ui"
)

func bundleOf(t *testing.T, src string) string {
	t.Helper()
	fsys := fstest.MapFS{"App.tsx": {Data: []byte(src)}}
	bundle, err := bundler.Compile(fsys, "App.tsx")
	if err != nil {
		t.Fatal(err)
	}
	return bundle
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func pumpUntil(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	wait.Until(t, what, func() bool {
		tt.Frame()
		return cond()
	})
}

func hasExact(tt *ui.Tester, text string) bool { return tt.HasExactText(text) }

const counterApp = `
import { signal, Column, Text, Button } from "iuf";

function Counter() {
  const n = signal(0);
  return (
    <Column>
      <Text>{"n=" + n()}</Text>
      <Button onClick={() => n.set(n() + 1)}>+</Button>
    </Column>
  );
}

export function App() {
  return (
    <Column>
      <Text>first</Text>
      <Counter />
    </Column>
  );
}
`

const counterAppEdited = `
import { signal, Column, Text, Button } from "iuf";

function Counter() {
  const n = signal(0);
  return (
    <Column>
      <Text>{"n=" + n()}</Text>
      <Button onClick={() => n.set(n() + 1)}>+</Button>
    </Column>
  );
}

export function App() {
  return (
    <Column>
      <Text>second</Text>
      <Counter />
    </Column>
  );
}
`

func TestHotReloadPreservesComponentState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bundle.js")
	writeFile(t, path, bundleOf(t, counterApp))
	t.Setenv(dialect.DevBundleEnv, path)
	tt := ui.NewTester(tsx.Run(bundleOf(t, counterApp)), 320, 240)
	t.Cleanup(tt.Close)
	if !hasExact(tt, "first") || !hasExact(tt, "n=0") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if !hasExact(tt, "n=1") {
		t.Fatalf("after click = %q", tt.Texts())
	}

	writeFile(t, path, bundleOf(t, counterAppEdited))
	pumpUntil(t, tt, "the edited app to mount", func() bool {
		return hasExact(tt, "second") && hasExact(tt, "n=1")
	})
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if !hasExact(tt, "n=2") {
		t.Fatalf("after click on reloaded app = %q", tt.Texts())
	}
}

const moduleAndEachApp = `
import { signal, Column, Row, Text, Button } from "iuf";

const counter = signal(5);

export function App() {
  return (
    <Column>
      <Text>{"mod=" + counter()}</Text>
      <Button onClick={() => counter.set(counter() + 1)}>m</Button>
      <Each of={[1, 2]} key={(i: number) => i}>
        {(i: number) => {
          const n = signal(0);
          return (
            <Row>
              <Text>{"r" + i + "=" + n()}</Text>
              <Button onClick={() => n.set(n() + 1)}>{"b" + i}</Button>
            </Row>
          );
        }}
      </Each>
    </Column>
  );
}
`

const moduleAndEachAppEdited = `
import { signal, Column, Row, Text, Button } from "iuf";

const counter = signal(5);

export function App() {
  return (
    <Column>
      <Text>{"mod=" + counter()}</Text>
      <Text>edited</Text>
      <Button onClick={() => counter.set(counter() + 1)}>m</Button>
      <Each of={[1, 2]} key={(i: number) => i}>
        {(i: number) => {
          const n = signal(0);
          return (
            <Row>
              <Text>{"r" + i + "=" + n()}</Text>
              <Button onClick={() => n.set(n() + 1)}>{"b" + i}</Button>
            </Row>
          );
        }}
      </Each>
    </Column>
  );
}
`

func TestHotReloadPreservesModuleAndEachState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bundle.js")
	writeFile(t, path, bundleOf(t, moduleAndEachApp))
	t.Setenv(dialect.DevBundleEnv, path)
	tt := ui.NewTester(tsx.Run(bundleOf(t, moduleAndEachApp)), 320, 240)
	t.Cleanup(tt.Close)
	if !hasExact(tt, "mod=5") || !hasExact(tt, "r1=0") || !hasExact(tt, "r2=0") {
		t.Fatalf("initial texts = %q", tt.Texts())
	}
	if err := tt.Click("m"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("b1"); err != nil {
		t.Fatal(err)
	}
	if !hasExact(tt, "mod=6") || !hasExact(tt, "r1=1") || !hasExact(tt, "r2=0") {
		t.Fatalf("after clicks = %q", tt.Texts())
	}

	writeFile(t, path, bundleOf(t, moduleAndEachAppEdited))
	pumpUntil(t, tt, "the edited module app to mount", func() bool {
		return hasExact(tt, "edited") && hasExact(tt, "mod=6") && hasExact(tt, "r1=1") && hasExact(tt, "r2=0")
	})
	if err := tt.Click("b2"); err != nil {
		t.Fatal(err)
	}
	if !hasExact(tt, "r2=1") {
		t.Fatalf("after click on reloaded row = %q", tt.Texts())
	}
}

func TestHotReloadErrorKeepsStateAndRecovers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bundle.js")
	writeFile(t, path, bundleOf(t, counterApp))
	t.Setenv(dialect.DevBundleEnv, path)
	tt := ui.NewTester(tsx.Run(bundleOf(t, counterApp)), 320, 240)
	t.Cleanup(tt.Close)
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if !hasExact(tt, "n=1") {
		t.Fatalf("after click = %q", tt.Texts())
	}

	writeFile(t, path, "export function App() {")
	pumpUntil(t, tt, "the compile error to show", func() bool {
		return strings.Contains(strings.Join(tt.Texts(), "\n"), "compile bundle.js")
	})

	writeFile(t, path, bundleOf(t, counterAppEdited))
	pumpUntil(t, tt, "the fixed app to mount", func() bool {
		return hasExact(tt, "second") && hasExact(tt, "n=1")
	})
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if !hasExact(tt, "n=2") {
		t.Fatalf("after click on recovered app = %q", tt.Texts())
	}
}

func TestCompilerAppDevBrokenEmbeddedSource(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bundle.js")
	t.Setenv(dialect.DevBundleEnv, path)
	broken := fstest.MapFS{"App.tsx": {Data: []byte("export function App() {")}}
	tt := ui.NewTester(compiler.App(broken, "App.tsx"), 320, 240)
	t.Cleanup(tt.Close)
	pumpUntil(t, tt, "the missing bundle error to show", func() bool {
		return len(tt.Texts()) > 0
	})

	writeFile(t, path, bundleOf(t, counterAppEdited))
	pumpUntil(t, tt, "the live bundle to mount", func() bool {
		return hasExact(tt, "second") && hasExact(tt, "n=0")
	})
}
