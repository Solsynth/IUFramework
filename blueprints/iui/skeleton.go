package iui

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// SkeletonVariant is the shape a LoadingSkeleton draws.
type SkeletonVariant uint8

const (
	SkeletonColumns SkeletonVariant = iota
	SkeletonRows
	SkeletonFeed
)

// SkeletonOptions configures a LoadingSkeleton.
type SkeletonOptions struct {
	Rows    int
	Columns []float32
	Height  float32
	Rules   bool
	Header  bool
	Variant SkeletonVariant
	Compact bool
}

// LoadingSkeleton is the shape of content that is about to render: column
// bars for a table, rows for a list, or feed cards. It carries no text and
// assistive technology ignores it.
func LoadingSkeleton(opts ...SkeletonOptions) ui.Element {
	o := SkeletonOptions{Rows: 4, Columns: []float32{3, 2}, Height: 12, Rules: true}
	if len(opts) > 0 {
		o = opts[0]
		if o.Rows <= 0 {
			o.Rows = 4
		}
		if len(o.Columns) == 0 {
			o.Columns = []float32{3, 2}
		}
		if o.Height <= 0 {
			o.Height = 12
		}
	}
	pulse := ui.Loop(1400*time.Millisecond, ui.EaseInOut)
	opacity := func() float32 { return 0.5 + 0.5*pulse.Get() }
	bar := func(h float32) ui.Element {
		return ui.Box().Style(s.Of(
			s.Height(h), s.Radius(RadiusChip), s.Background(Base300.Alpha(0.70)),
			s.Opacity(opacity),
		))
	}
	root := ui.Column().BaseStyle(s.Of(
		s.Width(s.Fill), s.Font(FontSans),
	)).Role(ui.RoleNone)
	if o.Compact {
		root.Style(s.MinHeight(128), s.Justify(s.Center))
	}
	root.Children(func() {
		switch o.Variant {
		case SkeletonFeed:
			cards := ui.Column().Style(s.Width(s.Fill), s.Gap(12))
			cards.Children(func() {
				for i := range o.Rows {
					card := ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Padding(16))
					if o.Rules {
						card.Style(s.Radius(RadiusCard), s.Background(Raised))
					}
					card.Children(func() {
						avatar := bar(36)
						avatar.Style(s.Width(36), s.Radius(18), s.NoShrink(true))
						body := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(10))
						body.Children(func() {
							top := ui.Row().Style(s.Gap(8), s.Align(s.Center))
							top.Children(func() {
								a := bar(10)
								a.Style(s.Width(112))
								b := bar(10)
								b.Style(s.Width(64))
							})
							pct := float32(68 + ((i+1)*7)%27)
							line := bar(8)
							line.Style(s.Width(s.Percent(pct)))
							half := bar(8)
							half.Style(s.Width(s.Percent(50)))
						})
					})
				}
			})
		case SkeletonRows:
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(6))
			list.Children(func() {
				for range o.Rows {
					row := ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12, 8))
					if o.Rules {
						row.Style(s.Radius(RadiusChip), s.Background(Raised))
					}
					row.Children(func() {
						top := ui.Row().Style(s.Gap(8), s.Align(s.Center))
						top.Children(func() {
							title := bar(12)
							title.Style(s.Width(128))
							chip := bar(16)
							chip.Style(s.Width(56))
						})
						line := bar(8)
						line.Style(s.Width(s.Fill), s.MaxWidth(448))
						short := bar(8)
						short.Style(s.Width(96))
					})
				}
			})
		default:
			// A table of column bars.
			var total float32 = 1
			for _, w := range o.Columns {
				total += w
			}
			if o.Header {
				head := ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.PaddingBottom(8), s.PaddingX(12))
				head.Children(func() {
					for _, w := range o.Columns {
						h := bar(8)
						h.Style(s.Grow(w / total))
					}
				})
			}
			rows := ui.Column().Style(s.Width(s.Fill), s.Gap(6))
			rows.Children(func() {
				for range o.Rows {
					row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16), s.Padding(12, 12))
					if o.Rules {
						row.Style(s.Radius(RadiusChip), s.Background(Raised))
					}
					row.Children(func() {
						for _, w := range o.Columns {
							b := bar(o.Height)
							b.Style(s.Grow(max(w, float32(0.01)) / total))
						}
					})
				}
			})
		}
	})
	return root
}
