// Run-level artifacts (openspec add-run-artifacts): the RUN plane's
// globals — Allure 3's `*-globals.json` results-dir convention parsed and
// anchored to the run the batch belongs to (the same journal discipline
// as executor.json: the raw file rides the batch registry, noop
// re-uploads never re-write rows), plus the API/CLI write lane
// (AddRunArtifact), the read surfaces (RunGlobals previews, full bodies)
// and the late-attachment linking for globals whose bytes arrive in a
// later batch.
//
// THE CONVENTION (the allure3 reader, packages/reader/src/allure2 —
// pinned byte-for-byte by globals_test against the recorded fixtures):
//
//	<uuid>-globals.json in a results dir:
//	{
//	  "attachments": [ { "name", "type", "source", "environment" } ],
//	  "errors":      [ { "message", "trace", "expected", "actual", "environment" } ]
//	}
//
// Global attachments reference their bytes by `source` (a sibling file
// in the results dir); global errors are environment-level failures
// (message/trace + the expected/actual diff pair). Anything else in the
// file is tolerated and dropped, exactly like the reader's
// processGlobals (missing members read as empty).

package ingest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// allureGlobalsSuffix is the allure3 run-level globals file marker.
const allureGlobalsSuffix = "-globals.json"

// RunArtifactBodyCap bounds the inline TEXT body of stdout/stderr/error
// rows at write time (1 MiB): the full-body endpoint serves what was
// stored, never an unbounded CI log. Attachment-kind bodies ride the
// blob plane (gated by the upload limits) instead.
const RunArtifactBodyCap = 1 << 20

// RunArtifactPreviewCap is the default preview window for the globals
// section on read surfaces (envelope + listing).
const RunArtifactPreviewCap = 4 << 10

// IsAllure2Globals reports whether name is an allure3 run-level globals
// file (*-globals.json) — stored raw like the other context files and
// parsed into run_artifacts rows by the batch commit.
func IsAllure2Globals(name string) bool {
	return strings.HasSuffix(name, allureGlobalsSuffix)
}

// a3Globals is the on-disk *-globals.json shape (the reader's Globals).
type a3Globals struct {
	Attachments []a3GlobalAttachment `json:"attachments"`
	Errors      []a3GlobalError      `json:"errors"`
}

// a3GlobalAttachment is one run-level attachment declaration (the
// reader's GlobalAttachment: Attachment + environment).
type a3GlobalAttachment struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Source      string `json:"source"`
	Environment string `json:"environment"`
}

// a3GlobalError is one environment-level failure (the reader's
// GlobalStatusDetails: StatusDetails + environment).
type a3GlobalError struct {
	Message     string `json:"message"`
	Trace       string `json:"trace"`
	Expected    string `json:"expected"`
	Actual      string `json:"actual"`
	Environment string `json:"environment"`
}

// ParseRunGlobals parses one *-globals.json body into normalized inputs.
// Malformed JSON is an error (the caller quarantines — the same
// discipline as result files); empty members and unknown fields are
// tolerated (the reader's posture).
func ParseRunGlobals(data []byte) ([]model.RunArtifactInput, error) {
	var g a3Globals
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, fmt.Errorf("allure3 globals: %w", err)
	}
	var out []model.RunArtifactInput
	for _, e := range g.Errors {
		if strings.TrimSpace(e.Message) == "" && strings.TrimSpace(e.Trace) == "" &&
			e.Expected == "" && e.Actual == "" {
			continue // an all-empty error carries nothing (ensureString posture)
		}
		out = append(out, model.RunArtifactInput{
			Kind: model.RunArtifactError, Message: e.Message, Trace: e.Trace,
			Expected: e.Expected, Actual: e.Actual, Environment: e.Environment,
		})
	}
	for _, a := range g.Attachments {
		if strings.TrimSpace(a.Source) == "" && strings.TrimSpace(a.Name) == "" {
			continue
		}
		out = append(out, model.RunArtifactInput{
			Kind: model.RunArtifactAttachment, Name: a.Name, Mime: a.Type,
			SourceFile: a.Source, Environment: a.Environment,
		})
	}
	return out, nil
}

// errorBody composes one error row's inline body from the structured
// fields (message headline, trace, the expected/actual diff pair).
func errorBody(in model.RunArtifactInput) string {
	var b strings.Builder
	if in.Message != "" {
		b.WriteString(in.Message)
	}
	if in.Expected != "" || in.Actual != "" {
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString("expected: " + in.Expected + "\nactual:   " + in.Actual)
	}
	if in.Trace != "" {
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(in.Trace)
	}
	return b.String()
}

// trimPartialRune backs a byte-sliced string up to a rune boundary: a
// naive [n:] cut can split a multi-byte UTF-8 sequence, and invalid
// UTF-8 in a TEXT column makes Postgres reject the whole batch (500
// where the contract says 2xx). Applied at EVERY byte cut site.
func trimPartialRune(s string) string {
	for len(s) > 0 && !utf8.RuneStart(s[0]) {
		s = s[1:]
	}
	return s
}

// trimTruncatedRune backs a FRONT-cut string's END up to a complete
// rune: a [n:] cap can also slice through the middle of a multi-byte
// sequence, and RuneStart (the leading-trim check) cannot see a
// truncated tail — DecodeLastRune's size-1 RuneError is exactly that
// case. (A validly-encoded U+FFFD decodes at size 3 and survives.)
func trimTruncatedRune(s string) string {
	for len(s) > 0 {
		_, size := utf8.DecodeLastRuneInString(s)
		if size != 1 {
			return s // last rune is complete
		}
		// size 1: either a lone byte (droppable) or a truncated tail —
		// a lone ASCII byte decodes complete; the invalid case IS the
		// truncation. Distinguish: a 1-byte rune below RuneStart-of-
		// continuation means valid ASCII — keep it.
		r, _ := utf8.DecodeLastRuneInString(s)
		if r < utf8.RuneSelf {
			return s
		}
		s = s[:len(s)-1]
	}
	return s
}

// hash8 is a short deterministic content fingerprint (name
// disambiguation suffixes; NOT a storage key).
func hash8(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:4])
}

// errorHeadline is an error row's display name (the message's first
// line, capped — the globals tab's row label). The 512 cut backs up to
// a rune boundary (a split multi-byte rune would 500 the Postgres
// batch on TEXT insert).
func errorHeadline(in model.RunArtifactInput) string {
	msg := strings.TrimSpace(in.Message)
	if msg == "" {
		msg = "global error"
	}
	if i := strings.IndexAny(msg, "\r\n"); i > 0 {
		msg = msg[:i]
	}
	if len(msg) > 512 {
		msg = trimTruncatedRune(msg[:512])
	}
	return msg
}

// TextArtifactMime is FORCED on every text-kind row (stdout/stderr/
// error): the stored body serves verbatim from our origin, so a client
// mime like text/html must never survive to the serving path — stored
// XSS (the inline branch pins the same type at read time; both layers,
// one law).
const TextArtifactMime = "text/plain; charset=utf-8"

// NormalizeRunArtifactInput fills the derived fields of one input (name
// defaults per kind, body composition, the write-time cap). Attachment
// inputs keep their bytes; text kinds get their inline body. The client
// mime on text kinds is IGNORED (text/plain; charset=utf-8 is forced).
func NormalizeRunArtifactInput(in *model.RunArtifactInput) {
	switch in.Kind {
	case model.RunArtifactStdout, model.RunArtifactStderr:
		if in.Name == "" {
			in.Name = string(in.Kind)
		}
		in.Mime = TextArtifactMime
	case model.RunArtifactError:
		if in.Name == "" {
			in.Name = errorHeadline(*in)
		}
		if in.Content == "" {
			in.Content = errorBody(*in)
		}
		in.Mime = TextArtifactMime
	case model.RunArtifactAttachment:
		// name may stay empty only on the ingest lane (the source file
		// names it at row time)
	}
	if len(in.Content) > RunArtifactBodyCap {
		// Tail trim, backed up to a rune boundary (a split sequence
		// would 500 the Postgres batch on TEXT insert).
		in.Content = trimPartialRune(in.Content[len(in.Content)-RunArtifactBodyCap:])
	}
}

// insertRunArtifactsTx writes the batch's globals rows INSIDE the batch
// transaction (the executor.json discipline): one *-globals.json per
// staged non-noop file, each entry a run_artifacts row anchored to the
// run the batch belongs to. Attachment entries with same-batch bytes
// resolve immediately through the ledger-aware door (ONE registry probe
// for the pass's distinct hashes, read on the batch transaction; a
// registered hash issues no request, every other hash one write inside
// the transaction and the landing on it — fix-storage-trust-registered-
// blobs, design §2), like the attachments plane; the rest stay PENDING
// (ref=”) for the post-commit resolve pass.
// A replace (same kind+name+source) updates in place — the latest
// stdout wins, identical re-ingests are noop by the registry compare.
func (s *Service) insertRunArtifactsTx(ctx context.Context, tx *sql.Tx, q func(string) string,
	org, projectID, testRunID string, parsed []parsedFile, staged []stagedFile, now int64) error {
	byBase := map[string]int{} // base name → staged index
	for i := range staged {
		if _, seen := byBase[path.Base(staged[i].input.Name)]; !seen {
			byBase[path.Base(staged[i].input.Name)] = i
		}
	}
	// The pass's distinct blob hashes, asked of the ledger ONCE and
	// landed through the door inside this transaction (the probe on the
	// transaction sees the rows it already wrote; the writes run
	// sequentially on the transaction's own writer).
	var items []blobstore.Item
	seen := map[string]bool{}
	for i := range parsed {
		if parsed[i].globals == nil || staged[i].version == 0 {
			continue
		}
		for _, in := range parsed[i].globals {
			if in.Kind != model.RunArtifactAttachment || in.SourceFile == "" {
				continue
			}
			if j, ok := byBase[path.Base(in.SourceFile)]; ok && staged[j].version != 0 {
				if staged[j].memberRef() != "" {
					continue // a member of this batch's pack: the row names it; no object, no request
				}
				sum := sha256.Sum256(staged[j].input.Content)
				h := hex.EncodeToString(sum[:])
				if !seen[h] {
					seen[h] = true
					items = append(items, blobstore.Item{Hash: h, Size: int64(len(staged[j].input.Content)), Content: staged[j].input.Content})
				}
			}
		}
	}
	verdicts, derr := s.door.LandBatch(ctx, org, items, blobstore.BatchOptions{Tx: tx})
	if derr != nil {
		return fmt.Errorf("store global blob: %w", derr)
	}
	for i := range parsed {
		if parsed[i].globals == nil || staged[i].version == 0 {
			continue // noop re-upload: the rows already landed with the raw file
		}
		for _, in := range parsed[i].globals {
			NormalizeRunArtifactInput(&in)
			hash, ref, compressed := "", "", int64(0)
			size := int64(len(in.Content))
			if in.Kind == model.RunArtifactAttachment && in.SourceFile != "" {
				if j, ok := byBase[path.Base(in.SourceFile)]; ok && staged[j].version != 0 {
					sum := sha256.Sum256(staged[j].input.Content)
					h := hex.EncodeToString(sum[:])
					if in.Mime == "" {
						in.Mime = effectiveMime(staged[j].input.Content, "")
					}
					// The bytes' address by their plane (add-ingest-batch-packs,
					// design §7): a member of this batch's pack names its ref —
					// the ledger row carries 'pack' and no blob is written —
					// else the blob key the door landed.
					if member := staged[j].memberRef(); member != "" {
						hash, ref, size, compressed = h, member, int64(len(staged[j].input.Content)), 0
					} else {
						hash, ref, size, compressed = h, blobKey(org, h), int64(len(staged[j].input.Content)), verdicts[h].StoredSize
					}
				}
				// No same-batch bytes: the row lands PENDING (ref=''); the
				// post-commit pass resolves it from the registry or a later
				// batch (the late-attachment discipline).
			}
			if in.Name == "" {
				in.Name = path.Base(in.SourceFile)
			}
			if _, err := writeRunArtifactRow(ctx, tx, q, org, projectID, testRunID,
				&in, model.RunArtifactSourceIngested, hash, ref, size, compressed, now); err != nil {
				return err
			}
		}
	}
	return nil
}

// runArtifactExecer is the write-path seam (a *sql.Tx or *sql.DB).
type runArtifactExecer interface {
	sqlExecer
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// writeRunArtifactRow performs the identity upsert with EXACT ledger
// accounting: the previous row's hash is read BEFORE the upsert — the
// blobs ledger increments only when the ref row is new or its hash
// changed, and the superseded hash decrements (floor at zero, the GC's
// shape). A re-write of identical bytes never moves the refcount (the
// review's leak: ON CONFLICT DO UPDATE reports RowsAffected=1 on the
// update path too, so a naive bump-after-upsert inflated on every
// re-POST and the superseded hash never came back down). A real-hash →
// PENDING rewrite (hash=”) decrements too — PENDING is 'unknown
// bytes', not 'no bytes' (the ledgered hash=” over-hold fix:
// openspec/changes/add-artifact-ledger-pending-fix).
//
// Error-kind rows with a same-named sibling carrying DIFFERENT content
// get a deterministic -<hash8> name suffix — two failures sharing a
// first line (or two empty messages) accumulate instead of collapsing
// into one row; identical content keeps the bare name (re-ingest stays
// idempotent). Returns the row's final name.
func writeRunArtifactRow(ctx context.Context, ex runArtifactExecer, q func(string) string,
	org, projectID, testRunID string, in *model.RunArtifactInput, via model.RunArtifactSource,
	hash, ref string, size, compressed int64, now int64) (string, error) {
	name := in.Name
	if in.Kind == model.RunArtifactError {
		var prevContent string
		err := ex.QueryRowContext(ctx, q(
			`SELECT content FROM run_artifacts WHERE testrun_id = ? AND kind = 'error' AND name = ? AND source = ? AND deleted_at IS NULL`),
			testRunID, name, string(via)).Scan(&prevContent)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("disambiguate error name: %w", err)
		}
		if err == nil && prevContent != in.Content {
			name = name + "-" + hash8(in.Content)
		}
	}

	// The ledger's BEFORE picture (exact accounting needs the prev hash,
	// not the upsert's RowsAffected — which is 1 on the replace path too).
	var prevHash string
	if perr := ex.QueryRowContext(ctx, q(
		`SELECT hash FROM run_artifacts WHERE testrun_id = ? AND kind = ? AND name = ? AND source = ? AND deleted_at IS NULL`),
		testRunID, string(in.Kind), name, string(via)).Scan(&prevHash); perr != nil && !errors.Is(perr, sql.ErrNoRows) {
		return "", fmt.Errorf("read prior run_artifact %s: %w", name, perr)
	}

	meta := model.RunArtifactMeta{Environment: in.Environment, Expected: in.Expected, Actual: in.Actual}
	if _, err := ex.ExecContext(ctx, q(`
		INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, mime,
			size, content, hash, ref, source_file, meta_json, source, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (testrun_id, kind, name, source) DO UPDATE SET
			mime = excluded.mime, size = excluded.size, content = excluded.content,
			hash = excluded.hash, ref = excluded.ref, source_file = excluded.source_file,
			meta_json = excluded.meta_json, created_at = excluded.created_at,
			deleted_at = NULL`),
		model.InternalRid(testRunID, string(in.Kind), name, string(via)), ids.New(),
		org, projectID, testRunID, string(in.Kind), name, in.Mime,
		size, in.Content, hash, ref, path.Base(in.SourceFile),
		model.MarshalMeta(meta), string(via), now); err != nil {
		return name, fmt.Errorf("insert run_artifact %s: %w", name, err)
	}

	// The ledger moves on ANY hash-state change of the ref row. PENDING is
	// 'unknown bytes', NOT 'no bytes': a real-hash → PENDING rewrite (a
	// re-uploaded globals file whose attachment bytes are not in the same
	// batch) still hands the superseded hash's ref back — the row no
	// longer references those bytes, and the post-commit resolve bumps
	// whatever hash it later heals to. Skipping the handback here leaked
	// the old hash's +1 forever (never GC-able), even after the heal.
	if in.Kind == model.RunArtifactAttachment && prevHash != hash {
		if hash != "" {
			// New ref (prevHash="") or changed bytes: +1 on the new hash —
			// the packed sibling of the upsert when the row names a pack
			// member (its ledger row is created as 'pack').
			if err := bumpBlobLedger(ctx, ex, q, org, hash, size, compressed, ref, now); err != nil {
				return name, fmt.Errorf("global blob ledger: %w", err)
			}
		}
		if prevHash != "" {
			// A superseded hash hands its ref back (floor zero — the GC
			// reaps zero-ref ledger rows; the shared bytes stay
			// content-addressed).
			if err := dropBlobLedgerRef(ctx, ex, q, org, prevHash); err != nil {
				return name, fmt.Errorf("global blob ledger (superseded): %w", err)
			}
		}
	}
	return name, nil
}

// dropBlobLedgerRef hands one ref back (blobledger.Unref: floor at
// zero, never negative — the owning seam since fable B3-04).
func dropBlobLedgerRef(ctx context.Context, ex sqlExecer, q func(string) string, org, hash string) error {
	return blobledger.Unref(ctx, ex, q, org, hash)
}

// bumpBlobLedger increments the (org, hash) refcount for a NEW run-
// artifact ref row (blobledger.Ref — the canonical upsert: size =
// uncompressed bytes, compressed where reported, zero-sizes healed on
// conflict); a row naming a pack member takes RefPacked (created as
// 'pack', never changing a blob row).
func bumpBlobLedger(ctx context.Context, ex sqlExecer, q func(string) string, org, hash string, size, compressed int64, ref string, now int64) error {
	if storage.IsPackRef(ref) {
		return blobledger.RefPacked(ctx, ex, q, org, hash, size, compressed, now)
	}
	return blobledger.Ref(ctx, ex, q, org, hash, size, compressed, now)
}

// resolveRunArtifacts is the post-commit pass: fill this run's PENDING
// attachment rows (ref=”) whose bytes live in an earlier batch's
// registry, then link LATE files — staged raw files of THIS batch that
// name a pending row's source_file. Both paths put the blob, bump the
// ledger and update the row in one small transaction; the ref=” guard
// makes concurrent fills converge (only the winner increments).
func (s *Service) resolveRunArtifacts(ctx context.Context, org, projectID, testRunID string, staged []stagedFile, parsed []parsedFile) {
	type pending struct{ id, sourceFile string }
	// The pending scan runs in its own defer-scoped closure: the fill
	// pass below does storage work, so the rows must close before it.
	pend := func() []pending {
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT id, source_file FROM run_artifacts
			 WHERE testrun_id = ? AND kind = 'attachment' AND ref = '' AND source_file != '' AND deleted_at IS NULL`),
			testRunID)
		if err != nil {
			return nil
		}
		defer func() { _ = rows.Close() }()
		var out []pending
		for rows.Next() {
			var p pending
			if err := rows.Scan(&p.id, &p.sourceFile); err != nil {
				return nil
			}
			out = append(out, p)
		}
		if rows.Err() != nil {
			return nil
		}
		return out
	}()
	if len(pend) == 0 {
		return
	}

	type lateBytes struct {
		content []byte
		ref     string // a member of a pack when the bytes live in one; "" = the blob plane
	}
	stagedBytes := map[string]lateBytes{}
	for i := range staged {
		base := path.Base(staged[i].input.Name)
		if staged[i].version == 0 || len(parsed[i].results) > 0 || parsed[i].err != nil ||
			IsAllure2Context(base) || IsAllure2Globals(base) {
			continue // results/context/globals files never feed the globals plane
		}
		if _, seen := stagedBytes[base]; !seen {
			stagedBytes[base] = lateBytes{content: staged[i].input.Content, ref: staged[i].memberRef()}
		}
	}
	for _, p := range pend {
		base := path.Base(p.sourceFile)
		lb, ok := stagedBytes[base]
		if !ok {
			// Earlier batch? The registry holds the file — by its own shape.
			if c, _, rf, regOK := s.attachmentFromRegistry(ctx, testRunID, p.sourceFile); regOK {
				if !storage.IsPackRef(rf) {
					rf = ""
				}
				lb, ok = lateBytes{content: c, ref: rf}, true
			}
		}
		if !ok {
			continue // may land in a later batch — the row stays honestly pending
		}
		s.fillRunArtifactBlob(ctx, org, projectID, testRunID, p.id, lb.content, lb.ref)
	}
}

// fillRunArtifactBlob stores one pending attachment row's bytes: blob
// put, ledger bump and the row UPDATE in one transaction; the ref=”
// guard means only the first fill writes (idempotent under races). A
// member ref (the bytes are in a pack) names the row without a put.
func (s *Service) fillRunArtifactBlob(ctx context.Context, org, projectID, testRunID, artifactID string, content []byte, memberRef string) {
	sum := sha256.Sum256(content)
	hash := hex.EncodeToString(sum[:])
	ref, storedSize := blobKey(org, hash), int64(0)
	if memberRef == "" {
		v, err := s.door.Land(ctx, org, hash, int64(len(content)), bytes.NewReader(content), nil)
		if err != nil {
			return
		}
		storedSize = v.StoredSize
	} else {
		ref = memberRef
	}
	now := nowMillis()
	tx, terr := s.db.Write.BeginTx(ctx, nil)
	if terr != nil {
		return
	}
	q := func(sqlStr string) string { return s.db.Rebind(sqlStr) }
	res, ierr := tx.ExecContext(ctx, q(`
		UPDATE run_artifacts SET hash = ?, ref = ?, size = ?, created_at = ?
		WHERE id = ? AND ref = ''`),
		hash, ref, len(content), now, artifactID)
	if ierr == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			ierr = bumpBlobLedger(ctx, tx, q, org, hash, int64(len(content)), storedSize, ref, now)
		}
	}
	if ierr != nil {
		_ = tx.Rollback()
		return
	}
	if cerr := tx.Commit(); cerr != nil {
		return
	}
	s.emitStandalone(ctx, events.New(events.RunArtifactStored, projectID, testRunID,
		map[string]any{"artifactId": artifactID, "hash": hash, "via": "ingest", "late": true}))
}

// --- the API/CLI write lane ------------------------------------------------------

// AddRunArtifact stores one run-level artifact from the API or CLI lane:
// the run resolves org-scoped (a foreign-org or foreign-project run is
// the same 404 as a missing one — the tenancy law), a CLOSED run
// refuses 409 (the batch lane's posture), and every write is
// org-stamped. The returned view is the stored row.
func (s *Service) AddRunArtifact(ctx context.Context, org, projectID, testRunID string,
	in model.RunArtifactInput, via model.RunArtifactSource) (*model.RunArtifactView, *APIError) {
	if org == "" {
		org = model.DefaultOrgID
	}
	if !model.ValidRunArtifactKind(string(in.Kind)) {
		return nil, apiErr(400, "bad-artifact-kind",
			fmt.Sprintf("kind %q is not one of stdout|stderr|error|attachment", in.Kind),
			"global errors: kind=error with message/trace; stdout/stderr: kind + content; attachments: multipart file parts")
	}
	NormalizeRunArtifactInput(&in)
	run, err := s.loadTestRun(ctx, org, testRunID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apiErr(404, "testrun-not-found",
			fmt.Sprintf("testRun %q does not exist", testRunID), "")
	}
	if err != nil {
		return nil, s.internalErr(err)
	}
	if run.ProjectID != projectID {
		// The MISS shape verbatim (the review's oracle): a run living in
		// another project is existence information — same bytes as a
		// missing run, never "not in project".
		return nil, apiErr(404, "testrun-not-found",
			fmt.Sprintf("testRun %q does not exist", testRunID), "")
	}
	if run.Lifecycle == string(model.LifecycleClosed) {
		return nil, apiErr(409, "testrun-closed",
			fmt.Sprintf("testRun %s is closed; run artifacts are rejected", testRunID),
			"create a new testRun")
	}
	if in.Kind == model.RunArtifactAttachment && len(in.Bytes) == 0 {
		return nil, apiErr(400, "artifact-bytes-required",
			"attachment artifacts need their bytes",
			"multipart/form-data with one file part per attachment (or kind stdout/stderr/error with a JSON content body)")
	}
	if in.Name == "" {
		return nil, apiErr(400, "artifact-name-required", "the artifact needs a name", "")
	}

	now := nowMillis()
	hash, ref, size := "", "", int64(len(in.Content))
	var storedSize int64
	if in.Kind == model.RunArtifactAttachment {
		sum := sha256.Sum256(in.Bytes)
		h := hex.EncodeToString(sum[:])
		v, serr := s.door.Land(ctx, org, h, int64(len(in.Bytes)), bytes.NewReader(in.Bytes), nil)
		if serr != nil {
			return nil, s.internalErr(serr)
		}
		storedSize = v.StoredSize
		hash, ref, size = h, blobKey(org, h), int64(len(in.Bytes))
		if in.Mime == "" {
			in.Mime = effectiveMime(in.Bytes, "")
		}
	}

	tx, terr := s.db.Write.BeginTx(ctx, nil)
	if terr != nil {
		return nil, s.internalErr(terr)
	}
	q := func(sqlStr string) string { return s.db.Rebind(sqlStr) }
	// The shared identity upsert (exact ledger accounting: identical
	// bytes re-POSTed never move the refcount; changed bytes hand the
	// superseded hash's ref back). Returns the row's FINAL name — error
	// rows may carry a disambiguation suffix.
	name, werr := writeRunArtifactRow(ctx, tx, q, org, projectID, testRunID,
		&in, via, hash, ref, size, storedSize, now)
	if werr != nil {
		_ = tx.Rollback()
		return nil, s.internalErr(werr)
	}
	if cerr := tx.Commit(); cerr != nil {
		return nil, s.internalErr(cerr)
	}
	s.emitStandalone(ctx, events.New(events.RunArtifactStored, projectID, testRunID,
		map[string]any{"kind": string(in.Kind), "name": name,
			"hash": hash, "via": string(via)}))

	// The view resolves by IDENTITY, not a minted id: a replace (same
	// kind+name+source) keeps the ORIGINAL row's id — the DO UPDATE never
	// inserts the fresh one.
	v, verr := s.runArtifactViewByIdentity(ctx, org, testRunID, string(in.Kind), name, string(via))
	if verr != nil {
		return nil, verr
	}
	return v, nil
}

// rowScanner abstracts QueryRow/Rows for scanRunArtifact.
type rowScanner interface {
	Scan(dest ...any) error
}

// scanRunArtifact materializes one row into a preview view.
func scanRunArtifact(row rowScanner, preview int) (model.RunArtifactView, error) {
	var v model.RunArtifactView
	var mime, content, hash, ref, meta, source string
	if err := row.Scan(&v.ID, &v.Kind, &v.Name, &mime, &v.Size, &content, &hash, &ref, &meta, &source, &v.CreatedAt); err != nil {
		return v, err
	}
	v.Mime, v.Hash, v.Source = mime, hash, source
	v.Environment = model.MetaJSON(meta).Environment
	if v.Kind == model.RunArtifactAttachment {
		v.Pending = ref == ""
	} else {
		body := content
		if len(body) > preview {
			// Rune-boundary backup (front cuts truncate the TAIL of a
			// multi-byte sequence — DecodeLastRune sees what RuneStart
			// cannot): the preview stays valid UTF-8 (a split sequence
			// would 500 the Postgres read).
			body = trimTruncatedRune(body[:preview])
			v.Truncated = true
		}
		v.Body = body
	}
	return v, nil
}

// runArtifactViewByIdentity loads the row's preview keyed by its
// (testrun, kind, name, source) identity — the replace-safe lookup.
func (s *Service) runArtifactViewByIdentity(ctx context.Context, org, testRunID, kind, name, source string) (*model.RunArtifactView, *APIError) {
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT id, kind, name, mime, size, content, hash, ref, meta_json, source, created_at
		FROM run_artifacts WHERE testrun_id = ? AND kind = ? AND name = ? AND source = ? AND org_id = ? AND deleted_at IS NULL`),
		testRunID, kind, name, source, org)
	v, err := scanRunArtifact(row, RunArtifactPreviewCap)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apiErr(404, "run-artifact-not-found",
			fmt.Sprintf("run artifact %q does not exist", name), "")
	}
	if err != nil {
		return nil, s.internalErr(err)
	}
	return &v, nil
}

// RunGlobals lists a run's globals section (counts + capped previews),
// org-scoped; the run resolves with the same 404 surface as
// AddRunArtifact.
func (s *Service) RunGlobals(ctx context.Context, org, projectID, testRunID string, preview int) (*model.RunGlobalsSection, *APIError) {
	if org == "" {
		org = model.DefaultOrgID
	}
	if preview <= 0 {
		preview = RunArtifactPreviewCap
	}
	run, err := s.loadTestRun(ctx, org, testRunID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apiErr(404, "testrun-not-found",
			fmt.Sprintf("testRun %q does not exist", testRunID), "")
	}
	if err != nil {
		return nil, s.internalErr(err)
	}
	if run.ProjectID != projectID {
		// The MISS shape verbatim (the review's oracle): a run living in
		// another project is existence information — same bytes as a
		// missing run, never "not in project".
		return nil, apiErr(404, "testrun-not-found",
			fmt.Sprintf("testRun %q does not exist", testRunID), "")
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT id, kind, name, mime, size, content, hash, ref, meta_json, source, created_at
		FROM run_artifacts WHERE testrun_id = ? AND org_id = ? AND deleted_at IS NULL
		ORDER BY created_at DESC, rid DESC`), testRunID, org)
	if err != nil {
		return nil, s.internalErr(err)
	}
	defer func() { _ = rows.Close() }()
	sec := &model.RunGlobalsSection{Artifacts: []model.RunArtifactView{}}
	for rows.Next() {
		v, serr := scanRunArtifact(rows, preview)
		if serr != nil {
			return nil, s.internalErr(serr)
		}
		switch v.Kind {
		case model.RunArtifactError:
			sec.Counts.Errors++
		case model.RunArtifactAttachment:
			sec.Counts.Attachments++
		case model.RunArtifactStdout:
			sec.Counts.Stdout++
		case model.RunArtifactStderr:
			sec.Counts.Stderr++
		}
		sec.Counts.Total++
		sec.Artifacts = append(sec.Artifacts, v)
	}
	if rerr := rows.Err(); rerr != nil {
		return nil, s.internalErr(rerr)
	}
	return sec, nil
}

// RunArtifactBody is the full-body read: text kinds serve their inline
// content; attachment kinds stream the blob (decompress-on-get is the
// storage layer's contract). The run resolves org-scoped (byte-identical
// 404s); a pruned/missing blob is the attachments plane's honest 404.
//
// aerr is the service's own answer (an *APIError) for everything it can
// word itself. An open of the object that failed for any other reason than a
// miss comes back bare, as the storage said it (openspec fix-cold-read-503,
// R9 and R10): the cold root away and a slow storage are the server's one
// error writer's to classify, as a read — never this service's internalErr,
// which answers a slow storage with the 429 of a write.
func (s *Service) RunArtifactBody(ctx context.Context, org, projectID, testRunID, artifactID string) (
	body io.ReadCloser, contentType, name, hash string, inline bool, aerr error) {
	if org == "" {
		org = model.DefaultOrgID
	}
	run, err := s.loadTestRun(ctx, org, testRunID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", "", "", false, apiErr(404, "testrun-not-found",
			fmt.Sprintf("testRun %q does not exist", testRunID), "")
	}
	if err != nil {
		return nil, "", "", "", false, s.internalErr(err)
	}
	if run.ProjectID != projectID {
		return nil, "", "", "", false, apiErr(404, "testrun-not-found",
			fmt.Sprintf("testRun %q does not exist", testRunID), "")
	}
	var kind, mime, content, hash2, ref, meta, source string
	var size, createdAt int64
	qerr := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT kind, name, mime, size, content, hash, ref, meta_json, source, created_at
		FROM run_artifacts WHERE id = ? AND testrun_id = ? AND org_id = ? AND deleted_at IS NULL`),
		artifactID, testRunID, org).
		Scan(&kind, &name, &mime, &size, &content, &hash2, &ref, &meta, &source, &createdAt)
	if errors.Is(qerr, sql.ErrNoRows) {
		return nil, "", "", "", false, apiErr(404, "run-artifact-not-found",
			fmt.Sprintf("run artifact %q does not exist", artifactID), "")
	}
	if qerr != nil {
		return nil, "", "", "", false, s.internalErr(qerr)
	}
	if model.RunArtifactKind(kind) != model.RunArtifactAttachment {
		// Text kinds serve VERBATIM from our origin: the content type is
		// FORCED text/plain regardless of any stored mime (the write path
		// already forces it; this is the serving-side pin — a stale row or
		// a future write-path regression must never turn the body into a
		// rendered HTML document from our origin).
		return io.NopCloser(strings.NewReader(content)), TextArtifactMime,
			name, hash2, true, nil
	}
	if ref == "" {
		return nil, "", "", "", false, apiErr(404, "run-artifact-unavailable",
			"the run attachment's bytes never landed",
			"the results dir referenced the file but it was never uploaded")
	}
	// By the row's shape (openspec add-ingest-batch-packs, design §5): a
	// blob key through Get, a pack member through the index and one
	// ranged read — the one dispatch seam.
	rc, gerr := blobstore.OpenRef(ctx, s.st, s.db, ref)
	switch {
	case errors.Is(gerr, storage.ErrNotFound), errors.Is(gerr, storage.ErrCorrupt):
		// The storage does not have it, or its decoder rejects the frame.
		return nil, "", "", "", false, apiErr(404, "run-artifact-unavailable",
			"the run attachment blob is pruned or missing from storage",
			"retention may have removed the underlying object")
	case gerr != nil:
		return nil, "", "", "", false, fmt.Errorf("run artifact open: %w", gerr)
	}
	return rc, mime, name, hash2, false, nil
}
