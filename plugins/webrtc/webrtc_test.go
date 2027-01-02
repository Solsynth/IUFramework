package webrtc_test

import (
	"context"
	"image"
	"image/color"
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/plugins/webrtc"
)

func TestRGBAToI420AndVideoSink(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	for y := range 12 {
		for x := range 16 {
			img.SetRGBA(x, y, color.RGBA{R: 200, G: 100, B: 50, A: 255})
		}
	}

	frame, buf := webrtc.RGBAToI420(img, nil, 33*time.Millisecond)
	if err := frame.Validate(); err != nil {
		t.Fatalf("RGBAToI420 produced invalid frame: %v", err)
	}
	if len(buf) != 16*12+2*(8*6) {
		t.Fatalf("unexpected I420 byte length: got %d", len(buf))
	}

	sink := webrtc.NewVideoSink(nil)
	defer sink.Close()

	if err := sink.Push(frame); err != nil {
		t.Fatalf("VideoSink.Push failed: %v", err)
	}
	w, h := sink.Size()
	if w != 16 || h != 12 {
		t.Fatalf("expected sink size 16x12, got %dx%d", w, h)
	}
	presented, dropped := sink.Stats()
	if presented != 1 || dropped != 0 {
		t.Fatalf("expected 1 presented, 0 dropped; got %d, %d", presented, dropped)
	}
}

func TestVideoSinkDropsWhenBackpressured(t *testing.T) {
	var queued []func()
	sink := webrtc.NewVideoSinkWithDispatch(func(fn func()) {
		queued = append(queued, fn)
	})
	defer sink.Close()

	raw := make([]byte, 8*8+2*(4*4))
	f1, err := webrtc.NewI420Frame(8, 8, raw, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := sink.Push(f1); err != nil {
		t.Fatal(err)
	}
	if err := sink.Push(f1); err != nil {
		t.Fatal(err)
	}
	if len(queued) != 1 {
		t.Fatalf("expected 1 coalesced flush, got %d", len(queued))
	}
	queued[0]()
	presented, dropped := sink.Stats()
	if presented != 1 || dropped != 1 {
		t.Fatalf("expected 1 presented, 1 dropped; got %d, %d", presented, dropped)
	}
}

func TestPeerConnectionFakeOfferAnswerDataAndVideo(t *testing.T) {
	ctx := context.Background()
	fb := webrtc.NewFakeBackend()

	pcA, err := webrtc.NewPeerConnection(ctx, webrtc.PeerConfig{Backend: fb})
	if err != nil {
		t.Fatal(err)
	}
	defer pcA.Close()

	pcB, err := webrtc.NewPeerConnection(ctx, webrtc.PeerConfig{Backend: fb})
	if err != nil {
		t.Fatal(err)
	}
	defer pcB.Close()

	peers := fb.Peers()
	peers[0].Link(peers[1])

	var gotData string
	pcB.OnEvent(func(ev webrtc.PeerEvent) {
		if ev.Kind == webrtc.PeerEventDataMessage && ev.Data != nil {
			gotData = string(ev.Data.Data)
		}
	})

	offer, err := pcA.CreateOffer(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := pcA.SetLocalDescription(ctx, offer); err != nil {
		t.Fatal(err)
	}
	if err := pcB.SetRemoteDescription(ctx, offer); err != nil {
		t.Fatal(err)
	}
	answer, err := pcB.CreateAnswer(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := pcB.SetLocalDescription(ctx, answer); err != nil {
		t.Fatal(err)
	}
	if err := pcA.SetRemoteDescription(ctx, answer); err != nil {
		t.Fatal(err)
	}
	if pcA.State() != webrtc.ConnectionStateConnected {
		t.Fatalf("expected connected state, got %s", pcA.State())
	}

	if err := pcA.CreateDataChannel("chat", webrtc.DataChannelOptions{Ordered: true}); err != nil {
		t.Fatal(err)
	}
	if err := pcA.SendData("chat", []byte("hello solian"), true); err != nil {
		t.Fatal(err)
	}
	if gotData != "hello solian" {
		t.Fatalf("expected data message %q, got %q", "hello solian", gotData)
	}

	sink := webrtc.NewVideoSink(nil)
	defer sink.Close()
	sub, err := pcB.AttachVideoSink(ctx, "cam-1", sink)
	if err != nil {
		t.Fatal(err)
	}
	defer sub.Close()

	raw := make([]byte, 8*6+2*(4*3))
	frame, err := webrtc.NewI420Frame(8, 6, raw, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if err := pcA.PushVideo("cam-1", frame); err != nil {
		t.Fatal(err)
	}
	w, h := sink.Size()
	if w != 8 || h != 6 {
		t.Fatalf("expected remote video sink 8x6, got %dx%d", w, h)
	}
}

func TestDefaultAudioConfigAndForwarding(t *testing.T) {
	cfg := webrtc.DefaultAudioConfig()
	if cfg.SampleRate != 48000 || cfg.Channels != 1 {
		t.Fatalf("unexpected format: %+v", cfg)
	}
	if !cfg.EchoCancellation || !cfg.NoiseSuppression || !cfg.AutoGainControl || !cfg.HighPassFilter {
		t.Fatalf("expected AEC/NS/AGC/HPF enabled in default config: %+v", cfg)
	}
	if cfg.ProcessingMode != webrtc.AudioProcessingAuto {
		t.Fatalf("expected auto processing mode, got %q", cfg.ProcessingMode)
	}

	ctx := context.Background()
	fb := webrtc.NewFakeBackend()
	pc, err := webrtc.NewPeerConnection(ctx, webrtc.PeerConfig{Backend: fb})
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()

	want := cfg
	want.ProcessingMode = webrtc.AudioProcessingSoftware
	want.TypingNoiseDetection = true
	if err := pc.AddAudioTrack("mic-1", want); err != nil {
		t.Fatal(err)
	}
	got, ok := fb.Peers()[0].AudioTrackConfig("mic-1")
	if !ok || got != want {
		t.Fatalf("expected forwarded audio config %+v, got %+v (ok=%v)", want, got, ok)
	}
}
