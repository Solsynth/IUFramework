package iui

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
	"src.solsynth.dev/islandui/iuf/ui/netimage"
)

// viewMotion is the Lightbox's programmatic transform: its zoom and
// rotate buttons, the keyboard and double-tap head for their target over
// IslandUI's base duration, while pinch, the wheel and the pointer move
// it at once.
var viewMotion = ui.Animation{Duration: DurationBase, Ease: EaseOut}

// LightboxItem is one picture shown in a Lightbox.
type LightboxItem struct {
	// URL is the picture's address, as Solian's drive file URL.
	URL string
	// Title is the name shown in the top bar; empty shows Image.
	Title string
	// Blurhash is the picture's BlurHash placeholder, if it has one.
	Blurhash string
	// Width and Height are the picture's dimensions, when known; they shape
	// the loading box so its placeholder does not stretch across the stage.
	Width, Height float64
	// Meta is extra information after the counter, as "Image · 1.2 MB".
	Meta string
}

// LightboxState says what a Lightbox shows while open.
type LightboxState struct {
	Items []LightboxItem
	Index int
}

// LightboxLabels are the Lightbox's control labels, from the app's locale.
type LightboxLabels struct {
	Close, Previous, Next          string
	ZoomIn, ZoomOut                string
	RotateLeft, RotateRight, Reset string
	Image                          string
}

// LightboxOptions configures a Lightbox.
type LightboxOptions struct {
	// Labels name its controls and the fallback picture title.
	Labels LightboxLabels
	// TopInset is the room the window's title bar takes at the top, in DIPs,
	// so the top bar stays clear of it; the system's safe area is added over
	// it.
	TopInset float32
}

// Lightbox shows the picture at state.Index over the whole window while state
// is not nil, as Solian's CloudFileLightbox: a near-black stage, a picture
// fitted inside it that zooms, pans, turns and swipes to the next picture, and
// the top bar with the picture's name, counter and details. Hovering or
// clicking reveals the controls, which fade after three seconds; Escape,
// arrows, +/-, R and 0 work from the keyboard, and clicking an edge arrow,
// the bottom pill's buttons or the picture itself works with the pointer.
// Closing sets state to nil.
func Lightbox(state *ui.Signal[*LightboxState], o LightboxOptions) {
	labels := o.Labels
	if labels.Close == "" {
		labels.Close = "Close"
	}
	if labels.Previous == "" {
		labels.Previous = "Previous"
	}
	if labels.Next == "" {
		labels.Next = "Next"
	}
	if labels.ZoomIn == "" {
		labels.ZoomIn = "Zoom in"
	}
	if labels.ZoomOut == "" {
		labels.ZoomOut = "Zoom out"
	}
	if labels.RotateLeft == "" {
		labels.RotateLeft = "Rotate left"
	}
	if labels.RotateRight == "" {
		labels.RotateRight = "Rotate right"
	}
	if labels.Reset == "" {
		labels.Reset = "Reset view"
	}
	if labels.Image == "" {
		labels.Image = "Image"
	}

	ui.Show(func() bool { return state.Get() != nil }, func() {
		st := state.Peek()
		if st == nil || len(st.Items) == 0 {
			return
		}
		items := st.Items
		start := st.Index
		if start < 0 || start >= len(items) {
			start = 0
		}

		c := ui.Current()
		safe := c.SafeArea()
		topInset := func() float32 {
			top := o.TopInset
			if st := safe.Get().Top; st > top {
				top = st
			}
			return top
		}
		idx := ui.NewSignal(start)
		// The picture's scale, pan and turn. A programmatic change heads
		// for its target over viewMotion; a gesture jumps straight to its
		// value, so the next one starts from what the picture shows.
		viewScale := ui.NewAnimated(1, viewMotion)
		viewX := ui.NewAnimated(0, viewMotion)
		viewY := ui.NewAnimated(0, viewMotion)
		viewAngle := ui.NewAnimated(0, viewMotion)
		rest := viewTransform{scale: 1}
		view := func() viewTransform {
			return viewTransform{
				scale: viewScale.Peek(),
				x:     viewX.Peek(),
				y:     viewY.Peek(),
				angle: viewAngle.Peek(),
			}
		}
		// show puts the picture at t. A programmatic change heads there
		// over viewMotion; a gesture's follows the pointer at once.
		show := func(t viewTransform, animated bool) {
			if animated {
				viewScale.Set(t.scale)
				viewX.Set(t.x)
				viewY.Set(t.y)
				viewAngle.Set(t.angle)
			} else {
				viewScale.Jump(t.scale)
				viewX.Jump(t.x)
				viewY.Jump(t.y)
				viewAngle.Jump(t.angle)
			}
		}
		chrome := ui.NewSignal(true)

		closeView := func() { state.Set(nil) }
		var cancelTimer func()
		stopTimer := func() {
			if cancelTimer != nil {
				cancelTimer()
				cancelTimer = nil
			}
		}
		var dragging bool
		var restartTimer func()
		restartTimer = func() {
			stopTimer()
			if !chrome.Peek() {
				return
			}
			cancelTimer = c.After(3*time.Second, func() {
				cancelTimer = nil
				if dragging {
					restartTimer()
					return
				}
				if chrome.Peek() {
					chrome.Set(false)
				}
			})
		}
		ui.OnCleanup(stopTimer)

		reveal := func() {
			chrome.Set(true)
			restartTimer()
		}
		toggleChrome := func() {
			if chrome.Peek() {
				stopTimer()
				chrome.Set(false)
				return
			}
			reveal()
		}
		goTo := func(i int) {
			if i < 0 || i >= len(items) || i == idx.Peek() {
				return
			}
			idx.Set(i)
			show(rest, false)
			reveal()
		}
		var viewport ui.Element
		// zoomFrom scales the picture from t to v keeping the point
		// (px, py) of the viewport still, as a pinch or the wheel around
		// the pointer does.
		zoomFrom := func(t viewTransform, v, px, py float32, animated bool) {
			next := max(1, min(v, 4))
			if next == t.scale {
				if next <= 1 && (t.x != 0 || t.y != 0) {
					t.x, t.y = 0, 0
					show(t, animated)
				}
				return
			}
			b := viewport.Bounds()
			k := next / t.scale
			cx, cy := px-b.W/2, py-b.H/2
			t.x = cx - (cx-t.x)*k
			t.y = cy - (cy-t.y)*k
			t.scale = next
			if t.scale <= 1 {
				t.x, t.y = 0, 0
			} else {
				mx := b.W * (t.scale - 1) / 2
				my := b.H * (t.scale - 1) / 2
				t.x = max(-mx, min(t.x, mx))
				t.y = max(-my, min(t.y, my))
			}
			show(t, animated)
			reveal()
		}
		// zoomAt follows a gesture at once.
		zoomAt := func(v, px, py float32) {
			zoomFrom(view(), v, px, py, false)
		}
		// zoomBy scales the target, so quick taps add up while the
		// picture is still on its way there.
		zoomBy := func(d float32) {
			t := viewTransform{
				scale: viewScale.Target(),
				x:     viewX.Target(),
				y:     viewY.Target(),
				angle: viewAngle.Target(),
			}
			b := viewport.Bounds()
			zoomFrom(t, t.scale+d, b.W/2, b.H/2, true)
		}
		rotateBy := func(deg float32) {
			t := viewTransform{
				scale: viewScale.Target(),
				angle: viewAngle.Target() + deg,
			}
			show(t, true)
			reveal()
		}
		resetView := func() {
			t := rest
			// Turn the short way back to upright when already rotated.
			t.angle = float32(math.Round(float64(viewAngle.Target()/360))) * 360
			show(t, true)
			reveal()
		}

		// Preload the neighbours so swiping to them shows at once.
		urls := make([]string, 0, len(items))
		for _, it := range items {
			if it.URL != "" {
				urls = append(urls, it.URL)
			}
		}
		if len(urls) > 0 {
			netimage.Preload(urls...)
		}

		itemAt := func(i int) LightboxItem {
			if i < 0 || i >= len(items) {
				return LightboxItem{}
			}
			return items[i]
		}
		titleAt := func(i int) string {
			it := itemAt(i)
			if t := strings.TrimSpace(it.Title); t != "" {
				return t
			}
			return labels.Image
		}
		metaAt := func(i int) string {
			var parts []string
			if len(items) > 1 {
				parts = append(parts, fmt.Sprintf("%d / %d", i+1, len(items)))
			}
			if m := strings.TrimSpace(itemAt(i).Meta); m != "" {
				parts = append(parts, m)
			}
			return strings.Join(parts, " · ")
		}

		ui.Overlay(func() {
			stage := ui.Box().Style(s.Of(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Background(MediaStageBg), s.Overflow(s.Clip), s.Font(FontSans),
				s.TextColor(MediaChromeFg),
				ui.Animate(&ui.Transition{
					Animation: ui.Animation{Duration: DurationBase, Ease: EaseOut},
					Opacity:   true, Pose: true,
					ExitDuration: DurationFast, ExitEase: EaseIn,
				}),
				s.Enter(s.Opacity(0), s.Scale(1.02)),
				s.Exit(s.Opacity(0), s.Scale(1.02)),
			)).Role(ui.RoleDialog).Label(labels.Image).Focusable().Modal().
				OverlayShortcut(0, ui.KeyEscape, closeView).
				OverlayShortcut(0, ui.KeyLeft, func() { goTo(idx.Peek() - 1) }).
				OverlayShortcut(0, ui.KeyRight, func() { goTo(idx.Peek() + 1) }).
				OverlayShortcut(0, ui.KeyEqual, func() { zoomBy(0.15) }).
				OverlayShortcut(ui.Shift, ui.KeyEqual, func() { zoomBy(0.15) }).
				OverlayShortcut(0, ui.KeyMinus, func() { zoomBy(-0.15) }).
				OverlayShortcut(0, ui.KeyR, func() { rotateBy(90) }).
				OverlayShortcut(0, ui.Key0, resetView)

			stage.Children(func() {
				viewport = ui.Box().Style(s.Of(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
					s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
				))
				viewport.OnPinch(func(p ui.Pinch) {
					zoomAt(viewScale.Peek()*p.Scale, p.X, p.Y)
				})
				viewport.OnScroll(func(ev ui.ScrollEvent) bool {
					if ev.DY == 0 {
						return false
					}
					factor := float32(math.Exp(-float64(ev.DY) * 0.0025))
					zoomAt(viewScale.Peek()*factor, ev.X, ev.Y)
					return true
				})
				var pressed bool
				var pressAt ui.Point
				var startT viewTransform
				var moved, doubleTapped bool
				viewport.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button != 0 {
							return
						}
						pressed = true
						pressAt = ev.Window
						// A press stops a zoom on its way where it shows,
						// so the drag starts from what is under the pointer.
						startT = view()
						show(startT, false)
						moved, doubleTapped = false, ev.Clicks == 2
						dragging = true
						if doubleTapped {
							if startT.scale > 1.001 {
								show(viewTransform{scale: 1, angle: startT.angle}, true)
							} else {
								show(viewTransform{scale: 2, angle: startT.angle}, true)
							}
							reveal()
						}
					case ui.PointerMove:
						if !pressed || doubleTapped {
							return
						}
						dx := ev.Window.X - pressAt.X
						dy := ev.Window.Y - pressAt.Y
						if !moved && math.Abs(float64(dx))+math.Abs(float64(dy)) > 3 {
							moved = true
						}
						if !moved {
							return
						}
						t := startT
						if startT.scale > 1.001 {
							t.x += dx
							t.y += dy
							b := viewport.Bounds()
							mx := b.W * (startT.scale - 1) / 2
							my := b.H * (startT.scale - 1) / 2
							t.x = max(-mx, min(t.x, mx))
							t.y = max(-my, min(t.y, my))
						} else {
							t.x, t.y = dx, dy
						}
						show(t, false)
					case ui.PointerRelease, ui.PointerCancel:
						if ev.Button != 0 || !pressed {
							return
						}
						pressed = false
						dragging = false
						if doubleTapped {
							doubleTapped = false
							restartTimer()
							return
						}
						dx := ev.Window.X - pressAt.X
						dy := ev.Window.Y - pressAt.Y
						switch {
						case ev.Kind == ui.PointerRelease && !moved && math.Abs(float64(dx)) < 6 && math.Abs(float64(dy)) < 6:
							toggleChrome()
						case startT.scale <= 1.001 && moved && math.Abs(float64(dx)) > math.Abs(float64(dy)) && math.Abs(float64(dx)) > 64:
							show(viewTransform{scale: 1, angle: startT.angle}, false)
							if dx < 0 {
								goTo(idx.Peek() + 1)
							} else {
								goTo(idx.Peek() - 1)
							}
						case startT.scale <= 1.001 && moved && dy > 96 && math.Abs(float64(dy)) > math.Abs(float64(dx)):
							closeView()
						default:
							if startT.scale <= 1.001 {
								show(viewTransform{scale: 1, angle: startT.angle}, false)
							} else {
								reveal()
							}
						}
					}
				})
				viewport.Children(func() {
					boxSize := viewport.Size()
					pictureSize := func() (float32, float32) {
						b := boxSize.Get()
						it := itemAt(idx.Get())
						if b.Width <= 0 || b.Height <= 0 {
							return 0, 0
						}
						if it.Width <= 0 || it.Height <= 0 {
							return b.Width, b.Height
						}
						ratio := float32(it.Width / it.Height)
						if b.Width/b.Height > ratio {
							return b.Height * ratio, b.Height
						}
						return b.Width, b.Width / ratio
					}
					imgBox := ui.Box().Style(s.Of(
						s.Width(func() float32 { w, _ := pictureSize(); return w }),
						s.Height(func() float32 { _, h := pictureSize(); return h }),
						ui.LivePose(ui.AnimatedPose{
							Scale:  viewScale,
							X:      viewX,
							Y:      viewY,
							Rotate: viewAngle,
						}),
					))
					imgBox.Children(func() {
						ui.Dynamic(func() {
							it := itemAt(idx.Get())
							pic := netimage.Image(it.URL, netimage.Options{
								Placeholder: s.RGBA(255, 255, 255, 0.06),
								Fit:         ui.Contain,
								MaxSide:     2048,
								Blurhash:    it.Blurhash,
							})
							pic.Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Label(titleAt(idx.Get()))
						})
					})
				})

				ui.Show(chrome.Get, func() {
					layer := ui.Box().Style(s.Of(
						s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
						ui.Animate(&ui.Transition{
							Animation:    ui.Animation{Duration: DurationBase, Ease: EaseOut},
							Opacity:      true,
							ExitDuration: DurationFast, ExitEase: EaseIn,
						}),
						s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
					)).PassThrough(true)
					layer.Children(func() {
						ui.Box().Style(s.Of(
							s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
							s.Height(func() float32 { return topInset() + 88 }),
							ui.GradientFill(ui.LinearGradient{
								Angle: 180,
								From:  s.RGBA(0, 0, 0, 0.68),
								To:    s.RGBA(0, 0, 0, 0),
							}),
						)).PassThrough(true)
						ui.Box().Style(s.Of(
							s.Position(s.Absolute), s.Bottom(0), s.Left(0), s.Right(0),
							s.Height(func() float32 { return safe.Get().Bottom + 104 }),
							ui.GradientFill(ui.LinearGradient{
								Angle: 0,
								From:  s.RGBA(0, 0, 0, 0.68),
								To:    s.RGBA(0, 0, 0, 0),
							}),
						)).PassThrough(true)

						edgeArrow := func(label string, icon Icon, atEnd bool, show func() bool, onClick func()) {
							box := ui.Box().Style(s.Of(
								s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(64),
								s.Align(s.Center), s.Justify(s.Center), s.ZIndex(2),
							)).PassThrough(true)
							if atEnd {
								box.Style(s.Right(12))
							} else {
								box.Style(s.Left(12))
							}
							box.Children(func() {
								ui.Show(show, func() {
									btn := ui.ButtonBase().Label(label).Tooltip(label).Style(s.Of(
										s.Width(44), s.Height(44), s.NoShrink(true), s.Radius(22),
										s.Align(s.Center), s.Justify(s.Center),
										s.Background(MediaChromeBg), s.TextColor(MediaChromeFg),
										s.Hover(s.Background(s.RGBA(34, 34, 40, 0.90))),
										s.Pressed(s.Background(s.RGBA(54, 54, 62, 0.94))),
										s.Enter(s.Opacity(0), s.Scale(0.86)),
										s.Exit(s.Opacity(0), s.Scale(0.86)),
										buttonMotion,
									))
									addRipple(btn, 22, MediaChromeFg, ripplePressed)
									btn.OnClick(onClick)
									btn.Children(func() {
										icon.Element(26).Style(s.TextColor(MediaChromeFg))
									})
								})
							})
						}
						edgeArrow(labels.Previous, ChevronLeftIcon, false, func() bool { return idx.Get() > 0 }, func() {
							goTo(idx.Peek() - 1)
						})
						edgeArrow(labels.Next, ChevronRightIcon, true, func() bool { return idx.Get() < len(items)-1 }, func() {
							goTo(idx.Peek() + 1)
						})

						top := ui.Row().Style(s.Of(
							s.Position(s.Absolute),
							s.Top(func() float32 { return topInset() + 8 }),
							s.Left(func() float32 { return safe.Get().Left + 12 }),
							s.Right(func() float32 { return safe.Get().Right + 12 }),
							s.Height(46),
							s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.ZIndex(3),
						)).PassThrough(true)
						top.Children(func() {
							closeBtn := ui.ButtonBase().Label(labels.Close).Tooltip(labels.Close).Style(s.Of(
								s.Width(42), s.Height(42), s.NoShrink(true), s.Radius(21),
								s.Align(s.Center), s.Justify(s.Center),
								s.Background(MediaChromeBg), s.TextColor(MediaChromeFg),
								s.Hover(s.Background(s.RGBA(34, 34, 40, 0.90))),
								s.Pressed(s.Background(s.RGBA(54, 54, 62, 0.94))),
								buttonMotion,
							))
							addRipple(closeBtn, 21, MediaChromeFg, ripplePressed)
							closeBtn.OnClick(closeView)
							closeBtn.Children(func() {
								CloseIcon.Element(21).Style(s.TextColor(MediaChromeFg))
							})

							titleCol := ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(1))).PassThrough(true)
							titleCol.Children(func() {
								ui.Text(func() string { return titleAt(idx.Get()) }).Style(s.Of(
									s.Font(FontSans), s.FontSize(15), s.FontWeight(s.Semibold),
									s.TextColor(MediaChromeFg), s.NoWrap(true), s.MaxLines(1),
								))
								ui.Show(func() bool { return metaAt(idx.Get()) != "" }, func() {
									ui.Text(func() string { return metaAt(idx.Get()) }).Style(s.Of(
										s.Font(FontSans), s.FontSize(12), s.TextColor(MediaChromeMuted),
										s.NoWrap(true), s.MaxLines(1),
									))
								})
							})
						})

						bottom := ui.Row().Style(s.Of(
							s.Position(s.Absolute),
							s.Bottom(func() float32 { return safe.Get().Bottom + 16 }),
							s.Left(func() float32 { return safe.Get().Left + 16 }),
							s.Right(func() float32 { return safe.Get().Right + 16 }),
							s.Height(42),
							s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.ZIndex(3),
						)).PassThrough(true)
						bottom.Children(func() {
							pill := ui.Row().Style(s.Of(
								s.Direction(s.Horizontal), s.Height(42), s.Align(s.Center), s.Gap(2),
								s.Radius(21), s.Background(MediaChromeBg), s.Padding(0, 6),
							)).PassThrough(true)
							pill.Children(func() {
								pillButton := func(label string, icon Icon, onClick func()) {
									btn := ui.ButtonBase().Label(label).Tooltip(label).Style(s.Of(
										s.Width(38), s.Height(38), s.NoShrink(true), s.Radius(19),
										s.Align(s.Center), s.Justify(s.Center),
										s.Background(s.Transparent), s.TextColor(MediaChromeFg),
										s.Hover(s.Background(s.RGBA(255, 255, 255, 0.14))),
										s.Pressed(s.Background(s.RGBA(255, 255, 255, 0.24))),
										buttonMotion,
									))
									addRipple(btn, 19, MediaChromeFg, ripplePressed)
									btn.OnClick(onClick)
									btn.Children(func() {
										icon.Element(20).Style(s.TextColor(MediaChromeFg))
									})
								}
								pillButton(labels.ZoomOut, ZoomOutIcon, func() { zoomBy(-0.15) })
								pillButton(labels.ZoomIn, ZoomInIcon, func() { zoomBy(0.15) })
								pillButton(labels.RotateLeft, RotateLeftIcon, func() { rotateBy(-90) })
								pillButton(labels.RotateRight, RotateRightIcon, func() { rotateBy(90) })
								pillButton(labels.Reset, ResetIcon, resetView)
							})
							ui.Box().Style(s.Of(s.Grow(1)))
						})
					})
				})
			})
		})
		restartTimer()
	})
}

type viewTransform struct {
	scale float32
	x, y  float32
	angle float32
}
