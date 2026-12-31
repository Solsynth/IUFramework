// Animations is IUF's animation showcase: Apple-style springs, Material 3
// and IBM Carbon easing curves, asymmetric enter/exit timing, layout
// gliding, shared elements, a choreographed timeline, and velocity-aware
// drag to snap.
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

const (
	windowW, windowH = 820, 740

	// Track geometry for the motion language comparison. overshootRoom
	// leaves visible space past the target tick so bouncy springs and Back
	// curves show their overshoot without leaving the pill.
	trackW        = 220
	trackH        = 22
	dotSize       = 14
	trackPad      = 4
	overshootRoom = 24
	trackStart    = trackPad
	trackTravel   = trackW - dotSize - trackPad*2 - overshootRoom
	targetTickX   = trackStart + trackTravel + dotSize/2 - 1
)

type motionSpec struct {
	group string
	name  string
	meta  string
	anim  ui.Animation
}

var comparisonSpecs = []motionSpec{
	// Apple HIG-inspired springs (duration is the undamped period).
	{group: "Apple (Springs)", name: "Smooth", meta: "320ms · b=0.00", anim: ui.SmoothSpring(320 * time.Millisecond)},
	{group: "Apple (Springs)", name: "Snappy", meta: "320ms · b=0.15", anim: ui.SnappySpring(320 * time.Millisecond)},
	{group: "Apple (Springs)", name: "Bouncy", meta: "420ms · b=0.30", anim: ui.BouncySpring(420 * time.Millisecond)},
	// Material Design 3 easing + duration pairings.
	{group: "Material 3 (Curves)", name: "Emphasized Decel", meta: "400ms · enter", anim: ui.Animation{Duration: 400 * time.Millisecond, Ease: ui.EaseM3EmphasizedDecelerate}},
	{group: "Material 3 (Curves)", name: "Standard", meta: "300ms · utility", anim: ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseM3Standard}},
	{group: "Material 3 (Curves)", name: "Emphasized Accel", meta: "200ms · exit", anim: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseM3EmphasizedAccelerate}},
	// IBM Carbon Productive & Expressive curves.
	{group: "IBM Carbon (Curves)", name: "Productive Std", meta: "240ms · crisp", anim: ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseCarbonProductiveStandard}},
	{group: "IBM Carbon (Curves)", name: "Productive Enter", meta: "240ms · enter", anim: ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseCarbonProductiveEntrance}},
	{group: "IBM Carbon (Curves)", name: "Expressive Enter", meta: "400ms · hero", anim: ui.Animation{Duration: 400 * time.Millisecond, Ease: ui.EaseCarbonExpressiveEntrance}},
}

// app holds the window's state: what the buttons set and the animated
// values and timeline the view makes.
type app struct {
	shown *ui.Signal[bool]
	rows  *ui.Signal[[]int]
	big   *ui.Signal[bool]
	drag  *ui.Signal[ui.Point]

	prog [9]*ui.Animated
	tl   *ui.Timeline
}

func newApp() *app {
	return &app{
		shown: ui.NewSignal(false),
		rows:  ui.NewSignalFunc([]int{1, 2, 3}, slices.Equal),
		big:   ui.NewSignal(false),
		drag:  ui.NewSignal(ui.Point{}),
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
	sub      = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	bodyTA   = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	cardBase = s.Of(s.Width(148), s.Height(82), s.Radius(12), s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center), s.Gap(4))
	rowBase  = s.Of(s.Width(s.Fill), s.Padding(10, 12), s.Radius(10), s.Background(s.Palette.Surface), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10))
	fillS    = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	dotBase  = s.Of(s.Width(dotSize), s.Height(dotSize), s.Radius(dotSize/2), s.Background(s.Palette.Accent))
	trackBg  = s.Of(s.Width(trackW), s.Height(trackH), s.Background(s.Palette.Surface), s.Radius(trackH/2))
	tickMark = s.Of(s.Position(s.Absolute), s.Left(targetTickX), s.Top(4), s.Width(2), s.Height(trackH-8), s.Radius(1), s.Background(s.Palette.Border))
)

func (a *app) view() {
	// Choreographed intro timeline: a restrained M3 emphasized slide-in
	// paired with a quick fade, then four dots stagger in while the card
	// is still settling so the motion reads as one continuous gesture.
	tl := ui.NewTimeline(ui.TimelineOptions{})
	a.tl = tl
	slide := tl.Tween(ui.Tween{From: -24, To: 0, Duration: 380 * time.Millisecond, Ease: ui.EaseM3EmphasizedDecelerate})
	fade := tl.Tween(ui.Tween{From: 0, To: 1, Duration: 240 * time.Millisecond, Ease: ui.EaseOutQuad})
	tl.Label("dots", ui.AtTime(140*time.Millisecond))
	var dots [4]*ui.Memo[float32]
	for i := range dots {
		dots[i] = tl.Tween(ui.Tween{From: 0, To: 1, Duration: 220 * time.Millisecond, Ease: ui.EaseOutBack},
			ui.AtLabel("dots", time.Duration(i)*60*time.Millisecond))
	}

	// Nine animated values racing across Apple, Material 3, and Carbon.
	for i, spec := range comparisonSpecs {
		a.prog[i] = ui.NewAnimated(0, spec.anim)
	}

	// Micro-interaction spring presets tuned for hover/press response,
	// quicker than the 500ms SwiftUI default period.
	cardSprings := []struct {
		name string
		meta string
		anim ui.Animation
	}{
		{"Smooth", "280ms · bounce 0.00", ui.SmoothSpring(280 * time.Millisecond)},
		{"Snappy", "280ms · bounce 0.15", ui.SnappySpring(280 * time.Millisecond)},
		{"Bouncy", "380ms · bounce 0.30", ui.BouncySpring(380 * time.Millisecond)},
	}

	ui.ScrollView().Style(fillS, s.Background(s.Palette.Background)).Children(func() {
		ui.Column().Style(s.Padding(24), s.Gap(24), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("IUF Animations").Style(title)
				ui.Text("Physics-first motion inspired by Apple HIG, alongside Material 3 and IBM Carbon curves.").Style(bodyTA)
			})

			// 1. Hover and press transitions, tuned for micro-interactions.
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Transitions & springs").Style(heading)
					ui.Text("Hover or press each card. Short spring periods keep micro-interactions crisp and interruptible.").Style(sub)
				})
				ui.Row().Style(s.Gap(16)).Children(func() {
					for _, sp := range cardSprings {
						ui.Box().Style(cardBase,
							s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-3), s.Scale(1.03)),
							s.Pressed(s.Scale(0.97)),
							ui.Animate(&ui.Transition{Animation: sp.anim, Pose: true, Colors: true, Shadow: true}),
						).Children(func() {
							ui.Text(sp.name).Style(s.FontSize(14), s.FontWeight(s.Bold))
							ui.Text(sp.meta).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						})
					}
				})
			})

			// 2. Asymmetric enter and exit: snappy arrival, faster exit.
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Entering & leaving").Style(heading)
					ui.Text("Enters with a 320ms snappy spring; exits faster in 180ms using M3 emphasized accelerate.").Style(sub)
				})
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					ui.Button("Toggle panel").OnClick(func() { a.shown.Set(!a.shown.Peek()) })
					ui.Show(a.shown, func() {
						ui.Box().Style(s.Padding(10, 14), s.Radius(10), s.Background(s.Palette.Accent),
							ui.Animate(&ui.Transition{
								Animation:    ui.SnappySpring(320 * time.Millisecond),
								ExitDuration: 180 * time.Millisecond,
								ExitEase:     ui.EaseM3EmphasizedAccelerate,
							}),
							s.Enter(s.Opacity(0), s.Y(10), s.Scale(0.96)),
							s.Exit(s.Opacity(0), s.Y(-6), s.Scale(0.98))).Children(func() {
							ui.Text("Panel shown").Style(s.TextColor(s.Palette.AccentText), s.FontWeight(s.Bold))
						})
					})
				})
			})

			// 3. Rows that glide to their new places when reordered.
			// AnimatedView scopes a 350ms smooth spring to every child inside
			// it, so each row glides without per-row ui.Animate boilerplate.
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Layout animation").Style(heading)
					ui.Text("Wrapped in ui.AnimatedView(SmoothSpring(350ms))—rows glide automatically.").Style(sub)
				})
				ui.Button("Reverse").OnClick(func() {
					cur := a.rows.Peek()
					next := make([]int, len(cur))
					for i, v := range cur {
						next[len(cur)-1-i] = v
					}
					a.rows.Set(next)
				})
				ui.AnimatedView(ui.SmoothSpring(350 * time.Millisecond)).Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
					ui.For(a.rows, func(i int) int { return i }, func(i int) {
						ui.Box().Style(rowBase).Children(func() {
							ui.Text(fmt.Sprintf("0%d", i)).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
							ui.Text(fmt.Sprintf("Row %d", i)).Style(s.FontSize(13))
						})
					})
				})
			})

			// 4. A shared element inside AnimatedView: the wrapper height,
			// layout, and surroundings all spring together in sync without
			// manually opting the parent container into Height: true.
			photoAnim := ui.SnappySpring(400 * time.Millisecond)
			ui.AnimatedView(photoAnim).Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Shared element (AnimatedView)").Style(heading)
					ui.Text("One AnimatedView wraps the section so the photo morph and surrounding height stay in sync.").Style(sub)
				})
				ui.Button("Open photo").OnClick(func() { a.big.Set(!a.big.Peek()) })
				ui.Box().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
					ui.Show(a.big,
						func() {
							ui.Box().Style(s.Width(240), s.Height(148), s.Radius(16), s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center),
								ui.Animate(&ui.Transition{Animation: photoAnim, Match: photoKey{}, Fly: true})).Children(func() {
								ui.Text("Photo").Style(s.TextColor(s.Palette.AccentText), s.FontWeight(s.Bold))
							})
						},
						func() {
							ui.Box().Style(s.Width(64), s.Height(42), s.Radius(8), s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center),
								ui.Animate(&ui.Transition{Animation: photoAnim, Match: photoKey{}, Fly: true})).Children(func() {
								ui.Text("Photo").Style(s.FontSize(10), s.TextColor(s.Palette.AccentText))
							})
						},
					)
				})
			})

			// 5. Side-by-side comparison: Apple vs Material 3 vs IBM Carbon.
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Gap(2)).Children(func() {
						ui.Text("Motion language comparison").Style(heading)
						ui.Text("Each dot lands on the vertical target tick; space to the right reveals overshoot.").Style(sub)
					})
					ui.Button("Play comparison").OnClick(func() {
						for _, x := range a.prog {
							x.Jump(0)
							x.Set(trackTravel)
						}
					})
				})
				ui.Row().Style(s.Gap(20), s.Align(s.Start)).Children(func() {
					groups := []string{"Apple (Springs)", "Material 3 (Curves)", "IBM Carbon (Curves)"}
					for _, group := range groups {
						g := group
						ui.Column().Style(s.Gap(10)).Children(func() {
							ui.Text(g).Style(s.FontSize(12), s.FontWeight(s.Bold))
							for i, spec := range comparisonSpecs {
								if spec.group != g {
									continue
								}
								idx, sp := i, spec
								ui.Column().Style(s.Width(trackW), s.Gap(4)).Children(func() {
									ui.Row().Style(s.Width(trackW), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
										ui.Text(sp.name).Style(s.FontSize(11), s.FontWeight(s.Bold))
										ui.Text(sp.meta).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
									})
									ui.Box().Style(trackBg).Children(func() {
										ui.Box().Style(tickMark)
										ui.Box().Style(s.Position(s.Absolute), s.Top((trackH-dotSize)/2), s.Dynamic(func() s.Attr {
											return s.Of(dotBase, s.X(trackStart+a.prog[idx].Get()))
										}))
									})
								})
							}
						})
					}
				})
			})

			// 6. A timeline: subtle slide + fade, overlapping staggered dots.
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Timeline").Style(heading)
					ui.Text("Short 24px emphasized slide paired with a fade and overlapping staggered dots.").Style(sub)
				})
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

			// 7. Dragging with a velocity-aware spring to the nearest snap notch.
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Drag to snap").Style(heading)
					ui.Text("Release with momentum; a 320ms snappy spring carries velocity to the nearest notch.").Style(sub)
				})
				ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(6), s.Height(110), s.Radius(3), s.Background(s.Palette.Surface)).Children(func() {
						for _, ny := range []float32{12, 52, 92} {
							ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(ny), s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Palette.Border))
						}
					})
					ui.Box().Style(s.Padding(10, 14), s.Radius(10), s.Background(s.Palette.Surface), s.Width(200),
						s.Dynamic(func() s.Attr { p := a.drag.Get(); return s.Of(s.X(p.X), s.Y(p.Y)) })).Draggable(a.drag, ui.DraggableOptions{
						Axis:      s.Vertical,
						Bounds:    &ui.Rect{Y: -40, H: 80},
						Snap:      ui.Nearest(ui.Point{Y: -40}, ui.Point{}, ui.Point{Y: 40}),
						Animation: ui.SnappySpring(320 * time.Millisecond),
					}).Children(func() {
						ui.Text("Drag me up or down").Style(s.FontSize(13))
					})
				})
			})
		})
	})
}
