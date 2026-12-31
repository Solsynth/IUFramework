# Island UI Framework (IUF)

`src.solsynth.dev/islandui/iuf` — the Solar Network's UI framework: a Go core
with a retained, GPU-drawn native UI toolkit (`ui`), built for animation and
fine-grained reactive updates.

IUF starts from a vendored snapshot of [MyGo](https://github.com/egoist/mygo)
(MIT, commit `cae431d`, 2026-12-31), re-branded and reworked as our own.

## What it is

- **Go first.** Views are Go functions that run once and build a retained tree
  of elements; state is fine-grained signals; only what changed lays out and
  paints.
- **Own painting system.** A flat scene of ops in device pixels, drawn as
  instanced quads by analytic signed-distance shaders on Metal, Direct3D 11,
  Vulkan, OpenGL ES and WebGL 2, with an identical CPU rasterizer for headless
  rendering, captures and tests. Text uses each platform's own text stack
  (Core Text, DirectWrite, Pango, canvas), so it looks native.
- **TSX apps** (opt-in, `tsx/`): write native views in TSX with signals and
  components, compiled with esbuild's Go API and run on a pure-Go JS engine
  (`docs/tsx.md`, `examples/tsx-counter`), with Tailwind-like utility
  classes measured by IUF's own metrics (`tw/`, `docs/tw.md`). Apps that
  don't import them pay nothing.
- **Animations are a first-class feature** (see below).
- **No webview in the UI toolkit.** `package ui` no longer has a web view
  element (`ui.WebView` / `TestWebView` are gone): IUF's screens are drawn by
  IUF. The core keeps web pages and webviews for the use cases that need them
  (`WindowOptions.URL` / `Page`, protocol handlers, and the low-level
  `Window.NewWebView` surface) — `ui.SurfaceView` still hosts platform surfaces
  such as plugin views, camera previews, maps and video players, which share
  that plumbing.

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
ui/{richtext,markdown,editor,chart,command,shader,video,router,...}   higher-level UI packages
examples/animations  the animation showcase (start here)
internal/            renderers (gpu/{metal,d3d11,vulkan,gl}, raster), text, scene,
                     platform backends (darwin, linux, windows, mobile, web, fake), ...
plugins/             plugins (glass, camera, maps, videoplayer, push, sqlite, ...)
docs/                IUF documentation, adapted from the upstream MyGo docs
```

## Status

- Module path `src.solsynth.dev/islandui/iuf`; root package `iuf`.
- Native UI's web view element stripped; core webview/page APIs retained.
- Easing presets added; animation showcase added.
- Upstream names renamed to IUF: the `iuf` CLI (`cmd/iuf`), `iuf-plugin.json`,
  `iuf.json`/`iuf.config.ts`, `IUF_*` environment variables, the npm packages
  and the docs. The automation CLI is the `iuf automation` subcommand.
- Planned: JavaScript authoring layer (React Native-like, off the frame path),
  IUF-specific docs, and a Solian migration path.

## Upstream

Vendored from MyGo (`github.com/egoist/mygo`), MIT License, see `LICENSE`.
