# @iuf-plugins/audiocapture

High-performance, zero-cgo native audio recording and system audio capture for
IUF applications (desktop, browser, and mobile).

## Go (Native UI & Backend)

No `iuf.Use` is needed when calling from Go:

```go
import "src.solsynth.dev/islandui/iuf/plugins/audiocapture"

// 1-liner: record speech directly to WAV (16 kHz mono, Whisper-ready)
res, err := audiocapture.RecordToWAV(ctx, "voice.wav", audiocapture.Options{
    Format:   audiocapture.PresetSpeech,
    HighPass: true,
})

// 1-liner: record directly into *audio.Sound and play back
sound, err := audiocapture.RecordToSound(ctx, audiocapture.Options{
    Format: audiocapture.PresetStudio,
})
sound.Play()
```

## WebView (`@iuf-plugins/audiocapture`)

Register the Go plugin before `App.Run`:

```go
iuf.Use(audiocapture.Plugin)
```

Then import from TypeScript:

```ts
import { listDevices, startCapture, recordToFile, PRESETS } from "@iuf-plugins/audiocapture";

const devices = await listDevices();
const session = await startCapture({ ...PRESETS.speech, highPass: true });
session.onLevel((lvl) => console.log(lvl.rmsDB));
for await (const chunk of session) {
  // chunk.pcm16 is Int16Array; chunk.float32() returns Float32Array
}
```

See [docs/plugins/audiocapture.md](../../docs/plugins/audiocapture.md) for the full guide.
