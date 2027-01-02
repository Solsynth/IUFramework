# `plugins/webrtc/callkit`

iOS **PushKit** VoIP push + **CallKit** integration for `plugins/webrtc` and `plugins/livekit`.

Kept as an opt-in subpackage so apps that do not need VoIP calling do not pull in `PushKit`, `CallKit`, or the `voip` background mode entitlement.

## Features
- Registers `PKPushRegistry` immediately on app launch so cold-start VoIP pushes report synchronously to `CXProvider` (as required by iOS 13+).
- Persists provider config in `UserDefaults` and reads `Info.plist` fallbacks (`IUFCallKitLocalizedName`, `IUFCallKitRingtoneSound`, `IUFCallKitIconName`, `IUFCallKitSupportsVideo`, `IUFCallKitIncludesCallsInRecents`, `IUFCallKitMaximumCallGroups`, `IUFCallKitMaximumCallsPerCallGroup`) before Go initializes.
- Full incoming & outgoing lifecycle: `ReportIncoming`, `StartOutgoing`, `ReportOutgoingConnecting`, `ReportOutgoingConnected`, `End`, `EndAll`, `SetMuted`, `SetHeld`.
- Distinguishes `OnDeclined` (unanswered incoming call dismissed) from `OnEnded`.
- Queues accepted calls in `UserDefaults` across cold starts (`ConsumePendingAccepted`).
- Coordinates `AVAudioSession` activation (`OnAudioSessionActive`) without forcing `.defaultToSpeaker` on voice-only calls.

## Quick start

```go
callkit.Configure(ctx, callkit.Config{
	LocalizedName:          "My App",
	RingtoneSound:          "Ringtone.wav",
	SupportsVideo:          true,
	IncludesCallsInRecents: true,
})
callkit.OnVoIPToken(uploadVoIPToken)
callkit.OnAccepted(func(c callkit.Call) {
	// Join LiveKit room c.RoomID (enable camera if c.HasVideo).
})
callkit.OnDeclined(func(c callkit.Call) { /* notify server / cleanup */ })
callkit.OnEnded(func(c callkit.Call) { /* leave active call */ })
callkit.OnMuted(func(c callkit.Call, muted bool) { /* sync mic state */ })
_ = callkit.Start(ctx)
```
