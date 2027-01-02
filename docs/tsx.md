# TSX

Package `tsx` is the TSX dialect of package [dialect](dialect.md): it runs
IUF native UI apps written in TSX. Components are JavaScript functions that
run once and return elements; signals wrap IUF's reactive graph, so only
what reads them updates. The design follows
[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) (Apache-2.0), with the
runtime built on IUF's own `ui` package. Import it from
`src.solsynth.dev/islandui/iuf/dialect/tsx`; its compiler is
`dialect/tsx/compiler` and its bundler `dialect/tsx/bundler`.

```go
//go:embed *.tsx
var src embed.FS

func main() {
	view := compiler.App(src, "App.tsx")
	iuf.App.WhenReady(func() {
		iuf.NewWindow(iuf.WindowOptions{
			Title:   "TSX Counter",
			Width:   360,
			Height:  260,
			Content: ui.View(view),
		})
	})
	log.Fatal(iuf.App.Run())
}
```

```tsx
import { signal, Column, Text, Button } from "iuf";

export function App() {
  const count = signal(0);
  return (
    <Column style={{ width: "fill", height: "fill", alignItems: "center", gap: 12 }}>
      <Text>{count()}</Text>
      <Button onClick={() => count.set(count() + 1)}>+</Button>
    </Column>
  );
}
```

Elements take `class` (or `className`) with utility classes from package
`tw` (`docs/tw.md`), applied before `style`, so an inline style object wins.
A class expression that reads a signal changes with it.

`compiler.App(fsys, entry)` (`dialect/tsx/compiler`) compiles the embedded
sources as the app starts with esbuild's Go API (no Node) and asserts the
bundle.

## Ahead-of-time bundles

`go run ./cmd/iuf tsx -o app.bundle.js .` compiles a directory's TSX into
one script with no Node and no runtime compiler:

```go
//go:generate go run ../../cmd/iuf tsx -o app.bundle.js .
//go:embed app.bundle.js
var bundle string

//go:build !js
view := tsx.Run(bundle)
```

The release binary embeds `app.bundle.js` and links only package
`dialect/tsx`: neither `dialect/tsx/compiler`, `dialect/tsx/bundler` nor
esbuild is in its dependency graph. `iuf tsx --check -o app.bundle.js .`
compiles and fails when the checked-in bundle is stale; `cmd/iuf`'s tests
run it on `examples/tsx-counter`, which uses this layout. Without `-o`, the
bundle goes to standard output.

## Hot reload and code push

Under `iuf dev`, a TSX app's sources hot reload without rebuilding the Go
binary. `iuf dev` finds the app's TSX entry (`tsxEntry` in `iuf.config.ts`,
default `App.tsx`), compiles it on change with the same bundler into
`.iuf/dev/tsx/bundle.js`, and starts the app with `IUF_DIALECT_BUNDLE`
naming that file. `tsx.Run`, `tsx.RunEntry` and `compiler.App` read and
watch the file; when it changes, a new runtime mounts in the running window
through `dialect.Host`, keeping the current signal state.

- Signals are matched across the swap by the component call they were made
  in and their order there (like hooks); adding or removing a signal
  before another in the same component resets the ones after it. Signals
  at a module's top level keep their values by module creation order, and
  signals made in an `Each` row by row order.
- Only JSON-like values cross a reload: `nil`, booleans, strings, numbers,
  arrays and plain objects. Functions, Dates, Maps, Sets, Go objects and
  cyclic data reset to the new code's initial value.
- A compile error or a runtime error while mounting the new bundle keeps
  the previous program's state and shows the error; the next successful
  save recovers.
- Go code changes still rebuild and relaunch the app (with `iuf.KeepState`
  as before). On phones and web, TSX keeps the rebuild/relaunch path.

For code push outside `iuf dev`, hold a host and push verified bundles:

```go
host := tsx.New(bundle) // or tsx.NewEntry(bundle, entry, props)
iuf.NewWindow(iuf.WindowOptions{Content: ui.View(host.View())})

// After fetching and verifying a new bundle, from any goroutine:
host.Push(newBundle)
```

`Host.Push` keeps the same state handoff; `Host.WatchFile` is the file
watch `iuf dev` uses. See [dialects](dialect.md) for the host contract.

## Language

- **Signals**: `signal(v)` returns a function that reads the value, with
  `.set(v)` and `.update(fn)`. `computed(fn)` is a memo, `effect(fn)` runs
  and re-runs on what it reads (a function it returns is its cleanup),
  and `batch(fn)` applies writes together.
- **Components**: functions taking props and returning elements. A prop
  that changes is a getter, so read `props.x` inside JSX or an effect, not
  once at the top of the component.
- **Control flow**: `<If when={cond} else={...}>`, `<Each of={items}
  key={(item) => key}>{(item, index) => ...}</Each>`, and fragments
  `<>...</>`. `If` and `Each` are compiler built-ins: write them without
  importing them from `iuf` (they are not runtime exports).
- **Children**: JSX text and expressions (strings, numbers, arrays of
  elements) render as text or elements; `{items.map(...)}` works.
- **Events**: `onClick` and `onPress` call the function with no arguments.
- **Classes**: `class`/`className` use the Tailwind-like utilities of
  package `tw` (`docs/tw.md`), measured with IUF's own metrics and palette.
- **Go interop**: `tsx.Register("module", map[string]any{...})` publishes a
  module TSX imports; a `func(args ...any) any` export is callable from JS
  and receives/returns Go values converted from/to JavaScript.

## Host elements

`Box`, `Row`, `Column`, `Scroll`, `Text`, `Button` and `PrimaryButton`.
`Text` and `Button` children are text or expressions returning text.
Elements take `class`/`className`, `style`, `label`, `testID`, `disabled`,
`onClick` and `onPress` where they apply.

## Styles

A `style` object takes numbers, lengths (`"fill"`, `"auto"`, `"fit"`, `"%"`
strings) and color strings (`"#rgb"`, `"#rrggbb"`, `"#rrggbbaa"`,
`"transparent"`, `rgb()`, `rgba()`). Keys map to IUF style attributes:
`width`, `height`, `minWidth`, `minHeight`, `maxWidth`, `maxHeight`,
`padding` (and `X`/`Y`/`Top`/`Right`/`Bottom`/`Left`), `margin` (and its
sides), `gap`, `flexGrow`/`grow`, `flexShrink`/`shrink`, `alignItems`,
`justifyContent`, `alignSelf`, `alignContent`, `flexDirection`,
`backgroundColor`/`background`, `color`, `fontSize`, `fontWeight`,
`textAlign`, `lineHeight`, `borderRadius`/`radius`, `borderWidth`,
`borderColor` and `opacity`. A value that is an expression is bound
reactively; a plain value is a constant.

## Limitations

- Native targets only (`//go:build !js`); the web target is not supported yet.
- JSX props must be object literals: no spread props (`<Box {...p} />`).
- No Tailwind compiler: `class` exists, but a `tailwind.config` and
  arbitrary JIT classes are not part of `tw`.
- Plain data props, not JS objects with methods; Go interop is functions and
  JSON-like values for now.
- Signed packages and sandboxing are not implemented yet.
