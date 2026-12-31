//go:build js && wasm

package webrtc

import (
	"context"
	"errors"
	"io"
	"sync"
	"syscall/js"
)

func defaultBackend() Backend { return jsBackend{} }

type jsBackend struct{}

func (jsBackend) NewPeer(ctx context.Context, cfg PeerConfig, onEvent func(PeerEvent)) (PeerHandle, error) {
	ctor := js.Global().Get("RTCPeerConnection")
	if ctor.IsUndefined() || ctor.IsNull() {
		return nil, ErrUnsupported
	}

	jsCfg := js.Global().Get("Object").New()
	if len(cfg.ICEServers) > 0 {
		servers := js.Global().Get("Array").New(len(cfg.ICEServers))
		for i, s := range cfg.ICEServers {
			entry := js.Global().Get("Object").New()
			urls := js.Global().Get("Array").New(len(s.URLs))
			for j, u := range s.URLs {
				urls.SetIndex(j, u)
			}
			entry.Set("urls", urls)
			if s.Username != "" {
				entry.Set("username", s.Username)
			}
			if s.Credential != "" {
				entry.Set("credential", s.Credential)
			}
			servers.SetIndex(i, entry)
		}
		jsCfg.Set("iceServers", servers)
	}

	pc := ctor.New(jsCfg)
	h := &jsPeerHandle{
		pc:       pc,
		channels: map[string]js.Value{},
		onEvent:  onEvent,
	}

	onState := js.FuncOf(func(this js.Value, args []js.Value) any {
		onEvent(PeerEvent{
			Kind:  PeerEventConnectionState,
			State: ConnectionState(pc.Get("connectionState").String()),
		})
		return nil
	})
	pc.Set("onconnectionstatechange", onState)

	onICE := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		cand := args[0].Get("candidate")
		if cand.IsNull() || cand.IsUndefined() {
			return nil
		}
		onEvent(PeerEvent{
			Kind: PeerEventICECandidate,
			Candidate: &ICECandidate{
				Candidate:     cand.Get("candidate").String(),
				SDPMid:        cand.Get("sdpMid").String(),
				SDPMLineIndex: cand.Get("sdpMLineIndex").Int(),
			},
		})
		return nil
	})
	pc.Set("onicecandidate", onICE)

	onTrack := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		track := args[0].Get("track")
		var streamID string
		if streams := args[0].Get("streams"); streams.Length() > 0 {
			streamID = streams.Index(0).Get("id").String()
		}
		onEvent(PeerEvent{
			Kind: PeerEventTrackAdded,
			Track: &TrackInfo{
				ID:       track.Get("id").String(),
				StreamID: streamID,
				Kind:     TrackKind(track.Get("kind").String()),
			},
		})
		return nil
	})
	pc.Set("ontrack", onTrack)

	onDC := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		ch := args[0].Get("channel")
		h.bindDataChannel(ch)
		return nil
	})
	pc.Set("ondatachannel", onDC)

	h.funcs = append(h.funcs, onState, onICE, onTrack, onDC)
	return h, nil
}

type jsPeerHandle struct {
	pc       js.Value
	mu       sync.Mutex
	channels map[string]js.Value
	funcs    []js.Func
	onEvent  func(PeerEvent)
	closed   bool
}

func (h *jsPeerHandle) bindDataChannel(ch js.Value) {
	label := ch.Get("label").String()
	h.mu.Lock()
	h.channels[label] = ch
	h.mu.Unlock()

	onOpen := js.FuncOf(func(this js.Value, args []js.Value) any {
		h.onEvent(PeerEvent{Kind: PeerEventDataChannelOpen, DataChannel: label})
		return nil
	})
	onMsg := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		raw := args[0].Get("data")
		if raw.Type() == js.TypeString {
			s := raw.String()
			h.onEvent(PeerEvent{
				Kind:        PeerEventDataMessage,
				DataChannel: label,
				Data:        &DataMessage{Channel: label, Data: []byte(s), Text: true},
			})
			return nil
		}
		u8 := js.Global().Get("Uint8Array").New(raw)
		buf := make([]byte, u8.Get("byteLength").Int())
		js.CopyBytesToGo(buf, u8)
		h.onEvent(PeerEvent{
			Kind:        PeerEventDataMessage,
			DataChannel: label,
			Data:        &DataMessage{Channel: label, Data: buf, Text: false},
		})
		return nil
	})
	ch.Set("onopen", onOpen)
	ch.Set("onmessage", onMsg)

	h.mu.Lock()
	h.funcs = append(h.funcs, onOpen, onMsg)
	h.mu.Unlock()
}

func (h *jsPeerHandle) Close() error {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil
	}
	h.closed = true
	funcs := h.funcs
	h.funcs = nil
	h.mu.Unlock()

	h.pc.Call("close")
	for _, fn := range funcs {
		fn.Release()
	}
	return nil
}

func (h *jsPeerHandle) CreateOffer(ctx context.Context) (SessionDescription, error) {
	v, err := awaitPromise(ctx, h.pc.Call("createOffer"))
	if err != nil {
		return SessionDescription{}, err
	}
	return SessionDescription{
		Type: SDPType(v.Get("type").String()),
		SDP:  v.Get("sdp").String(),
	}, nil
}

func (h *jsPeerHandle) CreateAnswer(ctx context.Context) (SessionDescription, error) {
	v, err := awaitPromise(ctx, h.pc.Call("createAnswer"))
	if err != nil {
		return SessionDescription{}, err
	}
	return SessionDescription{
		Type: SDPType(v.Get("type").String()),
		SDP:  v.Get("sdp").String(),
	}, nil
}

func (h *jsPeerHandle) SetLocalDescription(ctx context.Context, desc SessionDescription) error {
	init := js.Global().Get("Object").New()
	init.Set("type", string(desc.Type))
	init.Set("sdp", desc.SDP)
	_, err := awaitPromise(ctx, h.pc.Call("setLocalDescription", init))
	return err
}

func (h *jsPeerHandle) SetRemoteDescription(ctx context.Context, desc SessionDescription) error {
	init := js.Global().Get("Object").New()
	init.Set("type", string(desc.Type))
	init.Set("sdp", desc.SDP)
	_, err := awaitPromise(ctx, h.pc.Call("setRemoteDescription", init))
	return err
}

func (h *jsPeerHandle) AddICECandidate(ctx context.Context, cand ICECandidate) error {
	init := js.Global().Get("Object").New()
	init.Set("candidate", cand.Candidate)
	init.Set("sdpMid", cand.SDPMid)
	init.Set("sdpMLineIndex", cand.SDPMLineIndex)
	_, err := awaitPromise(ctx, h.pc.Call("addIceCandidate", init))
	return err
}

func (h *jsPeerHandle) CreateDataChannel(label string, opts DataChannelOptions) error {
	init := js.Global().Get("Object").New()
	init.Set("ordered", opts.Ordered)
	if opts.MaxRetransmits >= 0 {
		init.Set("maxRetransmits", opts.MaxRetransmits)
	}
	if opts.Protocol != "" {
		init.Set("protocol", opts.Protocol)
	}
	ch := h.pc.Call("createDataChannel", label, init)
	h.bindDataChannel(ch)
	return nil
}

func (h *jsPeerHandle) SendData(label string, data []byte, text bool) error {
	h.mu.Lock()
	ch, ok := h.channels[label]
	h.mu.Unlock()
	if !ok {
		return ErrDataChannelClosed
	}
	if text {
		ch.Call("send", string(data))
		return nil
	}
	u8 := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(u8, data)
	ch.Call("send", u8)
	return nil
}

func (h *jsPeerHandle) AddAudioTrack(string, AudioConfig) error { return ErrUnsupported }
func (h *jsPeerHandle) AddVideoTrack(string, VideoConfig) error { return ErrUnsupported }
func (h *jsPeerHandle) PushAudio(string, AudioFrame) error      { return ErrUnsupported }
func (h *jsPeerHandle) PushVideo(string, VideoFrame) error      { return ErrUnsupported }
func (h *jsPeerHandle) SubscribeVideo(context.Context, string, func(VideoFrame)) (io.Closer, error) {
	return nil, ErrUnsupported
}
func (h *jsPeerHandle) SubscribeAudio(context.Context, string, func(AudioFrame)) (io.Closer, error) {
	return nil, ErrUnsupported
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
		msg := "webrtc: js promise rejected"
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
