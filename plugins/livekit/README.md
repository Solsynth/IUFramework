# `plugins/livekit`

LiveKit WebRTC room client plugin for IUF, built on top of `plugins/webrtc`.

Supports **voice, video, screen sharing, and data channels** across every IUF target with zero `cgo` on desktops and browsers:

| Platform | Implementation | LiveKit SDK | Host Media Bridge |
| :--- | :--- | :--- | :--- |
| **macOS & iOS** | `internal/lkcore/swift` | `livekit/client-sdk-swift` | Built-in (AVAudioSession, Camera, ScreenCaptureKit/ReplayKit) |
| **Android** | `internal/lkcore/kotlin` | `io.livekit:livekit-android` | Built-in (AudioManager, Camera2, MediaProjection) |
| **Windows & Linux** | `internal/lkcore/rust` | `livekit` (`rust-sdks`) | Automatic via `plugins/audiocapture`, `audio`, and `plugins/screencapture` |
| **Web (WASM)** | `backend_js.go` | `livekit-client` (`globalThis.LivekitClient`) | Browser WebRTC |

## Quick start

```go
room, err := livekit.Connect(ctx, "wss://lk.example.com", token, livekit.RoomOptions{
	AdaptiveStream: true,
	Dynacast:       true,
})
if err != nil {
	return err
}
defer room.Disconnect()

_ = room.SetMicrophoneEnabled(ctx, true)
_ = room.SetCameraEnabled(ctx, true)
_ = room.SetScreenShareEnabled(ctx, true)

// Attach any remote video track to an IUF VideoSink (GPU YUV upload):
sink := webrtc.NewVideoSink(win)
defer sink.Close()

room.OnEvent(func(ev livekit.Event) {
	if ev.Kind == livekit.EventTrackSubscribed && ev.Track.Kind == webrtc.TrackKindVideo {
		_, _ = room.AttachVideo(ctx, ev.Track.SID, sink)
	}
})

// In your IUF view:
ui.Image(sink.ImageSource()).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(12))
```

## Generating & building native bindings

Run once after editing `internal/lkcore/lkcore.go`:

```sh
go run ./cmd/iuf native check ./plugins/livekit/internal/lkcore
go run ./cmd/iuf native build --target host ./plugins/livekit/internal/lkcore
go test ./plugins/livekit/...
```
