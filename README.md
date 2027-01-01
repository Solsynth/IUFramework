# Ideal Universal Framework (IUF)

Ideal Universal Framework is a framework that built based on the Golang that
helps you to create the universal app experience.

The word universal means consistent UI across platforms, consistent behaviors
across platforms. And consistent  experience (for both developers and users) across platforms.

The IUF can made this quickly is because it based on a pretty good start, shout
out to following open source projects. Without them, the IUF couldn't appear on this world.

- [MyGo](https://github.com/egoist/mygo) (MIT, the start of IUF render engine, 
  and we extend it to make it specalized to create animations)
- [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) (Apache-2.0, 
  the idea of support other languages binding of writing UIs, experimental)

## What it is

- **Go first.** Views are Go functions that run once and build a retained tree
  of elements; state is fine-grained signals; only what changed lays out and
  paints.
- **Own painting system.** A flat scene of ops in device pixels, drawn as
  instanced quads by analytic signed-distance shaders on Metal, Direct3D 11,
  Vulkan, OpenGL ES and WebGL 2, with an identical CPU rasterizer for headless
  rendering, captures and tests. Text uses each platform's own text stack
  (Core Text, DirectWrite, Pango, canvas), so it looks native.

### Compared to MyGO

- **Interpreted UI dialects** (opt-in, `dialect/`): `dialect` hosts UI
  programs written in interpreted languages over native UI, with state-
  preserving hot reload and code push (`Host.Push`); `dialect/tsx` writes
  native views in TSX with signals, components and Tailwind-like utility
  classes, compiled with esbuild's Go API and run on a pure-Go JS engine,
  with no Node at runtime. Apps that don't import a dialect pay nothing.
- **Animations are a first-class feature** (see below).
- **No webview in the UI toolkit.** `package ui` no longer has a web view
  element (`ui.WebView` / `TestWebView` are gone): IUF's screens are drawn by
  IUF. The core keeps web pages and webviews for the use cases that need them
  (`WindowOptions.URL` / `Page`, protocol handlers, and the low-level
  `Window.NewWebView` surface) — `ui.SurfaceView` still hosts platform surfaces
  such as plugin views, camera previews, maps and video players, which share
  that plumbing.

### Compared to Flutter

- **Lightweight** lightweight as hell

## TSX and the JSX runtime

Package `dialect/tsx` (under the `dialect` host for interpreted-language
UIs) compiles TSX at startup or ahead of time with esbuild's Go API and runs
it on a pure-Go JS engine, with no Node and no webview. Components run once:
props and style values that read a signal are bound as getters, so only the
nodes that read a signal update. Package `dialect/tsx/bundler` strips
TypeScript and lowers JSX to calls installed by `dialect/tsx/prelude.js`:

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
esbuild (`docs/tsx.md`, `examples/tsx-counter`). Under `iuf dev`, TSX
sources hot reload in place: the entry (`tsxEntry`, default `App.tsx`) is
recompiled and swapped into the running app through `dialect.Host`, keeping
signal state; `tsx.New` and `Host.Push` are the code-push path
(`docs/dialect.md`).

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
- **Shared elements**: `Transition.Match` (+ `Fly`) and `ui.Hero`, like SwiftUI's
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
dialect/             interpreted-language UI dialects over ui (code push, hot reload);
                     dialect/tsx: TSX compiler (bundler, compiler) and JSX runtime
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
`nowplaying`, `watch`, `screen`, `secrets`, `ffi`, `native` and `oauth` cover
networking, media integration, file watching, desktop capture, secret
storage, native library FFI, native modules and native system OAuth
(Authorization Code + PKCE through ASWebAuthenticationSession on macOS and iOS).
