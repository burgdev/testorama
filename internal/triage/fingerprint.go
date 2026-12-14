package triage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Fingerprint normalization (spec 12 "Matching order", authoritative):
//
//	fingerprint = hash(failure signature)
//	signature   = status + first M message lines + the ANCHORED window of
//	              the first N DISTINCT normalized trace lines (top: the
//	              first N, the failing line; bottom: the last N, the raise
//	              chain — add-triage-fingerprint-scope)
//
// The case stable key is NOT in the hash by default (the owner's
// ruling: "Do not use test cases in the fingerprint, other better make
// it optional as global and project setting. In my case I dont want
// it."); the `case_scoped` knob restores the historical case-keyed hash
// (v1) for deployments that want one defect per case+signature. The
// anchor is top by default for both statuses ("TOP matching is what we
// usually want"); `bottom` keys on the raise chain and `auto` picks by
// fail type (broken -> bottom, failed -> top). Both knobs resolve per
// project through the settings planes (fpolicy.go).
//
// Normalization is language-agnostic by design: lowercase, collapse
// whitespace, strip hex/uuids/numbers/quotes/timestamps. Frames belonging
// to vendored/stdlib code are dropped via configurable exclusion regexes
// (defaults shipped; tuned per project via config dir / env). Conservative
// by default: over-split beats over-merge — two defects can be merged by
// hand, a false merge cannot be auto-split. No merge-by-message-
// normalization default either: two failures with the same raise chain
// but different first message lines and different entry frames stay two
// defects under every anchor (the conquest-vs-orthanc ruling).

// FingerprintConfig tunes the normalizer (spec 12: the knob that decides
// auto-match quality; it owns a config surface and its own fixtures).
type FingerprintConfig struct {
	// TraceLines is N, the number of distinct normalized trace lines kept
	// in the signature (default 3; 0 = defaults).
	TraceLines int
	// MessageLines is M, the number of leading message lines kept in the
	// signature (default 1 — the historical behavior; raise for
	// multi-line assertion styles). 0 = defaults.
	MessageLines int
	// Exclude drops trace lines matching any pattern (vendor/stdlib
	// heuristics: node_modules, site-packages, vendor dirs, JDK internals).
	// Nil = DefaultExclude.
	Exclude []*regexp.Regexp
	// CaseScoped restores the historical v1 hash (case stable key +
	// signature) instead of the unscoped v2 default (signature alone).
	// Default false — the owner's posture: the same failure shape across
	// cases is one defect; case-scoped deployments opt back in per plane
	// (fpolicy.go resolves project > global).
	CaseScoped bool
	// SignatureAnchor moves the trace window: AnchorTop (default, both
	// statuses — the failing line is the story), AnchorBottom (the raise
	// chain), or AnchorAuto (broken -> bottom, failed -> top). "" = top.
	// The message lines are NEVER re-anchored — the first line of a
	// failure message is its name.
	SignatureAnchor string
	// MatchType (add-fingerprint-types) is the matching-type SELECTOR:
	// "" = the legacy derivation (CaseScoped + SignatureAnchor above —
	// the pre-typed-world key, bit for bit), "auto" = the rule over
	// stored types (broken -> bottom, failed -> top), or a concrete type
	// (top | bottom | case_top | case_bottom | plugin:<id>). The selector
	// never changes what is STORED — all builtin types are always seeded
	// at ingest; it only picks the type the matching tiers probe.
	MatchType string
	// PluginTypes (add-fingerprint-types) is the project's plugin-type
	// compute gate: the typed fact rows (result_fingerprints) of these
	// plugin types are stored by the async consumer's hook. Nil/empty =
	// none (the default posture — installing a plugin never forces row
	// growth; the millions bar stays opt-in).
	PluginTypes []string
	// Fallback (add-detection-policy) is the DECLARED builtin fallback:
	// the concrete builtin type matching falls to while the primary is
	// unavailable (an async primary's producer down or not yet attached).
	// "" = the legacy derivation (CaseScoped + SignatureAnchor — the
	// pre-policy law, byte-identical). The park-rule counterpart: the
	// full park window (triage.async_park_max) is a later slice's wire;
	// this is the fallback the selector law already had, now nameable.
	Fallback string
	// ActiveTypes (add-detection-policy, the owner's active-set ruling,
	// 2026-11-21 verbatim: "All 4 should be available, but per default
	// only top and bottom should be active. If someone wants he can
	// change that (as deploy config, or in the global/space/project
	// config. But we dont need all fours if not needed usually."): the
	// ACTIVE fingerprint windows whose facts seed per failing result.
	// nil = the default active set [top, bottom]; an explicitly EMPTY
	// non-nil list is the spelled-floor posture (matching's own windows
	// re-enter through the coherence law below — a primary selection is
	// the strongest opt-in). case_top / case_bottom are OPT-IN by
	// listing them; the async families (plugin:/js:) ride the same
	// enabled[] list and land in PluginTypes at resolution. The message
	// identity is NOT one of the owner's "4": it is the suggest tier's
	// always-on backbone and seeds outside this list.
	ActiveTypes []string
	// Suggest (add-detection-policy) is the ORDERED suggest list probed
	// on a primary miss: the first type (by list order) whose shape a
	// defect claims sets the suggestion's defect_id + declared
	// confidence, and proposed_by records the proposer. nil = the default
	// [message] tier (the historical behavior); an explicitly EMPTY list
	// turns the tier off (list-replaces: an inner plane's [] is the
	// opt-out, never a union with the outer plane's list).
	Suggest []string
	// Detectors (add-detection-policy) is the resolved per-detector
	// config (detector id -> raw config JSON), validated against each
	// detector's ConfigSchema and carried inline to its Detect calls.
	// nil = no plane configured any detector; a non-nil map REPLACES the
	// outer plane's whole map (the list-replaces discipline — a plane
	// that configures any detector owns the full statement).
	Detectors map[string]json.RawMessage
}

// Anchor vocabulary (the `signature_anchor` knob values).
const (
	AnchorTop    = "top"
	AnchorBottom = "bottom"
	AnchorAuto   = "auto"
)

const (
	defaultTraceLines   = 3
	defaultMessageLines = 1
)

// systemPythonRunnerContext is the Python family's runner-context
// pattern (fix-fingerprint-toolchain-tails): versioned-or-distro
// python trees under /usr/lib|/usr/local/lib carrying one of the
// runner segments as a path segment. Held as a named const so the
// family can be pinned in ISOLATION — the generic /usr/lib/ and
// /usr/local/lib/ blankets already drop every line under those roots,
// which would hide this pattern's own edges (the dist-packages/
// myapp survival) in the full-table family test.
const systemPythonRunnerContext = `[/\\]usr[/\\](?:local[/\\])?lib[/\\]python\d+(?:\.\d+)?[/\\](?:[^"\s/\\]*[/\\])*(?:_pytest|pytest|unittest|pluggy|click)[/\\]`

// DefaultExclude are the shipped vendor/stdlib heuristics, sorted by
// language family. None of them assume a specific language — they drop
// trace lines that provably point outside the project's own code, in
// either slash direction. Conservative by construction: any pattern
// that could ever catch project code stays out (noted per family
// below); the safe failure is keeping a vendor frame (over-split),
// never dropping a project one (false merge). testdata/fingerprints.json
// and TestDefaultExcludeFamilyTable pin the drops and the survivals.
var DefaultExclude = compileDefaults([]string{
	// JS/TS: npm dependency trees and Node.js internals.
	`node_modules`,
	`node:internal/`,

	// Python: virtualenvs and pip site-packages, plus the system-python
	// runner contexts — versioned python trees under /usr/lib or
	// /usr/local/lib carrying a test-runner PATH SEGMENT (pytest/_pytest,
	// unittest, pluggy, click: unittest's __call__ chain, pytest's
	// wrap_session, pluggy's _multicall, click's invoke). NOT the bare
	// system-python tree: distros install first-party code under
	// /usr/lib/python3/dist-packages/, so only the runner segments drop
	// (fix-fingerprint-toolchain-tails). Named const: the generic
	// /usr/lib/ and /usr/local/lib/ blankets below already drop every
	// line under those roots, which would hide this pattern's own edges
	// in the full-table family test — the isolation pin needs it.
	`site-packages`,
	`/\.venv/`,
	systemPythonRunnerContext,

	// JVM: JDK internals and the mainstream test frameworks; the
	// module@version spelling (java.base@9.0.4/...) is the same JDK
	// module as the java.base/ slash form — the java.* module names are
	// reserved, project code can never define them.
	`sun\.reflect`,
	`jdk\.internal`,
	`java\.base/`,
	`\bjava\.base@`,
	`org\.junit`,
	`org\.testng`,
	`kotlin\.jvm`,

	// Scala/JVM: stdlib frames anchored to the leading `at ` so project
	// packages like shop.scala.* or com.acme.scalatest_compat survive;
	// scalatest (word-bounded the same way); sbt's own layouts — the
	// ~/.sbt boot dir, the classic ~/.ivy2 cache and the coursier cache
	// (Linux/macOS spellings). A bare `/sbt/` would also catch project
	// subproject dirs named sbt — deliberately not used.
	`^\s*at scala\.`,
	`\borg\.scalatest`,
	`/\.sbt/`,
	`/\.ivy2/`,
	`(?i)[/\\](?:\.cache|caches)[/\\]coursier/`,

	// Go: test-runner/runtime frames and the module cache (go/pkg/mod —
	// always third-party dependencies, even when GOPATH lives inside
	// the repo on CI). The toolchain SOURCE tails — go/src/testing and
	// go/src/runtime path lines and the asm_*.s stubs — are never
	// project code: those two children of a go/src root are stdlib-
	// reserved (GOROOT layouts; a GOPATH checkout at .../go/src/
	// github.com/... still survives), and without them every Go panic's
	// bottom-anchored window was an identical toolchain tail, merging
	// distinct panics into one defect (fix-fingerprint-toolchain-tails).
	// A project path merely CONTAINING /testing/ or /runtime/ never
	// matches — the pattern anchors on the full go/src/<pkg> shape.
	`goroutine \d+ \[`,
	`^testing\.`,
	`^runtime\.`,
	`[/\\]go[/\\]pkg[/\\]mod[/\\]`,
	`(?i)[/\\]go[/\\]src[/\\](?:testing|runtime)[/\\]`,
	`(?i)[/\\]go[/\\]src[/\\](?:[^/\\]+[/\\])*asm_[a-z0-9_]+\.s:`,

	// Versioned-module FUNCTION prefixes — the vendor half-exclusion
	// (fix-fingerprint-toolchain-tails): the module-cache PATH line
	// drops above, but a frame's own identifier can carry the module
	// spelling — github.com/x@v1.2.3/pkg.Fn (go modules) or
	// @scope/pkg@1.2.3 (npm scoped). The @version is the discriminator:
	// a project's own frames never carry one, so a replace-directive
	// checkout (github.com/acme/shop.Pay) and bundler aliases
	// (@src/utils/helpers.ts) survive.
	`^[a-z0-9][a-z0-9.-]*\.[a-z]{2,}[/\\].*@v\d+\.\d+\.\d+`,
	`@[\w$.-]+/[\w$.-]+@v?\d+\.\d+\.\d+`,

	// Rust: the cargo registry cache, the /rustc/<commit-hash>/ sysroot
	// mirror, and std/core/alloc crate roots at frame start (those
	// three crate names are reserved). Mid-frame `::core::` is
	// deliberately not matched — project module paths like
	// myapp::core::engine would false-drop.
	`/\.cargo/registry/`,
	`/rustc/[0-9a-f]{8,}/`,
	`^\s*(?:\d+:\s*)?(?:std|core|alloc)::`,

	// Swift/ObjC: the Xcode toolchain, Apple system dylibs and the
	// XCTest framework. SPM `.build/` dirs are deliberately NOT
	// excluded — a project's own compiled test targets live there too.
	`/Applications/Xcode\.app/`,
	`\.xctoolchain/`,
	`/Library/Developer/`,
	`\bXCTest\.`,
	`\bXCTestCore`,
	`\bXCTAssert`,
	`libsystem_[a-z_]+\.dylib`,

	// Dart/Flutter: the Flutter SDK packages, dart: core libraries and
	// pub's dependency cache (Unix and Windows spellings). Requiring a
	// path after `dart:` keeps <file>.dart:<line> frames of the
	// project's own .dart files in the signature.
	`package:flutter/`,
	`package:flutter_test/`,
	`\bdart:[a-z-]+/`,
	`/\.pub-cache/`,
	`(?i)pub[-./\\]?cache[/\\]hosted`,

	// .NET: NUnit, xUnit (word-bounded so namespaces like XunitShop.*
	// survive), the VSTest host, the shared runtime directory and the
	// NuGet global package cache. Bare System.* frames are not
	// excluded — legacy code does define System.* namespaces.
	`nunit\.framework`,
	`\b[Xx]unit\.`,
	`(?i)microsoft\.visualstudio\.testplatform`,
	`Microsoft\.NETCore\.App[/\\]`,
	`[/\\]\.nuget[/\\]packages[/\\]`,

	// Ruby: version-manager layouts — rvm, rbenv, and the lib/ruby/gems
	// gem-home shape shared by chruby/asdf/system rubies. A bare
	// `gems/` segment is deliberately not excluded; projects can carry
	// their own gems/ directory of first-party code.
	`\.rvm/`,
	`rbenv/versions/`,
	`lib/ruby/gems/`,

	// Windows system locations: any drive letter, either slash
	// direction, case-insensitive (Go stacks on Windows print
	// backslashes). The drive-letter anchor keeps project paths like
	// C:\src\windows\app alive.
	`(?i)[a-z]:[\\/]program files`,
	`(?i)[a-z]:[\\/]windows[\\/]`,

	// Cross-project vendor trees (Composer's vendor/, Go's vendor/, …)
	// in either slash direction, including phar:// wrappers built from
	// a vendor/ install — a project's own .phar stays in. Then the
	// generic third-party and Unix system trees.
	`[/\\]vendor[/\\]`,
	`/third_party/`,
	`/usr/lib/`,
	`/usr/local/lib/`,
	`File "/usr/`,
})

func compileDefaults(pats []string) []*regexp.Regexp {
	out := make([]*regexp.Regexp, 0, len(pats))
	for _, p := range pats {
		re, err := regexp.Compile(p)
		if err != nil {
			// Shipped literals: a compile failure is a programmer error,
			// not a deployment knob — panic loudly, never silently drop
			// (a dropped default exclusion changes every fingerprint).
			// pi-lens-ignore: go-no-panic-in-lib
			panic(fmt.Sprintf("triage: default fingerprint exclude pattern %q does not compile: %v", p, err))
		}
		out = append(out, re)
	}
	return out
}

func (c FingerprintConfig) lines() int {
	if c.TraceLines <= 0 {
		return defaultTraceLines
	}
	return c.TraceLines
}

func (c FingerprintConfig) messageLines() int {
	if c.MessageLines <= 0 {
		return defaultMessageLines
	}
	return c.MessageLines
}

func (c FingerprintConfig) exclude() []*regexp.Regexp {
	if c.Exclude == nil {
		return DefaultExclude
	}
	return c.Exclude
}

// anchor answers the effective trace-window anchor for one failure
// status: the configured anchor, with `auto` split by fail type (broken
// -> bottom: infra errors, the raise chain is the story; failed -> top:
// test logic, the failing line is the story — the owner's ruling).
// Unknown values read as top (writes are validated; this is the
// defensive default for hand-edited rows).
func (c FingerprintConfig) anchor(status string) string {
	switch c.SignatureAnchor {
	case AnchorBottom:
		return AnchorBottom
	case AnchorAuto:
		if strings.EqualFold(strings.TrimSpace(status), "broken") {
			return AnchorBottom
		}
		return AnchorTop
	default:
		return AnchorTop
	}
}

// normalizer replacements — each maps noisy text to a stable token so two
// traces of the same failure with different ids/addresses/durations
// normalize identically. Case-tolerant where the shape has case markers
// (ISO T/Z), since lowercasing happens first.
var (
	reUUID     = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	reEpochMs  = regexp.MustCompile(`\b1[6-9]\d{13}\b|\b1[6-9]\d{11}\b|\b1[6-9]\d{9}\b|\b1[6-9]\d{8}\b`)
	reISOStamp = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}[Tt ]\d{2}:\d{2}(:\d{2})?(\.\d+)?([Zz]|[+-]\d{2}:?\d{2})?\b`)
	reHex0x    = regexp.MustCompile(`(?i)\b0x[0-9a-f]+\b`)   // pointers, addresses, short hex ids
	reHexRun   = regexp.MustCompile(`(?i)\b[0-9a-f]{12,}\b`) // long bare hex runs: hashes, ids
	reDuration = regexp.MustCompile(`\b\d+(?:\.\d+)?\s*(?:ms|µs|us|ns|s)\b`)
	reNumber   = regexp.MustCompile(`\b\d+(?:\.\d+)?\b`)
	reQuote    = regexp.MustCompile(`["'` + "`" + `]`)
	reSpaces   = regexp.MustCompile(`\s+`)
)

// NormalizeLine normalizes one message/trace line: trim, lowercase, strip
// quotes, replace uuids/hex/numbers/timestamps/durations with stable
// tokens, collapse whitespace.
func NormalizeLine(line string) string {
	s := strings.TrimSpace(strings.ToLower(line))
	if s == "" {
		return ""
	}
	s = reUUID.ReplaceAllString(s, "<uuid>")
	s = reEpochMs.ReplaceAllString(s, "<ts>")
	s = reISOStamp.ReplaceAllString(s, "<ts>")
	s = reHex0x.ReplaceAllString(s, "<hex>")
	s = reHexRun.ReplaceAllString(s, "<hex>")
	s = reDuration.ReplaceAllString(s, "<dur>")
	s = reNumber.ReplaceAllString(s, "<n>")
	s = reQuote.ReplaceAllString(s, "")
	s = reSpaces.ReplaceAllString(s, " ")
	return s
}

// literalsKeptLine is the LITERALS-KEPT render (add-assertion-strict
// §4): TrimSpace → ToLower → whitespace collapse — and NOTHING ELSE.
// The five masking replacements of NormalizeLine (`reUUID`→`<uuid>`,
// `reEpochMs`/`reISOStamp`→`<ts>`, `reHex0x`/`reHexRun`→`<hex>`,
// `reDuration`→`<dur>`, `reNumber`→`<n>`) and the quote strip
// (`reQuote`) DO NOT RUN: numbers, hex, uuids, durations, timestamps
// and the three quote characters survive as printed. "Literals kept"
// means exactly this: case- and whitespace-insensitive,
// value- and quote-SENSITIVE — `expected 5` ≠ `expected 6`;
// `'OK'` ≠ `"OK"` ≠ `OK`.
// messageLinesOf returns the first M normalized message lines (M =
// MessageLines; empty lines keep their place — the hash input of the
// historical single-line signature is unchanged at M=1).
func messageLinesOf(cfg FingerprintConfig, message string) []string {
	m := cfg.messageLines()
	out := make([]string, 0, min(m, 8))
	for i, raw := range strings.Split(message, "\n") {
		if i >= m {
			break
		}
		out = append(out, NormalizeLine(raw))
	}
	return out
}

func literalsKeptLine(line string) string {
	s := strings.TrimSpace(strings.ToLower(line))
	if s == "" {
		return ""
	}
	return reSpaces.ReplaceAllString(s, " ")
}

// survivingFrames returns the ordered DISTINCT surviving normalized
// trace frames (vendor/stdlib frames dropped, duplicates collapsed —
// repetition never burns the window budget). The anchor windows are
// head/tail slices of this one sequence, so top and bottom views of the
// same failure can never disagree about which frames survived.
func survivingFrames(cfg FingerprintConfig, trace string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, cfg.lines())
	for _, raw := range strings.Split(trace, "\n") {
		norm := NormalizeLine(raw)
		if norm == "" || seen[norm] {
			continue
		}
		if isExcluded(cfg, raw) {
			continue
		}
		seen[norm] = true
		out = append(out, norm)
	}
	return out
}

// literalsKeptLinesOf returns the first M LITERALS-KEPT message lines
// (add-assertion-strict §4): the SAME split and the SAME first-M walk
// as messageLinesOf, empty lines keeping their place — only the render
// differs (the masks and the quote strip never run).
func literalsKeptLinesOf(cfg FingerprintConfig, message string) []string {
	m := cfg.messageLines()
	out := make([]string, 0, min(m, 8))
	for i, raw := range strings.Split(message, "\n") {
		if i >= m {
			break
		}
		out = append(out, literalsKeptLine(raw))
	}
	return out
}

// framePair is one surviving frame with its RAW origin tracked beside
// the normalization (assertion-strict's §3/§5 columns of ONE pass).
type framePair struct {
	norm string
	raw  string
}

// survivingFramesWithRaw is the survivingFrames pass re-run tracking
// the raw line beside the normalized one (add-assertion-strict §5):
// the SAME skip rules — blank after normalize, duplicate normalized,
// excluded raw — so pairs[0].raw is the exact bytes of the trace line
// that produced survivingFrames[0]. RAW means: the exact bytes of
// strings.Split(trace, "\n")[i] with ONE suffix "\r" stripped (CRLF
// tolerance) and NOTHING else — no trim, no case fold, no quote
// strip, no masking, no whitespace collapse; invalid UTF-8 preserved
// as bytes. The frame's printed line number (`shop.spec.ts:42`'s
// `:42`) is inside these bytes.
func survivingFramesWithRaw(cfg FingerprintConfig, trace string) []framePair {
	seen := map[string]bool{}
	out := make([]framePair, 0, cfg.lines())
	for _, raw := range strings.Split(trace, "\n") {
		norm := NormalizeLine(raw)
		if norm == "" || seen[norm] {
			continue
		}
		if isExcluded(cfg, raw) {
			continue
		}
		seen[norm] = true
		// the raw frame keeps its line shape, a trailing CR dropped
		r := strings.TrimSuffix(raw, "\r")
		out = append(out, framePair{norm: norm, raw: r})
	}
	return out
}

// SignatureParts builds the transparent signature of a result: status,
// the first M normalized message lines, then the ANCHORED window of N
// distinct surviving normalized trace frames (top: first N — the
// historical shape; bottom: last N — the raise chain; auto: by status).
// The bottom window is ALSO always computed and rides RootCause (the
// root-cause signature: informational, never the matching key unless
// the anchor knob selects bottom — it feeds the shared-by-root-cause
// group and the planned why-didnt-these-merge diff view). Stored on
// defects and suggestions (add-triage-signature-ux: no mystic — the
// hash has a visible shape) and the input of GeneratePatterns.
func SignatureParts(cfg FingerprintConfig, status, message, trace string) SignatureInfo {
	sig := SignatureInfo{Status: strings.ToLower(strings.TrimSpace(status)), Message: messageLinesOf(cfg, message)}
	frames := survivingFrames(cfg, trace)
	n := cfg.lines()
	// The root-cause window: the LAST n surviving frames, always.
	lo := 0
	if len(frames) > n {
		lo = len(frames) - n
	}
	sig.RootCause = append([]string(nil), frames[lo:]...)
	// The matching window: the anchor's slice of the same sequence.
	if cfg.anchor(sig.Status) == AnchorBottom {
		sig.Trace = sig.RootCause
	} else {
		hi := len(frames)
		if hi > n {
			hi = n
		}
		sig.Trace = append([]string(nil), frames[:hi]...)
	}
	return sig
}

// Signature builds the normalized failure signature lines of a result:
// status, the first M normalized message lines, then the ANCHORED window
// of N distinct normalized trace frames that survive the exclusion
// regexes. M, N, the exclusions and the anchor come from the config
// (defaults: 1, 3, DefaultExclude, top — identical to the historical
// shape at those values).
func Signature(cfg FingerprintConfig, status, message, trace string) []string {
	p := SignatureParts(cfg, status, message, trace)
	lines := make([]string, 0, 1+len(p.Message)+len(p.Trace))
	lines = append(lines, p.Status)
	lines = append(lines, p.Message...)
	lines = append(lines, p.Trace...)
	return lines
}

// MessageKey hashes the message-tier identity: status + the first M
// normalized message lines. Deliberately WITHOUT the case stable key —
// the message tier only ever SUGGESTS (never auto-attaches), and the
// same failure message across cases is precisely the human merge the
// tier surfaces. Empty message lines hash like the signature does.
func MessageKey(cfg FingerprintConfig, status, message string) string {
	h := sha256.New()
	h.Write([]byte("m1\n"))
	h.Write([]byte(strings.ToLower(strings.TrimSpace(status))))
	h.Write([]byte("\n"))
	for _, l := range messageLinesOf(cfg, message) {
		h.Write([]byte(l))
		h.Write([]byte("\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Fingerprint hashes the failure signature lines — the case stable key
// joins ONLY under CaseScoped (v1, the historical byte-compatible hash;
// the unscoped v2 default is the owner's ruling: the same signature in
// any case is one defect). The domain tags keep the two formulas'
// hashes disjoint, so a flip can never collide a v1 row with a v2 row.
func Fingerprint(cfg FingerprintConfig, stableKey, status, message, trace string) string {
	h := sha256.New()
	if cfg.CaseScoped {
		h.Write([]byte("v1\n"))
		h.Write([]byte(stableKey))
		h.Write([]byte("\n"))
	} else {
		h.Write([]byte("v2\n"))
	}
	for _, l := range Signature(cfg, status, message, trace) {
		h.Write([]byte(l))
		h.Write([]byte("\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// RootCauseKey hashes the bottom-anchored signature lines (the
// root-cause identity): same domain-separation discipline as the
// fingerprint ("rc" tag), stored as defects/suggestions.root_cause_key
// so the shared-by-root-cause group is one indexed equality, never a
// JSON probe (portable across SQLite and Postgres).
func RootCauseKey(cfg FingerprintConfig, status, message, trace string) string {
	sig := SignatureParts(cfg, status, message, trace)
	return RootCauseKeyOf(sig)
}

// RootCauseKeyOf hashes a stored signature's root-cause lines (the
// write-side twin every signature writer uses). A signature with NO
// root-cause frames (a trace-less failure, an all-vendor trace, or a
// pre-recompute signature that predates the rootCause field) has no
// raise chain to share: it answers "" — never a hash of the status
// alone, which would lump every unrelated trace-less defect of that
// status into one fast-merge group (review finding: the group surface
// would offer merging unrelated defects).
func RootCauseKeyOf(sig SignatureInfo) string {
	if len(sig.RootCause) == 0 {
		return ""
	}
	h := sha256.New()
	h.Write([]byte("rc\n"))
	h.Write([]byte(sig.Status))
	h.Write([]byte("\n"))
	for _, l := range sig.RootCause {
		h.Write([]byte(l))
		h.Write([]byte("\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func isExcluded(cfg FingerprintConfig, rawLine string) bool {
	for _, re := range cfg.exclude() {
		if re.MatchString(rawLine) {
			return true
		}
	}
	return false
}
