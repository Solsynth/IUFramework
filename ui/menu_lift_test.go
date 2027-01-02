package ui

import (
	"testing"
	"time"

	"src.solsynth.dev/islandui/iuf/internal/scene"
	"src.solsynth.dev/islandui/iuf/style"
)

func openLiftMenu(t *testing.T, tt *Tester, label string) {
	t.Helper()
	if err := tt.RightClick(label); err != nil {
		t.Fatalf("RightClick(%q): %v", label, err)
	}
	if tt.SystemMenu() == nil {
		t.Fatal("expected native popup menu to open")
	}
}

func hasBlurAndShadow(s *scene.Scene) (hasBlur, hasShadow bool) {
	for _, op := range s.Ops {
		if op.Kind == scene.OpImage && op.Blur > 0 {
			hasBlur = true
		}
		if op.Kind == scene.OpShadow {
			hasShadow = true
		}
	}
	return
}

func TestMenuLiftDefaultOpaque(t *testing.T) {
	tt := NewTester(func() {
		Column().Style(style.Padding(20), style.Background(style.RGB(245, 245, 245))).Children(func() {
			Box().Style(style.Width(200), style.Height(80), style.Background(style.RGB(255, 255, 255)), style.Radius(14)).
				Label("Card").
				ContextMenu(func(m *Menu) { m.Item("Reply") }).
				Children(func() { Text("Hello") })
		})
	}, 400, 700)
	tt.h.menuLifts = true

	openLiftMenu(t, tt, "Card")
	ml, ok := tt.e.menuLift.(*menuLift)
	if !ok || ml == nil {
		t.Fatal("expected menuLift to be active")
	}
	if ml.hasFallback {
		t.Error("opaque card should not need fallback backing")
	}
	if tt.h.menu.Anchor.Width <= 0 || tt.h.menu.Anchor.Height <= 0 {
		t.Fatalf("expected non-empty Anchor, got %+v", tt.h.menu.Anchor)
	}
	if tt.h.menu.OnClosing == nil {
		t.Fatal("expected OnClosing callback")
	}

	// Advance through open animation.
	tt.Advance(300 * time.Millisecond)
	if ml.progress != 1 {
		t.Fatalf("progress after open = %v, want 1", ml.progress)
	}
	hasBlur, hasShadow := hasBlurAndShadow(tt.scene())
	if !hasBlur || !hasShadow {
		t.Fatalf("expected blur and shadow in scene, got blur=%v shadow=%v", hasBlur, hasShadow)
	}

	// Closing animates smoothly back down and disposes menuLift.
	tt.h.menu.OnClosing()
	tt.Advance(50 * time.Millisecond)
	if tt.e.menuLift == nil || ml.progress <= 0 || ml.progress >= 1 {
		t.Fatalf("expected mid-close progress in (0,1), lift=%v progress=%v", tt.e.menuLift, ml.progress)
	}
	tt.Advance(250 * time.Millisecond)
	if tt.e.menuLift != nil {
		t.Fatal("expected menuLift to be cleared after close animation")
	}
}

func TestMenuLiftTransparentFallback(t *testing.T) {
	tt := NewTester(func() {
		Column().Style(style.Padding(20), style.Background(style.RGB(250, 250, 250))).Children(func() {
			Box().Style(style.Width(200), style.Height(60)).
				Label("Row").
				ContextMenu(func(m *Menu) { m.Item("Copy") }).
				Children(func() { Text("Transparent Row") })
		})
	}, 400, 700)
	tt.h.menuLifts = true

	openLiftMenu(t, tt, "Row")
	ml := tt.e.menuLift.(*menuLift)
	if !ml.hasFallback {
		t.Fatal("expected fallback backing for transparent row")
	}
	if ml.fallbackBG != style.RGB(250, 250, 250) {
		t.Fatalf("fallbackBG = %+v, want rgb(250,250,250)", ml.fallbackBG)
	}
	tt.h.menu.OnClosing()
	tt.Advance(300 * time.Millisecond)
	if tt.e.menuLift != nil {
		t.Fatal("expected menuLift cleared")
	}
}

func TestMenuLiftCustomDetachedPreview(t *testing.T) {
	tt := NewTester(func() {
		Column().Style(style.Padding(20)).Children(func() {
			Box().Style(style.Width(200), style.Height(60)).
				Label("Row").
				ContextMenu(func(m *Menu) { m.Item("Share") }).
				ContextMenuPreview(func() Element {
					return Box().Style(style.Background(style.RGB(240, 240, 255)), style.Radius(16), style.Padding(12)).
						Children(func() { Text("Custom Preview") })
				}).
				Children(func() { Text("Plain Row") })
		})
	}, 400, 700)
	tt.h.menuLifts = true

	openLiftMenu(t, tt, "Row")
	ml := tt.e.menuLift.(*menuLift)
	if ml.customRoot == 0 {
		t.Fatal("expected detached preview to be stored in customRoot")
	}
	if ml.hasFallback {
		t.Fatal("custom preview should not use automatic fallback backing")
	}
	tt.Advance(300 * time.Millisecond)
	hasBlur, hasShadow := hasBlurAndShadow(tt.scene())
	if !hasBlur || !hasShadow {
		t.Fatalf("expected blur and shadow, got blur=%v shadow=%v", hasBlur, hasShadow)
	}
	tt.h.menu.OnClosing()
	tt.Advance(300 * time.Millisecond)
	if tt.e.menuLift != nil {
		t.Fatal("expected menuLift cleared and customRoot removed")
	}
}

func TestMenuLiftCustomAttachedChild(t *testing.T) {
	tt := NewTester(func() {
		Column().Style(style.Padding(20)).Children(func() {
			var photo Element
			row := Row().Style(style.Width(300), style.Height(140)).Label("Row").Children(func() {
				photo = Box().Style(style.Width(120), style.Height(100), style.Background(style.RGB(10, 120, 240)), style.Radius(12)).
					Label("Photo")
			})
			row.ContextMenu(func(m *Menu) { m.Item("Save") }).
				ContextMenuPreview(func() Element { return photo })
		})
	}, 400, 700)
	tt.h.menuLifts = true

	openLiftMenu(t, tt, "Row")
	ml := tt.e.menuLift.(*menuLift)
	if ml.customRoot != 0 {
		t.Fatal("attached child should be lifted directly, not as customRoot")
	}
	if ml.srcRect.W != 120 || ml.srcRect.H != 100 {
		t.Fatalf("srcRect = %+v, want 120x100 photo box", ml.srcRect)
	}
	if ml.hasFallback {
		t.Fatal("opaque attached photo should not use fallback backing")
	}
	tt.Advance(300 * time.Millisecond)
	tt.h.menu.OnClosing()
	tt.Advance(300 * time.Millisecond)
}

func TestMenuLiftCustomZeroFallsBack(t *testing.T) {
	tt := NewTester(func() {
		Column().Style(style.Padding(20)).Children(func() {
			Box().Style(style.Width(180), style.Height(60), style.Background(style.RGB(255, 255, 255))).
				Label("Fallback").
				ContextMenu(func(m *Menu) { m.Item("Edit") }).
				ContextMenuPreview(func() Element { return Element{} }).
				Children(func() { Text("Fallback") })
		})
	}, 400, 700)
	tt.h.menuLifts = true

	openLiftMenu(t, tt, "Fallback")
	ml := tt.e.menuLift.(*menuLift)
	if ml.customRoot != 0 || ml.target == 0 {
		t.Fatalf("expected fallback to trigger target, got target=%d customRoot=%d", ml.target, ml.customRoot)
	}
	tt.h.menu.OnClosing()
	tt.Advance(300 * time.Millisecond)
}

func TestMenuLiftDisabledOnNonLiftingHost(t *testing.T) {
	tt := NewTester(func() {
		Column().Style(style.Padding(20)).Children(func() {
			Box().Style(style.Width(180), style.Height(60), style.Background(style.RGB(255, 255, 255))).
				Label("Desktop").
				ContextMenu(func(m *Menu) { m.Item("Edit") }).
				Children(func() { Text("Desktop") })
		})
	}, 400, 700)

	openLiftMenu(t, tt, "Desktop")
	if tt.e.menuLift != nil {
		t.Fatal("non-lifting host should not create menuLift")
	}
	if tt.h.menu.Anchor.Width != 0 || tt.h.menu.OnClosing != nil {
		t.Fatalf("unexpected lift fields on non-lifting host: anchor=%+v onClosing=%v", tt.h.menu.Anchor, tt.h.menu.OnClosing != nil)
	}
}
