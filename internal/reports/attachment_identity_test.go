package reports_test

// attachment_identity_test.go — the reader's cells of openspec
// fix-attachments-swapped (design R2, R3 and R4's stamp; the writers'
// cells stand in internal/ingest and internal/server, lots 1 and 2).
// A REF KEEPS ITS FILE: the synthesizer resolves a step's or a fixture's
// attachment ref by its name AND its source, through the run's
// attachment_sources rows the store folds into AttachmentRow.Sources; a
// fixture's attachments leave the Test body's list by the rows its own
// refs resolve to; and a ref linked again to other bytes moves a cached
// document, the stamp folding the run's source rows. What each cell pins
// and which mutant reds is the proposal's (acceptance); the mechanics
// are the lane's. The cells read the synthesized document a client reads.
//
//   - TestSameNamedAttachmentsEachOpenTheirOwnFile: a result's own note
//     and two steps' notes under one name; each step its own file (red at
//     the base; M1, the source ignored: red);
//   - TestAFixtureAndTheResultEachKeepTheirOwnNote: the fixture's node
//     carries the fixture's file, the body lists the result's alone (red
//     at the base; M1 red on the fixture; M3, the skip by name: red);
//   - TestSameNamedAttachmentOfARunFromBeforeKeepsTheFirstRow: the
//     residual, its bound (M4, the step for a run from before removed:
//     red);
//   - TestSameNamedAttachmentThreeStepsOneNameTwoBytes: M5's, one source
//     per row: red, in both hash orders;
//   - TestSameNamedAttachmentTwoLaterBatchesEachStepItsOwnFile: R6's
//     reader half (a second file of a name links when it arrives later);
//   - TestSameNamedAttachmentNotLandedCarriesNoLink: M7, a single
//     candidate always answers: red;
//   - TestAFixtureOfARunFromBeforeKeepsItsAttachmentsOutOfTheBody: M8,
//     the no-source rule dropped: red;
//   - TestSameNamedAttachmentSameBytesThreeOrdersEachStepOpensTheBytes:
//     R7's reader half, its three orders;
//   - TestReplacedAttachmentFollowsThroughTheCachedSnapshot: M9, the
//     stamp without attachment_sources: red.
//
// THE CONTENTS are chosen by their sha256 (the proposal's acceptance:
// "whichever hash sorts first"): the first row of a name by hash is never
// the row the base or a mutant would luckily get right.
//
// Every cell runs on BOTH engines (onBothEngines): the store's sources
// read and the stamp's statement are hand-written SQL that reaches both
// through one path (the registry pins' D1 rule).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
)

// The notes, with the first 8 hex of each one's sha256:
//
//	ownNote     20eaa118  below stepNote and secondNote: the first row of
//	                       the name is the result's, so the base and M1 give
//	                       every step the result's file
//	stepNote    884cc5b8
//	secondNote  c8e216d2
//	fixtureOwn  a0c2b06e  below fixtureNote: the fixture's file is NOT the
//	                       first of its name, so M1 gives the fixture the
//	                       result's row
//	fixtureNote e0ed0913
//	shotA1      f41b7f86  above shotB (M5's first order: B sorts first)
//	shotA2      25e00bc5  below shotB (M5's second order: A sorts first)
//	shotB       c2c8486c
const (
	ownNote     = "the result's note\n"
	stepNote    = "the step's own note\n"
	secondNote  = "the second step's own note\n"
	fixtureOwn  = "the result's own note\n"
	fixtureNote = "a note the fixture wrote\n"
	shotA1      = "the bytes the first step shot\n"
	shotA2      = "the first step's screenshot bytes\n"
	shotB       = "the bytes the second and the third step shot\n"
)

// attRef is one declared attachment ref, as an adapter writes it.
type attRef struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Type   string `json:"type"`
}

// note is a `notes.md` ref under the given source file.
func note(source string) attRef {
	return attRef{Name: "notes.md", Source: source, Type: "text/markdown"}
}

// shot is a `shot` ref under the given source file.
func shot(source string) attRef { return attRef{Name: "shot", Source: source, Type: "text/plain"} }

// step is one passed step carrying refs.
type step struct {
	Name string
	Refs []attRef
}

// stage is one fixture entry of a container: its name and its refs.
type stage struct {
	Name string
	Refs []attRef
}

func jsonFile(name string, v any) ingest.FileInput {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return ingest.FileInput{Name: name, Content: b}
}

func textFile(name, content string) ingest.FileInput {
	return ingest.FileInput{Name: name, Content: []byte(content)}
}

// resultDoc is one passed result file (`*-result.json`): the result's own
// refs, then its steps, each with its refs.
func resultDoc(file, uuid, name string, own []attRef, steps ...step) ingest.FileInput {
	type stepDoc struct {
		Name        string   `json:"name"`
		Status      string   `json:"status"`
		Attachments []attRef `json:"attachments"`
	}
	type doc struct {
		UUID        string    `json:"uuid"`
		HistoryID   string    `json:"historyId"`
		Name        string    `json:"name"`
		FullName    string    `json:"fullName"`
		Status      string    `json:"status"`
		Stage       string    `json:"stage"`
		Start       int64     `json:"start"`
		Stop        int64     `json:"stop"`
		Attachments []attRef  `json:"attachments"`
		Steps       []stepDoc `json:"steps"`
	}
	d := doc{UUID: uuid, HistoryID: "h-" + uuid, Name: name, FullName: "Identity." + name,
		Status: "passed", Stage: "finished", Start: 1000, Stop: 2000,
		Attachments: append([]attRef{}, own...), Steps: []stepDoc{}}
	for _, s := range steps {
		d.Steps = append(d.Steps, stepDoc{Name: s.Name, Status: "passed", Attachments: append([]attRef{}, s.Refs...)})
	}
	return jsonFile(file, d)
}

// containerDoc is a `*-container.json` naming its children and carrying
// the befores. Each version's befores carry another name, so a later
// version is a REPLACEMENT: it lands a new version and declares its refs
// again on the already-landed result (design R4; the ingest's own cell
// TestAttachmentSourceRefLinkedAgainToOtherBytes walks the same road).
func containerDoc(children []string, befores ...stage) ingest.FileInput {
	type stageDoc struct {
		Name        string   `json:"name"`
		Status      string   `json:"status"`
		Start       int64    `json:"start"`
		Stop        int64    `json:"stop"`
		Attachments []attRef `json:"attachments"`
	}
	type doc struct {
		UUID     string     `json:"uuid"`
		Name     string     `json:"name"`
		Children []string   `json:"children"`
		Befores  []stageDoc `json:"befores"`
		Afters   []any      `json:"afters"`
	}
	d := doc{UUID: "c-identity", Name: "identity fixtures", Children: append([]string{}, children...), Befores: []stageDoc{}, Afters: []any{}}
	for _, s := range befores {
		d.Befores = append(d.Befores, stageDoc{Name: s.Name, Status: "passed", Start: 900, Stop: 950, Attachments: append([]attRef{}, s.Refs...)})
	}
	return jsonFile("identity-container.json", d)
}

// onBothEngines runs a cell's body over the report environment on SQLite
// and over a disposable Postgres (newPGReportEnv, which skips loudly
// without docker).
func onBothEngines(t *testing.T, body func(t *testing.T, e *rEnv)) {
	t.Helper()
	t.Run("sqlite", func(t *testing.T) { body(t, newReportEnv(t)) })
	t.Run("postgres", func(t *testing.T) { body(t, newPGReportEnv(t)) })
}

// openRun uploads a run's first batch into project p and answers its id.
func openRun(t *testing.T, e *rEnv, ref string, files ...ingest.FileInput) string {
	t.Helper()
	return ingestFiles(t, e, "p", ref, false, files)
}

// uploadInto uploads a later batch into the standing run.
func uploadInto(t *testing.T, e *rEnv, run string, files ...ingest.FileInput) {
	t.Helper()
	if _, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{Project: "p", TestRunID: run, Files: files}); aerr != nil {
		t.Fatalf("IngestBatch (%d files into %s): %d %s", len(files), run, aerr.Status, aerr.Message)
	}
}

// forgetSources is the run from before: its refs keep no source (the
// migration writes none; the rows are deleted here to stand for a run
// ingested before the table).
func forgetSources(t *testing.T, e *rEnv, run string) {
	t.Helper()
	execSQL(t, e, `DELETE FROM attachment_sources WHERE testrun_id = ?`, run)
}

// hashOf answers the id a document gives a file: its sha256.
func hashOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// attachmentIDs answers the ids of the attachment items in a node list
// (the body's attachments array, or a step's children).
func attachmentIDs(raw any) []string {
	items, _ := raw.([]any)
	out := []string{}
	for _, item := range items {
		m, _ := item.(map[string]any)
		if m["type"] != "attachment" {
			continue
		}
		link, _ := m["link"].(map[string]any)
		id, _ := link["id"].(string)
		out = append(out, id)
	}
	return out
}

// stepIDs answers the ids of the attachment children of every step named
// name in the body tree, depth first.
func stepIDs(doc map[string]any, name string) []string {
	var out []string
	var walk func(nodes any)
	walk = func(nodes any) {
		items, _ := nodes.([]any)
		for _, item := range items {
			m, _ := item.(map[string]any)
			if m["type"] != "step" {
				continue
			}
			if m["name"] == name {
				out = append(out, attachmentIDs(m["steps"])...)
			}
			walk(m["steps"])
		}
	}
	walk(doc["steps"])
	return out
}

// bodyIDs answers the document's top-level attachments array (the Test
// body's rows: the composed detail's Attachments tab reads it too).
func bodyIDs(doc map[string]any) []string { return attachmentIDs(doc["attachments"]) }

// fixtureIDs answers the attachment children of the result's first Set up
// fixture (the paired container's before).
func fixtureIDs(t *testing.T, doc map[string]any) []string {
	t.Helper()
	setup := group(doc, "setup")
	if len(setup) != 1 {
		t.Fatalf("setup = %v, want the one fixture", names(setup))
	}
	return attachmentIDs(setup[0]["steps"])
}

// wantIDs fails the test naming both sides when they differ; both are
// compared as sets (a row's place under a hash order is not the cell's to
// know). want empty pins NO link.
func wantIDs(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	g, w := slices.Clone(got), slices.Clone(want)
	slices.Sort(g)
	slices.Sort(w)
	if !slices.Equal(g, w) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// hashIDs answers the ids of the given contents.
func hashIDs(contents ...string) []string {
	out := make([]string, 0, len(contents))
	for _, c := range contents {
		out = append(out, hashOf(c))
	}
	return out
}

// sameNameFiles is one result whose own attachment and two steps'
// attachments all read notes.md: three files, three contents, the
// result's the first of the name by hash.
func sameNameFiles() []ingest.FileInput {
	return []ingest.FileInput{
		resultDoc("same-name-result.json", "u-same-name", "same name demo test",
			[]attRef{note("result-notes-attachment.md")},
			step{"write the step note", []attRef{note("step-notes-attachment.md")}},
			step{"write a second note", []attRef{note("second-step-notes-attachment.md")}}),
		textFile("result-notes-attachment.md", ownNote),
		textFile("step-notes-attachment.md", stepNote),
		textFile("second-step-notes-attachment.md", secondNote),
	}
}

// TestSameNamedAttachmentsEachOpenTheirOwnFile: a result's own note and
// two steps' notes share a name; each step's link names its own file, and
// the body's attachments list the three files each once. The base
// answered the first row of the name for every step (the result's, by the
// contents' hashes: both steps wrong). M1 (stepAttachmentLink never reads
// AttachmentRow.Sources) is red here.
func TestSameNamedAttachmentsEachOpenTheirOwnFile(t *testing.T) {
	onBothEngines(t, func(t *testing.T, e *rEnv) {
		doc := docOf(t, e.build(openRun(t, e, "same-name#1", sameNameFiles()...)), "same name demo test")
		wantIDs(t, `the step "write the step note" carries`, stepIDs(doc, "write the step note"), hashOf(stepNote))
		wantIDs(t, `the step "write a second note" carries`, stepIDs(doc, "write a second note"), hashOf(secondNote))
		wantIDs(t, "the body's attachments", bodyIDs(doc), hashIDs(ownNote, stepNote, secondNote)...)
	})
}

// fixtureNoteFiles is one result with a note of its own and a paired
// container whose fixture carries a note of the same name: two files, the
// fixture's NOT the first of the name by hash.
func fixtureNoteFiles() []ingest.FileInput {
	return []ingest.FileInput{
		resultDoc("fixture-note-result.json", "u-fixture-note", "fixture note demo test",
			[]attRef{note("result-notes-attachment.md")}),
		containerDoc([]string{"u-fixture-note"}, stage{"seed the note", []attRef{note("fixture-notes-attachment.md")}}),
		textFile("result-notes-attachment.md", fixtureOwn),
		textFile("fixture-notes-attachment.md", fixtureNote),
	}
}

// TestAFixtureAndTheResultEachKeepTheirOwnNote: a fixture's note and the
// result's own share a name, of other contents. The fixture's node
// carries the fixture's file and the body's attachments list the result's
// own alone. The base gave the fixture the first row of the name (the
// result's, by the hashes) and listed neither (the skip was by name).
// M1 is red on the fixture (its node carries the result's row); M3
// (attachmentLinks skips a name) on the body's list.
func TestAFixtureAndTheResultEachKeepTheirOwnNote(t *testing.T) {
	onBothEngines(t, func(t *testing.T, e *rEnv) {
		doc := docOf(t, e.build(openRun(t, e, "fixture-note#1", fixtureNoteFiles()...)), "fixture note demo test")
		wantIDs(t, "the fixture carries", fixtureIDs(t, doc), hashOf(fixtureNote))
		wantIDs(t, "the body's attachments", bodyIDs(doc), hashOf(fixtureOwn))
	})
}

// TestSameNamedAttachmentOfARunFromBeforeKeepsTheFirstRow: a run ingested
// before its refs kept their files (no attachment_sources row stands):
// each step carries the first row of its name, the base's answer, and the
// body lists the three files. The residual's bound (design R5). M4 (the
// resolver answers no candidate that keeps no source) is red here.
func TestSameNamedAttachmentOfARunFromBeforeKeepsTheFirstRow(t *testing.T) {
	onBothEngines(t, func(t *testing.T, e *rEnv) {
		run := openRun(t, e, "same-name#2", sameNameFiles()...)
		forgetSources(t, e, run)
		doc := docOf(t, e.build(run), "same name demo test")
		first := hashOf(ownNote) // below stepNote and secondNote by hash
		wantIDs(t, `the step "write the step note" carries`, stepIDs(doc, "write the step note"), first)
		wantIDs(t, `the step "write a second note" carries`, stepIDs(doc, "write a second note"), first)
		wantIDs(t, "the body's attachments", bodyIDs(doc), hashIDs(ownNote, stepNote, secondNote)...)
	})
}

// TestSameNamedAttachmentThreeStepsOneNameTwoBytes (M5): three steps
// attach one name, the second and third with the same bytes. Each step
// opens its own bytes, whichever hash sorts first (two fixtures, one per
// order): two attachments rows stand, and the third step finds its bytes
// by its own source. M5 (one source per row) is red: the third step
// finds no row keeping its source and carries no link.
func TestSameNamedAttachmentThreeStepsOneNameTwoBytes(t *testing.T) {
	orders := []struct {
		name, a, b string
	}{
		{"B sorts first", shotA1, shotB},
		{"A sorts first", shotA2, shotB},
	}
	for _, o := range orders {
		t.Run(o.name, func(t *testing.T) {
			onBothEngines(t, func(t *testing.T, e *rEnv) {
				files := []ingest.FileInput{
					resultDoc("three-steps-result.json", "u-three-steps", "three steps demo test", nil,
						step{"take the first shot", []attRef{shot("shot-1.txt")}},
						step{"take the second shot", []attRef{shot("shot-2.txt")}},
						step{"take the third shot", []attRef{shot("shot-3.txt")}}),
					textFile("shot-1.txt", o.a), textFile("shot-2.txt", o.b), textFile("shot-3.txt", o.b),
				}
				doc := docOf(t, e.build(openRun(t, e, "three-steps#1", files...)), "three steps demo test")
				wantIDs(t, `the step "take the first shot" carries`, stepIDs(doc, "take the first shot"), hashOf(o.a))
				wantIDs(t, `the step "take the second shot" carries`, stepIDs(doc, "take the second shot"), hashOf(o.b))
				wantIDs(t, `the step "take the third shot" carries`, stepIDs(doc, "take the third shot"), hashOf(o.b))
				wantIDs(t, "the body's attachments (two rows: one per content)", bodyIDs(doc), hashOf(o.a), hashOf(o.b))
			})
		})
	}
}

// TestSameNamedAttachmentTwoLaterBatchesEachStepItsOwnFile (design R6's
// reader half; the storage delta's "Two refs of one name, two arrivals"):
// two steps each name a file under one name and the files arrive one
// after the other, in two later batches. After the first, the first step
// carries its file and the second no link; after the second, each step
// its own file.
func TestSameNamedAttachmentTwoLaterBatchesEachStepItsOwnFile(t *testing.T) {
	onBothEngines(t, func(t *testing.T, e *rEnv) {
		a, b := "the first file's note\n", "the second file's note\n"
		run := openRun(t, e, "two-arrivals#1",
			resultDoc("late-result.json", "u-late", "two arrivals demo test", nil,
				step{"write the first note", []attRef{note("late-a.txt")}},
				step{"write the second note", []attRef{note("late-b.txt")}}))
		uploadInto(t, e, run, textFile("late-a.txt", a))
		doc := docOf(t, e.build(run), "two arrivals demo test")
		wantIDs(t, "after the first arrival, the first step carries", stepIDs(doc, "write the first note"), hashOf(a))
		wantIDs(t, "after the first arrival, the second step carries", stepIDs(doc, "write the second note"))

		uploadInto(t, e, run, textFile("late-b.txt", b))
		doc = docOf(t, e.build(run), "two arrivals demo test")
		wantIDs(t, "after the second arrival, the first step carries", stepIDs(doc, "write the first note"), hashOf(a))
		wantIDs(t, "after the second arrival, the second step carries", stepIDs(doc, "write the second note"), hashOf(b))
		wantIDs(t, "the body's attachments", bodyIDs(doc), hashOf(a), hashOf(b))
	})
}

// TestSameNamedAttachmentNotLandedCarriesNoLink (M7): two steps each
// name a file under one name and only the first step's file has landed
// (sent in the result's own batch). The first step's chip opens its file;
// the second step's one candidate keeps another source, so it carries no
// link, as a ref with no row at all does. M7 (a single candidate always
// answers) is red: the second step opens the first's file.
func TestSameNamedAttachmentNotLandedCarriesNoLink(t *testing.T) {
	onBothEngines(t, func(t *testing.T, e *rEnv) {
		a := "the first file's note, the only one sent\n"
		doc := docOf(t, e.build(openRun(t, e, "not-landed#1",
			resultDoc("not-landed-result.json", "u-not-landed", "not landed demo test", nil,
				step{"write the first note", []attRef{note("sent-a.txt")}},
				step{"write the second note", []attRef{note("never-sent-b.txt")}}),
			textFile("sent-a.txt", a))), "not landed demo test")
		wantIDs(t, "the first step carries", stepIDs(doc, "write the first note"), hashOf(a))
		wantIDs(t, "the second step carries", stepIDs(doc, "write the second note"))
		wantIDs(t, "the body's attachments", bodyIDs(doc), hashOf(a))
	})
}

// TestAFixtureOfARunFromBeforeKeepsItsAttachmentsOutOfTheBody (M8): a run
// from before (no source row stands) whose fixture holds two files of one
// name, and whose result has a note of its own under another name. The
// body lists the result's note alone: neither of the fixture's files is
// in the body's list (the base's rule, by name, for rows that keep no
// source), and the fixture's node carries the first row of its name under
// each of its two refs (the residual, per ref: design R5). M8
// (attachmentLinks' no-source rule dropped) is red: the resolver carries
// one of the two rows alone, and the other reaches the body's list.
func TestAFixtureOfARunFromBeforeKeepsItsAttachmentsOutOfTheBody(t *testing.T) {
	onBothEngines(t, func(t *testing.T, e *rEnv) {
		summary := "the result's summary\n"
		logA, logB := "the fixture's first log\n", "the fixture's second log\n"
		run := openRun(t, e, "before-fixture#1",
			resultDoc("before-result.json", "u-before", "run from before demo test",
				[]attRef{{Name: "summary.md", Source: "summary.md", Type: "text/markdown"}}),
			containerDoc([]string{"u-before"},
				stage{"write two logs", []attRef{{Name: "log.txt", Source: "fixture-a.log", Type: "text/plain"}, {Name: "log.txt", Source: "fixture-b.log", Type: "text/plain"}}}),
			textFile("summary.md", summary), textFile("fixture-a.log", logA), textFile("fixture-b.log", logB))
		forgetSources(t, e, run)
		doc := docOf(t, e.build(run), "run from before demo test")
		first := min(hashOf(logA), hashOf(logB)) // the first row of the name by hash
		wantIDs(t, "the fixture carries (each ref the first row: the residual)", fixtureIDs(t, doc), first, first)
		wantIDs(t, "the body's attachments", bodyIDs(doc), hashOf(summary))
	})
}

// TestSameNamedAttachmentSameBytesThreeOrdersEachStepOpensTheBytes (design
// R7's reader half; the storage delta's "The same bytes in a later
// batch"): two steps name two files of one name with the same bytes, in
// three arrival orders. One attachments row stands with two sources, and
// each step's link opens the bytes.
func TestSameNamedAttachmentSameBytesThreeOrdersEachStepOpensTheBytes(t *testing.T) {
	twinShot := "the same screenshot bytes\n"
	result := func() ingest.FileInput {
		return resultDoc("twins-result.json", "u-twins", "twins demo test", nil,
			step{"take the first shot", []attRef{shot("twin-1.txt")}},
			step{"take the second shot", []attRef{shot("twin-2.txt")}})
	}
	twin1, twin2 := textFile("twin-1.txt", twinShot), textFile("twin-2.txt", twinShot)
	orders := []struct {
		name string
		run  func(t *testing.T, e *rEnv) string
	}{
		{"both files in one later batch", func(t *testing.T, e *rEnv) string {
			run := openRun(t, e, "same-bytes#1", result())
			uploadInto(t, e, run, twin1, twin2)
			return run
		}},
		{"one file in each of two later batches", func(t *testing.T, e *rEnv) string {
			run := openRun(t, e, "same-bytes#2", result())
			uploadInto(t, e, run, twin1)
			uploadInto(t, e, run, twin2)
			return run
		}},
		{"both files in one batch before the result", func(t *testing.T, e *rEnv) string {
			run := openRun(t, e, "same-bytes#3", twin1, twin2)
			uploadInto(t, e, run, result())
			return run
		}},
	}
	for _, o := range orders {
		t.Run(o.name, func(t *testing.T) {
			onBothEngines(t, func(t *testing.T, e *rEnv) {
				doc := docOf(t, e.build(o.run(t, e)), "twins demo test")
				wantIDs(t, "the first step carries", stepIDs(doc, "take the first shot"), hashOf(twinShot))
				wantIDs(t, "the second step carries", stepIDs(doc, "take the second shot"), hashOf(twinShot))
				wantIDs(t, "the body's attachments (one row)", bodyIDs(doc), hashOf(twinShot))
			})
		})
	}
}

// sessionContainer is a container version whose before declares the ref
// session.log <- session-1.txt on the test u-session. Each version's
// before carries another name, so the next version is a REPLACEMENT that
// declares the ref again on the landed result.
func sessionContainer(version int) ingest.FileInput {
	return containerDoc([]string{"u-session"}, stage{fmt.Sprintf("login session (run %d)", version), []attRef{
		{Name: "session.log", Source: "session-1.txt", Type: "text/plain"}}})
}

// TestReplacedAttachmentFollowsThroughTheCachedSnapshot (design R4's
// stamp; M9): a fixture's file is replaced under its ref, its bytes A,
// B, then A, and each read goes through the MEMOIZED snapshot
// (SnapshotFor). A and B each arrive in the batch of their container
// WITH THE RESULT (re-sent: a noop), so the registry keeps no row for the
// file (the same-batch skip: a replacement container's file alone is a
// late arrival with a registry row, and the container landing alone would
// then link that copy, design R4's named limit). The changed container of
// the last A lands with the result re-sent and NO file: it declares the
// ref again and links nothing. Then the snapshot is read (cached), then A
// arrives ALONE: its link is a no-op on attachments (the row of A stands,
// count and newest stored_at unchanged) and the container stamp is still,
// so only attachment_sources moves. The fixture opens A. M9 (the stamp
// without attachment_sources) is red: the cached snapshot is served and
// the fixture opens B.
func TestReplacedAttachmentFollowsThroughTheCachedSnapshot(t *testing.T) {
	onBothEngines(t, func(t *testing.T, e *rEnv) {
		a, b := "session opened (the first landing)\n", "session opened again (other bytes)\n"
		syn := reports.NewSynthesizer(e.db, e.st)
		docThrough := func(run string) map[string]any {
			t.Helper()
			snap, err := syn.SnapshotFor(e.ctx, "", run)
			if err != nil {
				t.Fatalf("SnapshotFor: %v", err)
			}
			return docOf(t, snap, "session demo test")
		}
		result := resultDoc("session-result.json", "u-session", "session demo test", nil)

		// A with its container and the result: the fixture opens A, read through the cache.
		run := openRun(t, e, "replaced#1", result, sessionContainer(1), textFile("session-1.txt", a))
		wantIDs(t, "after A, the fixture carries", fixtureIDs(t, docThrough(run)), hashOf(a))

		// B with its changed container, the result re-sent: the fixture opens B, read through the cache.
		uploadInto(t, e, run, result, sessionContainer(2), textFile("session-1.txt", b))
		wantIDs(t, "after B, the fixture carries", fixtureIDs(t, docThrough(run)), hashOf(b))

		// The changed container of the last A lands with the result re-sent and
		// no file: the ref is declared again, nothing links; the snapshot is
		// read (cached): still B.
		uploadInto(t, e, run, result, sessionContainer(3))
		wantIDs(t, "after the container without its file, the fixture carries", fixtureIDs(t, docThrough(run)), hashOf(b))

		// A ALONE: no attachments row moves, the ref's source does.
		uploadInto(t, e, run, textFile("session-1.txt", a))
		wantIDs(t, "after the last A, through the cached snapshot, the fixture carries", fixtureIDs(t, docThrough(run)), hashOf(a))
	})
}
