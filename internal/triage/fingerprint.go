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
//	signature   = status + first line of message + the first N DISTINCT
//	              normalized trace lines (N configurable, default 3)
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
	// Exclude drops trace lines matching any pattern (vendor/stdlib
	// heuristics: node_modules, site-packages, vendor dirs, JDK internals).
	// Nil = DefaultExclude.
	Exclude []*regexp.Regexp
}

const (
	defaultTraceLines = 3
)

// DefaultExclude are the shipped vendor/stdlib heuristics (per language
// family — none of them assume a specific language; they just drop lines
// that point outside the project's own code).
var DefaultExclude = compileDefaults([]string{
	`node_modules`,
	`site-packages`,
	`/\.venv/`,
	`/vendor/`,
	`/third_party/`,
	`/usr/lib/`,
	`/usr/local/lib/`,
	`sun\.reflect`,
	`jdk\.internal`,
	`java\.base/`,
	`org\.junit`,
	`org\.testng`,
	`nunit\.framework`,
	`kotlin\.jvm`,
	`goroutine \d+ \[`,
	`^testing\.`,
	`^runtime\.`,
	`node:internal/`,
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

// Signature builds the normalized failure signature lines of a result:
// status, the first line of the message, then the first N DISTINCT
// normalized trace lines that survive the exclusion regexes. N and the
// exclusions come from the config (defaults: 3, DefaultExclude).
func Signature(cfg FingerprintConfig, status, message, trace string) []string {
	lines := []string{strings.ToLower(strings.TrimSpace(status)), NormalizeLine(firstLine(message))}
	seen := map[string]bool{}
	for _, raw := range strings.Split(trace, "\n") {
		if len(lines)-2 >= cfg.lines() {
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
		lines = append(lines, norm)
	}
	return lines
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

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
