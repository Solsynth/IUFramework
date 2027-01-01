// Package inspectorprobe exists for the inspector's tests: its functions
// stand in for components of an app, whose frames are outside package ui,
// as an app's own components are.
package inspectorprobe

// Outer calls fn as the component Outer.
func Outer(fn func()) { fn() }

// Inner calls fn as the component Inner.
func Inner(fn func()) { fn() }

// Row calls fn as the component Row.
func Row(fn func()) { fn() }

// Widget calls fn as the component Widget, through an unexported helper
// of the same package, which is part of it.
func Widget(fn func()) { widget(fn) }

func widget(fn func()) { fn() }
