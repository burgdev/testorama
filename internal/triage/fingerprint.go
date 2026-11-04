package triage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

// Fingerprint normalization (spec 12 "Matching order", authoritative):
//
//	fingerprint = hash(case stable key + failure signature)
//	signature   = status + first M message lines + the first N DISTINCT
//	              normalized trace lines (N configurable, default 3;
//	              M configurable, default 1 — add-triage-signature-ux)
//
// Normalization is language-agnostic by design: lowercase, collapse
// whitespace, strip hex/uuids/numbers/quotes/timestamps. Frames belonging
// to vendored/stdlib code are dropped via configurable exclusion regexes
// (defaults shipped; tuned per project via config dir / env). Conservative
// by default: over-split beats over-merge — two defects can be merged by
// hand, a false merge cannot be auto-split.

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
}

const (
	defaultTraceLines   = 3
	defaultMessageLines = 1
)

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

	// Python: virtualenvs and pip site-packages.
	`site-packages`,
	`/\.venv/`,

	// JVM: JDK internals and the mainstream test frameworks.
	`sun\.reflect`,
	`jdk\.internal`,
	`java\.base/`,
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
	// the repo on CI). Toolchain sources under /usr/local/go are not
	// distinguishable from project paths and stay in.
	`goroutine \d+ \[`,
	`^testing\.`,
	`^runtime\.`,
	`[/\\]go[/\\]pkg[/\\]mod[/\\]`,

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

// SignatureParts builds the transparent signature of a result: status,
// the first M normalized message lines, then the first N DISTINCT
// normalized trace lines that survive the exclusion regexes. Stored on
// defects and suggestions (add-triage-signature-ux: no mystic — the
// hash has a visible shape) and the input of GeneratePatterns.
func SignatureParts(cfg FingerprintConfig, status, message, trace string) SignatureInfo {
	sig := SignatureInfo{Status: strings.ToLower(strings.TrimSpace(status)), Message: messageLinesOf(cfg, message)}
	seen := map[string]bool{}
	for _, raw := range strings.Split(trace, "\n") {
		if len(sig.Trace) >= cfg.lines() {
			break
		}
		norm := NormalizeLine(raw)
		if norm == "" || seen[norm] {
			continue
		}
		if isExcluded(cfg, raw) {
			continue
		}
		seen[norm] = true
		sig.Trace = append(sig.Trace, norm)
	}
	return sig
}

// Signature builds the normalized failure signature lines of a result:
// status, the first M normalized message lines, then the first N
// DISTINCT normalized trace lines that survive the exclusion regexes.
// M, N and the exclusions come from the config (defaults: 1, 3,
// DefaultExclude — identical to the historical shape at those values).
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

// Fingerprint hashes the case stable key together with the signature
// lines (spec 12: "case stable key + normalized failure signature").
// Including the stable key keeps one defect per case+signature — the same
// signature in a different case is a different defect (over-split beats
// over-merge; humans merge).
func Fingerprint(cfg FingerprintConfig, stableKey, status, message, trace string) string {
	h := sha256.New()
	h.Write([]byte("v1\n"))
	h.Write([]byte(stableKey))
	h.Write([]byte("\n"))
	for _, l := range Signature(cfg, status, message, trace) {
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
