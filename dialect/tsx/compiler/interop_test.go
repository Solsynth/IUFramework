//go:build !js

package compiler_test

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/dialect/tsx"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestGoInterop(t *testing.T) {
	calls := 0
	tsx.Register("app/native-interop", map[string]any{
		"greet": func(args ...any) any {
			calls++
			name, _ := args[0].(string)
			return "hi " + name
		},
	})
	view := app(t, map[string]string{
		"App.tsx": `
import { signal, Box, Text, Button } from "iuf";
import { greet } from "app/native-interop";

export function App() {
  const msg = signal("");
  return (
    <Box>
      <Text>{msg()}</Text>
      <Button onClick={() => msg.set(greet("IUF"))}>Call</Button>
    </Box>
  );
}
`,
	}, "App.tsx")
	tt := ui.NewTester(view, 320, 240)
	if err := tt.Click("Call"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || !tt.HasExactText("hi IUF") {
		t.Fatalf("calls = %d, texts = %q", calls, tt.Texts())
	}
}
