// Package dialect hosts native UI programs written in interpreted
// languages, rendered over package ui. A language module, such as
// dialect/tsx for JavaScript and TSX, implements Runtime and a Loader; a
// Host mounts that program in a view and replaces it when new code is
// pushed or a bundle file changes, handing the program's state to the
// next runtime.
//
// A dialect app's code arrives as a string: embedded or bundled ahead of
// time, compiled from disk by `iuf dev`, or fetched and verified by the
// app and given to Host.Push (code push). The host owns no network or
// signing; it owns the view, the swap and the error fallback.
package dialect
