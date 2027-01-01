package ui

// HeroOptions configures a Hero.
type HeroOptions struct {
	// Animation times the flight when this element appears in place of the
	// one it shares its tag with. The zero Animation is Smooth.
	Animation Animation
	// ScaleContent shows the change of size by scaling the element laid out
	// once at its size, rather than laying its content out at every size on
	// the way: its text keeps its lines.
	ScaleContent bool
}

// Hero makes content a shared element between views, as Flutter's Hero:
// when content with tag appears and an element with an equal tag showed
// in the frame before, it flies from there to here, from that element's
// box, corners and colors, over the content and clips around it. The
// element it came from goes with it, fading out, if it is a Hero too.
//
// tag must be comparable and unique to the element. Use a type of your
// own, so that it matches no other app's or widget's. Across pages of a
// Router, give the router PageMatch so both pages show while the heroes
// fly.
//
// Hero sets content's transition, so style the element as the shared
// surface itself: its box, corners and colors are what travels. Styling
// other properties afterwards keeps the Hero transition; replacing the
// transition drops it.
func Hero(tag any, content Element, opts ...HeroOptions) Element {
	var o HeroOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	return content.Style(Animate(&Transition{
		Animation:    o.Animation,
		Match:        tag,
		Fly:          true,
		ScaleContent: o.ScaleContent,
	}))
}
