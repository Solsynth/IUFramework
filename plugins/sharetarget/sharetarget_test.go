package sharetarget

import (
	"context"
	"errors"
	"runtime"
	"testing"
)

func TestUnsupportedOutsideIOS(t *testing.T) {
	if runtime.GOOS == "ios" {
		t.Skip("runs on non-iOS hosts")
	}
	if Supported() {
		t.Fatal("Supported() = true outside iOS")
	}
	if _, err := ConsumePending(context.Background()); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("ConsumePending = %v, want ErrUnsupported", err)
	}
	if err := ClearFiles(context.Background(), ""); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("ClearFiles = %v, want ErrUnsupported", err)
	}
	if err := DonateSuggestion(context.Background(), Suggestion{ConversationID: "room-1", DisplayName: "General"}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("DonateSuggestion = %v, want ErrUnsupported", err)
	}
	if err := RemoveSuggestions(context.Background(), "room-1"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("RemoveSuggestions = %v, want ErrUnsupported", err)
	}
	if err := ClearSuggestions(context.Background()); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("ClearSuggestions = %v, want ErrUnsupported", err)
	}
	off := OnReceived(func(IncomingShare) {})
	off()
}

func TestNormalizeSuggestion(t *testing.T) {
	if _, err := normalizeSuggestion(Suggestion{}); err == nil {
		t.Fatal("expected error for empty ConversationID")
	}

	direct, err := normalizeSuggestion(Suggestion{
		ConversationID: " alice ",
		DisplayName:    " Alice ",
		Avatar:         []byte{1, 2, 3},
	})
	if err != nil {
		t.Fatal(err)
	}
	if direct.IsGroup {
		t.Fatal("direct suggestion marked as group")
	}
	if len(direct.Recipients) != 1 || direct.Recipients[0].ID != "alice" || direct.Recipients[0].Name != "Alice" {
		t.Fatalf("unexpected recipients: %+v", direct.Recipients)
	}

	group, err := normalizeSuggestion(Suggestion{
		ConversationID: "team",
		DisplayName:    "Design Team",
		Recipients: []Recipient{
			{ID: "a", Name: "Alice"},
			{ID: "b", Name: "Bob"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !group.IsGroup {
		t.Fatal("multi-recipient suggestion should be marked as group")
	}
	if len(group.Recipients) != 2 {
		t.Fatalf("got %d recipients, want 2", len(group.Recipients))
	}

	single, err := normalizeSuggestion(Suggestion{
		ConversationID: "dm-bob",
		Recipients:     []Recipient{{ID: "bob", Name: "Bob"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if single.DisplayName != "Bob" {
		t.Fatalf("DisplayName = %q, want Bob", single.DisplayName)
	}
}
