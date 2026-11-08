package triage

// The defect-compare star pairing (openspec add-defect-view-refactoring
// S0, design §4): one base occurrence against every other occurrence of
// the same defect, across runs and cases, over time. Keyed by rid (NOT
// caseId - same-case occurrences must not collapse), transition classes
// are meaningless (every row fails by definition), so the comparison
// dimension is sameness of the failure body plus time: separate
// length-prefixed sha256 digests for message / trace / the rest, fixed
// 32 bytes per part per row - payload text streams through and never
// accumulates (the same discipline the run-pairing compare holds).
//
// Boundary posture (the gateCompareRun law, defect edition): the defect
// gate is GetDefect's project scope + standing boundary - a foreign or
// invisible defect id is the plain no-leak 404. Rows add the hidden
// seam (hidden results and results of hidden runs never pair). An
// explicit base rid that is not an occurrence of this defect is an
// honest 400, never a silent fallback - the caller picked it.

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	"github.com/burgdev/testorama/internal/ingest"
)

// Body-difference classes (which part differs from base).
const (
	BodySame    = "same"
	BodyMessage = "message"
	BodyTrace   = "trace"
	BodyOther   = "other"
)

// digestFields folds length-prefixed fields into one sha256 digest:
// no concatenation of values can collide with another field split (the
// run-pairing compare's bodyDigest rule, restated here because the
// query-plane helper is unexported and this change stays zero-touch on
// internal/query).
func digestFields(fields ...string) [sha256.Size]byte {
	h := sha256.New()
	var lenBuf [8]byte
	for _, f := range fields {
		binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(f)))
		_, _ = h.Write(lenBuf[:])
		_, _ = h.Write([]byte(f))
	}
	var out [sha256.Size]byte
	copy(out[:], h.Sum(nil))
	return out
}

// bodyDigest6 digests the full failure body: identity (name/fullName -
// a rename within the same case is a change) + error (message/trace) +
// structured content (parameters/steps). The `differs` mark of the
// occurrence list compares these.
func bodyDigest6(name, fullName, message, trace, params, steps string) [sha256.Size]byte {
	return digestFields(name, fullName, message, trace, params, steps)
}

// --- tiny keyset cursors (the query plane's shape, defect-plane copy) --------------

// cursorPayloadT mirrors the query plane's cursor: a fingerprint that
// binds the cursor to one (order, base, scope) walk plus the ordered
// key values. A cursor from another walk refuses loudly (400) instead
// of paging sideways.
type cursorPayloadT struct {
	F string   `json:"f"`
	V []string `json:"v"`
}

func encodeCursorT(fingerprint string, vals ...string) string {
	b, _ := json.Marshal(cursorPayloadT{F: fingerprint, V: vals})
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodeCursorT validates shape + fingerprint and coerces the leading
// value to int64 (the (at, rid) keyset's time half).
func decodeCursorT(after, fingerprint string) ([2]any, *ingest.APIError) {
	var out [2]any
	raw, err := base64.RawURLEncoding.DecodeString(after)
	if err != nil {
		return out, badReqCursor("cursor is not valid base64")
	}
	var p cursorPayloadT
	if err := json.Unmarshal(raw, &p); err != nil {
		return out, badReqCursor("cursor payload is malformed")
	}
	if p.F != fingerprint {
		return out, badReqCursor("cursor was built for a different walk (order/base/scope); drop ?cursor= and restart paging")
	}
	if len(p.V) != 2 {
		return out, badReqCursor("cursor payload is malformed (needs the (at, rid) pair)")
	}
	at, err := strconv.ParseInt(p.V[0], 10, 64)
	if err != nil {
		return out, badReqCursor("cursor payload is malformed (at is not a timestamp)")
	}
	out[0], out[1] = at, p.V[1]
	return out, nil
}

func badReqCursor(msg string) *ingest.APIError {
	return &ingest.APIError{Status: 400, Code: "bad-cursor", Message: msg}
}

// --- the star pairing ---------------------------------------------------------------

// DefectCompareItem is one occurrence vs the base.
type DefectCompareItem struct {
	RID           string `json:"rid"`
	TestRunID     string `json:"testrunId"`
	RunTitle      string `json:"runTitle"`
	Branch        string `json:"branch"`
	CaseID        string `json:"caseId"`
	CaseName      string `json:"caseName"`
	At            int64  `json:"at"`
	Status        string `json:"status"`
	Duration      int64  `json:"duration"` // ms
	SameCase      bool   `json:"sameCase"`
	Body          string `json:"body"`          // same | message | trace | other
	DurationDelta int64  `json:"durationDelta"` // ms, vs base (signed)
}

// DefectCompareDelta is the envelope strip over the WHOLE filtered set
// (never just the page).
type DefectCompareDelta struct {
	Same           int64 `json:"same"`
	MessageDiffers int64 `json:"messageDiffers"`
	TraceDiffers   int64 `json:"traceDiffers"`
	OtherDiffers   int64 `json:"otherDiffers"`
	Cases          int64 `json:"cases"`
	Runs           int64 `json:"runs"`
	FirstAt        int64 `json:"firstAt"`
	LastAt         int64 `json:"lastAt"`
}

// DefectCompareResult is the handler envelope's core.
type DefectCompareResult struct {
	Items        []DefectCompareItem
	Delta        DefectCompareDelta
	Total        int64
	Limit        int
	NextCursor   string
	BaseRID      string
	BaseResolved string // "explicit" | "oldest"
}

// DefectCompareOpts is the request surface: base rid ("" = oldest,
// first seen), order asc|desc (default desc = newest first), scope
// all|case|branch, keyset cursor, page limit.
type DefectCompareOpts struct {
	Base   string
	Order  string
	Scope  string
	Cursor string
	Limit  int
}

// cmpRow is one occurrence folded to display fields + three part
// digests (message / trace / other). Payload text never survives the
// scan.
type cmpRow struct {
	rid, testRunID, runTitle, branch string
	caseID, caseName, status         string
	at                               int64
	duration                         int64
	msgDig, traceDig, otherDig       [sha256.Size]byte
}

// DefectCompare pairs the defect's occurrences against one base.
func (s *Service) DefectCompare(ctx context.Context, project, defectID string, o DefectCompareOpts) (*DefectCompareResult, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
	}
	if o.Limit <= 0 || o.Limit > 200 {
		o.Limit = 50
	}
	asc := o.Order == "asc"
	switch o.Scope {
	case "", "all", "case", "branch":
	default:
		return nil, badReq("scope must be all | case | branch, got %q", o.Scope)
	}
	if o.Scope == "" {
		o.Scope = "all"
	}

	// Load every occurrence row (rid-keyed; the same case twice never
	// collapses). Fixed-size digests retained per row.
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT o.result_id, o.testrun_id, COALESCE(l.title,''), `+branchPropSQL+`,
			o.case_id, COALESCE(c.full_name,''), o.created_at,
			COALESCE(r.status,''), COALESCE(r.duration_ms,0),
			r.message, r.trace, r.name, r.full_name, COALESCE(r.parameters_json,''), COALESCE(r.steps_json,'')
		`+occJoinSQL), defectID)
	if err != nil {
		return nil, fmt.Errorf("defect compare rows: %w", err)
	}
	byRID := map[string]*cmpRow{}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var row cmpRow
		var message, trace, name, fullName, params, steps string
		if err := rows.Scan(&row.rid, &row.testRunID, &row.runTitle, &row.branch,
			&row.caseID, &row.caseName, &row.at, &row.status, &row.duration,
			&message, &trace, &name, &fullName, &params, &steps); err != nil {
			return nil, fmt.Errorf("scan compare row: %w", err)
		}
		row.msgDig = digestFields(message)
		row.traceDig = digestFields(trace)
		row.otherDig = digestFields(name, fullName, params, steps)
		byRID[row.rid] = &row
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(byRID) == 0 {
		return &DefectCompareResult{Items: []DefectCompareItem{}, Limit: o.Limit,
			BaseResolved: "oldest"}, nil
	}

	// Total order (at, rid); the base resolves inside it.
	keys := make([]string, 0, len(byRID))
	for k := range byRID {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := byRID[keys[i]], byRID[keys[j]]
		if a.at != b.at {
			return a.at < b.at
		}
		return a.rid < b.rid
	})

	// Base: explicit (must be an occurrence of THIS defect - a foreign
	// rid is not the caller's to name) or the oldest occurrence.
	baseIdx := 0
	resolved := "oldest"
	if o.Base != "" {
		resolved = "explicit"
		found := false
		for i, k := range keys {
			if k == o.Base {
				baseIdx, found = i, true
				break
			}
		}
		if !found {
			return nil, badReq("base %s is not an occurrence of defect %s", o.Base, defectID)
		}
	}
	base := byRID[keys[baseIdx]]

	// Scope filter (over the whole set, base always kept - the star's
	// center never falls out of its own pairing).
	filtered := keys[:0:0]
	for _, k := range keys {
		row := byRID[k]
		switch o.Scope {
		case "case":
			if row.caseID != base.caseID && k != base.rid {
				continue
			}
		case "branch":
			if row.branch != base.branch && k != base.rid {
				continue
			}
		}
		filtered = append(filtered, k)
	}

	// Delta over the whole filtered set (base included - it is trivially
	// same; the trend strip's <same> of <total> counts it).
	delta := DefectCompareDelta{FirstAt: base.at, LastAt: base.at}
	caseSet, runSet := map[string]bool{}, map[string]bool{}
	for _, k := range filtered {
		row := byRID[k]
		body := bodyClass(row, base)
		switch body {
		case BodySame:
			delta.Same++
		case BodyMessage:
			delta.MessageDiffers++
		case BodyTrace:
			delta.TraceDiffers++
		default:
			delta.OtherDiffers++
		}
		caseSet[row.caseID] = true
		runSet[row.testRunID] = true
		if row.at < delta.FirstAt {
			delta.FirstAt = row.at
		}
		if row.at > delta.LastAt {
			delta.LastAt = row.at
		}
	}
	delta.Cases, delta.Runs = int64(len(caseSet)), int64(len(runSet))

	// Walk order: asc = oldest first, desc = newest first.
	if !asc {
		for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
			filtered[i], filtered[j] = filtered[j], filtered[i]
		}
	}

	// Keyset page over the (at, rid) walk.
	fingerprint := "defect-compare/" + defectID + "/" + base.rid + "/" + o.Order + "/" + o.Scope
	start := 0
	if o.Cursor != "" {
		vals, aerr := decodeCursorT(o.Cursor, fingerprint)
		if aerr != nil {
			return nil, aerr
		}
		curAt := vals[0].(int64)
		curRID := vals[1].(string)
		after := func(row *cmpRow) bool {
			if row.at != curAt {
				if asc {
					return row.at > curAt
				}
				return row.at < curAt
			}
			if asc {
				return row.rid > curRID
			}
			return row.rid < curRID
		}
		for start < len(filtered) {
			if after(byRID[filtered[start]]) {
				break
			}
			start++
		}
	}
	end := start + o.Limit
	if end > len(filtered) {
		end = len(filtered)
	}
	items := make([]DefectCompareItem, 0, end-start)
	for _, k := range filtered[start:end] {
		row := byRID[k]
		items = append(items, DefectCompareItem{
			RID: row.rid, TestRunID: row.testRunID, RunTitle: row.runTitle, Branch: row.branch,
			CaseID: row.caseID, CaseName: row.caseName, At: row.at, Status: row.status,
			Duration: row.duration, SameCase: row.caseID == base.caseID,
			Body:          bodyClass(row, base),
			DurationDelta: row.duration - base.duration,
		})
	}
	next := ""
	if end < len(filtered) && len(items) > 0 {
		last := byRID[filtered[end-1]]
		next = encodeCursorT(fingerprint, strconv.FormatInt(last.at, 10), last.rid)
	}
	return &DefectCompareResult{Items: items, Delta: delta, Total: int64(len(filtered)),
		Limit: o.Limit, NextCursor: next, BaseRID: base.rid, BaseResolved: resolved}, nil
}

// bodyClass classifies one row against the base: message first (the
// headline moved), then trace (the stack moved), then the rest
// (parameters/steps/identity) - same only when all three digests hold.
func bodyClass(row, base *cmpRow) string {
	switch {
	case row.msgDig != base.msgDig:
		return BodyMessage
	case row.traceDig != base.traceDig:
		return BodyTrace
	case row.otherDig != base.otherDig:
		return BodyOther
	}
	return BodySame
}
