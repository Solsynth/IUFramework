package tw

import (
	"math"
	"strings"
	"testing"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

func resolved(t *testing.T, classes string) s.Resolved {
	t.Helper()
	attr, err := Parse(classes)
	if err != nil {
		t.Fatalf("Parse(%q): %v", classes, err)
	}
	return s.Resolve(attr)
}

func near(a, b float32) bool { return math.Abs(float64(a-b)) < 0.001 }

func TestMetricsAreIUFTheme(t *testing.T) {
	lt := ui.LightTheme()
	if Spacing != lt.Spacing || Radius != lt.Radius || FontSize != lt.FontSize {
		t.Fatalf("metrics = %v/%v/%v, want IUF's %v/%v/%v", Spacing, Radius, FontSize, lt.Spacing, lt.Radius, lt.FontSize)
	}
	if Spacing != 4 || Radius != 6 {
		t.Fatalf("default IUF metrics changed: spacing %v radius %v", Spacing, Radius)
	}
}

func TestSpacing(t *testing.T) {
	r := resolved(t, "p-4 px-2 pt-1 pb-3 ml-2 -mt-1 mx-auto gap-2 gap-x-1 gap-y-3")
	p := r.Padding()
	if p.Top != 4 || p.Right != 8 || p.Bottom != 12 || p.Left != 8 {
		t.Errorf("padding = %+v, want top 4 right 8 bottom 12 left 8", p)
	}
	m := r.Margin()
	if m.Top != -4 || m.Left != s.AutoMargin || m.Right != s.AutoMargin {
		t.Errorf("margin = %+v, want top -4, left/right AutoMargin", m)
	}
	if m := resolved(t, "m-2 ml-4 mb-1").Margin(); m.Left != 16 || m.Top != 8 || m.Bottom != 4 {
		t.Errorf("m-2 ml-4 mb-1 = %+v", m)
	}
	if r.Gap() != 8 || r.GapX() != 4 || r.GapY() != 12 {
		t.Errorf("gaps = %v/%v/%v, want 8/4/12", r.Gap(), r.GapX(), r.GapY())
	}
	if p := resolved(t, "p-px").Padding(); p.Top != 1 {
		t.Errorf("p-px = %+v, want 1 DIP", p)
	}
	if p := resolved(t, "p-[10px]").Padding(); p.Top != 10 {
		t.Errorf("p-[10px] = %+v, want 10 DIP", p)
	}
}

func TestSizing(t *testing.T) {
	r := resolved(t, "w-4 h-10 min-w-2 max-w-md")
	if r.Width() != s.Px(16) {
		t.Errorf("w-4 = %v, want 16", r.Width())
	}
	if r.Height() != s.Px(40) {
		t.Errorf("h-10 = %v, want 40", r.Height())
	}
	if r.MinWidth() != s.Px(8) {
		t.Errorf("min-w-2 = %v, want 8", r.MinWidth())
	}
	if r.MaxWidth() != s.Px(28*FontSize) {
		t.Errorf("max-w-md = %v, want %v", r.MaxWidth(), 28*FontSize)
	}
	if r := resolved(t, "size-5"); r.Width() != s.Px(20) || r.Height() != s.Px(20) {
		t.Errorf("size-5 = %v/%v, want 20/20", r.Width(), r.Height())
	}
	r = resolved(t, "w-full h-1/2 w-fit h-auto")
	if r.Width() != s.Fit {
		t.Errorf("last width = %v, want Fit", r.Width())
	}
	if r.Height() != s.Auto {
		t.Errorf("h-auto = %v, want Auto", r.Height())
	}
	r = resolved(t, "w-full")
	if r.Width() != s.Fill {
		t.Errorf("w-full = %v, want Fill", r.Width())
	}
	r = resolved(t, "w-1/2")
	if want := s.Percent(50); r.Width() != want {
		t.Errorf("w-1/2 = %v, want %v", r.Width(), want)
	}
	r = resolved(t, "w-[120px] h-[50%]")
	if r.Width() != s.Px(120) {
		t.Errorf("w-[120px] = %v, want 120", r.Width())
	}
	if r.Height() != s.Percent(50) {
		t.Errorf("h-[50%%] = %v, want 50%%", r.Height())
	}
}

func TestColors(t *testing.T) {
	r := resolved(t, "bg-surface text-muted border-border border-2 border-dashed")
	if r.Background() != s.Palette.Surface {
		t.Errorf("bg-surface = %v, want Palette.Surface", r.Background())
	}
	if r.TextColor() != s.Palette.TextMuted {
		t.Errorf("text-muted = %v, want Palette.TextMuted", r.TextColor())
	}
	if r.BorderColor() != s.Palette.Border {
		t.Errorf("border-border = %v, want Palette.Border", r.BorderColor())
	}
	if r.BorderWidth() != 2 || r.BorderStyle() != s.Dashed {
		t.Errorf("border-2 dashed = %v/%v", r.BorderWidth(), r.BorderStyle())
	}
	c := resolved(t, "bg-accent/50").Background()
	want := s.Palette.Accent.Alpha(0.5)
	if c != want {
		t.Errorf("bg-accent/50 = %v, want %v", c, want)
	}
	if c := resolved(t, "bg-[#ff0000]").Background(); c != s.RGB(255, 0, 0) {
		t.Errorf("bg-[#ff0000] = %v, want red", c)
	}
	if c := resolved(t, "text-primary").TextColor(); c != s.Palette.Accent {
		t.Errorf("text-primary = %v, want Accent", c)
	}
	if c := resolved(t, "bg-transparent").Background(); c != s.Transparent {
		t.Errorf("bg-transparent = %v, want Transparent", c)
	}
}

func TestTypography(t *testing.T) {
	r := resolved(t, "text-sm font-bold italic underline text-center leading-tight tracking-wide")
	if !near(r.FontSize(), 0.875*FontSize) {
		t.Errorf("text-sm = %v, want %v", r.FontSize(), 0.875*FontSize)
	}
	if r.FontWeight() != s.Bold {
		t.Errorf("font-bold = %v", r.FontWeight())
	}
	if !r.Italic() || !r.Underline() {
		t.Errorf("italic/underline = %v/%v", r.Italic(), r.Underline())
	}
	if r.TextAlign() != s.Center {
		t.Errorf("text-center = %v", r.TextAlign())
	}
	if !near(r.LineHeight(), 1.25) {
		t.Errorf("leading-tight = %v", r.LineHeight())
	}
	if !near(r.LetterSpacing(), 0.025*FontSize) {
		t.Errorf("tracking-wide = %v", r.LetterSpacing())
	}
	r = resolved(t, "truncate line-clamp-3 font-[550] not-italic no-underline")
	if !r.SingleLine() || r.MaxLines() != 3 || r.FontWeight() != 550 || r.Italic() || r.Underline() {
		t.Errorf("typography = singleLine %v maxLines %d weight %v italic %v underline %v",
			r.SingleLine(), r.MaxLines(), r.FontWeight(), r.Italic(), r.Underline())
	}
	if r := resolved(t, "leading-6"); !near(r.FixedLineHeight(), 24) {
		t.Errorf("leading-6 fixed = %v, want 24", r.FixedLineHeight())
	}
}

func TestLayout(t *testing.T) {
	r := resolved(t, "flex-row flex-wrap items-center justify-between flex-1 grow-2 shrink-0")
	if r.Direction() != s.Horizontal || !r.Wrap() || r.Align() != s.Center || r.Justify() != s.SpaceBetween {
		t.Errorf("flex = direction %v wrap %v align %v justify %v", r.Direction(), r.Wrap(), r.Align(), r.Justify())
	}
	if r.Grow() != 2 || !r.NoShrink() || r.Shrink() != 0 {
		t.Errorf("flex grow/shrink = %v/%v/%v", r.Grow(), r.NoShrink(), r.Shrink())
	}
	r = resolved(t, "absolute top-2 left-1/2 -bottom-1 inset-x-4")
	if r.Position() != s.Absolute {
		t.Errorf("position = %v, want Absolute", r.Position())
	}
	if r.Top() != s.Px(8) || r.Left() != s.Px(16) || r.Right() != s.Px(16) {
		t.Errorf("insets = top %v left %v right %v", r.Top(), r.Left(), r.Right())
	}
	if r.Bottom() != s.Offset(-4) {
		t.Errorf("-bottom-1 = %v, want Offset(-4)", r.Bottom())
	}
	r = resolved(t, "overflow-hidden relative")
	if r.Overflow() != s.Clip || r.Position() != s.Relative {
		t.Errorf("overflow/position = %v/%v", r.Overflow(), r.Position())
	}
	r = resolved(t, "aspect-video")
	if !near(r.AspectRatio(), 16.0/9.0) {
		t.Errorf("aspect-video = %v", r.AspectRatio())
	}
	r = resolved(t, "grid-cols-3 col-span-2")
	if r.Columns().Len() != 3 || r.ColumnSpan() != 2 {
		t.Errorf("grid = %d cols, span %d; want 3 and 2", r.Columns().Len(), r.ColumnSpan())
	}
}

func TestEffectsAndRadius(t *testing.T) {
	if v, ok := resolved(t, "opacity-50").Opacity(); !ok || v != 0.5 {
		t.Errorf("opacity-50 = %v/%v, want 0.5", v, ok)
	}
	if r := resolved(t, "cursor-pointer"); r.Cursor() != s.CursorPointer {
		t.Errorf("cursor-pointer = %v", r.Cursor())
	}
	if r := resolved(t, "rounded-md"); r.Radius() != Radius {
		t.Errorf("rounded-md = %v, want Radius %v", r.Radius(), Radius)
	}
	if r := resolved(t, "rounded-none"); r.Radius() != 0 {
		t.Errorf("rounded-none = %v", r.Radius())
	}
	if r := resolved(t, "rounded-lg"); r.Radius() != Radius+2 {
		t.Errorf("rounded-lg = %v, want %v", r.Radius(), Radius+2)
	}
	if r := resolved(t, "rounded-[10px]"); r.Radius() != 10 {
		t.Errorf("rounded-[10px] = %v", r.Radius())
	}
	for _, c := range []string{"rounded-t-lg", "rounded-tl-md", "rounded-b-none", "rounded-full"} {
		if _, err := Parse(c); err != nil {
			t.Errorf("Parse(%q): %v", c, err)
		}
	}
	if _, err := Parse("shadow-md shadow-none shadow-2xl"); err != nil {
		t.Errorf("shadows: %v", err)
	}
}

func TestStaticVariants(t *testing.T) {
	attr, err := Parse("bg-surface hover:bg-accent hover:text-white focus:border-accent")
	if err != nil {
		t.Fatal(err)
	}
	// Resolve handles state attributes as constants; the base still
	// carries Background and the state wrappers are present in the attrs.
	if b := s.Resolve(attr).Background(); b != s.Palette.Surface {
		t.Fatalf("base background = %v", b)
	}
	if attr == (s.Attr{}) {
		t.Fatal("variants produced no attributes")
	}
}

func TestErrors(t *testing.T) {
	for _, c := range []string{
		"p-", "p-4x", "bg-nope", "hover:focus:bg-surface", "unknown:bg-surface",
		"p-4 hover:bg-nope", "-p-4", "-auto", "w-[-2px]", "border-3",
	} {
		if _, err := Parse(c); err == nil {
			t.Errorf("Parse(%q) = nil error, want error", c)
		}
	}
	for _, c := range []string{"", "   ", "flex", "flex-row", "inline-flex", "grid"} {
		attr, err := Parse(c)
		if err != nil {
			t.Errorf("Parse(%q): %v", c, err)
		}
		if c == "" || strings.TrimSpace(c) == "" {
			if attr != (s.Attr{}) {
				t.Errorf("Parse(%q) = non-zero Attr", c)
			}
		}
	}
}

func TestClassVariantsPixels(t *testing.T) {
	view := func() {
		ui.Box().Label("swatch").Style(Attrs("w-10 h-10 bg-surface hover:bg-accent"))
	}
	tt := ui.NewTester(view, 120, 120)
	r, ok := tt.Find("swatch")
	if !ok {
		t.Fatal("swatch not found")
	}
	px := func() [3]uint8 {
		img := tt.Image()
		c := img.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
		return [3]uint8{c.R, c.G, c.B}
	}
	before := px()
	if err := tt.Hover("swatch"); err != nil {
		t.Fatal(err)
	}
	after := px()
	if before == after {
		t.Fatalf("hover did not change the background: %v -> %v", before, after)
	}
}
