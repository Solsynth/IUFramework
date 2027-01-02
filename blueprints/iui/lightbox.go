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

// lightboxOriginalMaxSide bounds the decoded original-quality picture: the
// full frame of a desktop stage at 2x, under a phone's camera.
const lightboxOriginalMaxSide = 4096

// LightboxItem is one picture or video shown in a Lightbox.
type LightboxItem struct {
	// URL is the picture's address, as Solian's drive file URL.
	URL string
	// Original is the picture's original-quality address, shown in place of
	// URL when the viewer's HD toggle is on. Empty hides the toggle.
	Original string
	// Title is the name shown in the top bar; empty shows Image, or Video
	// for a video.
	Title string
	// Blurhash is the picture's BlurHash placeholder, if it has one.
	Blurhash string
	// Width and Height are the picture's dimensions, when known; they shape
	// the loading box so its placeholder does not stretch across the stage.
	Width, Height float64
	// Meta is extra information after the counter, as "Image · 1.2 MB".
	Meta string
	// Hero is the picture's shared-element tag: a thumbnail wrapped in
	// ui.Hero with an equal tag flies into place when the Lightbox opens.
	// Nil opens without a flight.
	Hero any
	// Thumbnail is the picture a video shows before its first frame, or
	// while its player loads. Ignored for pictures.
	Thumbnail string
	// Video opens the item's video player, making the item a video shown
	// with controls (play/pause, seek, time and mute) in place of the
	// picture. The Lightbox calls it when the item becomes current and
	// closes the player when the item is left or the Lightbox closes.
	Video func() (*ui.VideoPlayer, error)
}

// isVideo reports whether the item is a video rather than a picture.
func (it LightboxItem) isVideo() bool { return it.Video != nil }

// LightboxState says what a Lightbox shows while open.
type LightboxState struct {
	// Items is the full gallery for an eager state. For a lazy state
	// (Load set), it is ignored and Count and Load drive the gallery
	// instead.
	Items []LightboxItem
	Index int
	// Count is the number of items a lazy state pages through.
	Count int
	// Load builds the item at index for a lazy state, letting a viewer
	// page through a long gallery without building every item up front.
	// The Lightbox asks for the current item and its neighbours only.
	Load func(index int) LightboxItem
}

// LightboxLabels are the Lightbox's control labels, from the app's locale.
type LightboxLabels struct {
	Close, Previous, Next              string
	ZoomIn, ZoomOut                    string
	RotateLeft, RotateRight, Reset     string
	OriginalQuality, CompressedQuality string
	Image, Video                       string
	Play, Pause, Mute, Unmute          string
	Seek, VideoFailed                  string
}

// LightboxOptions configures a Lightbox.
type LightboxOptions struct {
	// Labels name its controls and the fallback picture title.
	Labels LightboxLabels
	// TopInset is the room the window's title bar takes at the top, in DIPs,
	// so the top bar stays clear of it; the system's safe area is added over
	// it.
	TopInset float32
	// OnNavigate, when set, runs after the Lightbox moves to another item,
	// with the new index, so the app can follow along (as chat scrolls to
	// the message whose media is showing).
	OnNavigate func(index int)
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
	if labels.OriginalQuality == "" {
		labels.OriginalQuality = "Original quality — HD"
	}
	if labels.CompressedQuality == "" {
		labels.CompressedQuality = "Compressed quality — SD"
	}
	if labels.Image == "" {
		labels.Image = "Image"
	}
	if labels.Video == "" {
		labels.Video = "Video"
	}
	if labels.Play == "" {
		labels.Play = "Play"
	}
	if labels.Pause == "" {
		labels.Pause = "Pause"
	}
	if labels.Mute == "" {
		labels.Mute = "Mute"
	}
	if labels.Unmute == "" {
		labels.Unmute = "Unmute"
	}
	if labels.Seek == "" {
		labels.Seek = "Seek"
	}
	if labels.VideoFailed == "" {
		labels.VideoFailed = "Couldn't play this video"
	}

	ui.Show(func() bool { return state.Get() != nil }, func() {
		st := state.Peek()
		if st == nil {
			return
		}
		lazy := st.Load != nil
		items := st.Items
		count := len(items)
		if lazy {
			count = max(st.Count, 0)
		}
		if count == 0 {
			return
		}
		start := st.Index
		if start < 0 || start >= count {
			start = 0
		}
		// Built items live only around the current one; an eager gallery
		// keeps its own slice.
		loaded := map[int]LightboxItem{}
		itemAt := func(i int) LightboxItem {
			if i < 0 || i >= count {
				return LightboxItem{}
			}
			if !lazy {
				return items[i]
			}
			if it, ok := loaded[i]; ok {
				return it
			}
			it := st.Load(i)
			loaded[i] = it
			return it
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
		// original asks for the picture's original-quality address instead of
		// its compressed preview; it resets on every item so swiping past a
		// picture never downloads its full file unbidden.
		original := ui.NewSignal(false)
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
		video := ui.NewSignal[*ui.VideoPlayer](nil)
		videoErr := ui.NewSignal("")
		isVideoAt := func(i int) bool { return i >= 0 && i < count && itemAt(i).isVideo() }
		currentIsVideo := func() bool { return isVideoAt(idx.Peek()) }
		closeVideo := func() {
			if p := video.Peek(); p != nil {
				p.Close()
				video.Set(nil)
			}
		}
		ui.OnCleanup(func() {
			if p := video.Peek(); p != nil {
				p.Close()
			}
		})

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
			if !chrome.Peek() || currentIsVideo() {
				return
			}
			cancelTimer = c.After(3*time.Second, func() {
				cancelTimer = nil
				if dragging {
					restartTimer()
					return
				}
				if chrome.Peek() && !currentIsVideo() {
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
			if i < 0 || i >= count || i == idx.Peek() {
				return
			}
			original.Set(false)
			idx.Set(i)
			show(rest, false)
			reveal()
			if o.OnNavigate != nil {
				o.OnNavigate(i)
			}
		}
		var viewport ui.Element
		// zoomFrom scales the picture from t to v keeping the point
		// (px, py) of the viewport still, as a pinch or the wheel around
		// the pointer does.
		zoomFrom := func(t viewTransform, v, px, py float32, animated bool) {
			if currentIsVideo() {
				return
			}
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
			if currentIsVideo() {
				return
			}
			t := viewTransform{
				scale: viewScale.Target(),
				angle: viewAngle.Target() + deg,
			}
			show(t, true)
			reveal()
		}
		resetView := func() {
			if currentIsVideo() {
				return
			}
			t := rest
			// Turn the short way back to upright when already rotated.
			t.angle = float32(math.Round(float64(viewAngle.Target()/360))) * 360
			show(t, true)
			reveal()
		}

		// Preload the current item and its neighbours so swiping to them
		// shows at once, without downloading the rest of a long gallery.
		preloadAt := func(i int) {
			// The cache fetches the last queued first, so queue the current
			// item last.
			urls := make([]string, 0, 3)
			for _, j := range [...]int{i - 1, i + 1, i} {
				if j < 0 || j >= count {
					continue
				}
				it := itemAt(j)
				if it.isVideo() {
					if it.Thumbnail != "" {
						urls = append(urls, it.Thumbnail)
					}
					continue
				}
				if it.URL != "" {
					urls = append(urls, it.URL)
				}
			}
			if len(urls) > 0 {
				netimage.Preload(urls...)
			}
		}
		preloadAt(start)
		titleAt := func(i int) string {
			it := itemAt(i)
			if t := strings.TrimSpace(it.Title); t != "" {
				return t
			}
			if it.isVideo() {
				return labels.Video
			}
			return labels.Image
		}
		// Open the current item's video and close the previous one's as the
		// gallery moves, so only the video on screen decodes and plays.
		ui.Watch(func() int { return idx.Get() }, func(i, _ int) {
			preloadAt(i)
			for k := range loaded {
				if k < i-1 || k > i+1 {
					delete(loaded, k)
				}
			}
			closeVideo()
			videoErr.Set("")
			it := itemAt(i)
			if !it.isVideo() {
				return
			}
			p, err := it.Video()
			if err != nil {
				videoErr.Set(err.Error())
				return
			}
			if p == nil {
				videoErr.Set("video player unavailable")
				return
			}
			video.Set(p)
		})
		// The picture that opened the Lightbox flies in from its thumbnail;
		// pictures swiped to after that change in place.
		heroTag := itemAt(start).Hero
		metaAt := func(i int) string {
			var parts []string
			if count > 1 {
				parts = append(parts, fmt.Sprintf("%d / %d", i+1, count))
			}
			if m := strings.TrimSpace(itemAt(i).Meta); m != "" {
				parts = append(parts, m)
			}
			return strings.Join(parts, " · ")
		}

		toggleVideoPlay := func() {
			if p := video.Peek(); p != nil {
				if p.Playing() {
					p.Pause()
				} else {
					p.Play()
				}
			}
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
				OverlayShortcut(0, ui.Key0, resetView).
				OverlayShortcut(0, ui.KeySpace, toggleVideoPlay)

			stage.Children(func() {
				viewport = ui.Box().Style(s.Of(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
					s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
				))
				viewport.OnPinch(func(p ui.Pinch) {
					if currentIsVideo() {
						return
					}
					zoomAt(viewScale.Peek()*p.Scale, p.X, p.Y)
				})
				viewport.OnScroll(func(ev ui.ScrollEvent) bool {
					if ev.DY == 0 || currentIsVideo() {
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
					if currentIsVideo() {
						return
					}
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
					winSize := c.Size()
					pictureSize := func() (float32, float32) {
						b := boxSize.Get()
						if b.Width <= 0 || b.Height <= 0 {
							// The first frame, before the viewport's size is
							// watched: the overlay fills the window, so its
							// size is the picture's stage. This also lets a
							// Hero land at its real box on the flight's start.
							b = winSize.Get()
						}
						it := itemAt(idx.Get())
						if b.Width <= 0 || b.Height <= 0 {
							return 0, 0
						}
						ratio := float32(0)
						if it.Width > 0 && it.Height > 0 {
							ratio = float32(it.Width / it.Height)
						}
						if ratio <= 0 {
							if it.isVideo() {
								if p := video.Get(); p != nil {
									if w, h := p.Size(); w > 0 && h > 0 {
										ratio = float32(w) / float32(h)
									}
								}
								if ratio <= 0 {
									ratio = 16.0 / 9.0
								}
							} else {
								return b.Width, b.Height
							}
						}
						if b.Width/b.Height > ratio {
							return b.Height * ratio, b.Height
						}
						return b.Width, b.Width / ratio
					}
					// A stack, so a video's poster, picture, play badge and
					// error overlay share the fitted box instead of laying
					// out one under another.
					imgBox := ui.ZStack().Style(s.Of(
						s.Width(func() float32 { w, _ := pictureSize(); return w }),
						s.Height(func() float32 { _, h := pictureSize(); return h }),
						ui.LivePose(ui.AnimatedPose{
							Scale:  viewScale,
							X:      viewX,
							Y:      viewY,
							Rotate: viewAngle,
						}),
					))
					if heroTag != nil {
						ui.Hero(heroTag, imgBox, ui.HeroOptions{
							Animation:    HeroMotion,
							ScaleContent: true,
						})
					}
					imgBox.Children(func() {
						ui.Dynamic(func() {
							it := itemAt(idx.Get())
							if it.isVideo() {
								poster := strings.TrimSpace(it.Thumbnail)
								if poster != "" {
									netimage.Image(poster, netimage.Options{
										Placeholder: s.RGBA(255, 255, 255, 0.06),
										Fit:         ui.Contain,
										MaxSide:     2048,
										Blurhash:    it.Blurhash,
									}).Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
								} else if it.Blurhash != "" {
									ui.Box().Style(s.Of(
										s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
									)).Children(func() { netimage.BlurhashImage(it.Blurhash) })
								}
								ui.Show(func() bool {
									p := video.Get()
									return p == nil || !p.Ready()
								}, func() {
									ui.Box().Style(s.Of(
										s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
										s.Align(s.Center), s.Justify(s.Center),
									)).PassThrough(true).Children(func() {
										badge := ui.Box().Style(s.Of(
											s.Width(64), s.Height(64), s.Radius(32),
											s.Align(s.Center), s.Justify(s.Center),
											s.Background(MediaChromeBg),
										)).AccessHidden(true)
										badge.Children(func() {
											PlayArrowFillIcon.Element(36).Style(s.TextColor(MediaChromeFg))
										})
									})
								})
								ui.Dynamic(func() {
									p := video.Get()
									if p == nil {
										return
									}
									ui.Video(p).Fit(ui.Contain).Style(s.Of(
										s.Width(s.Fill), s.Height(s.Fill),
									)).Label(titleAt(idx.Get()))
								})
								ui.Show(func() bool {
									if videoErr.Get() != "" {
										return true
									}
									p := video.Get()
									return p != nil && p.Err() != nil
								}, func() {
									ui.Box().Style(s.Of(
										s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
										s.Align(s.Center), s.Justify(s.Center),
										s.Background(s.RGBA(0, 0, 0, 0.55)),
									)).Children(func() {
										ui.Text(labels.VideoFailed).Style(s.Of(
											s.Font(FontSans), s.FontSize(14), s.FontWeight(s.Semibold),
											s.TextColor(MediaChromeFg), s.TextAlign(s.Center),
										))
									})
								})
								return
							}
							pic := netimage.Image(it.URL, netimage.Options{
								Placeholder: s.RGBA(255, 255, 255, 0.06),
								Fit:         ui.Contain,
								MaxSide:     2048,
								Blurhash:    it.Blurhash,
							})
							pic.Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Label(titleAt(idx.Get()))
							// The original-quality picture covers the compressed
							// one once the HD toggle is on. Its placeholder is
							// clear, so the compressed picture stays in sight
							// while the original downloads.
							ui.Show(func() bool {
								return original.Get() && strings.TrimSpace(it.Original) != ""
							}, func() {
								ui.Box().Style(s.Of(
									s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
								)).Children(func() {
									netimage.Image(strings.TrimSpace(it.Original), netimage.Options{
										Placeholder: s.RGBA(0, 0, 0, 0),
										Fit:         ui.Contain,
										MaxSide:     lightboxOriginalMaxSide,
									}).Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Label(titleAt(idx.Get()))
								})
							})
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
						edgeArrow(labels.Next, ChevronRightIcon, true, func() bool { return idx.Get() < count-1 }, func() {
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
							s.Height(46),
							s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.ZIndex(3),
						)).PassThrough(true)
						bottom.Children(func() {
							ui.Show(func() bool { return !itemAt(idx.Get()).isVideo() }, func() {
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
									ui.Show(func() bool {
										return strings.TrimSpace(itemAt(idx.Get()).Original) != ""
									}, func() {
										// The quality toggle names and shows the
										// setting it switches to.
										qualityLabel := func() string {
											if original.Get() {
												return labels.CompressedQuality
											}
											return labels.OriginalQuality
										}
										btn := ui.ButtonBase().Label(qualityLabel).Tooltip(qualityLabel).Style(s.Of(
											s.Width(38), s.Height(38), s.NoShrink(true), s.Radius(19),
											s.Align(s.Center), s.Justify(s.Center),
											s.Background(s.Transparent), s.TextColor(MediaChromeFg),
											s.Hover(s.Background(s.RGBA(255, 255, 255, 0.14))),
											s.Pressed(s.Background(s.RGBA(255, 255, 255, 0.24))),
											buttonMotion,
										))
										addRipple(btn, 19, MediaChromeFg, ripplePressed)
										btn.OnClick(func() {
											original.Set(!original.Peek())
											reveal()
										})
										btn.Children(func() {
											ui.Dynamic(func() {
												icon := OriginalQualityIcon
												if original.Get() {
													icon = CompressedQualityIcon
												}
												icon.Element(20).Style(s.TextColor(MediaChromeFg))
											})
										})
									})
								})
								ui.Box().Style(s.Of(s.Grow(1)))
							})
							ui.Dynamic(func() {
								p := video.Get()
								if p == nil || !itemAt(idx.Get()).isVideo() {
									return
								}
								seek := ui.NewSignal(ui.Untrack(func() float64 {
									return p.Position().Seconds()
								}))
								muted := ui.NewSignal(ui.Untrack(func() bool {
									return p.Muted()
								}))
								ui.Watch(func() float64 { return p.Position().Seconds() }, func(v, _ float64) {
									seek.Set(v)
								})
								ui.Watch(func() float64 { return seek.Get() }, func(v, _ float64) {
									if math.Abs(v-p.Position().Seconds()) > 0.3 {
										p.Seek(time.Duration(v * float64(time.Second)))
									}
								})
								bar := ui.Row().Style(s.Of(
									s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(46),
									s.Align(s.Center), s.Gap(8), s.Radius(23),
									s.Background(MediaChromeBg), s.Padding(0, 8),
								)).PassThrough(true)
								bar.Children(func() {
									controlStyle := s.Of(
										s.Width(34), s.Height(34), s.NoShrink(true), s.Radius(17),
										s.Align(s.Center), s.Justify(s.Center),
										s.Background(s.Transparent), s.TextColor(MediaChromeFg),
										s.Hover(s.Background(s.RGBA(255, 255, 255, 0.14))),
										s.Pressed(s.Background(s.RGBA(255, 255, 255, 0.24))),
										buttonMotion,
									)
									playLabel := func() string {
										if p.IsPlaying() {
											return labels.Pause
										}
										return labels.Play
									}
									playBtn := ui.ButtonBase().Label(playLabel).Tooltip(playLabel).
										Style(controlStyle).
										OnClick(func() {
											if p.Playing() {
												p.Pause()
											} else {
												p.Play()
											}
										})
									addRipple(playBtn, 17, MediaChromeFg, ripplePressed)
									playBtn.Children(func() {
										ui.Dynamic(func() {
											icon := PlayArrowFillIcon
											if p.IsPlaying() {
												icon = PauseFillIcon
											}
											icon.Element(20).Style(s.TextColor(MediaChromeFg))
										})
									})
									ui.Dynamic(func() {
										dur := p.Duration().Seconds()
										if dur <= 0 {
											dur = 1
										}
										Slider(seek, 0, dur, SliderOptions{Label: labels.Seek}).
											Style(s.Of(s.Grow(1), s.MinWidth(80)))
									})
									ui.Text(func() string {
										return lightboxClock(p.Position()) + " / " + lightboxClock(p.Duration())
									}).Style(s.Of(
										s.Font(FontSans), s.FontSize(11.5), s.TextColor(MediaChromeMuted),
										s.NoShrink(true),
									))
									muteLabel := func() string {
										if muted.Get() {
											return labels.Unmute
										}
										return labels.Mute
									}
									muteBtn := ui.ButtonBase().Label(muteLabel).Tooltip(muteLabel).
										Style(controlStyle).
										OnClick(func() {
											m := !muted.Peek()
											muted.Set(m)
											p.SetMuted(m)
										})
									addRipple(muteBtn, 17, MediaChromeFg, ripplePressed)
									muteBtn.Children(func() {
										ui.Dynamic(func() {
											icon := VolumeUpFillIcon
											if muted.Get() {
												icon = VolumeOffFillIcon
											}
											icon.Element(20).Style(s.TextColor(MediaChromeFg))
										})
									})
								})
							})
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

// lightboxClock formats a media time as m:ss or h:mm:ss.
func lightboxClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d / time.Second)
	h, m, sec := total/3600, (total/60)%60, total%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%d:%02d", m, sec)
}
