package iui

import (
	"testing"

	"src.solsynth.dev/islandui/iuf/ui"
)

func TestChatBubbleConnectsMorphsRadius(t *testing.T) {
	below := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ChatBubble(ChatBubbleOptions{
			Own:           true,
			ConnectsBelow: below.Get,
		}, func() {
			ui.Text("Hello IslandUI")
		})
	}, 400, 120)
	defer tt.Close()

	if !tt.HasText("Hello IslandUI") {
		t.Fatal("chat bubble text should render")
	}
	below.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("changing connected corner state should animate the bubble radius")
	}
}
