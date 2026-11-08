// Failure projection + the AI-verdict ingest contract (openspec
// add-analytics-foundations, section 1).
//
// test_results.message_key is the normalized message identity behind
// failures-by-reason grouping (Zebrunner's MESSAGE_HASH_CODE lesson): the
// unconfirmed failures of one reason share one key without a defect. The
// shape is the triage message tier's — status + the FIRST normalized
// message line, no case key — so an unconfirmed group lines up with the
// message-tier defect suggestions. PARITY LAW: this must classify
// byte-identically to triage.MessageKey under its DEFAULT config
// (MessageLines=1) — the normalization below mirrors
// triage.NormalizeLine; ingest writes the column at result insert, the
// triage lane re-stamps defect_id only on explicit re-match.
// The parity holds at the MessageLines=1 DEFAULT ONLY: a deployment
// that raises triage's MessageLines re-shapes triage.MessageKey while
// this projection stays first-line — the two then diverge by design.
//
// The AI verdict is the learnings contract: an optional free-text
// verdict + suggested next action on a result, supplied by EXTERNAL
// AI runners or plugins (examples/plugins/ai-verdict is the format doc
// in executable form). Testorama never runs anything; the column is
// storage only.
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// mkUUID etc. mirror triage.NormalizeLine's replacements BYTE-FOR-BYTE —
// see the parity law in the file comment. (Copies, not a shared helper,
// because triage sits above query/model in the import graph; the
// failure-projection tests pin the shapes both sides rely on.)
var (
	mkUUID     = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	mkEpochMs  = regexp.MustCompile(`\b1[6-9]\d{13}\b|\b1[6-9]\d{11}\b|\b1[6-9]\d{9}\b|\b1[6-9]\d{8}\b`)
	mkISOStamp = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}[Tt ]\d{2}:\d{2}(:\d{2})?(\.\d+)?([Zz]|[+-]\d{2}:?\d{2})?\b`)
	mkHex0x    = regexp.MustCompile(`(?i)\b0x[0-9a-f]+\b`)
	mkHexRun   = regexp.MustCompile(`(?i)\b[0-9a-f]{12,}\b`)
	mkDuration = regexp.MustCompile(`\b\d+(?:\.\d+)?\s*(?:ms|µs|us|ns|s)\b`)
	mkNumber   = regexp.MustCompile(`\b\d+(?:\.\d+)?\b`)
	mkQuote    = regexp.MustCompile("[\"'`]")
	mkSpaces   = regexp.MustCompile(`\s+`)
)

// NormalizeMessageLine is the one-line normalization shared by the
// projection (parity law: triage.NormalizeLine's shape).
func NormalizeMessageLine(line string) string {
	s := strings.TrimSpace(strings.ToLower(line))
	if s == "" {
		return ""
	}
	s = mkUUID.ReplaceAllString(s, "<uuid>")
	s = mkEpochMs.ReplaceAllString(s, "<ts>")
	s = mkISOStamp.ReplaceAllString(s, "<ts>")
	s = mkHex0x.ReplaceAllString(s, "<hex>")
	s = mkHexRun.ReplaceAllString(s, "<hex>")
	s = mkDuration.ReplaceAllString(s, "<dur>")
	s = mkNumber.ReplaceAllString(s, "<n>")
	s = mkQuote.ReplaceAllString(s, "")
	s = mkSpaces.ReplaceAllString(s, " ")
	return s
}

// ResultMessageKey hashes the result's message-tier identity: status +
// the first normalized message line. Written ONCE at result insert
// (frozen like every snapshot column); empty message lines participate
// like the triage tier's do.
func ResultMessageKey(status, message string) string {
	first := ""
	for _, raw := range strings.Split(message, "\n") {
		first = NormalizeMessageLine(raw)
		break
	}
	h := sha256.New()
	h.Write([]byte("m1\n"))
	h.Write([]byte(strings.ToLower(strings.TrimSpace(status))))
	h.Write([]byte("\n"))
	h.Write([]byte(first))
	h.Write([]byte("\n"))
	return hex.EncodeToString(h.Sum(nil))
}

// --- the AI-verdict ingest contract -------------------------------------------

// AIVerdictMaxLen bounds the stored verdict payload (a verdict is a
// sentence or two, not an essay).
const AIVerdictMaxLen = 4096

// AIVerdict is the structured shape of the free-text contract: a short
// verdict plus an optional suggested next action. The wire/storage form
// is its JSON encoding (one column); runners that only have a sentence
// may store {"verdict": "..."} alone.
type AIVerdict struct {
	Verdict    string `json:"verdict"`
	NextAction string `json:"nextAction,omitempty"`
}

// ParseAIVerdict validates a raw stored/wire payload: empty or absent →
// nil (no verdict); must be a JSON object with at least a non-empty
// verdict, within the length bound. Anything else is a contract error
// (ingest records it, never fails the batch over an optional column).
func ParseAIVerdict(raw string) (*AIVerdict, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	if len(raw) > AIVerdictMaxLen {
		return nil, errAIVerdict("ai verdict payload longer than %d chars", AIVerdictMaxLen)
	}
	var v AIVerdict
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, errAIVerdict("ai verdict payload is not the {verdict,nextAction} JSON object: %v", err)
	}
	if strings.TrimSpace(v.Verdict) == "" {
		return nil, errAIVerdict("ai verdict payload needs a non-empty \"verdict\"")
	}
	return &v, nil
}

// ParseAIVerdictWire normalizes the contract's WIRE value — the raw
// aiVerdict JSON — which arrives in BOTH forms: the OBJECT the format
// doc documents (examples/plugins/ai-verdict emits {"verdict":…}), and
// the STRING-ENCODED canonical payload (the string-typed carriers:
// report import pass-through, pre-contract files). Both normalize to
// the canonical stored string via ParseAIVerdict semantics; absent,
// null, or any contract violation yields "" (store nothing — the
// column is optional and never fails the batch over a bad verdict).
func ParseAIVerdictWire(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ""
	}
	payload := trimmed
	if trimmed[0] == '"' { // the string-encoded form: unwrap once
		var s string
		if json.Unmarshal([]byte(trimmed), &s) != nil {
			return ""
		}
		payload = s
	}
	v, err := ParseAIVerdict(payload)
	if err != nil || v == nil {
		return ""
	}
	return EncodeAIVerdict(v)
}

// EncodeAIVerdict renders the canonical stored form (” = none). The
// output is length-GUARDED: the bound applies to the encoded JSON —
// escaping overhead included (a verdict of quotes/newlines expands ~6x
// under \uXXXX) — so the encoder clamps the fields until the marshaled
// form fits AIVerdictMaxLen. Every value EncodeAIVerdict emits parses
// back through ParseAIVerdict (the round-trip invariant).
func EncodeAIVerdict(v *AIVerdict) string {
	if v == nil || strings.TrimSpace(v.Verdict) == "" {
		return ""
	}
	verdict := strings.TrimSpace(v.Verdict)
	nextAction := strings.TrimSpace(v.NextAction)
	// Clamp loop: trim the roomier field by the overflow (+ escape
	// slack), on rune boundaries, until the marshaled form fits. A few
	// iterations at worst (each cut covers the worst-case expansion).
	for i := 0; i < 64; i++ {
		b, err := json.Marshal(AIVerdict{Verdict: verdict, NextAction: nextAction})
		if err != nil {
			return ""
		}
		if len(b) <= AIVerdictMaxLen {
			return string(b)
		}
		overflow := len(b) - AIVerdictMaxLen
		if len(verdict) >= len(nextAction) {
			verdict = trimTailRunes(verdict, overflow+16)
		} else {
			nextAction = trimTailRunes(nextAction, overflow+16)
		}
		if verdict == "" {
			return "" // nothing sayable within the bound
		}
	}
	return ""
}

// trimTailRunes removes ~n bytes from the end of s, backing off to a
// UTF-8 rune boundary (never splits a multibyte rune).
func trimTailRunes(s string, n int) string {
	if n >= len(s) {
		return ""
	}
	cut := len(s) - n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

type aiVerdictError struct{ msg string }

func (e *aiVerdictError) Error() string { return e.msg }

func errAIVerdict(format string, a ...any) error {
	return &aiVerdictError{msg: fmt.Sprintf(format, a...)}
}
