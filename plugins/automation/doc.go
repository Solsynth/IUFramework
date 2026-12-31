// Package automation lets another process drive a running app, as an
// end-to-end test runner or an agent does: list its windows, read what
// their native UI shows as elements, act on them, send pointer, wheel,
// key and text input, choose items of the application menu, evaluate
// scripts in pages, capture windows as PNG images, and wait for them to
// settle.
//
// An app opts in by importing the package:
//
//	import _ "src.solsynth.dev/islandui/iuf/plugins/automation"
//
// Once ready, a desktop app listens on its own private Unix domain
// socket. Run iuf automation list, then iuf automation open --pid <pid>.
// To listen on an explicit socket and stay out of discovery, set
// IUF_AUTOMATION before launch:
//
//	IUF_AUTOMATION=/tmp/app.sock ./app
//
// Builds without the inspector of native UI (-tags iuf_noinspector, as
// iuf build makes for release) leave the plugin out: it never listens
// there. See docs/plugins/automation.md for the protocol, and for
// iuf automation (the automation subcommand of cmd/iuf), its command
// line client for agents.
package automation
