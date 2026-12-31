# Island UI Framework (IUF)

English | [简体中文](README.zh.md)

`src.solsynth.dev/islandui/iuf` — the Solar Network's UI framework: a Go core
with a retained, GPU-drawn native UI toolkit (`ui`), built for animation and
fine-grained reactive updates.

IUF keeps an app's logic, reactive graph, layout and painting in Go, draws
native UI itself instead of using a webview, and offers TSX as an optional
authoring layer on top. It is inspired by
[NSGo](https://github.com/nsgo-dev/nsgo) (Apache-2.0), a cross-platform
native UI engine written in Go; the TSX layer follows
[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx). The codebase starts from a
vendored snapshot of [MyGo](https://github.com/egoist/mygo) (MIT, commit
`cae431d`, 2026-12-31), re-branded and reworked as our own.

## What it is

- **Go first.** Views are Go functions that run once and build a retained tree
  of elements; state is fine-grained signals; only what changed lays out and
  paints.
- **Own painting system.** A flat scene of ops in device pixels, drawn as
  instanced quads by analytic signed-distance shaders on Metal, Direct3D 11,
  Vulkan, OpenGL ES and WebGL 2, with an identical CPU rasterizer for headless
  rendering, captures and tests. Text uses each platform's own text stack
  (Core Text, DirectWrite, Pango, canvas), so it looks native.
- **TSX apps** (opt-in, `tsx/`): write native views in TSX with signals,
  components and Tailwind-like utility classes; compiled with esbuild's Go
  API and run on a pure-Go JS engine, with no Node at runtime. Apps that
  don't import them pay nothing.
- **Animations are a first-class feature** (see below).
- **No webview in the UI toolkit.** `package ui` no longer has a web view
  element (`ui.WebView` / `TestWebView` are gone): IUF's screens are drawn by
  IUF. The core keeps web pages and webviews for the use cases that need them
  (`WindowOptions.URL` / `Page`, protocol handlers, and the low-level
  `Window.NewWebView` surface) — `ui.SurfaceView` still hosts platform surfaces
  such as plugin views, camera previews, maps and video players, which share
  that plumbing.

## TSX and the JSX runtime

Package `tsx` compiles TSX at startup or ahead of time with esbuild's Go API
and runs it on a pure-Go JS engine, with no Node and no webview. Components
run once: props and style values that read a signal are bound as getters, so
only the nodes that read a signal update. Package `tsx/bundler` strips
TypeScript and lowers JSX to calls installed by `tsx/prelude.js`:

- `__jsx(tag, props, ...children)` for host elements and components; non-event
  props and style values are wrapped as thunks so they bind to signals, while
  events (`on*`) stay functions.
- `__if`, `__each` and `__frag` for `<If>`, `<Each>` and fragments.
- The `iuf` module exports `signal`, `computed`, `effect`, `batch` and the host
  elements `Box`, `Row`, `Column`, `Scroll`, `Text`, `Button`,
  `PrimaryButton`. `<Text>{count()}</Text>` lowers to
  `__jsx(Text, null, () => count())`.

```tsx
import { signal, Column, Text, Button } from "iuf";

export function App() {
  const count = signal(0);
  return (
    <Column class="w-full h-full items-center justify-center gap-4 p-4">
      <Text class="text-5xl font-bold">{count()}</Text>
      <Button onClick={() => count.set(count() + 1)}>+</Button>
    </Column>
  );
}
```

`class`/`className` takes the Tailwind-like utilities in `tw`; `style` takes
IUF's style keys and overrides classes. Go modules cross into TSX with
`tsx.Register`:

```go
tsx.Register("app/native", map[string]any{
	"greet": func(args ...any) any { return "Hello, " + args[0].(string) },
})
```

```tsx
import { greet } from "app/native";
```

`compiler.App(fsys, "App.tsx")` compiles the embedded sources as the app
starts. `go run ./cmd/iuf tsx -o app.bundle.js .` compiles ahead of time, so
the release binary embeds one script and links neither the compiler nor
esbuild (`docs/tsx.md`, `examples/tsx-counter`).

## Animations

Everything runs on the window's frame clock, dirty-driven: idle windows request
no frames.

- **Implicit transitions**: `ui.Animate(&ui.Transition{...})` animates changed
  style properties (colors, opacity, radius, shadow, pose, position, size,
  width, height, clip insets), with interruptible, velocity-preserving
  **springs** (`ui.Smooth`, `ui.Snappy`, `ui.Bouncy`, `ui.SpringOptions`)
  and curves.
- **Easing presets** (`ui/easings.go`): `EaseIn/Out/InOut` for Sine, Quad,
  Cubic, Quart, Quint, Expo, Circ and Back, alongside `Linear`, `Bounce` and
  `CubicBezier`.
- **Enter and exit**: `s.Enter` / `s.Exit`, `s.Collapse`, `AfterExits`,
  `ExitDuration` / `ExitEase` / `ExitDelay`, `Element.ChildExit`.
- **Layout animation**: `Transition.Position` glides elements when rows move;
  `Size` / `Width` / `Height` resize with content laid out on the way;
  `ScaleContent` keeps text lines.
- **Shared elements**: `Transition.Match` (+ `Fly`), like SwiftUI's
  matchedGeometryEffect / Flutter's Hero; content transitions for icons and
  images; text `Morph`.
- **Timelines & values**: `ui.NewTimeline` choreographs tweens on one playhead
  (labels, stagger, sequence, reverse, seek); `ui.Animated` gives bindable
  spring/curve/keyframe/loop values; `ui.AnimatedColor`; `ui.LivePose` /
  `ui.LiveOpacity` bind paint-time motion without running bindings.
- **Gestures**: `Element.Draggable` with bounds, spring-back and snap points
  (`Shown`, `OnSettle`).
- **Reduced motion** respected (`Preferences.ReduceMotion`), `DisableAnimations`
  for instant state restores, and `Element.Transitioning()` to wait for rest.

See `docs/ui/transitions.md`, `docs/ui/motion.md`, and run the showcase:

```sh
go run ./examples/animations
go test ./examples/animations
```

## Layout

```
.                    package iuf (the Go API: app, windows, pages, IPC, ...)
ui/                  native UI toolkit: elements, layout, paint, motion, widgets
style/               style attributes and theme tokens
tsx/                 TSX compiler (bundler, compiler) and JSX runtime (prelude.js)
tw/                  Tailwind-like utility classes measured with IUF's metrics
ui/{richtext,markdown,editor,chart,command,shader,video,mobile,netimage,syntax,...}   higher-level UI packages
examples/animations  the animation showcase (start here)
examples/tsx-counter TSX counter (precompiled bundle, tests)
internal/            renderers (gpu/{metal,d3d11,vulkan,gl}, raster), text, scene,
                     platform backends (darwin, linux, windows, mobile, web, fake), ...
plugins/             opt-in features: glass, camera, maps, videoplayer, push, sqlite,
                     terminal, lottie, loading, render, screencapture, automation, ...
docs/                IUF documentation, adapted from the upstream MyGo docs
```

Beyond these, `audio` handles sounds, streaming and mixing, `i18n` provides
ICU catalogs and typed Go and TypeScript functions, and `network`,
`nowplaying`, `watch`, `screen`, `secrets`, `ffi` and `native` cover
networking, media integration, file watching, desktop capture, secret
storage, native library FFI and native modules.

## Status

- Module path `src.solsynth.dev/islandui/iuf`; root package `iuf`.
- Native UI's web view element stripped; core webview/page APIs retained.
- Easing presets added; animation showcase added.
- Upstream names renamed to IUF: the `iuf` CLI (`cmd/iuf`), `iuf-plugin.json`,
  `iuf.json`/`iuf.config.ts`, `IUF_*` environment variables, the npm packages
  and the docs. The automation CLI is the `iuf automation` subcommand.
- Planned: JavaScript authoring layer (React Native-like, off the frame path),
  IUF-specific docs, and a Solian migration path.

## Sources

- [NSGo](https://github.com/nsgo-dev/nsgo) (Apache-2.0) is the design
  inspiration: a cross-platform native UI engine where app logic, the
  reactive graph, layout and text run in Go and each platform draws its own
  native views. Its modules (`core`, `base`, `ui`, `mobile`, `desktop`,
  `audio`, `camera`, `gamepad`, ...) and the JSX runtime of
  [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) shaped IUF's reactive UI
  and TSX layer.
- [MyGo](https://github.com/egoist/mygo) (MIT License) is the codebase IUF
  starts from, vendored at commit `cae431d`; it provides the desktop
  framework core, windows, web pages, IPC, menus, docs and plugin base. See
  `LICENSE`.
