package livekit_test

import (
	"context"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/plugins/livekit"
	"src.solsynth.dev/islandui/iuf/plugins/webrtc"
)

func TestRoomConnectMediaDataAndVideoSink(t *testing.T) {
	ctx := context.Background()
	fb := livekit.NewFakeBackend()

	room, err := livekit.Connect(ctx, "wss://lk.solian.app", "test-jwt", livekit.RoomOptions{
		AdaptiveStream: true,
		Dynacast:       true,
		Backend:        fb,
	})
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer room.Disconnect()

	if room.State() != livekit.StateConnected {
		t.Fatalf("expected connected state, got %s", room.State())
	}

	fake := fb.Rooms()[0]

	if err := room.SetMicrophoneEnabled(ctx, true); err != nil {
		t.Fatal(err)
	}
	if err := room.SetCameraEnabled(ctx, true); err != nil {
		t.Fatal(err)
	}
	if err := room.SetScreenShareEnabled(ctx, true); err != nil {
		t.Fatal(err)
	}
	if !fake.MicEnabled() || !fake.CamEnabled() || !fake.ScreenEnabled() {
		t.Fatalf("expected mic, cam, and screen share to be enabled")
	}

	var receivedTopic string
	var receivedBody string
	room.OnEvent(func(ev livekit.Event) {
		if ev.Kind == livekit.EventDataReceived && ev.Data != nil {
			receivedTopic = ev.Data.Topic
			receivedBody = string(ev.Data.Payload)
		}
	})

	fake.Emit(livekit.Event{
		Kind: livekit.EventParticipantConnected,
		Participant: &livekit.Participant{
			SID:      "PA_alice",
			Identity: "alice",
			Name:     "Alice",
		},
	})
	if got := len(room.RemoteParticipants()); got != 1 {
		t.Fatalf("expected 1 remote participant, got %d", got)
	}

	fake.Emit(livekit.Event{
		Kind: livekit.EventTrackSubscribed,
		Track: &livekit.TrackPublication{
			SID:                 "TR_cam_alice",
			Name:                "camera",
			ParticipantIdentity: "alice",
			Kind:                webrtc.TrackKindVideo,
			Source:              webrtc.TrackSourceCamera,
			Subscribed:          true,
		},
	})
	if got := len(room.Tracks()); got != 1 {
		t.Fatalf("expected 1 subscribed track, got %d", got)
	}

	if err := room.PublishData(ctx, []byte("ping"), livekit.DataPublishOptions{
		Reliable: true,
		Topic:    "chat",
	}); err != nil {
		t.Fatal(err)
	}
	if pubs := fake.PublishedData(); len(pubs) != 1 || pubs[0].Topic != "chat" || string(pubs[0].Payload) != "ping" {
		t.Fatalf("unexpected published data: %+v", pubs)
	}

	fake.Emit(livekit.Event{
		Kind: livekit.EventDataReceived,
		Data: &livekit.DataPacket{
			ParticipantIdentity: "alice",
			Topic:               "chat",
			Payload:             []byte("pong"),
			Reliable:            true,
		},
	})
	if receivedTopic != "chat" || receivedBody != "pong" {
		t.Fatalf("expected chat/pong, got %s/%s", receivedTopic, receivedBody)
	}

	sink := webrtc.NewVideoSink(nil)
	defer sink.Close()
	sub, err := room.AttachVideo(ctx, "TR_cam_alice", sink)
	if err != nil {
		t.Fatal(err)
	}
	defer sub.Close()

	raw := make([]byte, 16*12+2*(8*6))
	frame, err := webrtc.NewI420Frame(16, 12, raw, 16*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	fake.EmitVideoFrame("TR_cam_alice", frame)

	w, h := sink.Size()
	if w != 16 || h != 12 {
		t.Fatalf("expected sink size 16x12, got %dx%d", w, h)
	}
}

func TestSetMicrophoneAudioConfigDefaultsAndOverride(t *testing.T) {
	ctx := context.Background()
	fb := livekit.NewFakeBackend()

	room, err := livekit.Connect(ctx, "wss://lk.solian.app", "test-jwt", livekit.RoomOptions{Backend: fb})
	if err != nil {
		t.Fatal(err)
	}
	defer room.Disconnect()

	fake := fb.Rooms()[0]
	if err := room.SetMicrophoneEnabled(ctx, true); err != nil {
		t.Fatal(err)
	}
	if got, want := fake.MicConfig(), webrtc.DefaultAudioConfig(); got != want {
		t.Fatalf("expected default mic config %+v, got %+v", want, got)
	}

	custom := webrtc.DefaultAudioConfig()
	custom.ProcessingMode = webrtc.AudioProcessingSoftware
	custom.TypingNoiseDetection = true
	if err := room.SetMicrophoneEnabled(ctx, true, custom); err != nil {
		t.Fatal(err)
	}
	if got := fake.MicConfig(); got != custom {
		t.Fatalf("expected custom mic config %+v, got %+v", custom, got)
	}
}
