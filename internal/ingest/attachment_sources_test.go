package ingest

// attachment_sources_test.go — the storage delta's cells of openspec
// fix-attachments-swapped, beside the BATCH writer (design R1, R4, R6,
// R7; the tus twins stand in internal/server/it_tus_test.go). A REF
// KEEPS ITS FILE: the row attachment_sources (result, name, source) →
// hash is written in the transaction that links the ref, a ref is
// retired by its name AND its source, and a file the run's content
// dedupe skipped still links under its own source. What each cell pins
// and which mutant reds is the proposal's (acceptance); the mechanics
// are the lane's.
//
//   - two files under one name: two rows, each source its own hash (M2 red);
//   - one content under two sources: one row, the blob counted once, two
//     sources (M2 red);
//   - a ref linked again to other bytes, new and seen before: the source
//     names the bytes of the latest link (the container road, the one
//     batch road that declares a ref on a landed result);
//   - retirement by name and source: two files in two later batches (M6 red);
//   - the same bytes in R7's three orders, on both storage planes (one
//     object per file, and the pack the server runs): one row, two sources
//     (M10 reds the first two orders, M11 the third);
//   - a ref past the storage bound (design R1's second named limit): the
//     link lands and no source names it (M12, the bound dropped: red on
//     both engines).
//
// Every cell runs on BOTH engines: the upsert's statement must hold on
// Postgres as it does on SQLite, and the bound is the key's limit there.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// attSource is one attachment_sources row beside its result's file: the
// ref (result file, name and source) and the hash it names.
type attSource struct{ resultFile, name, source, hash string }

func (a attSource) String() string {
	return a.resultFile + "|" + a.name + "|" + a.source + "|" + a.hash
}

// attSourceRows reads the run's attachment_sources rows, sorted.
func attSourceRows(t *testing.T, s *Service, testRunID string) []string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT r.filename, x.name, x.source, x.hash FROM attachment_sources x
		 JOIN test_results r ON r.id = x.result_id
		 WHERE x.testrun_id = ? ORDER BY r.filename, x.name, x.source`), testRunID)
	if err != nil {
		t.Fatalf("attachment_sources read: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var a attSource
		if err := rows.Scan(&a.resultFile, &a.name, &a.source, &a.hash); err != nil {
			t.Fatalf("attachment_sources scan: %v", err)
		}
		out = append(out, a.String())
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("attachment_sources walk: %v", err)
	}
	return out
}

// attRowsOf reads the run's live attachments rows as "file|name|hash", sorted.
func attRowsOf(t *testing.T, s *Service, testRunID string) []string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT r.filename, a.name, a.hash FROM attachments a JOIN test_results r ON r.id = a.result_id
		 WHERE a.testrun_id = ? AND a.deleted_at IS NULL ORDER BY r.filename, a.name, a.hash`), testRunID)
	if err != nil {
		t.Fatalf("attachments read: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var f, n, h string
		if err := rows.Scan(&f, &n, &h); err != nil {
			t.Fatalf("attachments scan: %v", err)
		}
		out = append(out, f+"|"+n+"|"+h)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("attachments walk: %v", err)
	}
	return out
}

// declaredRefsOf answers the refs the run's results still declare (the
// linking state in attachments_json), as "file|name|source", sorted.
func declaredRefsOf(t *testing.T, s *Service, testRunID string) []string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT filename, attachments_json FROM test_results WHERE testrun_id = ? ORDER BY filename`), testRunID)
	if err != nil {
		t.Fatalf("declared refs read: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var f, refs string
		if err := rows.Scan(&f, &refs); err != nil {
			t.Fatalf("declared refs scan: %v", err)
		}
		var atts []attRefJSON
		if refs != "" && refs != "[]" && json.Unmarshal([]byte(refs), &atts) != nil {
			t.Fatalf("declared refs of %s do not decode: %s", f, refs)
		}
		for _, a := range atts {
			out = append(out, f+"|"+a.Name+"|"+a.Source)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("declared refs walk: %v", err)
	}
	slices.Sort(out)
	return out
}

// registryRowsOf answers the run's upload_files rows as
// "file|version|status", sorted.
func registryRowsOf(t *testing.T, s *Service, testRunID string) []string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT filename, version, status FROM upload_files WHERE testrun_id = ? ORDER BY filename, version, status`), testRunID)
	if err != nil {
		t.Fatalf("registry read: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var f, st string
		var v int
		if err := rows.Scan(&f, &v, &st); err != nil {
			t.Fatalf("registry scan: %v", err)
		}
		out = append(out, fmt.Sprintf("%s|%d|%s", f, v, st))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("registry walk: %v", err)
	}
	return out
}

// txtRef is one declared text attachment ref.
func txtRef(name, source string) attRefJSON {
	return attRefJSON{Name: name, Source: source, Type: "text/plain"}
}

// openRun uploads a run's first batch and answers the run id.
func openRun(t *testing.T, s *Service, ref string, files ...FileInput) string {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{Project: "proj", ExternalRef: ref, Files: files})
	if aerr != nil {
		t.Fatalf("IngestBatch (first batch, %d files): %d %s (%s)", len(files), aerr.Status, aerr.Message, aerr.Code)
	}
	return res.TestRunID
}

// uploadInto uploads a later batch into the standing run.
func uploadInto(t *testing.T, s *Service, runID string, files ...FileInput) {
	t.Helper()
	if _, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{Project: "proj", TestRunID: runID, Files: files}); aerr != nil {
		t.Fatalf("IngestBatch (%d files): %d %s (%s)", len(files), aerr.Status, aerr.Message, aerr.Code)
	}
}

// wantStrings fails the test naming both sides when they differ; both
// sides are compared as sets (a row's place under a hash order is not
// the cell's to know).
func wantStrings(t *testing.T, what string, got, want []string) {
	t.Helper()
	g, w := slices.Clone(got), slices.Clone(want)
	slices.Sort(g)
	slices.Sort(w)
	if !slices.Equal(g, w) {
		t.Errorf("%s:\n got  %v\n want %v", what, g, w)
	}
}

// wantRefcount pins a hash's ledger refcount (the attachments rows that
// name it: the blob is counted once per row, never per source).
func wantRefcount(t *testing.T, s *Service, hash string, want int64) {
	t.Helper()
	if _, _, rc, ok := ledgerRow(t, s, hash); !ok || rc != want {
		t.Errorf("the blob %s… has ledger refcount %d (found %v), want %d", hash[:12], rc, ok, want)
	}
}

// onBothEngines runs a cell's body over the ingest service on SQLite and
// over a disposable Postgres (bootBadgePG, which skips loudly without
// docker), each with packing off: every file its own object.
func onBothEngines(t *testing.T, body func(t *testing.T, s *Service)) {
	t.Helper()
	for _, e := range sourceEngines {
		for _, plane := range sourcePlanes[:1] {
			t.Run(e.name+"/"+plane.name, func(t *testing.T) { body(t, e.boot(t, plane.packed)) })
		}
	}
}

// sourcePlane is a storage plane: packing off (every file its own object,
// a late attachment on the raw plane and a deduped twin's link on the
// blob plane) or the pack ceiling the server runs (a late attachment
// below it a member of its batch's pack — the anchor a deduped twin's
// memberRef names).
type sourcePlane struct {
	name   string
	packed bool
}

var sourcePlanes = []sourcePlane{{"one object per file", false}, {"packed", true}}

// sourceEngines boots the ingest service on each engine, on the plane.
var sourceEngines = []struct {
	name string
	boot func(t *testing.T, packed bool) *Service
}{
	{"sqlite", func(t *testing.T, packed bool) *Service {
		if packed {
			s, _, _ := newPackService(t, 64)
			return s
		}
		return newBareService(t)
	}},
	{"postgres", func(t *testing.T, packed bool) *Service {
		if packed {
			return bootPGPacked(t)
		}
		return bootBadgePG(t)
	}},
}

// bootPGPacked is bootBadgePG (verdict_postgres_test.go) with the pack
// ceiling on, as the server runs it. The house's Postgres halves each
// carry their own container bootstrap; none takes Options.
func bootPGPacked(t *testing.T) *Service {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — the packed leg skipped (the SQLite leg covers the plane): %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	fs, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	return NewService(d, fs, Options{AutoCreateProjects: true, PackCeiling: 64 << 10})
}

// attachmentRefOf answers the one attachments row's address (ref) of a
// hash in the run.
func attachmentRefOf(t *testing.T, s *Service, testRunID, hash string) string {
	t.Helper()
	var ref string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT ref FROM attachments WHERE testrun_id = ? AND hash = ? AND deleted_at IS NULL`), testRunID, hash).Scan(&ref); err != nil {
		t.Fatalf("attachments row of %s…: %v", hash[:12], err)
	}
	return ref
}

// TestAttachmentSourceTwoFilesUnderOneName (storage delta, "Two files
// under one name"): a result declares two refs of one name under two
// source files of different contents — two attachments rows stand, and
// each ref's source names its own hash. M2 (the writer upserts no row)
// is red here.
func TestAttachmentSourceTwoFilesUnderOneName(t *testing.T) {
	onBothEngines(t, func(t *testing.T, s *Service) {
		stepNote, ownNote := []byte("the step's own note"), []byte("the result's own note")
		runID := openRun(t, s, "two-files#1",
			resultWithAtts("notes-result.json", "notes", 1767139201000, []attRefJSON{
				txtRef("notes.md", "step-note.txt"), txtRef("notes.md", "own-note.txt")}),
			FileInput{Name: "step-note.txt", Content: stepNote},
			FileInput{Name: "own-note.txt", Content: ownNote})
		wantStrings(t, "attachments rows", attRowsOf(t, s, runID), []string{
			"notes-result.json|notes.md|" + sha256Hex(ownNote),
			"notes-result.json|notes.md|" + sha256Hex(stepNote)})
		wantStrings(t, "the refs' sources", attSourceRows(t, s, runID), []string{
			"notes-result.json|notes.md|own-note.txt|" + sha256Hex(ownNote),
			"notes-result.json|notes.md|step-note.txt|" + sha256Hex(stepNote)})
		wantStrings(t, "declared refs left", declaredRefsOf(t, s, runID), nil)
	})
}

// TestAttachmentSourceOneContentUnderTwoSources ("One content under two
// sources"): two refs of one name name two source files of the same
// bytes — one attachments row stands, its blob counted once, and both
// sources name its hash. M2 red.
func TestAttachmentSourceOneContentUnderTwoSources(t *testing.T) {
	onBothEngines(t, func(t *testing.T, s *Service) {
		note := []byte("the same note twice")
		h := sha256Hex(note)
		runID := openRun(t, s, "one-content#1",
			resultWithAtts("twin-result.json", "twin", 1767139201000, []attRefJSON{
				txtRef("notes.md", "twin-1.txt"), txtRef("notes.md", "twin-2.txt")}),
			FileInput{Name: "twin-1.txt", Content: note},
			FileInput{Name: "twin-2.txt", Content: note})
		wantStrings(t, "attachments rows", attRowsOf(t, s, runID), []string{"twin-result.json|notes.md|" + h})
		wantRefcount(t, s, h, 1)
		wantStrings(t, "the refs' sources", attSourceRows(t, s, runID), []string{
			"twin-result.json|notes.md|twin-1.txt|" + h,
			"twin-result.json|notes.md|twin-2.txt|" + h})
		wantStrings(t, "declared refs left", declaredRefsOf(t, s, runID), nil)
	})
}

// sessionContainer is a `*-container.json` whose before declares the ref
// session.log ← session-1.txt on the test u-session. Each version's
// before carries another name, so the next version is a REPLACEMENT: it
// lands a new version and declares the ref again on the already-landed
// result — the one batch road that links a ref again (design R4).
func sessionContainer(version int) FileInput {
	doc := map[string]any{
		"uuid": "7a6b5c4d-2222-4222-8222-0000000000b1", "children": []string{"u-session"},
		"befores": []map[string]any{{
			"name": fmt.Sprintf("login session (run %d)", version), "status": "passed",
			"attachments": []map[string]any{{"name": "session.log", "source": "session-1.txt", "type": "text/plain"}},
			"start":       1900, "stop": 1990,
		}},
		"afters": []any{},
	}
	b, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return FileInput{Name: "session-container.json", Content: b}
}

// TestAttachmentSourceRefLinkedAgainToOtherBytes ("A ref linked again to
// other bytes"): a ref is declared again — a changed container lands on
// the result — and its source file arrives with other bytes: first bytes
// new to the run, then bytes the run already holds under another name.
// The ref's source names the bytes that arrival linked, each time, and
// the attachments rows of its earlier links stand. Red with no writer
// (M2), and red where the upsert never moves a ref.
func TestAttachmentSourceRefLinkedAgainToOtherBytes(t *testing.T) {
	onBothEngines(t, func(t *testing.T, s *Service) {
		seen := []byte("bytes the run holds under another name")
		runID := openRun(t, s, "linked-again#1",
			resultWithAtts("session-result.json", "session", 1767139201000, []attRefJSON{txtRef("seed.log", "seed.txt")}),
			FileInput{Name: "seed.txt", Content: seen})
		first, second := []byte("session opened (the first landing)"), []byte("session opened again (bytes new to the run)")
		const seed, session = "session-result.json|seed.log|seed.txt|", "session-result.json|session.log|session-1.txt|"
		const sessionRow = "session-result.json|session.log|"

		// The container lands on the landed result, its file with it.
		uploadInto(t, s, runID, sessionContainer(1), FileInput{Name: "session-1.txt", Content: first})
		wantStrings(t, "sources after the first link", attSourceRows(t, s, runID),
			[]string{seed + sha256Hex(seen), session + sha256Hex(first)})
		wantStrings(t, "declared refs left", declaredRefsOf(t, s, runID), nil)

		// Declared again, the file with bytes new to the run.
		uploadInto(t, s, runID, sessionContainer(2), FileInput{Name: "session-1.txt", Content: second})
		wantStrings(t, "sources after the second link", attSourceRows(t, s, runID),
			[]string{seed + sha256Hex(seen), session + sha256Hex(second)})
		wantStrings(t, "attachments rows (each link's bytes stand)", attRowsOf(t, s, runID), []string{
			"session-result.json|seed.log|" + sha256Hex(seen),
			sessionRow + sha256Hex(first),
			sessionRow + sha256Hex(second)})

		// Declared again, the file with bytes the run has seen before.
		uploadInto(t, s, runID, sessionContainer(3), FileInput{Name: "session-1.txt", Content: seen})
		wantStrings(t, "sources after the third link", attSourceRows(t, s, runID),
			[]string{seed + sha256Hex(seen), session + sha256Hex(seen)})
		wantStrings(t, "declared refs left", declaredRefsOf(t, s, runID), nil)
	})
}

// TestAttachmentSourceRetirementByNameAndSource (design R6; the storage
// delta's "Two refs of one name, two arrivals"): a result declares two
// refs of one name and their two files arrive one after the other, in
// two later batches. The first arrival retires its own ref alone — the
// second stays declared — and the second links to the result: two
// attachments rows, two sources, no declared ref left. M6 (retirement by
// name) is red: the first arrival retires both, and the second file
// finds no ref.
func TestAttachmentSourceRetirementByNameAndSource(t *testing.T) {
	onBothEngines(t, func(t *testing.T, s *Service) {
		a, b := []byte("the first file's note"), []byte("the second file's note")
		runID := openRun(t, s, "two-arrivals#1",
			resultWithAtts("late-result.json", "late", 1767139201000, []attRefJSON{
				txtRef("notes.md", "late-a.txt"), txtRef("notes.md", "late-b.txt")}))

		uploadInto(t, s, runID, FileInput{Name: "late-a.txt", Content: a})
		wantStrings(t, "rows after the first arrival", attRowsOf(t, s, runID), []string{"late-result.json|notes.md|" + sha256Hex(a)})
		wantStrings(t, "sources after the first arrival", attSourceRows(t, s, runID), []string{"late-result.json|notes.md|late-a.txt|" + sha256Hex(a)})
		wantStrings(t, "the refs still declared", declaredRefsOf(t, s, runID), []string{"late-result.json|notes.md|late-b.txt"})

		uploadInto(t, s, runID, FileInput{Name: "late-b.txt", Content: b})
		wantStrings(t, "rows after the second arrival", attRowsOf(t, s, runID), []string{
			"late-result.json|notes.md|" + sha256Hex(a), "late-result.json|notes.md|" + sha256Hex(b)})
		wantStrings(t, "sources after the second arrival", attSourceRows(t, s, runID), []string{
			"late-result.json|notes.md|late-a.txt|" + sha256Hex(a), "late-result.json|notes.md|late-b.txt|" + sha256Hex(b)})
		wantStrings(t, "declared refs left", declaredRefsOf(t, s, runID), nil)
	})
}

// TestAttachmentSourceSameBytesThreeOrders (design R7; the storage
// delta's "The same bytes in a later batch"): two refs of one name name
// two files of the same bytes. In every arrival order, on both engines
// and both storage planes, one attachments row stands, its blob counted
// once, and both sources name its hash — the file the run's content
// dedupe skipped still links under its own source, from the anchor's
// pack member or the blob plane, and its registry outcome stays a noop
// shadow (no stored row, no new registry row). M10 (pass 2 skips a
// deduped file) reds the first two orders; M11 (the registry read ignores
// noop rows) the third.
func TestAttachmentSourceSameBytesThreeOrders(t *testing.T) {
	shot := []byte("the same screenshot bytes")
	h := sha256Hex(shot)
	result := func() FileInput {
		return resultWithAtts("twins-result.json", "twins", 1767139201000, []attRefJSON{
			txtRef("shot", "twin-1.txt"), txtRef("shot", "twin-2.txt")})
	}
	twin1 := FileInput{Name: "twin-1.txt", Content: shot}
	twin2 := FileInput{Name: "twin-2.txt", Content: shot}
	// one pins an order's end state on the plane: the row's address is the
	// anchor's pack member where the anchor is one, else the blob key
	// (design R7: "the anchor's member where memberRef names one, else the
	// blob plane").
	one := func(t *testing.T, s *Service, runID string, plane sourcePlane) {
		t.Helper()
		wantStrings(t, "attachments rows", attRowsOf(t, s, runID), []string{"twins-result.json|shot|" + h})
		wantRefcount(t, s, h, 1)
		ref := attachmentRefOf(t, s, runID, h)
		if plane.packed && !storage.IsPackRef(ref) {
			t.Errorf("the row's address = %q, want the anchor's pack member", ref)
		}
		if !plane.packed && ref != blobKey(model.DefaultOrgID, h) {
			t.Errorf("the row's address = %q, want the blob key", ref)
		}
		wantStrings(t, "the refs' sources", attSourceRows(t, s, runID), []string{
			"twins-result.json|shot|twin-1.txt|" + h, "twins-result.json|shot|twin-2.txt|" + h})
		wantStrings(t, "declared refs left", declaredRefsOf(t, s, runID), nil)
		wantStrings(t, "registry rows (the twin's stays a noop shadow)", registryRowsOf(t, s, runID), []string{
			"twin-1.txt|1|stored", "twin-2.txt|1|noop", "twins-result.json|1|stored"})
	}
	orders := []struct {
		name string
		run  func(t *testing.T, s *Service, result, twin1, twin2 FileInput) string
	}{
		{"both files in one later batch", func(t *testing.T, s *Service, result, twin1, twin2 FileInput) string {
			runID := openRun(t, s, "same-bytes#1", result)
			uploadInto(t, s, runID, twin1, twin2)
			return runID
		}},
		{"one file in each of two later batches", func(t *testing.T, s *Service, result, twin1, twin2 FileInput) string {
			runID := openRun(t, s, "same-bytes#2", result)
			uploadInto(t, s, runID, twin1)
			uploadInto(t, s, runID, twin2)
			return runID
		}},
		{"both files in one batch before the result", func(t *testing.T, s *Service, result, _, _ FileInput) string {
			runID := openRun(t, s, "same-bytes#3", twin1, twin2)
			uploadInto(t, s, runID, result)
			return runID
		}},
	}
	for _, o := range orders {
		t.Run(o.name, func(t *testing.T) {
			for _, e := range sourceEngines {
				for _, plane := range sourcePlanes {
					t.Run(e.name+"/"+plane.name, func(t *testing.T) {
						s := e.boot(t, plane.packed)
						one(t, s, o.run(t, s, result(), twin1, twin2), plane)
					})
				}
			}
		})
	}
}

// pastTheBoundSource is a ref's source 3 kB long under the short base name
// note.txt, INCOMPRESSIBLE (the hex of successive digests): with the bound
// dropped, Postgres refuses its index row — a compressible source would be
// TOASTed into the key and the refusal would not show.
func pastTheBoundSource() string {
	var b strings.Builder
	for i := 0; b.Len() < 3000; i++ {
		sum := sha256.Sum256([]byte(strconv.Itoa(i)))
		b.WriteString(hex.EncodeToString(sum[:]))
	}
	return b.String()[:3000] + "/note.txt"
}

// TestAttachmentRefPastTheStorageBoundLinks (design R1's second named
// limit; lot 1's code review, the ruling on the key's length): a ref
// whose name and source together exceed attRefKeyMax bytes writes no
// attachment_sources row; its link lands exactly as at the base — the
// attachments row, the attachment.stored event, the ref retired. Green at
// the base and at the tip; M12 (the bound dropped) reds on both engines:
// on Postgres the index row is refused and the chunk fails, on SQLite a
// row lands.
func TestAttachmentRefPastTheStorageBoundLinks(t *testing.T) {
	onBothEngines(t, func(t *testing.T, s *Service) {
		// The source is 3 kB under a short base name: the batch file is
		// named by its base (a file name is bounded at 512), the ref as
		// written is not.
		longSource := pastTheBoundSource()
		note := []byte("a note under a ref past the storage bound")
		runID := openRun(t, s, "past-bound#1",
			resultWithAtts("bound-result.json", "bound", 1767139201000, []attRefJSON{txtRef("notes.md", longSource)}),
			FileInput{Name: "note.txt", Content: note})
		wantStrings(t, "attachments rows", attRowsOf(t, s, runID), []string{"bound-result.json|notes.md|" + sha256Hex(note)})
		// attachment.stored is emitted for the link (the same-batch file's
		// pass-2 re-link emits again, as at the base): every event is the
		// ref's, and there is one at least.
		evs := storedEvents(t, s, runID)
		if len(evs) == 0 {
			t.Fatal("attachment.stored events = none, want the ref's")
		}
		for _, ev := range evs {
			if ev["name"] != "notes.md" || ev["hash"] != sha256Hex(note) {
				t.Errorf("attachment.stored event = %v, want the ref's (name notes.md, its hash)", ev)
			}
		}
		wantStrings(t, "declared refs left", declaredRefsOf(t, s, runID), nil)
		wantStrings(t, "the refs' sources (none past the bound)", attSourceRows(t, s, runID), nil)
	})
}
