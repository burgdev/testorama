// Package web carries the built SPA bundle into the Go binary.
//
// The bundle itself (web/dist) is a BUILD ARTIFACT, never committed: it is
// produced by `just web-build` (vue-tsc + vite build). Because go:embed
// cannot express "embed this directory only when it exists", the embed
// directive lives in a GENERATED file (web/distembed_gen.go, gitignored)
// that `just web-build` writes after a successful vite build:
//
//	//go:embed all:dist
//	var distEmbed embed.FS
//	func init() { distFS, _ = fs.Sub(distEmbed, "dist") }
//
// Fresh clone / CI without node: the generated file is absent, DistFS stays
// nil, and routes_ui.go serves a one-page "UI not built" notice instead of
// a broken shell — Go builds and tests stay green without node (documented
// deviation from a hard build dependency; `just ci` therefore runs the UI
// integration test in skip mode unless web/dist exists).
package web

import "io/fs"

// distFS holds the embedded SPA tree; nil until the generated embed file
// assigns it at init time.
var distFS fs.FS

// Dist returns the embedded SPA filesystem (rooted at the bundle root:
// index.html, assets/…), or nil when the UI bundle was not built into this
// binary.
func Dist() fs.FS { return distFS }

// Built reports whether the binary carries a real SPA bundle.
func Built() bool { return distFS != nil }
