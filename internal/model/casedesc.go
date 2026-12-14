// Case-description vocabulary (openspec add-case-descriptions-versions):
// the markdown description synced from a case's last result until
// edited, the pin/reset semantics, tagged manual revisions, and the
// qualified version key. Kept in its own file — model.go is a shared
// touchpoint (same discipline as collab.go / milestones.go).
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode/utf8"
)

// Case-description audit actions (audit_log.action vocabulary; targets
// are 'case:<caseId>' so the changelog read finds them by exact match —
// the ONE timeline: every revision writes its audit row carrying the
// revision id/number/tag, and the Activity tab renders that row).
const (
	AuditCaseDescriptionEdit  = "case.description.edit"
	AuditCaseDescriptionReset = "case.description.reset"
)

// Case-revision kinds (case_revisions.kind CHECK vocabulary).
const (
	CaseRevisionDescription = "description"
	CaseRevisionLabels      = "labels"
	CaseRevisionPin         = "pin"
)

// ValidCaseRevisionKind reports whether k is in the revision vocabulary.
func ValidCaseRevisionKind(k string) bool {
	switch k {
	case CaseRevisionDescription, CaseRevisionLabels, CaseRevisionPin:
		return true
	}
	return false
}

// EventCaseDescriptionUpdated is the SSE event of a MANUAL description
// write (edit or reset): the case view refreshes its pin state. The
// ingest sync stays silent — batch.ingested already flows per batch,
// and a per-result description event would be noise on the hot path.
// Namespaced like the case.* collab registry style; defined here, not
// in internal/events, to keep this change zero-touch on the shared
// registry file.
const EventCaseDescriptionUpdated = "case.description.updated"

// MaxCaseDescriptionBytes caps the stored case description. 64 KiB:
// generous for a description document (comments cap at 16 KiB), far
// below any audit snapshot the changelog renders.
const MaxCaseDescriptionBytes = 64 << 10

// TruncateCaseDescription bounds a synced description to
// MaxCaseDescriptionBytes ON A RUNE BOUNDARY: a byte cut at the cap can
// split a multibyte character, and Postgres rejects the invalid UTF-8
// with the whole upload behind it (review fix 7). Oversized honest
// payloads truncate with a visible marker.
func TruncateCaseDescription(s string) string {
	if len(s) <= MaxCaseDescriptionBytes {
		return s
	}
	cut := MaxCaseDescriptionBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut-- // back up to the start of the split rune and drop it whole
	}
	return s[:cut] + "\n\n…(truncated)"
}

// DescriptionSyncHash is the change-only guard's hash (sha256 hex of
// the stored value) — ONE definition shared by the ingest sync and
// the manual writes, so the pinned/unpinned paths can never disagree
// about what "unchanged" means.
func DescriptionSyncHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// maxResultDescriptionParseBytes is the junk guard on the PARSE side:
// a result file whose description fields exceed it passes them as
// absent (the aiVerdict contract's boundAIVerdictPass discipline — an
// optional field never quarantines a result file). Result-file caps
// already bound the upload; this only stops pathological payloads from
// riding the sync.
const maxResultDescriptionParseBytes = 1 << 20

// BoundResultDescription applies the parse-side junk guard: over-long
// or over-long-HTML inputs read as absent.
func BoundResultDescription(desc, html string) (string, string) {
	if len(desc) > maxResultDescriptionParseBytes {
		desc = ""
	}
	if len(html) > maxResultDescriptionParseBytes {
		html = ""
	}
	return desc, html
}

// The version-key qualification (the owner's "version label adds just a
// tag to the edit" rule, made addressable): versions usually live in
// RUN properties, labels only sometimes — the setting carries a
// QUALIFIED key so both spaces share one setting without collisions.
//
// Storage: project = project_settings key "cases.version_label"; global
// = settings row "cases.version_label" (JSON string, never secret).
// Resolution: project > global > "" (off — revisions stay untagged).
const (
	// CaseVersionLabelKey is the settings key on BOTH planes.
	CaseVersionLabelKey = "cases.version_label"
	// CaseVersionLabelQualifiers are the two address spaces.
	CaseVersionLabelQualifierLabel    = "label"
	CaseVersionLabelQualifierProperty = "property"
)

// CaseVersionKey is one parsed qualified key (label:<kind> |
// property:<key>). Zero value = off.
type CaseVersionKey struct {
	Scope string // label | property
	Key   string
}

// Off reports whether no key is configured.
func (v CaseVersionKey) Off() bool { return v.Scope == "" || v.Key == "" }

// String renders the canonical qualified form.
func (v CaseVersionKey) String() string {
	if v.Off() {
		return ""
	}
	return v.Scope + ":" + v.Key
}

// ParseCaseVersionKey parses a qualified version key. "" parses to the
// off state (no error — unset IS the default). Anything else must be
// label:<kind> | property:<key> with shape-valid kind/key halves.
func ParseCaseVersionKey(raw string) (CaseVersionKey, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return CaseVersionKey{}, nil
	}
	scope, key, ok := strings.Cut(raw, ":")
	if !ok {
		return CaseVersionKey{}, errBadVersionKey(raw, "want label:<kind> or property:<key>")
	}
	key = strings.TrimSpace(key)
	switch scope {
	case CaseVersionLabelQualifierLabel:
		if !ValidLabelKind(key) {
			return CaseVersionKey{}, errBadVersionKey(raw, "label kind shape invalid")
		}
	case CaseVersionLabelQualifierProperty:
		if key == "" || len(key) > 128 {
			return CaseVersionKey{}, errBadVersionKey(raw, "property key must be 1-128 chars")
		}
	default:
		return CaseVersionKey{}, errBadVersionKey(raw, "qualifier must be label or property")
	}
	return CaseVersionKey{Scope: scope, Key: key}, nil
}

// errBadVersionKey is the one error shape the parser answers (kept a
// plain error so both the settings validator and the tag capture can
// wrap it in their own honest 400s / logs).
type caseVersionKeyError struct{ raw, why string }

func (e *caseVersionKeyError) Error() string {
	return "cases.version_label " + e.raw + ": " + e.why
}

func errBadVersionKey(raw, why string) error {
	return &caseVersionKeyError{raw: raw, why: why}
}

// PromoteCaseLabels filters one result's labels down to the kinds the
// registry promotes (label_kinds.use_case), returning the
// deterministic promoted set (kind asc, value asc, deduped) — the
// case-level label chips.
func PromoteCaseLabels(labels []Label, useCaseKinds map[string]bool) []Label {
	seen := make(map[Label]bool, len(labels))
	out := make([]Label, 0, len(labels))
	for _, l := range labels {
		if !useCaseKinds[l.Name] || seen[l] {
			continue
		}
		seen[l] = true
		out = append(out, l)
	}
	sortLabels(out)
	return out
}

// sortLabels orders name asc then value asc (the promoted set's
// canonical order — hashable, diffable, byte-stable).
func sortLabels(ls []Label) {
	for i := 1; i < len(ls); i++ {
		for j := i; j > 0 && labelLess(ls[j], ls[j-1]); j-- {
			ls[j], ls[j-1] = ls[j-1], ls[j]
		}
	}
}

func labelLess(a, b Label) bool {
	if a.Name != b.Name {
		return a.Name < b.Name
	}
	return a.Value < b.Value
}
