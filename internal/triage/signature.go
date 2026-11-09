package triage

import (
	"regexp"
	"strings"
)

// Signature transparency (openspec add-triage-signature-ux): the
// normalized signature lines are STORED on defects and suggestions
// (alongside the opaque hash) and every normalized line round-trips to a
// concrete regex — the fingerprint explained in plain sight. The same
// generated pair is the starting point for per-defect pattern overrides
// (overrides.go): the human edit replaces the computed fingerprint.

// SignatureInfo is the stored, transparent signature shape: the status,
// the first M normalized message lines, the ANCHORED window of N distinct
// surviving normalized trace frames (M = FingerprintConfig.MessageLines,
// N = TraceLines; the anchor per FingerprintConfig.SignatureAnchor), and
// the always-computed BOTTOM window as RootCause (the root-cause
// signature: the raise chain, informational — never the matching key
// unless the anchor knob selects bottom). It is persisted as JSON on
// defects and suggestions.
type SignatureInfo struct {
	Status    string   `json:"status"`
	Message   []string `json:"message"`
	Trace     []string `json:"trace"`
	RootCause []string `json:"rootCause,omitempty"`
}

// SignaturePattern is one concrete regex pair generated from a
// SignatureInfo (or written by a human as an override): one regex for
// the message, one for the ordered trace frames.
type SignaturePattern struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

// PatternOverride is the recorded human edit on a defect: it REPLACES
// the computed fingerprint for matching (the ownership rule), never
// supplements it.
type PatternOverride struct {
	Message   string `json:"message"`
	Trace     string `json:"trace"`
	UpdatedBy string `json:"updatedBy"`
	UpdatedAt int64  `json:"updatedAt"`
}

// Normalizer tokens and their concrete regex equivalents. The value
// patterns mirror the normalizer's own replacements (fingerprint.go):
// a line that normalized to a token must match raw text of that shape,
// so the round-trip "normalized line -> regex -> fresh failure" holds.
const (
	tokNumber = "<n>"
	tokUUID   = "<uuid>"
	tokStamp  = "<ts>"
	tokHex    = "<hex>"
	tokDur    = "<dur>"
)

var tokenPatterns = map[string]string{
	tokNumber: `\b\d+(?:\.\d+)?\b`,
	tokUUID:   `\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`,
	tokStamp:  `\b(?:1[6-9]\d{13}|1[6-9]\d{11}|1[6-9]\d{9}|1[6-9]\d{8}|\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(?::\d{2})?(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?)\b`,
	tokHex:    `\b(?:0x[0-9a-f]+|[0-9a-f]{12,})\b`,
	tokDur:    `\b\d+(?:\.\d+)?\s*(?:ms|µs|us|ns|s)\b`,
}

// preNormalize renders the halfway form override regexes match against:
// the normalizer's textual cleanup WITHOUT token replacement — per line
// trim, lowercase, strip quotes, collapse whitespace. Raw values (uuids,
// numbers, timestamps) stay, so a regex generated from normalized lines
// (tokens expanded to value patterns) matches the halfway form of the
// same failure under fresh noise.
func preNormalize(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		t := strings.TrimSpace(strings.ToLower(l))
		t = reQuote.ReplaceAllString(t, "")
		t = reSpaces.ReplaceAllString(t, " ")
		lines[i] = t
	}
	return strings.Join(lines, "\n")
}

// tokenTable pairs normalizer tokens with their concrete value patterns,
// scanned in occurrence order (no token is a prefix of another).
var tokenTable = []struct{ token, pattern string }{
	{tokNumber, tokenPatterns[tokNumber]},
	{tokUUID, tokenPatterns[tokUUID]},
	{tokStamp, tokenPatterns[tokStamp]},
	{tokHex, tokenPatterns[tokHex]},
	{tokDur, tokenPatterns[tokDur]},
}

// linePattern converts one normalized signature line into a concrete
// regex fragment. The normalizer replaces tokens ANYWHERE in a line
// ("port=<n>):" , "at <hex>)", "(<n>.<n>)"), so the generator scans the
// line for embedded tokens: each expands to its value pattern, every
// other run of text is quoted literally, and whitespace runs become
// \s+ (both sides collapse whitespace — the round-trip stays tolerant).
func linePattern(normLine string) string {
	var b strings.Builder
	rest := normLine
	for len(rest) > 0 {
		if rest[0] == ' ' { // normalized lines carry single-space runs only
			b.WriteString(`\s+`)
			rest = rest[1:]
			continue
		}
		matched := false
		for _, tp := range tokenTable {
			if strings.HasPrefix(rest, tp.token) {
				b.WriteString(tp.pattern)
				rest = rest[len(tp.token):]
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		// Quote the literal gap up to the next token or whitespace run.
		gapEnd := len(rest)
		if idx := strings.IndexByte(rest, ' '); idx >= 0 && idx < gapEnd {
			gapEnd = idx
		}
		for _, tp := range tokenTable {
			if idx := strings.Index(rest, tp.token); idx > 0 && idx < gapEnd {
				gapEnd = idx
			}
		}
		b.WriteString(regexp.QuoteMeta(rest[:gapEnd]))
		rest = rest[gapEnd:]
	}
	return b.String()
}

// joinPatterns joins per-line fragments: message lines are adjacent
// lines of one message (whitespace-tolerant); trace frames are ordered
// but vendor frames may interleave in a fresh stack (any text between).
func joinPatterns(frags []string, sep string) string {
	var keep []string
	for _, f := range frags {
		if f != "" {
			keep = append(keep, f)
		}
	}
	if len(keep) == 0 {
		return ""
	}
	return `(?i)` + strings.Join(keep, sep)
}

// GeneratePatterns round-trips a stored signature into the concrete
// regex pair the API exposes (the popover's "what would match"): one
// regex for the message, one for the ordered trace frames. An empty side
// (no lines) yields "" — no constraint. The pair is also the prefill for
// a pattern override.
func GeneratePatterns(sig SignatureInfo) SignaturePattern {
	msgFrags := make([]string, 0, len(sig.Message))
	for _, l := range sig.Message {
		msgFrags = append(msgFrags, linePattern(l))
	}
	trFrags := make([]string, 0, len(sig.Trace))
	for _, l := range sig.Trace {
		trFrags = append(trFrags, linePattern(l))
	}
	return SignaturePattern{
		Message: joinPatterns(msgFrags, `\s+`),
		Trace:   joinPatterns(trFrags, `[\s\S]*?`),
	}
}
