package triage

// fingerprint_types.go — the typed fingerprint vocabulary (openspec
// add-fingerprint-types, the owner's model verbatim: "Maybe we should
// make it even more flexible, with fingerprint and type (or category or
// so) field (both together are unique), this would make it easy to
// write custom plugins how to do the fingerprint. All of them are
// stored per failing test. And then depending on the settings used to
// created defects?").
//
// The model: a fingerprint TYPE names one formula (or one plugin's
// way of deriving identity); every failing result stores one hash per
// registered type (result_fingerprints), the registry keys on
// (project, fp_type, hash) and the matching settings SELECT the type a
// project matches under — a flip changes matching only, never storage.
// The builtin types are the four windows of the historical formula
// (anchor × scope); plugin types are namespaced ("plugin:<id>") and
// computed by the async consumer's fingerprint hook, never the ingest
// transaction.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

// The builtin fingerprint types: (top|bottom anchor) × (unscoped|case
// scoped). The unscoped top hash is byte-identical to the historical
// v2 default (the domain tags are the same); the case-scoped variants
// speak v1; bottom windows are new identities under the same tags.
// FPTypeAuto is SELECTOR-ONLY (the rule over stored types: broken ->
// bottom, failed -> top — the owner's ruling) and is never a stored
// row's type.
//
// FPTypeAssertionStrict (add-assertion-strict) is the FIFTH window:
// top's FULL input plus the extras (the M literals-kept message lines,
// the first surviving RAW trace frame with its line number). It is NOT
// one of BuiltinFingerprintTypes — it is OPT-IN via enabled[] (the
// default-active ruling) and computes through its OWN sync detector
// (assertion-strict), only where active.
const (
	FPTypeTop             = "top"
	FPTypeBottom          = "bottom"
	FPTypeCaseTop         = "case_top"
	FPTypeCaseBottom      = "case_bottom"
	FPTypeAuto            = "auto"
	FPTypeAssertionStrict = "assertion_strict"

	// FPTypePluginPrefix namespaces plugin-derived types so they can
	// never collide with a builtin, whatever a plugin names itself.
	FPTypePluginPrefix = "plugin:"
)

// BuiltinFingerprintTypes lists the four always-computed types (the
// ingest seeding order; also the millions bar's builtin floor).
var BuiltinFingerprintTypes = []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom}

// pluginTypeShapeRe pins the plugin type suffix (after the prefix): the
// same kebab-case shape every registry id in the codebase carries.
var pluginTypeShapeRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// ValidFingerprintType answers whether a stored row / selector value is
// a well-formed type name (builtin or plugin-namespaced; "auto" is a
// selector value and is accepted here for vocabulary checks by callers
// that pass selectors). The async family (plugin: | js:) is accepted in
// FULL per the vocabulary law — placement is never decided here, the
// registry answers it (IsAsyncType); an async name that no producer
// registered yet safely falls back to the builtin rule at matching.
// FPTypeMessage is deliberately NOT selector vocabulary: it names a
// stored fact type of the message detector (suggest-only — a primary
// selector spelling it is rejected by slice 2's policy validation and
// degrades to the builtin rule until then). FPTypeAssertionStrict IS
// selector vocabulary (a primary-role builtin window, opt-in).
func ValidFingerprintType(t string) bool {
	switch t {
	case FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom, FPTypeAuto, FPTypeAssertionStrict:
		return true
	}
	return IsAsyncTypeName(t)
}

// IsPluginFingerprintType answers whether t names a plugin type (the
// namespaced, hook-computed family).
func IsPluginFingerprintType(t string) bool {
	if !strings.HasPrefix(t, FPTypePluginPrefix) {
		return false
	}
	return pluginTypeShapeRe.MatchString(strings.TrimPrefix(t, FPTypePluginPrefix))
}

// TypedFingerprint is one (type, hash) fact of a result.
type TypedFingerprint struct {
	Type string `json:"type"`
	Hash string `json:"hash"`
}

// fpShape is the typed shape key (registry probes, the members-pass
// map): the owner's "both together are unique" — a hash is only an
// identity TOGETHER with its type.
type fpShape struct {
	fpType string
	hash   string
}

// fpTypeOrTop answers the stored row's type, defaulting legacy rows
// (the migration stamps 'top'; hand-built test rows may say "") to the
// historical top.
func fpTypeOrTop(t string) string {
	if t == "" {
		return FPTypeTop
	}
	return t
}

// scopeAndAnchorOf decomposes a builtin type into its formula knobs.
// GUARD (add-assertion-strict): it answers the FOUR-window family
// only (scope × anchor); assertion_strict is NOT expressible in those
// knobs and is branched explicitly (FingerprintOfType / its own sync
// detector) — an unknown spelling here still reads as the historical
// default, never as the strict key.
func scopeAndAnchorOf(fpType string) (caseScoped bool, anchor string) {
	switch fpType {
	case FPTypeBottom:
		return false, AnchorBottom
	case FPTypeCaseTop:
		return true, AnchorTop
	case FPTypeCaseBottom:
		return true, AnchorBottom
	default: // top and anything else reads as the historical default
		return false, AnchorTop
	}
}

// cfgForType narrows one compute config to a builtin type's formula
// (scope + anchor); normalization knobs (M/N/exclude) ride through
// untouched. Plugin types keep the caller's cfg verbatim — their hash
// is never computed here. GUARD (add-assertion-strict): the FOUR-window
// family's decomposer only; assertion_strict is not expressible in
// these knobs and is branched explicitly BEFORE any fall-through here
// (FingerprintOfType's FPTypeAssertionStrict case).
func cfgForType(cfg FingerprintConfig, fpType string) FingerprintConfig {
	cs, a := scopeAndAnchorOf(fpType)
	cfg.CaseScoped = cs
	cfg.SignatureAnchor = a
	return cfg
}

// TypedFingerprints computes EVERY builtin type's hash of one failure in
// a single normalization pass (frames and message lines are rendered
// once; each hash is one sha256 over the pre-rendered lines — the
// ingest hot path pays ~4 hashes, not 4 normalizations). Plugin types
// are absent by construction: they are the async hook's answer, never
// recomputed from text.
func TypedFingerprints(cfg FingerprintConfig, stableKey, status, message, trace string) []TypedFingerprint {
	msg := messageLinesOf(cfg, message)
	frames := survivingFrames(cfg, trace)
	n := cfg.lines()
	top := frames
	if len(top) > n {
		top = top[:n]
	}
	bottom := frames
	if len(bottom) > n {
		bottom = bottom[len(bottom)-n:]
	}
	statusLine := strings.ToLower(strings.TrimSpace(status))
	out := make([]TypedFingerprint, 0, len(BuiltinFingerprintTypes))
	out = append(out,
		TypedFingerprint{Type: FPTypeTop, Hash: hashTyped(false, stableKey, statusLine, msg, top)},
		TypedFingerprint{Type: FPTypeBottom, Hash: hashTyped(false, stableKey, statusLine, msg, bottom)},
		TypedFingerprint{Type: FPTypeCaseTop, Hash: hashTyped(true, stableKey, statusLine, msg, top)},
		TypedFingerprint{Type: FPTypeCaseBottom, Hash: hashTyped(true, stableKey, statusLine, msg, bottom)},
	)
	return out
}

// hashTyped is the historical Fingerprint domain logic over
// pre-rendered lines (v1 = case-scoped, v2 = unscoped — the tags keep
// the typed families disjoint from each other and byte-identical to
// their historical spellings).
func hashTyped(caseScoped bool, stableKey, status string, msg, frames []string) string {
	h := sha256.New()
	if caseScoped {
		h.Write([]byte("v1\n"))
		h.Write([]byte(stableKey))
		h.Write([]byte("\n"))
	} else {
		h.Write([]byte("v2\n"))
	}
	h.Write([]byte(status))
	h.Write([]byte("\n"))
	for _, l := range msg {
		h.Write([]byte(l))
		h.Write([]byte("\n"))
	}
	for _, l := range frames {
		h.Write([]byte(l))
		h.Write([]byte("\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// assertionStrictTag is assertion_strict's OWN gen-0 domain tag (the
// generation-tag law; slice 4a's domainTag(type, gen) wraps it when
// the async families land) — NOT v1/v2/m1: the typed families stay
// disjoint. The tag string is pinned by test.
const assertionStrictTag = "a1\n"

// AssertionStrictKey renders the assertion_strict identity of one
// failure (add-assertion-strict — a pure function, no I/O,
// deterministic; inputs exactly the four text fields, NO stable key:
// the strict identity is unscoped). THE FORMULA: the strict key
// contains TOP'S FULL INPUT — §1 the status render (the same
// strings.ToLower(strings.TrimSpace(status)) hashTyped writes), §2 the
// M normalized message lines (messageLinesOf VERBATIM — no second M
// knob, no re-split), §3 the N top-window frames (the first N of the
// SAME surviving-frames pass top slices) — PLUS the extras: §4 the M
// literals-kept message lines (literalsKeptLine — the masks and the
// quote strip never run), §5 the first surviving RAW trace frame
// (exact bytes minus ONE trailing "\r"; the line number rides inside
// them). §6: no surviving frame ⇒ "" (NO FACT — the extras refine a
// top identity, they are not one; an empty hash never enters the
// registry).
//
// THE SUBSET-BY-CONSTRUCTION PROPERTY: the leading sections of any
// strict key DECODE to exactly top's input, so identical strict keys
// ⇒ identical top inputs ⇒ identical `top` hashes — every
// assertion_strict group is a subset of exactly ONE top group, by
// construction (the oracle still checks it on the corpus).
//
// THE ENCODING: the tag, a fixed-width u32 big-endian section COUNT,
// then per section a fixed-width u64 big-endian byte LENGTH followed
// by exactly that many bytes (sections in the fixed order §1–§5;
// empty sections still emitted — a missing middle section can never
// be read as a shorter list). The stored hash is
// hex(sha256(tag || frame)) — same column shape as every stored fact;
// the hash is OPAQUE (no test, doc or UI asserts anything of its bytes
// beyond equality/inequality between keys of inputs).
func AssertionStrictKey(cfg FingerprintConfig, status, message, trace string) string {
	secs, ok := AssertionStrictSections(cfg, status, message, trace)
	if !ok {
		return "" // §6: no surviving frame ⇒ no fact
	}
	sum := sha256.Sum256(assertionStrictEncode(secs))
	return hex.EncodeToString(sum[:])
}

// AssertionStrictSections renders the strict key's section list (the
// §1–§5 order; ok=false when §6 holds — no surviving frame, no fact).
// Exposed for the decode-level oracles (the subset proof's reader and
// the unambiguity round trip): the sections ARE the key's pre-hash
// truth, AssertionStrictKey is their opaque digest.
func AssertionStrictSections(cfg FingerprintConfig, status, message, trace string) ([]string, bool) {
	norm := messageLinesOf(cfg, message)        // §2 — verbatim
	lit := literalsKeptLinesOf(cfg, message)    // §4
	pairs := survivingFramesWithRaw(cfg, trace) // §3+§5 — ONE pass
	if len(pairs) == 0 {
		return nil, false // §6: no surviving frame ⇒ no fact
	}
	n := cfg.lines()
	secs := make([]string, 0, 2+len(norm)+len(lit)+min(n, len(pairs)))
	secs = append(secs, strings.ToLower(strings.TrimSpace(status))) // §1
	secs = append(secs, norm...)                                    // §2
	for i := 0; i < n && i < len(pairs); i++ {                      // §3 — the top window
		secs = append(secs, pairs[i].norm)
	}
	secs = append(secs, lit...)       // §4
	secs = append(secs, pairs[0].raw) // §5
	return secs, true
}

// assertionStrictEncode frames the sections so no boundary can shift:
// the tag, then the fixed-width count, then per section its
// fixed-width length and exactly that many bytes. THE ADVERSARIAL
// UNAMBIGUITY LAW: distinct tuples ⇒ distinct encodings (quotes,
// embedded \n/\r, delimiter-lookalikes, multi-byte and invalid UTF-8,
// empty beside non-empty sections, and the concatenation class
// ["ab","c"] vs ["a","bc"] — all decode-injective; the unambiguity
// suite is the gate).
func assertionStrictEncode(sections []string) []byte {
	buf := make([]byte, 0, 64)
	buf = append(buf, assertionStrictTag...)
	var w [8]byte
	binary.BigEndian.PutUint32(w[:4], uint32(len(sections))) //nolint:gosec // G115: one message's section list (the status, at most MessageLines message lines, at most lines() frames, at most MessageLines kept-literal lines, one raw frame), both knobs capped at 32 by the settings validation (settings.go), so at most 98 sections, far below 2^32 (fix-lint-gosec, R-LG-1)
	buf = append(buf, w[:4]...)
	for _, s := range sections {
		binary.BigEndian.PutUint64(w[:], uint64(len(s)))
		buf = append(buf, w[:]...)
		buf = append(buf, s...)
	}
	return buf
}

// assertionStrictDecode is the encoder's inverse (the round-trip half
// of the unambiguity law; also the subset oracle's reader — it
// extracts the leading sections a strict key carries of top's input).
// Errors on truncation and trailing bytes: the encoder never produces
// either, so a non-nil error means the bytes are not a strict frame.
func assertionStrictDecode(frame []byte) ([]string, error) {
	tag := []byte(assertionStrictTag)
	if !bytes.HasPrefix(frame, tag) {
		return nil, fmt.Errorf("assertion-strict frame: bad tag")
	}
	b := frame[len(tag):]
	if len(b) < 4 {
		return nil, fmt.Errorf("assertion-strict frame: short count")
	}
	cnt := binary.BigEndian.Uint32(b[:4])
	b = b[4:]
	secs := make([]string, 0, min(int(cnt), 64))
	for i := uint32(0); i < cnt; i++ {
		if len(b) < 8 {
			return nil, fmt.Errorf("assertion-strict frame: short length")
		}
		ln := binary.BigEndian.Uint64(b[:8])
		b = b[8:]
		if uint64(len(b)) < ln {
			return nil, fmt.Errorf("assertion-strict frame: short section")
		}
		secs = append(secs, string(b[:ln]))
		b = b[ln:]
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("assertion-strict frame: trailing bytes")
	}
	return secs, nil
}

// FingerprintOfType answers one type's hash of a failure (the single
// hash the matching tiers probe). Placement is the registry's answer
// (the vocabulary law): a SYNC type computes from text (the four
// fingerprint windows; the message identity), an async type answers
// "" — its hashes exist only as stored facts (result_fingerprints /
// the registry), never recomputed. A nil registry reads the
// compiled-in builtin placement table (hand-built contexts; the
// async-family early-out holds either way).
func FingerprintOfType(cfg FingerprintConfig, reg *DetectorRegistry, fpType, stableKey, status, message, trace string) string {
	if IsAsyncTypeName(fpType) {
		return "" // the async family: host-forced async, never computed from text
	}
	if reg != nil && !reg.IsSyncType(fpType) {
		return "" // unknown to the registry: never computed either
	}
	if fpType == "" {
		fpType = FPTypeTop
	}
	if fpType == FPTypeMessage {
		// the message detector's formula (the m1 tag — gen-0's domain tag)
		return MessageKey(cfg, status, message)
	}
	if fpType == FPTypeAssertionStrict {
		// the strict window's OWN key (the a1 tag) — the EXPLICIT branch
		// BEFORE the cfgForType fall-through (the FPTypeMessage
		// precedent): without it the fall-through silently answers
		// TOP's hash under the strict name (the regression the review
		// caught; the differs-from-top gate fails exactly that bug).
		return AssertionStrictKey(cfg, status, message, trace)
	}
	// One full pass (the single-hash paths are off the per-result hot
	// loop; TypedFingerprints' shared-render form serves the seeding).
	c := cfgForType(cfg, fpType)
	return Fingerprint(c, stableKey, status, message, trace)
}

// ResolveMatchType maps a failure to the CONCRETE builtin type it
// matches under, given the resolved selector. asyncOK=false (no async
// producer attached, the producer down, or the ingest-time stamp —
// async types are consumer-only by law) makes an async selection fall
// back to the builtin rule (logged by the caller): builtin matching
// never breaks while an async producer is unavailable.
func ResolveMatchType(cfg FingerprintConfig, selector, status string, asyncOK bool) string {
	switch selector {
	case "", FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom, FPTypeAssertionStrict:
		if selector == "" {
			// the legacy derivation: the anchor rule (auto resolves by
			// status) scoped by the case knob — bit-for-bit the
			// pre-typed-world matching key.
			a := cfg.anchor(status)
			if cfg.CaseScoped {
				return "case_" + a // case_top / case_bottom
			}
			return a
		}
		return selector
	case FPTypeAuto:
		if strings.EqualFold(strings.TrimSpace(status), "broken") {
			return FPTypeBottom
		}
		return FPTypeTop
	default:
		// The async family (plugin: | js: — the vocabulary law): the name
		// passes through when async producers may participate; its
		// PLACEMENT (never a sync path) is the registry's answer, and the
		// availability gate lives in the caller (matchTypeForInput).
		if IsAsyncTypeName(selector) && asyncOK {
			return selector
		}
		// an async type while its producer is unavailable (or an unknown
		// value): the builtin rule — over-split stays impossible, the
		// log names the fallback.
		a := cfg.anchor(status)
		if cfg.CaseScoped {
			return "case_" + a
		}
		return a
	}
}
