//go:build !ios && !android && !js

package iui

// hasWindowChrome reports whether the platform has a desktop window whose
// chrome the Frame's title bar belongs under: a draggable window with
// traffic lights or window buttons. Browsers and phones draw Frame
// full-bleed, with no window to drag and their own title, so no title bar.
const hasWindowChrome = true
