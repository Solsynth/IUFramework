// Animations is IUF's animation showcase: implicit style transitions and
// springs, entering and leaving, rows that glide when reordered, shared
// elements, easing presets, keyframes, a timeline and dragging with snap.
//
//	go run ./examples/animations
package main

import (
	"fmt"
	"log"
	"slices"
	"time"

	"src.solsynth.dev/islandui/iuf"
	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

const windowW, windowH = 760, 640

// app holds the window's state: what the buttons set and the animated
// values and timeline the view makes.
type app struct {
	shown  *ui.Signal[bool]
	rows   *ui.Signal[[]int]
	big    *ui.Signal[bool]
	drag   *ui.Signal[ui.Point]
	shownP *ui.Signal[int]

	prog [3]*ui.Animated
	tl   *ui.Timeline
}

func newApp() *app {
	return &app{
		shown:  ui.NewSignal(false),
		rows:   ui.NewSignalFunc([]int{1, 2, 3}, slices.Equal),
		big:    ui.NewSignal(false),
		drag:   ui.NewSignal(ui.Point{}),
		shownP: ui.NewSignal(0),
	}
}

func main() {
	a := newApp()
	iuf.App.WhenReady(func() {
		iuf.NewWindow(iuf.WindowOptions{
			Title:   "IUF Animations",
			Width:   windowW,
			Height:  windowH,
			Content: ui.View(a.view),
		})
	})
	if err := iuf.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// photoKey is the Match identity the thumbnail and the large photo share.
type photoKey struct{}

var (
	title    = s.Of(s.FontSize(24), s.FontWeight(s.Bold))
	heading  = s.Of(s.FontSize(15), s.FontWeight(s.Bold))
	bodyTA   = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	cardBase = s.Of(s.Width(120), s.Height(76), s.Radius(12), s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center))
	rowBase  = s.Of(s.Width(s.Fill), s.Padding(10, 12), s.Radius(10), s.Background(s.Palette.Surface), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	fillS    = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	dotBase  = s.Of(s.Width(14), s.Height(14), s.Radius(7), s.Background(s.Palette.Accent))
)

func (a *app) view() {
	// One timeline drives the intro: the panel slides in from the left as
	// it fades in, then four dots pop in one after another.
	tl := ui.NewTimeline(ui.TimelineOptions{})
	a.tl = tl
	slide := tl.Tween(ui.Tween{From: -260, To: 0, Duration: 420 * time.Millisecond, Ease: ui.EaseOutBack})
	fade := tl.Tween(ui.Tween{From: 0.2, To: 1, Duration: 260 * time.Millisecond})
	tl.Label("dots", ui.AtTime(420*time.Millisecond))
	var dots [4]*ui.Memo[float32]
	for i := range dots {
		dots[i] = tl.Tween(ui.Tween{From: 0, To: 1, Duration: 220 * time.Millisecond, Ease: ui.EaseOutBack},
			ui.AtLabel("dots", time.Duration(i)*80*time.Millisecond))
	}

	// Three values on the same target, one per easing preset.
	a.prog[0] = ui.NewAnimated(0, ui.Animation{Duration: 420 * time.Millisecond, Ease: ui.EaseOutBack})
	a.prog[1] = ui.NewAnimated(0, ui.Animation{Duration: 420 * time.Millisecond, Ease: ui.EaseOutExpo})
	a.prog[2] = ui.NewAnimated(0, ui.Animation{Duration: 420 * time.Millisecond, Ease: ui.EaseOutCubic})

	ui.ScrollView().Style(fillS, s.Background(s.Palette.Background)).Children(func() {
		ui.Column().Style(s.Padding(24), s.Gap(22), s.Width(s.Fill)).Children(func() {
			ui.Text("IUF Animations").Style(title)
			ui.Text("Transitions, springs, shared elements, easings, timelines and drag: all stepped on the window's frame clock.").Style(bodyTA)

			// 1. Hover and press transitions, one per spring preset.
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Text("Transitions & springs").Style(heading)
				ui.Row().Style(s.Gap(16)).Children(func() {
					for i, name := range []string{"Smooth", "Snappy", "Bouncy"} {
						anim := []ui.Animation{ui.Smooth, ui.Snappy, ui.Bouncy}[i]
						ui.Box().Style(cardBase,
							s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-4), s.Scale(1.04)),
							s.Pressed(s.Scale(0.96)),
							ui.Animate(&ui.Transition{Animation: anim, Pose: true, Colors: true, Shadow: true}),
						).Children(func() { ui.Text(name) })
					}
				})
			})

			// 2. Entering and leaving.
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Text("Entering & leaving").Style(heading)
				ui.Button("Toggle panel").OnClick(func() { a.shown.Set(!a.shown.Peek()) })
				ui.Show(a.shown, func() {
					ui.Box().Style(s.Padding(12, 14), s.Radius(10), s.Background(s.Palette.Accent),
						ui.Animate(&ui.Transition{Animation: ui.Snappy}),
						s.Enter(s.Opacity(0), s.Y(12), s.Scale(0.94)),
						s.Exit(s.Opacity(0), s.Y(-8))).Children(func() {
						ui.Text("Panel shown").Style(s.TextColor(s.Palette.AccentText))
					})
				})
			})

			// 3. Rows that glide to their new places when reordered.
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Text("Layout animation").Style(heading)
				ui.Button("Reverse").OnClick(func() {
					cur := a.rows.Peek()
					next := make([]int, len(cur))
					for i, v := range cur {
						next[len(cur)-1-i] = v
					}
					a.rows.Set(next)
				})
				ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
					ui.For(a.rows, func(i int) int { return i }, func(i int) {
						ui.Box().Style(rowBase, ui.Animate(&ui.Transition{Animation: ui.Smooth, Position: true})).Children(func() {
							ui.Text(fmt.Sprintf("Row %d", i)).Style(s.FontSize(13))
						})
					})
				})
			})

			// 4. A shared element: the thumbnail flies into the big photo.
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Text("Shared element").Style(heading)
				ui.Button("Open photo").OnClick(func() { a.big.Set(!a.big.Peek()) })
				ui.Show(a.big,
					func() {
						ui.Box().Style(s.Width(220), s.Height(140), s.Radius(16), s.Background(s.Palette.Accent),
							ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: photoKey{}, Fly: true})).Children(func() {
							ui.Text("Photo").Style(s.TextColor(s.Palette.AccentText), s.FontWeight(s.Bold))
						})
					},
					func() {
						ui.Box().Style(s.Width(64), s.Height(40), s.Radius(8), s.Background(s.Palette.Accent),
							ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: photoKey{}, Fly: true})).Children(func() {
							ui.Text("Photo").Style(s.FontSize(10), s.TextColor(s.Palette.AccentText))
						})
					},
				)
			})

			// 5. Easing presets side by side.
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Text("Easing presets").Style(heading)
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Button("Play easings").OnClick(func() {
						for _, x := range a.prog {
							x.Jump(0)
							x.Set(200)
						}
					})
					for i, name := range []string{"EaseOutBack", "EaseOutExpo", "EaseOutCubic"} {
						idx, label := i, name
						ui.Column().Style(s.Width(170), s.Gap(4)).Children(func() {
							ui.Text(label).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							ui.Box().Style(s.Width(170), s.Height(20), s.Background(s.Palette.Surface), s.Radius(10)).Children(func() {
								ui.Box().Style(s.Dynamic(func() s.Attr {
									return s.Of(dotBase, s.X(a.prog[idx].Get()), s.Y(3))
								}))
							})
						})
					}
				})
			})

			// 6. A timeline: the card slides in, its rows follow one by one.
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Text("Timeline").Style(heading)
				ui.Button("Replay intro").OnClick(func() { tl.Restart() })
				ui.Box().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Padding(14), s.Radius(12), s.Background(s.Palette.Surface), s.Width(300), s.Gap(8),
						s.X(slide.Get()), s.Opacity(fade.Get()))
				})).Children(func() {
					ui.Text("Sliding card").Style(s.FontSize(14), s.FontWeight(s.Bold))
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						for i := range dots {
							ui.Box().Style(s.Dynamic(func() s.Attr {
								return s.Of(dotBase, s.Scale(dots[i].Get()), s.Opacity(dots[i].Get()))
							}))
						}
					})
				})
			})

			// 7. Dragging with a spring back to the nearest snap point.
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Text("Drag to snap").Style(heading)
				ui.Box().Style(s.Padding(10, 12), s.Radius(10), s.Background(s.Palette.Surface), s.Width(200),
					s.Dynamic(func() s.Attr { p := a.drag.Get(); return s.Of(s.X(p.X), s.Y(p.Y)) })).Draggable(a.drag, ui.DraggableOptions{
					Axis:   s.Vertical,
					Bounds: &ui.Rect{Y: -40, H: 80},
					Snap:   ui.Nearest(ui.Point{Y: -40}, ui.Point{}, ui.Point{Y: 40}),
				}).Children(func() {
					ui.Text("Drag me up or down").Style(s.FontSize(13))
				})
			})
		})
	})
}
