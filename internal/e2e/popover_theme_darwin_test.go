//go:build darwin && !ios

package e2e

import (
	"testing"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/darwin"
	"src.solsynth.dev/islandui/iuf/ui"
)

func TestPopoverAppearanceFollowsAppInsteadOfAnchor(t *testing.T) {
	defer iuf.Theme.SetSource(iuf.Theme.Source())
	iuf.Theme.SetSource(iuf.ThemeLight)
	parent := newWindow(t, iuf.WindowOptions{Width: 300, Height: 200})
	eventually(t, "anchor window visible", parent.IsVisible)
	fl := iuf.NewFlyout(iuf.FlyoutOptions{Parent: parent, Anchor: iuf.Rectangle{X: 100, Y: 20, Width: 80, Height: 24}, Popover: true, Width: 220, Height: 120, Content: ui.View(func() { ui.Text("Popover theme test") })})
	defer fl.Destroy()
	eventually(t, "popover window adopted", func() bool { return fl.NativeHandle() != 0 })
	appearance := func() (chrome, window, content string) {
		iuf.RunOnMain(func() { chrome, window, content = darwin.TestPopoverAppearance(fl.NativeHandle()) })
		return
	}
	if chrome, window, content := appearance(); chrome == "" {
		t.Fatalf("native popover inherits the status-item appearance instead of following the app (handle=%x visible=%v window=%s content=%s)", fl.NativeHandle(), fl.IsVisible(), window, content)
	}
	iuf.RunOnMain(func() { darwin.TestSetPopoverAnchorAppearance(fl.NativeHandle(), false) })
	check := func() {
		want := "NSAppearanceNameAqua"
		if iuf.Theme.IsDark() {
			want = "NSAppearanceNameDarkAqua"
		}
		eventually(t, "popover chrome, window and content match "+want, func() bool {
			chrome, window, content := appearance()
			return chrome == want && window == want && content == want
		})
	}
	for _, source := range []iuf.ThemeSource{iuf.ThemeDark, iuf.ThemeLight, iuf.ThemeDark, iuf.ThemeSystem} {
		iuf.Theme.SetSource(source)
		check()
	}
	fl.Hide()
	iuf.Theme.SetSource(iuf.ThemeDark)
	fl.Show()
	check()
}
