//go:build !js

package bundler

import (
	"strings"
	"testing"
	"testing/fstest"
)

func lowerTSX(t *testing.T, src string) string {
	t.Helper()
	code, err := transform("App.tsx", src)
	if err != nil {
		t.Fatal(err)
	}
	out, err := lower("App.tsx", code)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLowerHostPropsAndChildren(t *testing.T) {
	out := lowerTSX(t, `
import { Box, Text } from "iuf";
declare const n: number, f: () => void;
export const a = <Box testID="a" style={{ padding: n, gap: 8 }} onClick={f}><Text>hi {n}</Text></Box>;
`)
	for _, want := range []string{
		`testID: () => ("a")`,
		`style: () => ({padding: () => (n), gap: 8})`,
		`onClick: f}`,
		`__jsx(import_iuf.Text, null, "hi ", () => (n))`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in\n%s", want, out)
		}
	}
}

func TestLowerIfEachFragment(t *testing.T) {
	out := lowerTSX(t, `
import { Box, Text } from "iuf";
declare const c: boolean, items: { id: number }[];
export const a = <Box>
  <If when={c} else={<Text>no</Text>}><Text>yes</Text></If>
  <Each of={items} key={(it) => it.id}>{(it) => <Text>{it.id}</Text>}</Each>
  <><Text>frag</Text></>
</Box>;
`)
	for _, want := range []string{
		`__if(() => (c), () => (__jsx(import_iuf.Text, null, "yes")), () => (__jsx(import_iuf.Text, null, "no")))`,
		`__each(() => (items), (it) =>`,
		`__jsx(import_iuf.Text, null, () => (it.id))`,
		`(it) => it.id)`,
		`__frag(__jsx(import_iuf.Text, null, "frag"))`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in\n%s", want, out)
		}
	}
}

func TestLowerRejectsSpreadProps(t *testing.T) {
	code, err := transform("App.tsx", `import { Box } from "iuf"; declare const p: object; export const a = <Box {...p} />;`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lower("App.tsx", code); err == nil || !strings.Contains(err.Error(), "spread props") {
		t.Fatalf("err = %v, want spread props error", err)
	}
}

func TestCompileBundlesRelativeModules(t *testing.T) {
	fsys := fstest.MapFS{
		"App.tsx": &fstest.MapFile{Data: []byte(`
import { Box, Text } from "iuf";
import { Greeting } from "./greeting";
export function App() { return <Box><Text>hello</Text><Greeting /></Box>; }
`)},
		"greeting.tsx": &fstest.MapFile{Data: []byte(`
import { Text } from "iuf";
export function Greeting() { return <Text>world</Text>; }
`)},
	}
	out, err := Compile(fsys, "App.tsx")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `require("iuf")`) || !strings.Contains(out, `__iuf_exports`) {
		t.Errorf("bundle missing runtime wiring:\n%s", out[:min(len(out), 400)])
	}
}
