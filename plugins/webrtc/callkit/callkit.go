// Package callkit integrates PushKit VoIP pushes and Apple CallKit with
// WebRTC and LiveKit calls on iOS.
//
// On iOS, CallKitPlugin registers a PKPushRegistry immediately at app launch
// so cold-start VoIP pushes report synchronously to CXProvider (required by
// iOS 13+). Configure stores settings in UserDefaults for future cold starts;
// apps may also set Info.plist fallbacks (IUFCallKitLocalizedName,
// IUFCallKitRingtoneSound, IUFCallKitIconName, IUFCallKitSupportsVideo,
// IUFCallKitIncludesCallsInRecents, IUFCallKitMaximumCallGroups,
// IUFCallKitMaximumCallsPerCallGroup).
//
// Outside iOS, Supported returns false and calls return errors.ErrUnsupported.
package callkit

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"strconv"
	"strings"

	"src.solsynth.dev/islandui/iuf"
)

const pluginID = "callkit"

// ErrUnsupported is returned outside iOS.
var ErrUnsupported = errors.ErrUnsupported

// Supported reports whether native PushKit/CallKit support is available on
// this platform.
func Supported() bool { return runtime.GOOS == "ios" }

// Config configures the system CallKit provider and audio session defaults.
type Config struct {
	LocalizedName            string `json:"localizedName,omitempty"`
	RingtoneSound            string `json:"ringtoneSound,omitempty"`
	IconName                 string `json:"iconName,omitempty"`
	SupportsVideo            bool   `json:"supportsVideo"`
	IncludesCallsInRecents   bool   `json:"includesCallsInRecents"`
	MaximumCallGroups        int    `json:"maximumCallGroups,omitempty"`
	MaximumCallsPerCallGroup int    `json:"maximumCallsPerCallGroup,omitempty"`
	DefaultToSpeakerForVoice bool   `json:"defaultToSpeakerForVoice,omitempty"`
}

// Call describes an incoming or outgoing CallKit call.
type Call struct {
	UUID       string         `json:"uuid"`
	RoomID     string         `json:"roomId,omitempty"`
	CallerName string         `json:"callerName,omitempty"`
	Handle     string         `json:"handle,omitempty"`
	HasVideo   bool           `json:"hasVideo,omitempty"`
	Outgoing   bool           `json:"outgoing,omitempty"`
	Extra      map[string]any `json:"extra,omitempty"`
}

// MuteEvent is emitted when the user toggles mute in the CallKit UI.
type MuteEvent struct {
	Call  Call `json:"call"`
	Muted bool `json:"muted"`
}

// HoldEvent is emitted when the user toggles hold in the CallKit UI.
type HoldEvent struct {
	Call Call `json:"call"`
	Held bool `json:"held"`
}

func callNative(ctx context.Context, method string, args, out any) error {
	if !Supported() {
		return ErrUnsupported
	}
	return iuf.Native(pluginID).Call(ctx, method, args, out)
}

// Configure updates the CallKit provider configuration and persists it for
// future cold-start VoIP pushes.
func Configure(ctx context.Context, cfg Config) error {
	return callNative(ctx, "configure", cfg, nil)
}

// Start ensures PushKit VoIP registration is active. On iOS the plugin already
// registers at app launch so cold-start pushes are never missed; Start is
// idempotent and safe to call when the app becomes ready.
func Start(ctx context.Context) error {
	return callNative(ctx, "start", nil, nil)
}

// VoIPToken returns the latest PushKit VoIP device token (hex string), or ""
// if none has been issued yet.
func VoIPToken(ctx context.Context) (string, error) {
	var out struct {
		Token string `json:"token"`
	}
	if err := callNative(ctx, "voipToken", nil, &out); err != nil {
		return "", err
	}
	return out.Token, nil
}

// ReportIncoming presents an incoming call in the system CallKit UI (for
// example when a call invite arrives over WebSocket while in the foreground).
func ReportIncoming(ctx context.Context, call Call) (Call, error) {
	call.UUID = NormalizeUUID(call.UUID)
	var out Call
	if err := callNative(ctx, "reportIncoming", call, &out); err != nil {
		return Call{}, err
	}
	return out, nil
}

// StartOutgoing reports a new outgoing call to CallKit.
func StartOutgoing(ctx context.Context, call Call) (Call, error) {
	call.UUID = NormalizeUUID(call.UUID)
	call.Outgoing = true
	var out Call
	if err := callNative(ctx, "startOutgoing", call, &out); err != nil {
		return Call{}, err
	}
	return out, nil
}

// ReportOutgoingConnecting marks an outgoing call as connecting in CallKit.
func ReportOutgoingConnecting(ctx context.Context, uuid string) error {
	return callNative(ctx, "reportOutgoingConnecting", map[string]string{
		"uuid": NormalizeUUID(uuid),
	}, nil)
}

// ReportOutgoingConnected marks an outgoing call as connected in CallKit so
// the system call timer starts.
func ReportOutgoingConnected(ctx context.Context, uuid string) error {
	return callNative(ctx, "reportOutgoingConnected", map[string]string{
		"uuid": NormalizeUUID(uuid),
	}, nil)
}

// End ends a single CallKit call by UUID.
func End(ctx context.Context, uuid string) error {
	return callNative(ctx, "end", map[string]string{
		"uuid": NormalizeUUID(uuid),
	}, nil)
}

// EndAll ends all active CallKit calls.
func EndAll(ctx context.Context) error {
	return callNative(ctx, "endAll", nil, nil)
}

// SetMuted updates CallKit's microphone mute state for uuid.
func SetMuted(ctx context.Context, uuid string, muted bool) error {
	return callNative(ctx, "setMuted", map[string]any{
		"uuid":  NormalizeUUID(uuid),
		"muted": muted,
	}, nil)
}

// SetHeld updates CallKit's hold state for uuid.
func SetHeld(ctx context.Context, uuid string, held bool) error {
	return callNative(ctx, "setHeld", map[string]any{
		"uuid": NormalizeUUID(uuid),
		"held": held,
	}, nil)
}

// ConsumePendingAccepted reads and clears an incoming call that the user
// answered before Go finished booting or attaching listeners. Returns (nil, nil)
// when no accepted call is pending.
func ConsumePendingAccepted(ctx context.Context) (*Call, error) {
	var out Call
	if err := callNative(ctx, "consumePendingAccepted", nil, &out); err != nil {
		return nil, err
	}
	if out.UUID == "" && out.RoomID == "" {
		return nil, nil
	}
	return &out, nil
}

// OnVoIPToken calls fn on the main thread when the PushKit VoIP token updates
// or is invalidated (empty string).
func OnVoIPToken(fn func(token string)) (off func()) {
	if !Supported() || fn == nil {
		return func() {}
	}
	return iuf.Native(pluginID).On("voipToken", func(data []byte) {
		var p struct {
			Token string `json:"token"`
		}
		if json.Unmarshal(data, &p) == nil {
			fn(p.Token)
		}
	})
}

// OnIncoming calls fn on the main thread when an incoming call is reported to CallKit.
func OnIncoming(fn func(call Call)) (off func()) { return onCallEvent("incoming", fn) }

// OnStarted calls fn on the main thread when CallKit fulfills an outgoing start action.
func OnStarted(fn func(call Call)) (off func()) { return onCallEvent("started", fn) }

// OnAccepted calls fn on the main thread when the user answers an incoming CallKit call.
func OnAccepted(fn func(call Call)) (off func()) { return onCallEvent("accepted", fn) }

// OnDeclined calls fn on the main thread when the user declines an unanswered incoming call.
func OnDeclined(fn func(call Call)) (off func()) { return onCallEvent("declined", fn) }

// OnEnded calls fn on the main thread when an active or outgoing call ends via CallKit.
func OnEnded(fn func(call Call)) (off func()) { return onCallEvent("ended", fn) }

// OnMuted calls fn on the main thread when mute is toggled from the CallKit UI.
func OnMuted(fn func(call Call, muted bool)) (off func()) {
	if !Supported() || fn == nil {
		return func() {}
	}
	return iuf.Native(pluginID).On("muted", func(data []byte) {
		var ev MuteEvent
		if json.Unmarshal(data, &ev) == nil {
			fn(ev.Call, ev.Muted)
		}
	})
}

// OnHeld calls fn on the main thread when hold is toggled from the CallKit UI.
func OnHeld(fn func(call Call, held bool)) (off func()) {
	if !Supported() || fn == nil {
		return func() {}
	}
	return iuf.Native(pluginID).On("held", func(data []byte) {
		var ev HoldEvent
		if json.Unmarshal(data, &ev) == nil {
			fn(ev.Call, ev.Held)
		}
	})
}

// OnAudioSessionActive calls fn on the main thread when CallKit activates or
// deactivates the shared AVAudioSession.
func OnAudioSessionActive(fn func(active bool)) (off func()) {
	if !Supported() || fn == nil {
		return func() {}
	}
	return iuf.Native(pluginID).On("audioSession", func(data []byte) {
		var p struct {
			Active bool `json:"active"`
		}
		if json.Unmarshal(data, &p) == nil {
			fn(p.Active)
		}
	})
}

// OnReset calls fn on the main thread if the system resets the CallKit provider.
func OnReset(fn func()) (off func()) {
	if !Supported() || fn == nil {
		return func() {}
	}
	return iuf.Native(pluginID).On("reset", func([]byte) { fn() })
}

func onCallEvent(name string, fn func(call Call)) (off func()) {
	if !Supported() || fn == nil {
		return func() {}
	}
	return iuf.Native(pluginID).On(name, func(data []byte) {
		if call, ok := decodeCallJSON(data); ok {
			fn(call)
		}
	})
}

func decodeCallJSON(data []byte) (Call, bool) {
	var call Call
	if err := json.Unmarshal(data, &call); err != nil {
		return Call{}, false
	}
	call.UUID = NormalizeUUID(call.UUID)
	return call, true
}

// NormalizeUUID trims and lowercases a UUID string.
func NormalizeUUID(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// ParseCall extracts a [Call] from a VoIP or notification push JSON payload,
// supporting both flat keys and keys nested under "meta" or "data", and both
// snake_case and camelCase names.
func ParseCall(raw []byte) (Call, bool) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || len(m) == 0 {
		return Call{}, false
	}
	src := m
	if meta, ok := m["meta"].(map[string]any); ok && len(meta) > 0 {
		src = meta
	} else if data, ok := m["data"].(map[string]any); ok && len(data) > 0 {
		if meta, ok := data["meta"].(map[string]any); ok && len(meta) > 0 {
			src = meta
		} else {
			src = data
		}
	}

	roomID := firstString(src, "room_id", "roomId")
	uuid := NormalizeUUID(firstString(src, "uuid", "call_uuid", "callUuid"))
	if roomID == "" && uuid == "" {
		return Call{}, false
	}
	callerName := firstString(src, "caller_name", "callerName", "nameCaller")
	if callerName == "" {
		callerName = "Voice Call"
	}
	handle := firstString(src, "handle")
	if handle == "" {
		roomType, hasType := firstInt(src, "room_type", "roomType")
		scope := firstString(src, "room_scope", "scope")
		slug := firstString(src, "room_slug", "slug")
		if hasType && roomType != 1 && scope != "" && slug != "" {
			handle = scope + "/" + slug
		} else if callerID := firstString(src, "caller_id", "callerId"); callerID != "" {
			handle = callerID
		} else if roomID != "" {
			handle = roomID
		} else {
			handle = uuid
		}
	}
	hasVideo := firstBool(src, "has_video", "hasVideo")
	if !hasVideo {
		if t, ok := firstInt(src, "type"); ok && t == 1 {
			hasVideo = true
		}
	}
	return Call{
		UUID:       uuid,
		RoomID:     roomID,
		CallerName: callerName,
		Handle:     handle,
		HasVideo:   hasVideo,
		Extra:      src,
	}, true
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		if s, ok := v.(string); ok {
			if t := strings.TrimSpace(s); t != "" {
				return t
			}
		}
	}
	return ""
}

func firstBool(m map[string]any, keys ...string) bool {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch x := v.(type) {
		case bool:
			return x
		case float64:
			return x != 0
		case string:
			switch strings.ToLower(strings.TrimSpace(x)) {
			case "true", "1":
				return true
			case "false", "0":
				return false
			}
		}
	}
	return false
}

func firstInt(m map[string]any, keys ...string) (int, bool) {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch x := v.(type) {
		case float64:
			return int(x), true
		case int:
			return x, true
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(x)); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}
