// Package metrics implements attachment-carried metric history (openspec
// add-metric-history): parsers for the three carrier formats, ingest-time
// extraction into typed rows at result grain, the per-project dim allowlist
// and unit-drift quarantine, per-run summaries, the query surface (registry,
// series with grouping over point context, chart preferences) and serving
// normalization for the +metrics MIME markers.
//
// Design decisions (recorded once, normative for this package):
//
//   - Carriers (design "Decisions"): long CSV auto-detected by the reserved
//     header (`metric,value` as the first two header cells); wide CSV ONLY by
//     declared MIME `text/csv+metrics` (first column `t`, fan-out at parse —
//     wide headers are ambiguous and never auto-sniffed); JSON envelope by
//     declared `application/json+metrics` OR, in `auto` mode only, by exact
//     shape (metric + value|points, every key known). Strict carrier
//     detection over sniffing: a mis-sniffed metric is a permanent phantom
//     series in a forever table.
//   - Project toggle off|auto|strict, default OFF (metrics_config table).
//     `strict` extracts only DECLARED carriers (+metrics MIME, or the long
//     CSV reserved header, which is itself an unambiguous declaration);
//     `auto` additionally auto-shapes JSON envelopes.
//   - Extraction is best-effort post-commit at ingest: a parse failure or DB
//     hiccup logs and skips — it NEVER fails the upload; the attachment
//     stays a normal attachment (raw bytes are already stored append-only).
//   - captured_at anchors to the result's execution time (start_ms + t
//     offset in seconds), never ingest time — re-uploads and backfills must
//     not skew trends.
//   - Series identity = case x metric name x identity-dims from the
//     per-project allowlist (default EMPTY; testRun properties are
//     cardinality landmines and never implicitly dims). Unknown dims and
//     breakdown-class dims are stored as point annotations only. Test
//     parameters already fold into case identity and are never dims.
//   - Unit drift on an existing (case, name, identity) series → rows stored
//     but flagged quarantine, never silently merged; the registry surfaces
//     the conflict.
//   - Cardinality cap (TESTORAMA_METRICS_CARDINALITY_CAP, default 10000
//     distinct series per project, mirroring TESTORAMA_CASE_DURATION_CAP):
//     new series beyond the cap are dropped-and-logged; existing series
//     keep appending.
//   - Retention posture (spec 03): scalar rows and per-run summaries live
//     forever (case_aggregates sibling, registered in the rebuild-exclusion
//     list — non-derivable after attachment pruning); dense point rows stay
//     only as long as their result/blob does.
//   - Serving transparency: `+metrics` structured suffixes (RFC 6839) are
//     dropped at every serving boundary (NormalizeServeMime) — the vendored
//     viewer and raw endpoints see plain text/csv / application/json. The
//     marker survives verbatim in the DB and ingest, where its job is.
package metrics

import (
	"strings"
)

// ValueType is the stored type of a metric point.
type ValueType string

const (
	TypeNumber      ValueType = "number"
	TypeState       ValueType = "state"
	TypeCategorical ValueType = "categorical"
)

// MIME markers (RFC 6839 structured suffixes are the standard extension
// point; allure adapters accept free-form type strings).
const (
	// MIMEWideCSV declares a wide-CSV metric attachment (first column `t`).
	MIMEWideCSV = "text/csv+metrics"
	// MIMEJSON declares a JSON-envelope metric attachment.
	MIMEJSON = "application/json+metrics"
)

// Mode is the per-project extraction toggle.
type Mode string

const (
	ModeOff    Mode = "off"
	ModeAuto   Mode = "auto"
	ModeStrict Mode = "strict"
)

// ValidMode reports whether raw is a legal toggle value.
func ValidMode(raw string) bool {
	switch Mode(raw) {
	case ModeOff, ModeAuto, ModeStrict:
		return true
	}
	return false
}

// Point is one typed metric point in the internal row format (all carriers
// normalize to this; wide CSV fans out at parse time).
type Point struct {
	Name     string
	Unit     string
	Type     ValueType
	ValueNum float64
	ValueStr string
	// OffsetSec is the point's t offset from the result's execution time,
	// in seconds (may be fractional; 0 for scalars).
	OffsetSec float64
	// Dims carries every declared dim (envelope/CSV columns); the allowlist
	// decides identity vs annotation at extraction time.
	Dims map[string]string
	// Dense marks points of a dense series — wide CSV columns, JSON
	// points[], and long-CSV rows carrying a t value: they prune with
	// their blob; scalars (dense=false) live forever.
	Dense bool
}

// NormalizeServeMime drops the +metrics structured-suffix marker at serving
// boundaries: "text/csv+metrics" → "text/csv" (parameters after `;`
// preserved). The marker survives verbatim in the DB and ingest (its
// actual job); the embedded viewer (which prefix-matches text/ but
// exact-matches application/json) and every downstream consumer see the
// base type and behave exactly as before.
func NormalizeServeMime(mime string) string {
	v := strings.TrimSpace(mime)
	base, params := v, ""
	if i := strings.IndexByte(v, ';'); i >= 0 {
		base, params = v[:i], v[i:]
	}
	if strings.HasSuffix(strings.ToLower(base), "+metrics") {
		return base[:len(base)-len("+metrics")] + params
	}
	return mime
}

// DeclaredWideCSV reports whether a declared mime marks a wide-CSV carrier
// (case-insensitive; parameters after `;` ignored).
func DeclaredWideCSV(declared string) bool {
	return mimeEquals(declared, MIMEWideCSV)
}

// DeclaredJSON reports whether a declared mime marks a JSON-envelope carrier.
func DeclaredJSON(declared string) bool {
	return mimeEquals(declared, MIMEJSON)
}

func mimeEquals(declared, want string) bool {
	v := strings.ToLower(strings.TrimSpace(declared))
	if i := strings.IndexByte(v, ';'); i >= 0 {
		v = strings.TrimSpace(v[:i])
	}
	return v == want
}
