package ingest

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/model"
)

// containers.go — the container fixtures' landing inside the batch commit
// (openspec add-allure2-container-ingest, design §4, §5, §8). A
// `*-container.json` is parsed (allure2.go), stored raw like a result
// (service.go's staging loop: STRUCTURED, so never blob material), and
// lands ONE ROW PER CHILD in result_containers — the orphan arrival
// order's children index. The pairing key is the result's SOURCE uuid
// (test_results.source_uuid: the file's own `uuid` field, never its name,
// never the container's own uuid), and every arrival order is served
// with one read and one write shape:
//
//	same batch          the batch's decoded containers declare their fixture
//	                    refs on its results AT INSERT (prepareBatchContainers);
//	                    the rows land with the results (landContainersTx)
//	container later     the container's batch probes its children against
//	                    the run's result rows (declareOnLandedChildrenTx: one
//	                    chunked statement, served by ix_results_source_uuid)
//	                    and declares the refs on each found row
//	container earlier   the result's batch reads the rows naming its
//	                    results' source uuids before the staging loop
//	                    (prepareBatchContainers again) and declares at insert
//
// Every write sits on the serialized writer, inside the batch's
// transaction (locked-517); no storage read is added inside one.

// containerProbeTick is a TEST SEAM (P9's statement count, design §11):
// when non-nil, the children probe calls it once per statement it runs —
// the count a per-child probe would grow and one-chunk-per-500 keeps at
// ceil(children / attResolveChunk). Never set outside tests.
var containerProbeTick func()

// containerRefJob is one fixture attachment ref a landed container
// declared on an ALREADY-LANDED result row (the container-later order):
// the attachment pass links same-batch or registry bytes for it, and the
// run's cached ref index folds it so a later batch's bytes find the ref.
type containerRefJob struct {
	resultID   string
	resultFile string
	att        model.AttachmentInput
}

// batchContainers is the commit's view of the batch's containers before
// the staging loop: the fixture refs each result FILE of the batch
// declares through the containers naming its source uuid (the batch's own
// decoded containers and the rows that landed in an earlier batch).
type batchContainers struct {
	refsByFile map[string][]model.AttachmentInput
	// byChild maps a child uuid to the batch's decoded containers naming
	// it: the probe (declareOnLandedChildrenTx) declares THEIR refs.
	byChild map[string][]*Allure2Container
}

// refsFor answers the fixture refs declared on the result file source
// (nil when none): the result's own refs stay first (the caller appends).
func (bc *batchContainers) refsFor(source string) []model.AttachmentInput {
	if bc == nil {
		return nil
	}
	return bc.refsByFile[source]
}

// addBlobBases folds every fixture ref's source base name into the
// batch's blob-plane set: a same-batch attachment referenced ONLY by a
// fixture joins blobBases (single copy, no registry row — the "Raw
// storage" exception, design §7).
func (bc *batchContainers) addBlobBases(blobBases map[string]bool) {
	if bc == nil {
		return
	}
	for _, refs := range bc.refsByFile {
		for _, a := range refs {
			if a.Source != "" {
				blobBases[path.Base(a.Source)] = true
			}
		}
	}
}

// prepareBatchContainers runs inside the batch's transaction after the
// run's serialization point (currentSeq: the FOR UPDATE on Postgres, the
// single writer on SQLite) and before the staging loop, so `blobBases`
// can take the fixture refs a same-batch attachment rides. Two sources,
// one map: the batch's own decoded containers (the same-batch order) and
// the rows that landed in an EARLIER batch (the container-first order:
// one chunked statement over the batch's results' source uuids, served by
// ix_result_containers_child — never per result). Per result the refs are
// deduped against its own by (name, source) and against each other; the
// result's own stay first (design §7). The spec's "before its
// transaction" reads as before its WRITES: the read rides the run's lock,
// so a container committing beside this batch is seen or lands after it
// (its own batch then declares on this batch's rows).
func (s *Service) prepareBatchContainers(ctx context.Context, tx *sql.Tx, q func(string) string, p commitParams) (*batchContainers, error) {
	bc := &batchContainers{refsByFile: map[string][]model.AttachmentInput{}, byChild: map[string][]*Allure2Container{}}
	// 1. the batch's own containers, keyed by every non-empty child.
	for i := range p.parsed {
		c := p.parsed[i].container
		if c == nil {
			continue
		}
		for _, child := range c.Children {
			if child != "" {
				bc.byChild[child] = append(bc.byChild[child], c)
			}
		}
	}
	// 2. the rows that landed earlier, for this batch's results' uuids.
	uuids := map[string]bool{}
	var ordered []string
	for i := range p.parsed {
		if p.parsed[i].err != nil {
			continue
		}
		for j := range p.parsed[i].results {
			u := p.parsed[i].results[j].SourceUUID
			if u != "" && !uuids[u] {
				uuids[u] = true
				ordered = append(ordered, u)
			}
		}
	}
	sort.Strings(ordered) // deterministic statement order
	for _, chunk := range chunks(ordered, attResolveChunk) {
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(chunk)), ", ")
		args := make([]any, 0, len(chunk)+1)
		args = append(args, p.testRun.ID)
		for _, u := range chunk {
			args = append(args, u)
		}
		rows, err := tx.QueryContext(ctx, q(db.ResultContainersForChildren(marks)), args...)
		if err != nil {
			return nil, fmt.Errorf("container rows for the batch's results: %w", err)
		}
		for rows.Next() {
			var child string
			var befores, afters []byte
			if err := rows.Scan(&child, &befores, &afters); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				return nil, fmt.Errorf("container rows for the batch's results: %w", err)
			}
			b, _ := db.DecompressContent(befores)
			a, _ := db.DecompressContent(afters)
			bc.byChild[child] = append(bc.byChild[child], &Allure2Container{Befores: b, Afters: a})
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("container rows for the batch's results: %w", err)
		}
		_ = rows.Close()
	}
	// 3. per result: the refs of every container naming its source uuid.
	for i := range p.parsed {
		if p.parsed[i].err != nil {
			continue
		}
		for j := range p.parsed[i].results {
			r := &p.parsed[i].results[j]
			if r.SourceUUID == "" {
				continue
			}
			conts := bc.byChild[r.SourceUUID]
			if len(conts) == 0 {
				continue
			}
			seen := make(map[string]bool, len(r.Attachments))
			for _, a := range r.Attachments {
				seen[a.Name+"\x00"+a.Source] = true
			}
			var refs []model.AttachmentInput
			for _, c := range conts {
				refs = c.AttachmentRefs(seen, refs)
			}
			if len(refs) > 0 {
				bc.refsByFile[r.Source] = refs
			}
		}
	}
	return bc, nil
}

// landContainersTx lands the batch's NEW container versions inside the
// transaction (design §8): for each stored container (version > 0 that
// decoded), the rows of its identity die — its wire uuid, else its file
// name, and with a wire uuid its file name's rows too (a version that
// lost or changed its uuid leaves no second set against the unique key) —
// and one row per child is inserted: an empty child lands no row, a child
// named twice lands one row (the unique key is the law, never an error).
// A no-op version, a deduped twin and a quarantined replacement write
// nothing (the quarantined replacement keeps the prior version's rows:
// the result law). The batch's children — the probe's IN list — are
// returned, distinct and non-empty, in document order.
func (s *Service) landContainersTx(ctx context.Context, tx *sql.Tx, q func(string) string, p commitParams, staged []stagedFile) ([]string, error) {
	var children []string
	seenChild := map[string]bool{}
	for i := range staged {
		c := p.parsed[i].container
		if c == nil || staged[i].version == 0 || staged[i].deduped {
			continue
		}
		name := staged[i].input.Name
		var derr error
		if c.UUID != "" {
			_, derr = tx.ExecContext(ctx, q(
				`DELETE FROM result_containers WHERE testrun_id = ? AND (container_uuid = ? OR filename = ?)`),
				p.testRun.ID, c.UUID, name)
		} else {
			_, derr = tx.ExecContext(ctx, q(
				`DELETE FROM result_containers WHERE testrun_id = ? AND filename = ?`),
				p.testRun.ID, name)
		}
		if derr != nil {
			return nil, fmt.Errorf("replace container %s: %w", name, derr)
		}
		befores, afters := db.CompressContent(c.Befores), db.CompressContent(c.Afters)
		version := strconv.Itoa(staged[i].version)
		seenDup := map[string]bool{}
		for _, child := range c.Children {
			if child == "" || seenDup[child] {
				continue // the empty child is no key; the unique key is the law
			}
			seenDup[child] = true
			rid := model.InternalRid(p.testRun.ID, name, child, c.UUID, version)
			if _, err := tx.ExecContext(ctx, q(`
				INSERT INTO result_containers (rid, id, org_id, project_id, testrun_id, child_uuid, container_uuid,
					filename, version, befores_json, afters_json, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
				rid, ids.New(), p.org, p.projectID, p.testRun.ID, child, c.UUID, name,
				staged[i].version, befores, afters, p.now); err != nil {
				return nil, fmt.Errorf("insert container %s child %s: %w", name, child, err)
			}
			if !seenChild[child] {
				seenChild[child] = true
				children = append(children, child)
			}
		}
	}
	return children, nil
}

// declareOnLandedChildrenTx serves the container-later order (design §8,
// row 2): the batch's children resolve to result rows of THIS testRun
// that landed earlier — ONE chunked statement over the children (P9: the
// statement count does not grow with the children), served by
// ix_results_source_uuid — and each found row declares the fixture refs
// of every container of the batch naming it: attachments_json gains the
// refs it does not carry (the standing chunk rewrite's shape: one read,
// one write per child) and a job rides to the attachment pass for every
// ref of those containers the row now carries. Rows this batch itself
// inserts (skipIDs: they declared at insert) are skipped. A child naming
// no landed result of this run pairs with nothing yet: its rows wait
// keyed by the child uuid for the result's own batch.
func (s *Service) declareOnLandedChildrenTx(ctx context.Context, tx *sql.Tx, q func(string) string,
	testRunID string, byChild map[string][]*Allure2Container, children []string, skipIDs map[string]bool) ([]containerRefJob, error) {
	var jobs []containerRefJob
	for _, chunk := range chunks(children, attResolveChunk) {
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(chunk)), ", ")
		args := make([]any, 0, len(chunk)+1)
		args = append(args, testRunID)
		for _, u := range chunk {
			args = append(args, u)
		}
		if containerProbeTick != nil {
			containerProbeTick()
		}
		rows, err := tx.QueryContext(ctx, q(db.ResultsForSourceUUIDs(s.db.Dialect, marks)), args...)
		if err != nil {
			return nil, fmt.Errorf("container children probe: %w", err)
		}
		type found struct{ id, filename, uuid string }
		var hits []found
		for rows.Next() {
			var f found
			if err := rows.Scan(&f.id, &f.filename, &f.uuid); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				return nil, fmt.Errorf("container children probe: %w", err)
			}
			hits = append(hits, f)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("container children probe: %w", err)
		}
		_ = rows.Close()
		for _, f := range hits {
			if skipIDs[f.id] {
				continue
			}
			conts := byChild[f.uuid]
			if len(conts) == 0 {
				continue
			}
			refs, err := s.declareRefsTx(ctx, tx, q, f.id, conts)
			if err != nil {
				return nil, err
			}
			for _, a := range refs {
				jobs = append(jobs, containerRefJob{resultID: f.id, resultFile: f.filename, att: a})
			}
		}
	}
	return jobs, nil
}

// declareRefsTx appends to one landed result's attachments_json every
// fixture ref of conts it does not carry (by name and source), in one
// read and at most one write, and answers the deduped refs of conts the
// row carries afterwards (the pre-existing unlinked ones among them: a
// link attempt on a linked ref is the unique row's no-op).
func (s *Service) declareRefsTx(ctx context.Context, tx *sql.Tx, q func(string) string,
	resultID string, conts []*Allure2Container) ([]model.AttachmentInput, error) {
	var refsJSON string
	if err := tx.QueryRowContext(ctx, q(`SELECT attachments_json FROM test_results WHERE id = ?`), resultID).Scan(&refsJSON); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // the row died inside this transaction: nothing to declare on
		}
		return nil, fmt.Errorf("declare container refs on %s: %w", resultID, err)
	}
	var existing []model.AttachmentInput
	if refsJSON != "" && json.Unmarshal([]byte(refsJSON), &existing) != nil {
		existing = nil // an undecodable column starts over as the declared set
	}
	seen := make(map[string]bool, len(existing))
	for _, a := range existing {
		seen[a.Name+"\x00"+a.Source] = true
	}
	before := len(existing)
	for _, c := range conts {
		existing = c.AttachmentRefs(seen, existing)
	}
	// The refs of conts the row carries afterwards — the newly declared
	// and the pre-existing unlinked alike (a link attempt on a linked ref
	// is the unique row's no-op): the membership walk reads the final set.
	var refs []model.AttachmentInput
	dup := map[string]bool{}
	for _, c := range conts {
		for _, a := range c.AttachmentRefs(map[string]bool{}, nil) {
			key := a.Name + "\x00" + a.Source
			if seen[key] && !dup[key] {
				dup[key] = true
				refs = append(refs, a)
			}
		}
	}
	if len(existing) > before {
		if _, err := tx.ExecContext(ctx, q(`UPDATE test_results SET attachments_json = ? WHERE id = ?`),
			attachmentsJSON(existing), resultID); err != nil {
			return nil, fmt.Errorf("declare container refs on %s: %w", resultID, err)
		}
	}
	return refs, nil
}

// chunks splits xs into runs of at most n.
func chunks[T any](xs []T, n int) [][]T {
	var out [][]T
	for start := 0; start < len(xs); start += n {
		end := start + n
		if end > len(xs) {
			end = len(xs)
		}
		out = append(out, xs[start:end])
	}
	return out
}

// foldAttRefLinks adds the containers' declared refs to the run's CACHED
// ref index (design §7: a declaration written onto a row the index
// already folded — seq at or below its high-water — must reach the index
// too, or a later batch's bytes find no ref until a restart rebuilds it).
// Idempotent: a link the index already carries — the same result and the
// same ref, name AND source as written (openspec fix-attachments-swapped,
// design R6: two refs of one name under two sources are two links) — is
// not added twice; a concurrent batch's lazy build may have read the
// committed attachments_json first. A run not cached needs nothing: its
// lazy build reads the committed rows.
func (s *Service) foldAttRefLinks(testRunID string, jobs []containerRefJob) {
	if len(jobs) == 0 {
		return
	}
	s.attRefs.mu.Lock()
	defer s.attRefs.mu.Unlock()
	st := s.attRefs.byRun[testRunID]
	if st == nil {
		return
	}
	for _, job := range jobs {
		base := path.Base(job.att.Source)
		dup := false
		for _, lk := range st.index.byBase[base] {
			if lk.resultID == job.resultID && lk.name == job.att.Name && lk.source == job.att.Source {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		st.index.byBase[base] = append(st.index.byBase[base], attLink{
			resultID: job.resultID, resultFile: job.resultFile, name: job.att.Name, source: job.att.Source, mime: job.att.Type})
	}
}
