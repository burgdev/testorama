package ingest

// containers_test.go — the container fixtures' pins (openspec
// add-allure2-container-ingest, design §11: P1 to P9 with their named
// mutants M1 to M13 and M25, M26). The committed directory
// testdata/allure2-container (PROVENANCE.md beside it) is the data; the
// document is read through a Synthesizer over the ingest's own DB — the
// same read the server serves — fresh (Build) where the data is the
// subject, memoized (SnapshotFor) where the stamp is (P3, P5).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
)

// The committed directory's names and uuids (design §11).
const (
	cResultFile    = "a1b2c3d4-0000-4000-8000-000000000001-result.json"
	cContainerFile = "b2c3d4e5-0000-4000-8000-000000000002-container.json"
	cSessionLog    = "c3d4e5f6-0000-4000-8000-000000000003-attachment.txt"
	cTeardownLog   = "d4e5f6a7-0000-4000-8000-000000000004-attachment.txt"
	cDecoyAFile    = "9f8e7d6c-1111-4111-8111-00000000000a-result.json"
	cDecoyBFile    = "e5f6a7b8-0000-4000-8000-000000000005-result.json"
	cDecoyCFile    = "f6a7b8c9-0000-4000-8000-000000000006-result.json"

	cTestUUID      = "9f8e7d6c-1111-4111-8111-00000000000a"
	cContainerUUID = "7a6b5c4d-2222-4222-8222-00000000000b"
)

// containerFiles loads the committed directory in list order.
func containerFiles(t *testing.T) []FileInput {
	t.Helper()
	return loadDirFiles(t, filepath.Join("testdata", "allure2-container"))
}

func loadDirFiles(t *testing.T, dir string) []FileInput {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []FileInput
	for _, e := range ents {
		if e.IsDir() || !strings.Contains(e.Name(), "-") || strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // G304: the test's own committed directory joined with an entry ReadDir listed from it
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, FileInput{Name: e.Name(), Content: b})
	}
	if len(out) == 0 {
		t.Fatalf("%s holds no files", dir)
	}
	return out
}

// pick answers the named files of a set, in the order named.
func pick(files []FileInput, names ...string) []FileInput {
	idx := map[string]FileInput{}
	for _, f := range files {
		idx[f.Name] = f
	}
	out := make([]FileInput, 0, len(names))
	for _, n := range names {
		out = append(out, idx[n])
	}
	return out
}

// replaceJSON edits one file's JSON document through fn and answers the
// re-serialized file (the replacement's second version; compact bytes).
func replaceJSON(t *testing.T, f FileInput, fn func(doc map[string]any)) FileInput {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(f.Content, &doc); err != nil {
		t.Fatal(err)
	}
	fn(doc)
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return FileInput{Name: f.Name, Content: b}
}

// cEnv is a packed service with a report synthesizer over its DB and one
// live run the cells upload into batch by batch.
type cEnv struct {
	s     *Service
	synth *reports.Synthesizer
	runID string
}

func newCEnv(t *testing.T) *cEnv {
	t.Helper()
	s, _, _ := newPackService(t, 64)
	e := &cEnv{s: s, synth: reports.NewSynthesizer(s.db, blobstore.NewReader(s.st, s.db))}
	e.runID = e.create(t, "ci#container")
	return e
}

// create opens a live run under ref (the first batch's shape).
func (e *cEnv) create(t *testing.T, ref string) string {
	t.Helper()
	res := packIngest(t, e.s, "proj", ref, pick(containerFiles(t), cDecoyCFile))
	if !res.Created {
		t.Fatalf("the run %s was not created by its first batch", res.TestRunID)
	}
	return res.TestRunID
}

// batch uploads files into the run (a later batch: the run stands).
func (e *cEnv) batch(t *testing.T, files ...FileInput) *BatchResult {
	t.Helper()
	res, aerr := e.s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{Project: "proj", TestRunID: e.runID, Files: files})
	if aerr != nil {
		t.Fatalf("IngestBatch (%d files): %d %s (%s)", len(files), aerr.Status, aerr.Message, aerr.Code)
	}
	return res
}

// outcome answers one file's outcome.
func outcome(t *testing.T, res *BatchResult, name string) FileOutcome {
	t.Helper()
	for _, oc := range res.Files {
		if oc.Filename == name {
			return oc
		}
	}
	t.Fatalf("no outcome for %s in %+v", name, res.Files)
	return FileOutcome{}
}

// resultID answers the run's result row id of the result FILE name.
func (e *cEnv) resultID(t *testing.T, filename string) string {
	t.Helper()
	var id string
	if err := e.s.db.Read.QueryRowContext(context.Background(), e.s.db.Rebind(
		`SELECT id FROM test_results WHERE testrun_id = ? AND filename = ? ORDER BY seq DESC LIMIT 1`), e.runID, filename).Scan(&id); err != nil {
		t.Fatalf("result row of %s: %v", filename, err)
	}
	return id
}

// docBytes answers a result's document bytes: fresh (Build) or memoized
// (SnapshotFor: the stamp's path).
func (e *cEnv) docBytes(t *testing.T, filename string, memoized bool) []byte {
	t.Helper()
	var snap *reports.Snapshot
	var err error
	if memoized {
		snap, err = e.synth.SnapshotFor(context.Background(), "proj", e.runID)
	} else {
		snap, err = e.synth.Build(context.Background(), "proj", e.runID)
	}
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	raw, err := snap.Data("data/test-results/" + e.resultID(t, filename) + ".json")
	if err != nil {
		t.Fatalf("document of %s: %v", filename, err)
	}
	return raw
}

func (e *cEnv) doc(t *testing.T, filename string) map[string]any {
	t.Helper()
	return decodeDoc(t, e.docBytes(t, filename, false))
}

func decodeDoc(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("parse document: %v", err)
	}
	return m
}

// stage answers a document's stage group as a list.
func stage(doc map[string]any, key string) []map[string]any {
	raw, _ := doc[key].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, r := range raw {
		if m, ok := r.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func stageNames(group []map[string]any) []string {
	out := make([]string, 0, len(group))
	for _, n := range group {
		name, _ := n["name"].(string)
		out = append(out, name)
	}
	return out
}

// children answers a node's step/attachment children as "kind:name".
func children(node map[string]any) []string {
	raw, _ := node["steps"].([]any)
	out := make([]string, 0, len(raw))
	for _, c := range raw {
		m, _ := c.(map[string]any)
		kind, _ := m["type"].(string)
		name, _ := m["name"].(string)
		if kind == "attachment" {
			if link, ok := m["link"].(map[string]any); ok {
				name, _ = link["name"].(string)
			}
		}
		out = append(out, kind+":"+name)
	}
	return out
}

type cRow struct {
	child, uuid, filename string
	version               int
}

// containerRows lists the run's container rows by child.
func (e *cEnv) containerRows(t *testing.T) []cRow {
	t.Helper()
	rows, err := e.s.db.Read.QueryContext(context.Background(), e.s.db.Rebind(
		`SELECT child_uuid, container_uuid, filename, version FROM result_containers WHERE testrun_id = ? ORDER BY child_uuid`), e.runID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []cRow
	for rows.Next() {
		var r cRow
		if err := rows.Scan(&r.child, &r.uuid, &r.filename, &r.version); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// containerCreated answers the run's container rows' newest created_at.
func (e *cEnv) containerCreated(t *testing.T) int64 {
	t.Helper()
	var c int64
	if err := e.s.db.Read.QueryRowContext(context.Background(), e.s.db.Rebind(
		`SELECT COALESCE(MAX(created_at), 0) FROM result_containers WHERE testrun_id = ?`), e.runID).Scan(&c); err != nil {
		t.Fatal(err)
	}
	return c
}

// attachments lists the run's attachment rows as "resultFile:name".
func (e *cEnv) attachments(t *testing.T) []string {
	t.Helper()
	rows, err := e.s.db.Read.QueryContext(context.Background(), e.s.db.Rebind(
		`SELECT r.filename, a.name FROM attachments a JOIN test_results r ON r.id = a.result_id
		 WHERE a.testrun_id = ? ORDER BY r.filename, a.name`), e.runID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var f, n string
		if err := rows.Scan(&f, &n); err != nil {
			t.Fatal(err)
		}
		out = append(out, f+":"+n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// registryRows lists the run's upload_files rows by filename.
func (e *cEnv) registryRows(t *testing.T) []string {
	t.Helper()
	rows, err := e.s.db.Read.QueryContext(context.Background(), e.s.db.Rebind(
		`SELECT filename FROM upload_files WHERE testrun_id = ? ORDER BY filename`), e.runID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// --- task 1.1: the shape check ------------------------------------------------

// TestContainerDirectoryShape: the four result files and the container
// decode through ParseAllure2Result/ParseAllure2Container with the uuids
// and children the design names; every file's name uuid differs from its
// content's (the adapter's writer rule).
func TestContainerDirectoryShape(t *testing.T) {
	files := containerFiles(t)
	if len(files) != 7 {
		t.Fatalf("the directory holds %d files, want the design's seven", len(files))
	}
	byName := map[string]FileInput{}
	for _, f := range files {
		byName[f.Name] = f
	}
	wantUUIDs := map[string]string{
		cResultFile: cTestUUID,
		cDecoyAFile: "5e000000-0000-4000-8000-00000000000c",
		cDecoyBFile: cContainerUUID,
		cDecoyCFile: "b2c3d4e5-0000-4000-8000-000000000002",
	}
	wantNames := map[string]string{
		cResultFile: "test_container_fixtures", cDecoyAFile: "test_decoy_named_like_the_child",
		cDecoyBFile: "test_decoy_uuid_like_the_container", cDecoyCFile: "test_decoy_uuid_like_the_container_filename",
	}
	for name, want := range wantUUIDs {
		r, err := ParseAllure2Result(name, byName[name].Content)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if r.SourceUUID != want || r.UUID != want {
			t.Errorf("%s: source uuid %q (uuid %q), want %q", name, r.SourceUUID, r.UUID, want)
		}
		if r.Name != wantNames[name] {
			t.Errorf("%s: name %q, want %q", name, r.Name, wantNames[name])
		}
		// The file name's uuid is never the content's (the finding that
		// decides the pairing).
		if strings.HasPrefix(name, r.SourceUUID) {
			t.Errorf("%s: the file is named by its own content uuid", name)
		}
	}
	c, err := ParseAllure2Container(cContainerFile, byName[cContainerFile].Content)
	if err != nil {
		t.Fatal(err)
	}
	if c.UUID != cContainerUUID {
		t.Errorf("container uuid %q, want %q", c.UUID, cContainerUUID)
	}
	if len(c.Children) != 1 || c.Children[0] != cTestUUID {
		t.Errorf("container children %v, want [%s]", c.Children, cTestUUID)
	}
	var befores, afters []map[string]any
	if json.Unmarshal(c.Befores, &befores) != nil || json.Unmarshal(c.Afters, &afters) != nil {
		t.Fatal("the entry arrays do not decode")
	}
	if len(befores) != 1 || befores[0]["name"] != "login session" || len(afters) != 1 || afters[0]["name"] != "logout session" {
		t.Errorf("befores %v / afters %v, want login session / logout session", c.Befores, c.Afters)
	}
	refs := c.AttachmentRefs(map[string]bool{}, nil)
	if len(refs) != 2 || refs[0].Name != "session.log" || refs[1].Name != "teardown.log" {
		t.Errorf("fixture refs %v, want session.log then teardown.log", refs)
	}
	// The container's file-name uuid pairs nothing: no result carries it
	// as its content uuid.
	for name, f := range byName {
		if name == cContainerFile {
			continue
		}
		if strings.Contains(string(f.Content), `"uuid": "b2c3d4e5-0000-4000-8000-000000000002"`) && name != cDecoyCFile {
			t.Errorf("%s carries the container's file-name uuid", name)
		}
	}
}

// TestIsAllure2Container: the fourth role beside the standing three.
func TestIsAllure2Container(t *testing.T) {
	if !IsAllure2Container("abc-container.json") || !IsAllure2Container("x/y/3f104501-container.json") {
		t.Errorf("a *-container.json is not a container")
	}
	for _, n := range []string{"containers.json", "abc-result.json", "container.json.bak", "abc-attachment.txt", "executor.json"} {
		if IsAllure2Container(n) {
			t.Errorf("%s is not a container", n)
		}
	}
	if IsAllure2Container("abc-result.json") || IsAllure2Result("abc-container.json") || IsAllure2Context("abc-container.json") {
		t.Error("the roles overlap")
	}
	pf := parseFile(FileInput{Name: "c-container.json", Content: []byte(`{"uuid":"u","children":["a"],"befores":[],"afters":[]}`)})
	if pf.container == nil || pf.err != nil || len(pf.results) != 0 {
		t.Errorf("parseFile: %+v", pf)
	}
	if attachmentClassFile(pf) {
		t.Error("a decoded container is attachment-class (blob material)")
	}
	if formatOf("c-container.json") != "allure2" {
		t.Errorf("formatOf(container) = %s, want allure2", formatOf("c-container.json"))
	}
	// A null child decodes as the empty child; a non-string child fails.
	c, err := ParseAllure2Container("c-container.json", []byte(`{"children":[null,"a","a"]}`))
	if err != nil || len(c.Children) != 3 || c.Children[0] != "" {
		t.Errorf("null child: %v %v", c.Children, err)
	}
	if _, err := ParseAllure2Container("c-container.json", []byte(`{"children":[1]}`)); err == nil {
		t.Error("a numeric child decoded")
	}
	if _, err := ParseAllure2Container("c-container.json", []byte(`{"befores":"x"}`)); err == nil {
		t.Error("a non-array befores decoded")
	}
	if _, err := ParseAllure2Container("c-container.json", []byte(`{nope`)); err == nil {
		t.Error("malformed JSON decoded")
	}
	c, err = ParseAllure2Container("c-container.json", []byte(`{"uuid":"u"}`))
	if err != nil || string(c.Befores) != "[]" || string(c.Afters) != "[]" || c.Children == nil {
		t.Errorf("absent fields: %v %+v", err, c)
	}
}

// --- P1: the directory in one batch -------------------------------------------

// TestP1ContainerLandsWithItsDirectory: the container's outcome `stored`,
// its raw copy and registry row present, one result_containers row (child
// 9f8e…), source_uuid on the four result rows. M1 (the parse arm
// removed) reds here: no row, no fixtures.
func TestP1ContainerLandsWithItsDirectory(t *testing.T) {
	s := newBareService(t)
	files := containerFiles(t)
	res := packIngest(t, s, "proj", "ci#1", files)
	runID := res.TestRunID
	oc := outcome(t, res, cContainerFile)
	if oc.Status != OutcomeStored || oc.Version != 1 {
		t.Fatalf("the container's outcome = %+v, want stored v1", oc)
	}
	for _, n := range []string{cResultFile, cDecoyAFile, cDecoyBFile, cDecoyCFile} {
		if o := outcome(t, res, n); o.Status != OutcomeStored {
			t.Errorf("%s = %s, want stored", n, o.Status)
		}
	}
	ctx := context.Background()
	var key string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT storage_key FROM upload_files WHERE testrun_id = ? AND filename = ? AND status = 'stored'`), runID, cContainerFile).Scan(&key); err != nil {
		t.Fatalf("the container's registry row: %v", err)
	}
	if !bytes.Equal(readRef(t, s, key), pick(files, cContainerFile)[0].Content) {
		t.Error("the container's raw copy differs from its bytes")
	}
	var n int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM result_containers WHERE testrun_id = ?`), runID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("result_containers rows = %d (err %v), want 1", n, err)
	}
	var child, uuid string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT child_uuid, container_uuid FROM result_containers WHERE testrun_id = ?`), runID).Scan(&child, &uuid); err != nil {
		t.Fatal(err)
	}
	if child != cTestUUID || uuid != cContainerUUID {
		t.Errorf("the row = (%s, %s), want (%s, %s)", child, uuid, cTestUUID, cContainerUUID)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT filename, source_uuid FROM test_results WHERE testrun_id = ?`), runID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	got := map[string]string{}
	for rows.Next() {
		var f, u string
		if err := rows.Scan(&f, &u); err != nil {
			t.Fatal(err)
		}
		got[f] = u
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		cResultFile: cTestUUID, cDecoyAFile: "5e000000-0000-4000-8000-00000000000c",
		cDecoyBFile: cContainerUUID, cDecoyCFile: "b2c3d4e5-0000-4000-8000-000000000002",
	}
	if len(got) != len(want) {
		t.Fatalf("result rows = %v, want four", got)
	}
	for f, u := range want {
		if got[f] != u {
			t.Errorf("%s source_uuid = %q, want %q", f, got[f], u)
		}
	}
	// A container writes no result, case, label, counter or verdict: the
	// run's counters count the four results alone.
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT cnt_total FROM testruns WHERE id = ?`), runID).Scan(&total); err != nil || total != 4 {
		t.Errorf("cnt_total = %d (err %v), want 4", total, err)
	}
	var cases int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND name LIKE '%container%' AND filename = ?`), runID, cContainerFile).Scan(&cases); err != nil || cases != 0 {
		t.Errorf("the container wrote %d result rows", cases)
	}
}

// --- P2: the pairing -----------------------------------------------------------

// TestP2PairingByChildrenOnly: only test_container_fixtures pairs; all
// three decoys pair with nothing (their groups empty, no row); the
// result's steps_json is its file's own. M2 (pairing by the child's file
// name: decoy A pairs), M3 (by the container's own uuid: decoy B pairs)
// and M12 (by the container's own FILE-NAME uuid: decoy C pairs) red here.
func TestP2PairingByChildrenOnly(t *testing.T) {
	e := newCEnv(t)
	e.batch(t, pick(containerFiles(t), cContainerFile, cResultFile, cDecoyAFile, cDecoyBFile)...)
	rows := e.containerRows(t)
	if len(rows) != 1 || rows[0].child != cTestUUID {
		t.Fatalf("container rows = %+v, want one for %s", rows, cTestUUID)
	}
	for _, f := range []string{cResultFile, cDecoyAFile, cDecoyBFile, cDecoyCFile} {
		doc := e.doc(t, f)
		setup, teardown := stage(doc, "setup"), stage(doc, "teardown")
		if f == cResultFile {
			if n := stageNames(setup); len(n) != 1 || n[0] != "login session" {
				t.Errorf("the test's setup = %v, want [login session]", n)
			}
			if n := stageNames(teardown); len(n) != 1 || n[0] != "logout session" {
				t.Errorf("the test's teardown = %v, want [logout session]", n)
			}
			continue
		}
		if len(setup) != 0 || len(teardown) != 0 {
			t.Errorf("decoy %s pairs: setup %v teardown %v", f, stageNames(setup), stageNames(teardown))
		}
	}
	// The result's steps_json is its file's own (a classic array: the
	// body step alone, never the fixtures).
	var steps []byte
	if err := e.s.db.Read.QueryRowContext(context.Background(), e.s.db.Rebind(
		`SELECT steps_json FROM test_results WHERE testrun_id = ? AND filename = ?`), e.runID, cResultFile).Scan(&steps); err != nil {
		t.Fatal(err)
	}
	dec, ok := decompressContentForTest(steps)
	if !ok || strings.Contains(string(dec), "login session") || !strings.Contains(string(dec), "place order") {
		t.Errorf("steps_json = %q, want the file's own steps", dec)
	}

	// THE EMPTY CHILD (design §4, the storage delta's scenario): a
	// container whose children carry an empty string beside a real uuid,
	// in a run holding a result WITHOUT a uuid — the empty child lands no
	// row, the uuid-less result gains no fixture, the real child pairs.
	// M26 (an empty child landed as a row) reds here: its row's child ''
	// pairs with the uuid-less result's source_uuid ''.
	e2 := newCEnv(t)
	noUUID := FileInput{Name: "zz-no-uuid-result.json", Content: []byte(`{"name":"test_no_uuid","status":"passed","start":1,"stop":2,"steps":[]}`)}
	mixed := FileInput{Name: "zz-mixed-container.json", Content: []byte(`{"uuid": "mixed-1", "children": ["", "9f8e7d6c-1111-4111-8111-00000000000a", null],
		"befores": [{"name": "mixed fixture", "status": "passed", "start": 1, "stop": 2}], "afters": []}`)}
	e2.batch(t, noUUID, mixed)
	for _, r := range e2.containerRows(t) {
		if r.child == "" {
			t.Errorf("the empty child landed a row: %+v", r)
		}
	}
	if n := stageNames(stage(e2.doc(t, "zz-no-uuid-result.json"), "setup")); len(n) != 0 {
		t.Errorf("the uuid-less result gained a fixture through the empty child: %v", n)
	}
	if n := stageNames(stage(e2.doc(t, cDecoyCFile), "setup")); len(n) != 0 {
		t.Errorf("a uuid-carrying result not named gained a fixture: %v", n)
	}
	// The real child pairs: the test of the first run is not in this run;
	// in a run holding it, the mixed before shows on it alone.
	e3 := newCEnv(t)
	e3.batch(t, pick(containerFiles(t), cResultFile)[0], mixed)
	if n := stageNames(stage(e3.doc(t, cResultFile), "setup")); len(n) != 1 || n[0] != "mixed fixture" {
		t.Errorf("the real child's setup = %v, want [mixed fixture]", n)
	}
	if rows := e3.containerRows(t); len(rows) != 1 || rows[0].child != cTestUUID {
		t.Errorf("rows = %+v, want one for the real child alone", rows)
	}
}

// decompressContentForTest is the content codec's decode (the stored
// steps_json / fixture arrays are zstd frames).
func decompressContentForTest(b []byte) ([]byte, bool) { return db.DecompressContent(b) }

// --- P3: the three arrival orders --------------------------------------------

// fixtureDoc answers a document's stage groups and body fold as one
// comparable value: everything a container moves, nothing a run's own
// identity (ids, order) does.
func fixtureDoc(t *testing.T, raw []byte) string {
	t.Helper()
	doc := decodeDoc(t, raw)
	out := map[string]any{"setup": doc["setup"], "teardown": doc["teardown"], "steps": doc["steps"], "attachments": doc["attachments"]}
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestP3ThreeArrivalOrders: the same document for the same-batch, the
// container-later and the container-first orders — the fixture's
// attachment child included in each (M4: the container-first declaration
// removed, the child missing there; M5: the result-first declaration
// removed, the child missing in the container-later order) — and through
// the MEMOIZED path: one Synthesizer, SnapshotFor before the late
// container's batch and after it answers the new fixtures (M25: the
// stamp input removed, the memo answers the pre-container snapshot).
func TestP3ThreeArrivalOrders(t *testing.T) {
	files := containerFiles(t)
	resultSet := pick(files, cResultFile)
	containerSet := pick(files, cContainerFile, cSessionLog, cTeardownLog)
	want := ""
	for _, leg := range []struct {
		name  string
		first []FileInput
		then  []FileInput
	}{
		{"same batch", append(append([]FileInput{}, resultSet...), containerSet...), nil},
		{"container later", resultSet, containerSet},
		{"container first", containerSet, resultSet},
	} {
		t.Run(leg.name, func(t *testing.T) {
			e := newCEnv(t)
			e.batch(t, leg.first...)
			var memoBefore string
			if leg.name == "container later" {
				// The memo is warm on the result BEFORE the container's
				// batch (the stamp's path: the container moves no counter).
				memoBefore = fixtureDoc(t, e.docBytes(t, cResultFile, true))
			}
			if leg.then != nil {
				e.batch(t, leg.then...)
			}
			got := fixtureDoc(t, e.docBytes(t, cResultFile, false))
			memo := fixtureDoc(t, e.docBytes(t, cResultFile, true))
			if got != memo {
				t.Errorf("the memoized document differs from the fresh one:\n memo %s\n fresh %s", memo, got)
			}
			if !strings.Contains(got, `"name":"login session"`) || !strings.Contains(got, `"name":"logout session"`) {
				t.Errorf("the fixtures are missing: %s", got)
			}
			if !strings.Contains(got, `"name":"session.log"`) || !strings.Contains(got, `"name":"teardown.log"`) {
				t.Errorf("the fixtures' attachment children are missing (the declaration of this order): %s", got)
			}
			if want == "" {
				want = got
			} else if got != want {
				t.Errorf("the %s document differs from the first leg's:\n got  %s\n want %s", leg.name, got, want)
			}
			if leg.name == "container later" {
				if strings.Contains(memoBefore, "login session") {
					t.Errorf("the memo answered fixtures before the container landed: %s", memoBefore)
				}
				if !strings.Contains(memoBefore, `"setup":[]`) {
					t.Errorf("the pre-container snapshot already carried a setup group: %s", memoBefore)
				}
			}
		})
	}

	// THE MEMOIZED PATH, the stamp's own case (design §9 THE STAMP; M25
	// reds here): a late container whose fixtures link NO attachment moves
	// no counter, no result_seq and no attachment count — only the run's
	// container rows move. One Synthesizer: SnapshotFor before the
	// container's batch answers no fixtures, after it the new ones.
	e := newCEnv(t)
	e.batch(t, pick(files, cResultFile)...)
	before := fixtureDoc(t, e.docBytes(t, cResultFile, true))
	if !strings.Contains(before, `"setup":[]`) {
		t.Fatalf("the pre-container memoized snapshot carries a setup group: %s", before)
	}
	bare := FileInput{Name: "zz-bare-container.json", Content: []byte(`{"uuid": "bare-1", "children": ["` + cTestUUID + `"],
		"befores": [{"name": "bare before", "status": "passed", "start": 1900, "stop": 1990}], "afters": [{"name": "bare after", "status": "passed", "start": 2505, "stop": 2590}]}`)}
	e.batch(t, bare)
	after := fixtureDoc(t, e.docBytes(t, cResultFile, true))
	if after == before {
		t.Errorf("the memo kept the pre-container snapshot after a late container whose fixtures link no attachment (the stamp did not move): %s", after)
	}
	if !strings.Contains(after, "bare before") || !strings.Contains(after, "bare after") {
		t.Errorf("the memoized document after the late container lacks its fixtures: %s", after)
	}
	if fresh := fixtureDoc(t, e.docBytes(t, cResultFile, false)); fresh != after {
		t.Errorf("the memoized document differs from the fresh one:\n memo %s\n fresh %s", after, fresh)
	}
	// And a CHANGED container moves it too (P5's memo leg is the same law).
	v2 := replaceJSON(t, bare, func(doc map[string]any) {
		doc["befores"].([]any)[0].(map[string]any)["name"] = "bare before two"
	})
	e.batch(t, v2)
	changed := fixtureDoc(t, e.docBytes(t, cResultFile, true))
	if !strings.Contains(changed, "bare before two") || strings.Contains(changed, `"name":"bare before"`) {
		t.Errorf("the memo did not answer the changed container's fixtures: %s", changed)
	}
}

// --- P4: the idempotent re-send -----------------------------------------------

// TestP4IdempotentResend: the same directory again — every file noop, the
// row count unchanged, the document byte-identical. M6 (the container
// re-parsed on a no-op: a second row set) reds here.
func TestP4IdempotentResend(t *testing.T) {
	e := newCEnv(t)
	files := containerFiles(t)
	e.batch(t, files...)
	before := e.docBytes(t, cResultFile, false)
	rowsBefore := e.containerRows(t)
	createdBefore := e.containerCreated(t)
	res := e.batch(t, files...)
	for _, oc := range res.Files {
		if oc.Status != OutcomeNoop {
			t.Errorf("%s = %s (%s), want noop", oc.Filename, oc.Status, oc.Detail)
		}
	}
	if rows := e.containerRows(t); fmt.Sprint(rows) != fmt.Sprint(rowsBefore) {
		t.Errorf("container rows = %+v after the re-send, want %+v unchanged", rows, rowsBefore)
	}
	// The rows are UNCHANGED: no new landing (created_at still), so the
	// report's stamp moved nothing.
	if c := e.containerCreated(t); c != createdBefore {
		t.Errorf("the container rows' newest created_at = %d after the re-send, want %d (a no-op writes none)", c, createdBefore)
	}
	if after := e.docBytes(t, cResultFile, false); !bytes.Equal(before, after) {
		t.Errorf("the document moved on a no-op re-send:\n before %s\n after  %s", before, after)
	}
}

// containerV2 is the replacement's second version (design §11): the before
// `failed` with a statusDetails, one step more in the after.
func containerV2(t *testing.T, files []FileInput) FileInput {
	t.Helper()
	return replaceJSON(t, pick(files, cContainerFile)[0], func(doc map[string]any) {
		befores := doc["befores"].([]any)
		b := befores[0].(map[string]any)
		b["status"] = "failed"
		b["statusDetails"] = map[string]any{"message": "session expired", "trace": "Traceback: login session"}
		afters := doc["afters"].([]any)
		a := afters[0].(map[string]any)
		a["steps"] = append(a["steps"].([]any), map[string]any{"name": "dump cookies", "status": "passed", "start": 2551, "stop": 2555})
	})
}

// --- P5: the changed container replaces ---------------------------------------

// TestP5ChangedContainerReplaces: version 2, the identity's rows replaced
// (one live set), the document — through the same memoized path — shows
// the new before `failed` with its message and the after's third step,
// the result's status still `passed`. M7 (replacement appending: the old
// `passed` before still listed) and M8 (the test's status derived from
// the fixture) red here.
func TestP5ChangedContainerReplaces(t *testing.T) {
	e := newCEnv(t)
	files := containerFiles(t)
	e.batch(t, files...)
	_ = e.docBytes(t, cResultFile, true) // the memo is warm on version 1
	v2 := containerV2(t, files)
	res := e.batch(t, v2)
	if oc := outcome(t, res, cContainerFile); oc.Status != OutcomeStored || oc.Version != 2 {
		t.Fatalf("the replacement = %+v, want stored v2", oc)
	}
	rows := e.containerRows(t)
	if len(rows) != 1 || rows[0].version != 2 {
		t.Errorf("container rows after the replacement = %+v, want one live set at v2", rows)
	}
	doc := e.docBytes(t, cResultFile, true)
	d := decodeDoc(t, doc)
	setup, teardown := stage(d, "setup"), stage(d, "teardown")
	if len(setup) != 1 || setup[0]["status"] != "failed" {
		t.Errorf("setup through the memo = %v, want the one failed before", setup)
	} else {
		if sd, _ := setup[0]["statusDetails"].(map[string]any); sd == nil || sd["message"] != "session expired" {
			t.Errorf("the failed before's statusDetails = %v", setup[0]["statusDetails"])
		}
		if er, _ := setup[0]["error"].(map[string]any); er == nil || er["message"] != "session expired" || er["trace"] != "Traceback: login session" {
			t.Errorf("the failed before's error = %v", setup[0]["error"])
		}
	}
	if len(teardown) != 1 {
		t.Errorf("teardown through the memo = %v, want one after", teardown)
	} else if kids := children(teardown[0]); strings.Join(kids, ",") != "step:close browser,step:dump cookies,attachment:teardown.log" {
		t.Errorf("the after's children = %v, want close browser, dump cookies, teardown.log (steps, then attachments)", kids)
	}
	if d["status"] != "passed" {
		t.Errorf("the result's status = %v, want passed (never derived from a fixture)", d["status"])
	}
	// Fresh and memoized agree.
	if fresh := e.docBytes(t, cResultFile, false); fixtureDoc(t, fresh) != fixtureDoc(t, doc) {
		t.Errorf("the memoized document differs from the fresh one after the replacement")
	}
}

// --- P6: the attachments --------------------------------------------------------

// TestP6FixtureAttachmentsThreeOrders: attachments rows for session.log
// and teardown.log owned by the result in the same batch, an earlier
// batch and a later batch; a same-batch fixture-only attachment leaves
// no raw copy and no registry row (the blob plane's single copy). M9
// (the collector not walking the fixtures: no rows) and M10 (blobBases
// without the fixture refs: a registry row appears) red here.
func TestP6FixtureAttachmentsThreeOrders(t *testing.T) {
	files := containerFiles(t)
	resultSet := pick(files, cResultFile, cContainerFile)
	logs := pick(files, cSessionLog, cTeardownLog)
	wantRows := []string{cResultFile + ":session.log", cResultFile + ":teardown.log"}
	for _, leg := range []struct {
		name      string
		batches   [][]FileInput
		blobPlane bool
	}{
		{"same batch", [][]FileInput{append(append([]FileInput{}, resultSet...), logs...)}, true},
		{"bytes earlier", [][]FileInput{logs, resultSet}, false},
		{"bytes later", [][]FileInput{resultSet, logs}, false},
	} {
		t.Run(leg.name, func(t *testing.T) {
			e := newCEnv(t)
			for _, b := range leg.batches {
				e.batch(t, b...)
			}
			got := e.attachments(t)
			if strings.Join(got, ",") != strings.Join(wantRows, ",") {
				t.Errorf("attachments rows = %v, want %v", got, wantRows)
			}
			doc := e.doc(t, cResultFile)
			setup, teardown := stage(doc, "setup"), stage(doc, "teardown")
			if len(setup) != 1 || strings.Join(children(setup[0]), ",") != "step:open browser,attachment:session.log" {
				t.Errorf("setup children = %v", setup)
			}
			if len(teardown) != 1 || strings.Join(children(teardown[0]), ",") != "step:close browser,attachment:teardown.log" {
				t.Errorf("teardown children = %v", teardown)
			}
			// The attachments are the fixture's alone: none top-level, none
			// in the body fold (design §7, P10's negative leg).
			if atts, _ := doc["attachments"].([]any); len(atts) != 0 {
				t.Errorf("top-level attachments = %v, want none (the fixture's alone)", atts)
			}
			if strings.Contains(fmt.Sprint(doc["steps"]), "attachment") {
				t.Errorf("the body fold carries a fixture attachment: %v", doc["steps"])
			}
			registry := e.registryRows(t)
			has := func(n string) bool {
				for _, r := range registry {
					if r == n {
						return true
					}
				}
				return false
			}
			if leg.blobPlane && (has(cSessionLog) || has(cTeardownLog)) {
				t.Errorf("same-batch fixture-only attachments minted registry rows: %v", registry)
			}
			if !leg.blobPlane && (!has(cSessionLog) || !has(cTeardownLog)) {
				t.Errorf("attachment files arriving apart from their result keep raw copies and registry rows: %v", registry)
			}
		})
	}
	// The declared refs are retired once linked (the retirement law
	// untouched, task 5.2): attachments_json is [] after the same-batch leg.
	e := newCEnv(t)
	e.batch(t, append(append([]FileInput{}, resultSet...), logs...)...)
	var refs string
	if err := e.s.db.Read.QueryRowContext(context.Background(), e.s.db.Rebind(
		`SELECT attachments_json FROM test_results WHERE testrun_id = ? AND filename = ?`), e.runID, cResultFile).Scan(&refs); err != nil {
		t.Fatal(err)
	}
	if refs != "[]" {
		t.Errorf("attachments_json after the links = %s, want [] (the refs retired)", refs)
	}
}

// --- P7: the quarantined container ---------------------------------------------

// TestP7QuarantinedContainer: a container that is not JSON quarantines
// (quarantined, raw staged, the batch proceeds); a quarantined
// replacement keeps version 1's rows. M11 (the decode error swallowed:
// stored, zero rows) reds here.
func TestP7QuarantinedContainer(t *testing.T) {
	e := newCEnv(t)
	files := containerFiles(t)
	bad := FileInput{Name: cContainerFile, Content: []byte(`{"uuid": "x", "children": [`)}
	res := e.batch(t, append(pick(files, cResultFile), bad)...)
	if oc := outcome(t, res, cContainerFile); oc.Status != OutcomeQuarantined || oc.Version != 1 {
		t.Fatalf("the bad container = %+v, want quarantined v1", oc)
	}
	if oc := outcome(t, res, cResultFile); oc.Status != OutcomeStored {
		t.Errorf("the batch did not proceed: the result = %s", oc.Status)
	}
	if rows := e.containerRows(t); len(rows) != 0 {
		t.Errorf("a quarantined container wrote rows: %+v", rows)
	}
	var status string
	if err := e.s.db.Read.QueryRowContext(context.Background(), e.s.db.Rebind(
		`SELECT status FROM upload_files WHERE testrun_id = ? AND filename = ?`), e.runID, cContainerFile).Scan(&status); err != nil || status != OutcomeQuarantined {
		t.Errorf("the registry row = %s (err %v), want quarantined", status, err)
	}
	if len(stage(e.doc(t, cResultFile), "setup")) != 0 {
		t.Error("a quarantined container shows fixtures")
	}
	// A byte-identical re-send of the quarantined version is a noop.
	res = e.batch(t, bad)
	if oc := outcome(t, res, cContainerFile); oc.Status != OutcomeNoop {
		t.Errorf("the re-sent quarantined version = %+v, want noop", oc)
	}

	// The other way round: version 1 good, version 2 quarantined — the
	// prior version's rows stand.
	e2 := newCEnv(t)
	e2.batch(t, pick(files, cResultFile, cContainerFile)...)
	res = e2.batch(t, bad)
	if oc := outcome(t, res, cContainerFile); oc.Status != OutcomeQuarantined || oc.Version != 2 {
		t.Fatalf("the bad replacement = %+v, want quarantined v2", oc)
	}
	rows := e2.containerRows(t)
	if len(rows) != 1 || rows[0].version != 1 {
		t.Errorf("container rows after a quarantined replacement = %+v, want version 1's set", rows)
	}
	if n := stageNames(stage(e2.doc(t, cResultFile), "setup")); len(n) != 1 || n[0] != "login session" {
		t.Errorf("setup after a quarantined replacement = %v, want the prior fixtures", n)
	}
}

// --- P8: the container without children ----------------------------------------

// TestP8ContainerWithoutChildren: a container without `children` lands
// `stored` with zero rows and nothing declared; under the container's
// own FILE NAME, so a file-name-uuid pairing would pair decoy C (whose
// content uuid equals it): M12 reds here. And a container naming a
// result of ANOTHER testrun pairs with nothing (the probe is
// testrun-scoped).
func TestP8ContainerWithoutChildren(t *testing.T) {
	e := newCEnv(t) // the run holds decoy C alone
	noChildren := FileInput{Name: cContainerFile, Content: []byte(
		`{"uuid": "dae7f06a-5895-4812-aa55-6312b00256a7", "befores": [{"name": "region", "status": "passed", "start": 1900, "stop": 1990}], "afters": [{"name": "region::<lambda>", "start": 2590}], "start": 1900, "stop": 2591}`)}
	res := e.batch(t, noChildren)
	if oc := outcome(t, res, cContainerFile); oc.Status != OutcomeStored {
		t.Fatalf("the container without children = %+v, want stored", oc)
	}
	if rows := e.containerRows(t); len(rows) != 0 {
		t.Errorf("a container without children wrote rows: %+v", rows)
	}
	if doc := e.doc(t, cDecoyCFile); len(stage(doc, "setup")) != 0 || len(stage(doc, "teardown")) != 0 {
		t.Errorf("decoy C (the container's file-name uuid) gained fixtures: %v", doc["setup"])
	}

	// Another run's result: the rows wait keyed by the child, nothing
	// pairs inside THIS run, and the other run's result is untouched.
	other := newCEnv(t) // holds decoy C
	named := FileInput{Name: "zz-foreign-container.json", Content: []byte(
		`{"uuid": "foreign-1", "children": ["` + cDecoyCFileUUID + `", "9f8e7d6c-1111-4111-8111-00000000000a"], "befores": [{"name": "foreign fixture", "status": "passed", "attachments": [{"name": "foreign.log", "source": "foreign-attachment.txt", "type": "text/plain"}], "start": 1, "stop": 2}], "afters": []}`)}
	e.batch(t, named)
	rows := e.containerRows(t)
	if len(rows) != 2 {
		t.Fatalf("the container's rows = %+v, want two (one per child, keyed by uuid)", rows)
	}
	if doc := e.doc(t, cDecoyCFile); len(stage(doc, "setup")) != 1 || stageNames(stage(doc, "setup"))[0] != "foreign fixture" {
		t.Errorf("decoy C's setup = %v: the child naming THIS run's result did not pair", doc["setup"])
	}
	_ = other
	// The 9f8e… child names no result of this run: no declaration reached
	// the other run's row (its attachments_json is the file's own []).
	var refs string
	if err := other.s.db.Read.QueryRowContext(context.Background(), other.s.db.Rebind(
		`SELECT attachments_json FROM test_results WHERE testrun_id = ?`), other.runID).Scan(&refs); err != nil {
		t.Fatal(err)
	}
	if refs != "[]" {
		t.Errorf("a foreign run's result gained a declaration: %s", refs)
	}
}

// cDecoyCFileUUID is decoy C's content uuid (the container's file-name uuid).
const cDecoyCFileUUID = "b2c3d4e5-0000-4000-8000-000000000002"

// --- P9: the children probe --------------------------------------------------------

// TestP9ChildrenProbeIsOneStatementPerChunk: ONE statement per chunk of
// attResolveChunk children over the batch's children (the count does not
// grow with the children), and a result's insert adds no per-row probe.
// M13 (a per-child probe) reds here: the count grows with the children.
func TestP9ChildrenProbeIsOneStatementPerChunk(t *testing.T) {
	e := newCEnv(t)
	const n = 2*attResolveChunk + 7 // three chunks
	results := make([]FileInput, 0, n)
	children := make([]string, 0, n)
	for i := 0; i < n; i++ {
		u := fmt.Sprintf("p9-%04d-0000-4000-8000-000000000000", i)
		children = append(children, u)
		results = append(results, FileInput{Name: fmt.Sprintf("p9-%04d-result.json", i), Content: []byte(
			fmt.Sprintf(`{"name":"p9 %d","status":"passed","uuid":%q,"start":1,"stop":2}`, i, u))})
	}
	// A result's insert adds no per-row probe.
	ticks := 0
	containerProbeTick = func() { ticks++ }
	defer func() { containerProbeTick = nil }()
	e.batch(t, results...)
	if ticks != 0 {
		t.Fatalf("a results-only batch ran %d children probes, want 0", ticks)
	}
	sort.Strings(children)
	doc := map[string]any{"uuid": "p9-container", "children": children, "befores": []any{}, "afters": []any{}}
	b, _ := json.Marshal(doc)
	e.batch(t, FileInput{Name: "p9-container.json", Content: b})
	if want := (n + attResolveChunk - 1) / attResolveChunk; ticks != want {
		t.Fatalf("the children probe ran %d statements for %d children, want %d (one per chunk of %d)", ticks, n, want, attResolveChunk)
	}
	// Every child paired (the probe's declarations and rows stand).
	var rows int
	if err := e.s.db.Read.QueryRowContext(context.Background(), e.s.db.Rebind(
		`SELECT COUNT(*) FROM result_containers WHERE testrun_id = ?`), e.runID).Scan(&rows); err != nil || rows != n {
		t.Errorf("container rows = %d (err %v), want %d", rows, err, n)
	}
}

// --- P6b: the container-later declaration reaches the cached ref index ------

// TestP6ContainerLaterIntoTheCachedRefIndex (design §7's second
// consequence, the implementer's): a fixture ref a container declares on a
// result row the run's CACHED ref index already folded (seq at or below its
// high-water) must reach that index too, or the bytes of a LATER batch find
// no ref until a restart rebuilds it. The sequence P6's "bytes later" leg
// does not walk (there the result and its container share a batch, so the
// lazy index build reads the declared refs off the committed row): the
// result lands, an unrelated raw file builds and caches the index, the
// container lands ALONE (the probe declares on the folded row), and only
// then do the logs arrive.
func TestP6ContainerLaterIntoTheCachedRefIndex(t *testing.T) {
	e := newCEnv(t)
	files := containerFiles(t)
	e.batch(t, pick(files, cResultFile)...)
	e.batch(t, FileInput{Name: "zz-orphan.bin", Content: []byte("orphan bytes")})
	if e.s.attRefs.byRun[e.runID] == nil {
		t.Fatal("the run's ref index is not cached after the orphan batch (the premise of this order)")
	}
	e.batch(t, pick(files, cContainerFile)...)
	e.batch(t, pick(files, cSessionLog, cTeardownLog)...)
	want := []string{cResultFile + ":session.log", cResultFile + ":teardown.log"}
	if got := e.attachments(t); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("attachments rows = %v, want %v (the later batch's bytes found no ref: the declaration never reached the cached index)", got, want)
	}
	if n := children(stage(e.doc(t, cResultFile), "setup")[0]); strings.Join(n, ",") != "step:open browser,attachment:session.log" {
		t.Errorf("the before's children = %v, want its step and its attachment", n)
	}
}
