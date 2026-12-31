package md3

import (
	"time"

	s "src.solsynth.dev/islandui/iuf/style"
	"src.solsynth.dev/islandui/iuf/ui"
)

// stateMotion is the M3 state-layer transition (md.sys.motion Short2):
// short, color-only.
var stateMotion = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.EaseOutCubic},
	Colors:    true,
	Pose:      true,
})

// stateColor composites a state layer over a container, as M3 state layers
// do: on an opaque container the layer is blended into the fill; on a
// transparent container it stays translucent over whatever is behind it.
func stateColor(t *Theme, layer, container ColorRef, alpha float32) s.Color {
	lc := t.Ref(layer).Alpha(alpha)
	if container.Role == ColorTransparent {
		return lc
	}
	return lc.Over(t.Ref(container))
}

// elevationLevels are the Material 3 elevation shadows in DIPs.
var elevationLevels = [6][]s.BoxShadow{
	0: nil,
	1: {
		{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.30)},
		{Y: 1, Blur: 3, Spread: 1, Color: s.RGBA(0, 0, 0, 0.15)},
	},
	2: {
		{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.30)},
		{Y: 2, Blur: 6, Spread: 2, Color: s.RGBA(0, 0, 0, 0.15)},
	},
	3: {
		{Y: 4, Blur: 8, Spread: 3, Color: s.RGBA(0, 0, 0, 0.15)},
		{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.30)},
	},
	4: {
		{Y: 6, Blur: 10, Spread: 4, Color: s.RGBA(0, 0, 0, 0.15)},
		{Y: 2, Blur: 3, Color: s.RGBA(0, 0, 0, 0.30)},
	},
	5: {
		{Y: 8, Blur: 12, Spread: 6, Color: s.RGBA(0, 0, 0, 0.15)},
		{Y: 4, Blur: 4, Color: s.RGBA(0, 0, 0, 0.30)},
	},
}

// Elevation returns the M3 shadow attributes for elevation level 0..5.
func Elevation(level int) s.Attr {
	if level <= 0 {
		return s.Shadow(s.BoxShadow{})
	}
	if level >= len(elevationLevels) {
		level = len(elevationLevels) - 1
	}
	return s.Shadow(elevationLevels[level])
}
