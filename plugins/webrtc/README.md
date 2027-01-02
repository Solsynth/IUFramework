# `plugins/webrtc`

General-purpose WebRTC primitives, IUF UI video sinks, audio/screen capture bridges, and a cross-platform `PeerConnection` API for IUF apps.

Higher-level SFU plugins (such as `plugins/livekit`) build directly on the shared `VideoFrame`, `AudioFrame`, `VideoSink`, `AudioOutput`, `MicCapturer`, and `ScreenCapturer` types here.

## Platform backends

| Platform | Backend | Engine |
| :--- | :--- | :--- |
| **macOS & iOS** | `internal/rtccore/swift` | `LiveKitWebRTC` XCFramework |
| **Android** | `internal/rtccore/kotlin` | `io.getstream:stream-webrtc-android` |
| **Windows & Linux** | `internal/rtccore/rust` | `webrtc` (Rust `cdylib`) |
| **Web (WASM)** | `backend_js.go` | Browser `RTCPeerConnection` via `syscall/js` |
| **Tests** | `fake.go` | Deterministic in-memory `FakeBackend` |

## Rendering remote video in IUF

```go
sink := webrtc.NewVideoSink(win)
defer sink.Close()

sub, err := pc.AttachVideoSink(ctx, trackID, sink)
defer sub.Close()

// Inside your IUF view:
ui.Image(sink.ImageSource()).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(12))
```

`VideoSink` uploads `I420` and `NV12` planes directly via `ui.Bitmap.UpdateYUV`, letting IUF's GPU shaders perform YUV→RGB conversion with zero CPU color conversion.

## Generating & building native bindings

Run once after editing `internal/rtccore/rtccore.go`:

```sh
go run ./cmd/iuf native check ./plugins/webrtc/internal/rtccore
go run ./cmd/iuf native build --target host ./plugins/webrtc/internal/rtccore
go test ./plugins/webrtc/...
```
