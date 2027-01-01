//go:build js && wasm

package livekit

import (
	"context"
	"errors"
	"io"
	"sync"
	"syscall/js"

	"src.solsynth.dev/islandui/iuf/plugins/webrtc"
)

func defaultBackend() Backend { return jsBackend{} }

type jsBackend struct{}

// Connect bridges to the browser livekit-client SDK exposed on
// globalThis.LivekitClient (e.g. via <script src="...livekit-client.umd.min.js">
// or bundled as window.LivekitClient = LiveKit).
func (jsBackend) Connect(ctx context.Context, url, token string, opts RoomOptions, onEvent func(Event)) (RoomHandle, error) {
	sdk := js.Global().Get("LivekitClient")
	if sdk.IsUndefined() || sdk.IsNull() {
		return nil, errors.New("livekit: globalThis.LivekitClient is not loaded")
	}
	roomCtor := sdk.Get("Room")
	if roomCtor.IsUndefined() || roomCtor.IsNull() {
		return nil, ErrUnsupported
	}

	roomOpts := js.Global().Get("Object").New()
	roomOpts.Set("adaptiveStream", opts.AdaptiveStream)
	roomOpts.Set("dynacast", opts.Dynacast)

	room := roomCtor.New(roomOpts)
	h := &jsRoomHandle{
		room:    room,
		onEvent: onEvent,
	}
	h.bindEvents()

	connectOpts := js.Global().Get("Object").New()
	connectOpts.Set("autoSubscribe", !opts.AutoSubscribeDisabled)
	if _, err := awaitPromise(ctx, room.Call("connect", url, token, connectOpts)); err != nil {
		h.releaseFuncs()
		return nil, err
	}
	return h, nil
}

type jsRoomHandle struct {
	room    js.Value
	onEvent func(Event)
	mu      sync.Mutex
	funcs   []js.Func
	closed  bool
}

func (h *jsRoomHandle) on(eventName string, fn func(args []js.Value)) {
	cb := js.FuncOf(func(this js.Value, args []js.Value) any {
		fn(args)
		return nil
	})
	h.room.Call("on", eventName, cb)
	h.funcs = append(h.funcs, cb)
}

func (h *jsRoomHandle) bindEvents() {
	h.on("connected", func(_ []js.Value) {
		h.onEvent(Event{Kind: EventConnected, State: StateConnected})
	})
	h.on("reconnecting", func(_ []js.Value) {
		h.onEvent(Event{Kind: EventReconnecting, State: StateReconnecting})
	})
	h.on("reconnected", func(_ []js.Value) {
		h.onEvent(Event{Kind: EventReconnected, State: StateConnected})
	})
	h.on("disconnected", func(args []js.Value) {
		var reason string
		if len(args) > 0 && !args[0].IsUndefined() {
			reason = args[0].String()
		}
		h.onEvent(Event{Kind: EventDisconnected, State: StateDisconnected, Reason: reason})
	})
	h.on("participantConnected", func(args []js.Value) {
		if len(args) == 0 {
			return
		}
		p := jsParticipant(args[0], false)
		h.onEvent(Event{Kind: EventParticipantConnected, Participant: &p})
	})
	h.on("participantDisconnected", func(args []js.Value) {
		if len(args) == 0 {
			return
		}
		p := jsParticipant(args[0], false)
		h.onEvent(Event{Kind: EventParticipantDisconnected, Participant: &p})
	})
	h.on("trackSubscribed", func(args []js.Value) {
		if len(args) < 3 {
			return
		}
		pub := jsTrackPub(args[1], args[2], true)
		h.onEvent(Event{Kind: EventTrackSubscribed, Track: &pub})
	})
	h.on("trackUnsubscribed", func(args []js.Value) {
		if len(args) < 3 {
			return
		}
		pub := jsTrackPub(args[1], args[2], false)
		h.onEvent(Event{Kind: EventTrackUnsubscribed, Track: &pub})
	})
	h.on("trackMuted", func(args []js.Value) {
		if len(args) == 0 {
			return
		}
		pub := jsTrackPub(args[0], js.Undefined(), true)
		pub.ParticipantIdentity = jsPublicationParticipantIdentity(args[0])
		pub.Muted = true
		h.onEvent(Event{Kind: EventTrackMuted, Track: &pub})
	})
	h.on("trackUnmuted", func(args []js.Value) {
		if len(args) == 0 {
			return
		}
		pub := jsTrackPub(args[0], js.Undefined(), true)
		pub.ParticipantIdentity = jsPublicationParticipantIdentity(args[0])
		pub.Muted = false
		h.onEvent(Event{Kind: EventTrackUnmuted, Track: &pub})
	})
	h.on("activeSpeakersChanged", func(args []js.Value) {
		if len(args) == 0 || args[0].IsUndefined() || args[0].IsNull() {
			return
		}
		speakers := args[0]
		n := speakers.Length()
		ids := make([]string, 0, n)
		for i := range n {
			p := speakers.Index(i)
			if p.IsUndefined() || p.IsNull() {
				continue
			}
			if id := p.Get("identity"); !id.IsUndefined() && !id.IsNull() {
				ids = append(ids, id.String())
			}
		}
		h.onEvent(Event{Kind: EventActiveSpeakersChanged, ActiveSpeakers: ids})
	})
	h.on("dataReceived", func(args []js.Value) {
		if len(args) == 0 {
			return
		}
		u8 := js.Global().Get("Uint8Array").New(args[0])
		payload := make([]byte, u8.Get("byteLength").Int())
		js.CopyBytesToGo(payload, u8)
		var identity, topic string
		if len(args) > 1 && !args[1].IsUndefined() && !args[1].IsNull() {
			identity = args[1].Get("identity").String()
		}
		if len(args) > 3 && !args[3].IsUndefined() && !args[3].IsNull() {
			topic = args[3].String()
		}
		h.onEvent(Event{
			Kind: EventDataReceived,
			Data: &DataPacket{
				ParticipantIdentity: identity,
				Topic:               topic,
				Payload:             payload,
				Reliable:            true,
			},
		})
	})
}

func (h *jsRoomHandle) releaseFuncs() {
	h.mu.Lock()
	funcs := h.funcs
	h.funcs = nil
	h.mu.Unlock()
	for _, fn := range funcs {
		fn.Release()
	}
}

func (h *jsRoomHandle) Close() error {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil
	}
	h.closed = true
	h.mu.Unlock()
	h.room.Call("disconnect")
	h.releaseFuncs()
	return nil
}

func (h *jsRoomHandle) Name() string {
	return h.room.Get("name").String()
}

func (h *jsRoomHandle) LocalParticipant() Participant {
	return jsParticipant(h.room.Get("localParticipant"), true)
}

func (h *jsRoomHandle) RemoteParticipants() []Participant {
	var out []Participant
	rp := h.room.Get("remoteParticipants")
	if rp.IsUndefined() || rp.IsNull() {
		return nil
	}
	cb := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			out = append(out, jsParticipant(args[0], false))
		}
		return nil
	})
	defer cb.Release()
	rp.Call("forEach", cb)
	return out
}

func (h *jsRoomHandle) SetMicrophoneEnabled(ctx context.Context, enabled bool, _ webrtc.AudioConfig) error {
	_, err := awaitPromise(ctx, h.room.Get("localParticipant").Call("setMicrophoneEnabled", enabled))
	return err
}

func (h *jsRoomHandle) SetCameraEnabled(ctx context.Context, enabled bool, _ webrtc.VideoConfig) error {
	_, err := awaitPromise(ctx, h.room.Get("localParticipant").Call("setCameraEnabled", enabled))
	return err
}

func (h *jsRoomHandle) SetScreenShareEnabled(ctx context.Context, enabled bool, cfg webrtc.ScreenShareConfig) error {
	opts := js.Global().Get("Object").New()
	opts.Set("audio", cfg.IncludeAudio)
	_, err := awaitPromise(ctx, h.room.Get("localParticipant").Call("setScreenShareEnabled", enabled, opts))
	return err
}

func (h *jsRoomHandle) PublishData(ctx context.Context, payload []byte, opts DataPublishOptions) error {
	u8 := js.Global().Get("Uint8Array").New(len(payload))
	js.CopyBytesToJS(u8, payload)
	jsOpts := js.Global().Get("Object").New()
	jsOpts.Set("reliable", opts.Reliable)
	if opts.Topic != "" {
		jsOpts.Set("topic", opts.Topic)
	}
	if len(opts.DestinationIdentities) > 0 {
		arr := js.Global().Get("Array").New(len(opts.DestinationIdentities))
		for i, id := range opts.DestinationIdentities {
			arr.SetIndex(i, id)
		}
		jsOpts.Set("destinationIdentities", arr)
	}
	_, err := awaitPromise(ctx, h.room.Get("localParticipant").Call("publishData", u8, jsOpts))
	return err
}

func (h *jsRoomHandle) SubscribeVideo(ctx context.Context, trackSID string, onFrame func(webrtc.VideoFrame)) (io.Closer, error) {
	// Browser video tracks are typically rendered via HTMLVideoElement or
	// OffscreenCanvas frame extraction. Returning ErrUnsupported here lets
	// callers fall back to attaching the browser video element when needed.
	return nil, ErrUnsupported
}

func jsParticipant(v js.Value, local bool) Participant {
	if v.IsUndefined() || v.IsNull() {
		return Participant{}
	}
	return Participant{
		SID:      v.Get("sid").String(),
		Identity: v.Get("identity").String(),
		Name:     v.Get("name").String(),
		Metadata: v.Get("metadata").String(),
		IsLocal:  local,
		Speaking: v.Get("isSpeaking").Bool(),
	}
}

func jsPublicationParticipantIdentity(pub js.Value) string {
	if pub.IsUndefined() || pub.IsNull() {
		return ""
	}
	p := pub.Get("participant")
	if p.IsUndefined() || p.IsNull() {
		return ""
	}
	id := p.Get("identity")
	if id.IsUndefined() || id.IsNull() {
		return ""
	}
	return id.String()
}

func jsTrackPub(pub, participant js.Value, subscribed bool) TrackPublication {
	var id string
	if !participant.IsUndefined() && !participant.IsNull() {
		id = participant.Get("identity").String()
	}
	return TrackPublication{
		SID:                 pub.Get("trackSid").String(),
		Name:                pub.Get("trackName").String(),
		ParticipantIdentity: id,
		Kind:                webrtc.TrackKind(pub.Get("kind").String()),
		Source:              webrtc.TrackSource(pub.Get("source").String()),
		Muted:               pub.Get("isMuted").Bool(),
		Subscribed:          subscribed,
	}
}

func awaitPromise(ctx context.Context, p js.Value) (js.Value, error) {
	type res struct {
		val js.Value
		err error
	}
	ch := make(chan res, 1)
	var thenFn, catchFn js.Func
	thenFn = js.FuncOf(func(this js.Value, args []js.Value) any {
		var v js.Value
		if len(args) > 0 {
			v = args[0]
		}
		ch <- res{val: v}
		thenFn.Release()
		catchFn.Release()
		return nil
	})
	catchFn = js.FuncOf(func(this js.Value, args []js.Value) any {
		msg := "livekit: js promise rejected"
		if len(args) > 0 {
			msg = args[0].String()
		}
		ch <- res{err: errors.New(msg)}
		thenFn.Release()
		catchFn.Release()
		return nil
	})
	p.Call("then", thenFn).Call("catch", catchFn)
	select {
	case r := <-ch:
		return r.val, r.err
	case <-ctx.Done():
		return js.Undefined(), ctx.Err()
	}
}
