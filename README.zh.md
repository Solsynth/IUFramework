# Island UI Framework（IUF）

[English](README.md) | 简体中文

`src.solsynth.dev/islandui/iuf` —— Solar Network 的 UI 框架：以 Go 为核心，
带有保留式、GPU 绘制的原生 UI 工具包（`ui`），面向动画和细粒度响应式更新。

IUF 把应用的逻辑、响应式图、布局和绘制都留在 Go 中，自己绘制原生 UI 而不是
使用 webview，并把 TSX 作为可选的编写层。它的灵感来自
[NSGo](https://github.com/nsgo-dev/nsgo)（Apache-2.0），一个用 Go 编写的跨平台
原生 UI 引擎；TSX 层遵循 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)。
代码库起始于 [MyGo](https://github.com/egoist/mygo)（MIT，提交 `cae431d`，
2026-12-31）的内置快照，经过更名和改造，成为我们自己的框架。

## IUF 是什么

- **Go 优先。** 视图是只运行一次的 Go 函数，构建一棵保留式（retained）元素树；
  状态是细粒度信号；只有发生变化的部分才会重新布局和绘制。
- **自己的绘制系统。** 设备像素上的扁平场景由解析式有向距离着色器以实例化四边形
  绘制，支持 Metal、Direct3D 11、Vulkan、OpenGL ES 和 WebGL 2，并有完全一致的
  CPU 光栅化器，用于无头渲染、截图和测试。文本使用各平台自己的文本栈
  （Core Text、DirectWrite、Pango、canvas），因此看起来和原生一致。
- **TSX 应用**（可选，`tsx/`）：用 TSX 编写原生视图，带信号、组件和类 Tailwind
  的工具类；用 esbuild 的 Go API 编译，在纯 Go 的 JS 引擎上运行，运行时不需要
  Node。不导入它们的应用不会为此付出代价。
- **动画是一等功能**（见下文）。
- **UI 工具包中没有 webview。** `package ui` 不再有 web 视图元素
  （`ui.WebView` / `TestWebView` 已移除）：IUF 的界面由 IUF 自己绘制。核心仍为
  需要它们的场景保留网页和 webview（`WindowOptions.URL` / `Page`、协议处理器
  以及底层的 `Window.NewWebView` 表面）——`ui.SurfaceView` 仍托管平台表面，
  例如插件视图、相机预览、地图和视频播放器，它们共用这套管道。

## TSX 与 JSX 运行时

`tsx` 包在启动时或提前用 esbuild 的 Go API 编译 TSX，并在纯 Go 的 JS 引擎上
运行，既不需要 Node，也不需要 webview。组件只运行一次：读取信号的 props 和
样式值会绑定为 getter，因此只有读取该信号的节点会更新。`tsx/bundler` 包去除
TypeScript 类型，把 JSX 降为 `tsx/prelude.js` 安装的调用：

- `__jsx(tag, props, ...children)` 用于宿主元素和组件；非事件的 props 和样式值
  会被包装成 thunk，以便绑定到信号，而事件（`on*`）保持为函数。
- `__if`、`__each` 和 `__frag` 用于 `<If>`、`<Each>` 和片段。
- `iuf` 模块导出 `signal`、`computed`、`effect`、`batch`，以及宿主元素
  `Box`、`Row`、`Column`、`Scroll`、`Text`、`Button`、`PrimaryButton`。
  `<Text>{count()}</Text>` 会降为 `__jsx(Text, null, () => count())`。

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

`class`/`className` 使用 `tw` 中的类 Tailwind 工具类；`style` 使用 IUF 的样式键，
并覆盖 class。Go 模块通过 `tsx.Register` 进入 TSX：

```go
tsx.Register("app/native", map[string]any{
	"greet": func(args ...any) any { return "Hello, " + args[0].(string) },
})
```

```tsx
import { greet } from "app/native";
```

`compiler.App(fsys, "App.tsx")` 在应用启动时编译内嵌的源码。
`go run ./cmd/iuf tsx -o app.bundle.js .` 提前编译，因此发布版本的二进制只嵌入
一个脚本，既不链接编译器，也不链接 esbuild（`docs/tsx.md`、
`examples/tsx-counter`）。

## 动画

一切都跑在窗口的帧时钟上，由脏标记驱动：空闲窗口不请求帧。

- **隐式过渡**：`ui.Animate(&ui.Transition{...})` 为发生变化的样式属性（颜色、
  不透明度、圆角、阴影、姿态、位置、尺寸、宽高、裁剪内边距）做动画，带有可打断、
  保持速度的**弹簧**（`ui.Smooth`、`ui.Snappy`、`ui.Bouncy`、
  `ui.SpringOptions`）和曲线。
- **缓动预设**（`ui/easings.go`）：Sine、Quad、Cubic、Quart、Quint、Expo、Circ
  和 Back 的 `EaseIn/Out/InOut`，以及 `Linear`、`Bounce` 和 `CubicBezier`。
- **进入与退出**：`s.Enter` / `s.Exit`、`s.Collapse`、`AfterExits`、
  `ExitDuration` / `ExitEase` / `ExitDelay`、`Element.ChildExit`。
- **布局动画**：`Transition.Position` 在行移动时平滑移动元素；
  `Size` / `Width` / `Height` 在内容重新布局的过程中调整尺寸；
  `ScaleContent` 保持文本行。
- **共享元素**：`Transition.Match`（+ `Fly`），类似 SwiftUI 的
  matchedGeometryEffect / Flutter 的 Hero；图标和图片的内容过渡；文本 `Morph`。
- **时间线与值**：`ui.NewTimeline` 在一条播放头上编排补间（标签、错峰、序列、
  反向、定位）；`ui.Animated` 提供可绑定的弹簧、曲线、关键帧和循环值；
  `ui.AnimatedColor`；`ui.LivePose` / `ui.LiveOpacity` 在绘制时绑定动效，不运行
  绑定。
- **手势**：`Element.Draggable`，带边界、回弹和吸附点（`Shown`、`OnSettle`）。
- **减少动态效果**（`Preferences.ReduceMotion`）、用于瞬间恢复状态的
  `DisableAnimations`，以及等待静止的 `Element.Transitioning()`。

参见 `docs/ui/transitions.md`、`docs/ui/motion.md`，并运行展示：

```sh
go run ./examples/animations
go test ./examples/animations
```

## 目录结构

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

除此之外，`audio` 负责声音、流式播放和混音，`i18n` 提供 ICU 目录以及有类型的
Go 和 TypeScript 函数，`network`、`nowplaying`、`watch`、`screen`、`secrets`、
`ffi` 和 `native` 分别覆盖网络、媒体集成、文件监视、桌面捕获、机密存储、原生库
FFI 和原生模块。

## 状态

- 模块路径 `src.solsynth.dev/islandui/iuf`；根包 `iuf`。
- 原生 UI 的 web 视图元素已移除；核心的 webview/页面 API 保留。
- 新增缓动预设；新增动画展示。
- 上游名称已重命名为 IUF：`iuf` CLI（`cmd/iuf`）、`iuf-plugin.json`、
  `iuf.json`/`iuf.config.ts`、`IUF_*` 环境变量、npm 包和文档。自动化 CLI 是
  `iuf automation` 子命令。
- 计划中：JavaScript 编写层（类似 React Native，不经过帧路径）、IUF 专属文档，
  以及 Solian 迁移路径。

## 来源

- [NSGo](https://github.com/nsgo-dev/nsgo)（Apache-2.0）是设计灵感来源：一个
  跨平台的原生 UI 引擎，应用逻辑、响应式图、布局和文本都在 Go 中运行，每个平台
  绘制自己的原生视图。它的模块（`core`、`base`、`ui`、`mobile`、`desktop`、
  `audio`、`camera`、`gamepad` 等）以及
  [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) 的 JSX 运行时塑造了 IUF 的
  响应式 UI 和 TSX 层。
- [MyGo](https://github.com/egoist/mygo)（MIT License）是 IUF 的起始代码库，
  以提交 `cae431d` 的快照内置于本仓库；它提供了桌面框架核心、窗口、网页、IPC、
  菜单、文档和插件基础。参见 `LICENSE`。
