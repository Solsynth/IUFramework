package ui

import (
	"math"
	"testing"
	"time"

	style "src.solsynth.dev/islandui/iuf/style"
)

type heroRouteTag struct{}

func TestHeroFliesBetweenPages(t *testing.T) {
	router := NewRouter("/")
	router.Transition = PageMatch
	anim := Animation{Duration: 100 * time.Millisecond, Ease: Linear}
	tag := heroRouteTag{}

	tt := NewTester(func() {
		router.View(func(rt *Route) {
			switch {
			case rt.Match("/"):
				Hero(tag, Box().Label("thumb").Style(style.Of(
					style.Position(style.Absolute), style.Left(20), style.Top(20), style.Width(40), style.Height(40),
					style.Background(style.RGB(255, 0, 0)),
				)), HeroOptions{Animation: anim})
			case rt.Match("/photo"):
				Hero(tag, Box().Label("hero").Style(style.Of(
					style.Position(style.Absolute), style.Left(200), style.Top(100), style.Width(200), style.Height(100),
					style.Background(style.RGB(0, 0, 255)),
				)), HeroOptions{Animation: anim})
			}
		})
	}, 400, 300)

	start, ok := tt.Find("thumb")
	if !ok {
		t.Fatal("thumbnail not found")
	}
	router.Push("/photo")
	tt.Frame()
	// Half the 100 ms linear flight.
	tt.Advance(34 * time.Millisecond)
	mid, ok := tt.Find("hero")
	if !ok {
		t.Fatal("hero not found mid-flight")
	}
	if !(mid.X > start.X+20 && mid.X < 180 && mid.W > start.W+20 && mid.W < 180) {
		t.Errorf("hero jumped instead of flying: start=%+v mid=%+v", start, mid)
	}
	tt.Advance(300 * time.Millisecond)
	end, ok := tt.Find("hero")
	if !ok {
		t.Fatal("hero not found after flight")
	}
	if math.Abs(float64(end.X-200)) > 1 || math.Abs(float64(end.Y-100)) > 1 ||
		math.Abs(float64(end.W-200)) > 1 || math.Abs(float64(end.H-100)) > 1 {
		t.Errorf("hero settled at %+v, want {200 100 200 100}", end)
	}
}
