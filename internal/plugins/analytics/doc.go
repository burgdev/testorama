// Package analytics is the compiled-in analytics PROVIDER plugin
// (openspec: add-pluggable-analytics).
//
// ARCHITECTURE RULINGS (user): (1) analytics ships as a PLUGIN, not
// core: core (internal/server) owns only the generic seams (the
// [analytics] config section, the SPA <head> injection point, the CSP
// merge and the TUI proxy endpoints) and knows NOTHING about any
// specific analytics tool; (2) Sentry error tracking is NOT here: it
// is hard-wired in core (internal/obs/errors.go + cmd/main) because
// error capture must exist from the earliest boot moment, before any
// plugin registers. This package carries providers ONLY: it registers
// the NATIVE Umami + Plausible adapters (the closed native set, per
// the user's ruling) in each adapter's init(), compiled into the
// normal binary (never an external .so). Every other tool (Matomo,
// PostHog, GoatCounter, GA, custom) is a separate plugin build
// registering through the same Registry: never a config token in
// core.
//
// THE ZERO-TELEMETRY LAW: when [analytics] is unset (provider "none"),
// a deployment makes exactly ZERO outbound requests the operator did
// not configure: no script tag is injected, the proxy endpoints drop
// every event unanswered to the void, and no SDK initializes. A test
// pins this (internal/server TestZeroTelemetry).
//
// THE DATA-CONTENT BAN: adapters MUST render script tags with
// auto-pageview tracking disabled (Umami: data-auto-pageview="false";
// Plausible: the manual script variant, validated): the SPA tracks
// ROUTE NAMES through its shim, never resolved paths.
package analytics
