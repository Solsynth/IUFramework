// Package sharetarget receives content shared through an iOS Share Extension
// and donates conversation suggestions to the iOS Share Sheet via
// INSendMessageIntent.
//
// Importing this package on iOS makes `iuf dev --platform ios` and
// `iuf build --platform ios` compile and embed PlugIns/ShareExtension.appex
// automatically using an App Group container (`group.<identifier>`). For real
// device builds, enable the App Groups capability for both `<identifier>` and
// `<identifier>.share` in your Apple provisioning profiles.
//
// Each app is isolated by its bundle identifier: the extension is
// `<identifier>.share`, and the App Group defaults to `group.<identifier>`
// (override it with `ios.infoPlist.IUFShareAppGroup` to share an existing App
// Group with other extensions). To bring the app to the foreground after
// sharing, the Share Extension picks its URL scheme in order:
//  1. `ios.infoPlist.IUFShareURLScheme`, if set (for example when choosing a
//     specific scheme from `urlSchemes`).
//  2. The app's first `urlSchemes` entry, if configured (no extra scheme is
//     registered in Info.plist).
//  3. Otherwise, an automatic per-bundle scheme `iufshare.<identifier>` is
//     registered so multiple IUF apps (and `iuf dev` alongside release builds)
//     do not collide.
//
// Note that on iOS the handoff URL (`<scheme>://iuf-share?batch=...`) may also
// reach [iuf.Application.OnOpenURL] if the app listens for all URLs.
//
// On Android, use [iuf.Application.OnOpenShare] and `android.receiveSharedText`
// for shared text/links, and `fileAssociations` with
// [iuf.Application.OnOpenFiles] for shared files. Outside iOS, [Supported]
// returns false and calls return [ErrUnsupported].
package sharetarget

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"strings"

	"src.solsynth.dev/islandui/iuf"
)

const pluginID = "sharetarget"

// ErrUnsupported is returned outside iOS.
var ErrUnsupported = errors.ErrUnsupported

// Supported reports whether the native iOS share target and share suggestions
// plugin is available on this platform.
func Supported() bool { return runtime.GOOS == "ios" }

// IncomingShare is a batch of items shared to the app through the iOS Share
// Extension. When the user picks a Share Sheet suggestion, ConversationID,
// Recipients, and GroupName identify the selected target.
type IncomingShare struct {
	ID             string   `json:"id"`
	Text           string   `json:"text,omitempty"`
	Texts          []string `json:"texts,omitempty"`
	URLs           []string `json:"urls,omitempty"`
	Files          []string `json:"files,omitempty"`
	ConversationID string   `json:"conversationId,omitempty"`
	Recipients     []string `json:"recipients,omitempty"`
	GroupName      string   `json:"groupName,omitempty"`
	CreatedAt      int64    `json:"createdAt,omitempty"`
}

// Recipient describes a person in an iOS Share Sheet suggestion.
type Recipient struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Avatar []byte `json:"avatar,omitempty"`
}

// Suggestion describes a conversation or contact donated to the iOS Share
// Sheet's suggestions row via INSendMessageIntent.
type Suggestion struct {
	ConversationID string      `json:"conversationId"`
	DisplayName    string      `json:"displayName,omitempty"`
	IsGroup        bool        `json:"isGroup,omitempty"`
	Avatar         []byte      `json:"avatar,omitempty"`
	Recipients     []Recipient `json:"recipients,omitempty"`
}

func callNative(ctx context.Context, method string, args, out any) error {
	if !Supported() {
		return ErrUnsupported
	}
	return iuf.Native(pluginID).Call(ctx, method, args, out)
}

// OnReceived calls fn on the main thread whenever the iOS Share Extension
// delivers a batch of shared items. Registering a listener also drains any
// shares queued while the app was closed once the app is ready.
func OnReceived(fn func(IncomingShare)) (off func()) {
	if !Supported() || fn == nil {
		return func() {}
	}
	off = iuf.Native(pluginID).On("received", func(data []byte) {
		var s IncomingShare
		if json.Unmarshal(data, &s) == nil {
			fn(s)
		}
	})
	iuf.App.WhenReady(func() {
		go iuf.Native(pluginID).Call(context.Background(), "listen", nil, nil)
	})
	return off
}

// ConsumePending reads and removes all pending share manifests currently
// queued in the App Group inbox. Any copied files remain available at the
// paths in IncomingShare.Files until deleted by the app or via [ClearFiles].
func ConsumePending(ctx context.Context) ([]IncomingShare, error) {
	var out struct {
		Shares []IncomingShare `json:"shares"`
	}
	if err := callNative(ctx, "consumePending", nil, &out); err != nil {
		return nil, err
	}
	return out.Shares, nil
}

// ClearFiles removes the App Group directory holding copied files for shareID.
// Passing an empty shareID removes all leftover directories from the inbox.
func ClearFiles(ctx context.Context, shareID string) error {
	return callNative(ctx, "clearFiles", map[string]string{"id": strings.TrimSpace(shareID)}, nil)
}

func normalizeSuggestion(s Suggestion) (Suggestion, error) {
	s.ConversationID = strings.TrimSpace(s.ConversationID)
	s.DisplayName = strings.TrimSpace(s.DisplayName)
	if s.ConversationID == "" {
		return Suggestion{}, errors.New("sharetarget: ConversationID is required")
	}
	recipients := make([]Recipient, 0, len(s.Recipients))
	for _, r := range s.Recipients {
		id := strings.TrimSpace(r.ID)
		name := strings.TrimSpace(r.Name)
		if id == "" && name == "" {
			continue
		}
		if id == "" {
			id = name
		}
		if name == "" {
			name = id
		}
		recipients = append(recipients, Recipient{ID: id, Name: name, Avatar: r.Avatar})
	}
	if len(recipients) == 0 && s.DisplayName != "" {
		recipients = []Recipient{{ID: s.ConversationID, Name: s.DisplayName, Avatar: s.Avatar}}
	}
	if s.DisplayName == "" && len(recipients) == 1 {
		s.DisplayName = recipients[0].Name
	}
	if len(recipients) > 1 {
		s.IsGroup = true
	}
	s.Recipients = recipients
	return s, nil
}

// DonateSuggestion donates an outgoing INSendMessageIntent so the conversation
// or contact can appear in the iOS Share Sheet's suggestions row.
func DonateSuggestion(ctx context.Context, s Suggestion) error {
	norm, err := normalizeSuggestion(s)
	if err != nil {
		return err
	}
	return callNative(ctx, "donateSuggestion", norm, nil)
}

// RemoveSuggestions deletes previously donated suggestions for the given
// conversation IDs from the iOS Share Sheet.
func RemoveSuggestions(ctx context.Context, conversationIDs ...string) error {
	var ids []string
	for _, id := range conversationIDs {
		if t := strings.TrimSpace(id); t != "" {
			ids = append(ids, t)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return callNative(ctx, "removeSuggestions", map[string]any{"ids": ids}, nil)
}

// ClearSuggestions deletes all donated share suggestions for this app.
func ClearSuggestions(ctx context.Context) error {
	return callNative(ctx, "clearSuggestions", nil, nil)
}
