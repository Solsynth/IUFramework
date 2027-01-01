package iui

import "src.solsynth.dev/islandui/iuf/ui"

// SwitchOptions configures a Switch.
type SwitchOptions struct {
	// Label names the switch for assistive technology and shows as its
	// hover tooltip when the visible row already carries the label.
	Label string
}

// Switch is a toggle setting: the track slides right while on is true.
func Switch(on *ui.Signal[bool], opts ...SwitchOptions) ui.Element {
	o := SwitchOptions{}
	if len(opts) > 0 {
		o = opts[0]
	}
	el := ui.Switch(on, "")
	if o.Label != "" {
		el.Label(o.Label).Tooltip(o.Label)
	}
	return el
}
