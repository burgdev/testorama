// conformance_attachments_test.go — the attachment conservation
// invariant at the ingest→synthesis seam (add-integration-hardening
// Tier 1.4): the conformance corpus's ONLY attachment is result-level,
// so the entire step-scoped path (allure-pytest attaches inside
// `with allure.step(...)` blocks) was exercised VACUOUSLY — nothing
// pinned that a step-nested ref survives ingest, lands as a row, and
// surfaces in the synthesized doc. This fixture covers every documented
// attachment field class and asserts the conservation invariant in both
// directions:
//
//   - forward: every ingested ref (top-level, classic step-nested at
//     every depth, staged before/test/after — stage-level AND nested
//     step-level, plus a same-bytes alias under a different name)
//     appears in the synthesized result doc, and each step-scoped one
//     folds inline into its own step's children;
//   - backward: every attachment link the doc surfaces resolves to the
//     EXACT ingested bytes (content-addressed blobs: sha256 == link id,
//     byte-equal Get), never a placeholder (missed=false everywhere).
package reports_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// attConsFixture builds the two-result batch: the classic carrier (a
// steps ARRAY with nesting) and the staged carrier (the folded
// beforeStages/testStage/afterStages object). Returns the files plus
// the source→content map the assertions hash against.
func attConsFixture(t *testing.T) (files []ingest.FileInput, contents map[string][]byte) {
	t.Helper()
	contents = map[string][]byte{
		"att-a.txt": []byte("top level log line\n"),
		"att-b.txt": []byte("step scoped log line\n"),
		"att-c.txt": []byte("deeply nested step log line\n"),
		"att-d.txt": []byte("before stage log line\n"),
		"att-e.txt": []byte("install step log line\n"),
		"att-f.txt": []byte("test body log line\n"),
		"att-g.txt": []byte("click step log line\n"),
		"att-h.txt": []byte("after stage log line\n"),
	}
	ref := func(name, source string) string {
		return fmt.Sprintf(`{"name": %q, "source": %q, "type": "text/plain"}`, name, source)
	}
	classic := `{
  "uuid": "att-cons-classic-0001",
  "historyId": "att-cons-classic",
  "testCaseId": "att-cons-classic",
  "name": "classic nested attachments",
  "fullName": "AttCons.classic nested attachments",
  "status": "passed",
  "stage": "finished",
  "start": 1793755213000, "stop": 1793755214000,
  "attachments": [` + ref("top-level log", "att-a.txt") + `, ` + ref("alias same-bytes", "att-a.txt") + `],
  "steps": [
    {"name": "outer step", "status": "passed", "start": 1793755213100, "stop": 1793755213200,
     "attachments": [` + ref("step log", "att-b.txt") + `],
     "steps": [
       {"name": "inner step", "status": "passed", "start": 1793755213150, "stop": 1793755213160,
        "attachments": [` + ref("deep log", "att-c.txt") + `]}
     ]}
  ],
  "labels": [{"name": "suite", "value": "Att cons"}]
}`
	staged := `{
  "uuid": "att-cons-staged-0001",
  "historyId": "att-cons-staged",
  "testCaseId": "att-cons-staged",
  "name": "staged nested attachments",
  "fullName": "AttCons.staged nested attachments",
  "status": "passed",
  "stage": "finished",
  "start": 1793755215000, "stop": 1793755216000,
  "steps": {
    "beforeStages": [
      {"name": "prepare env", "status": "passed",
       "attachments": [` + ref("setup log", "att-d.txt") + `],
       "steps": [{"name": "install dep", "status": "passed",
                  "attachments": [` + ref("install log", "att-e.txt") + `]}]}
    ],
    "testStage": [
      {"name": "the test", "status": "passed",
       "attachments": [` + ref("body log", "att-f.txt") + `],
       "steps": [{"name": "click", "status": "passed",
                  "attachments": [` + ref("click log", "att-g.txt") + `]}]}
    ],
    "afterStages": [
      {"name": "teardown", "status": "passed",
       "attachments": [` + ref("teardown log", "att-h.txt") + `]}
    ]
  },
  "labels": [{"name": "suite", "value": "Att cons"}]
}`
	files = append(files, ingest.FileInput{Name: "att-cons-classic-result.json", Content: []byte(classic)})
	files = append(files, ingest.FileInput{Name: "att-cons-staged-result.json", Content: []byte(staged)})
	for name, content := range contents {
		files = append(files, ingest.FileInput{Name: name, Content: content})
	}
	return files, contents
}

// attLink is one surfaced attachment link in the doc (top-level array
// or folded step child — same {type:"attachment", link:{…}} shape).
type attLink struct {
	name    string
	id      string
	missed  bool
	size    int64
	context string // where it surfaced: "attachments" | "steps:<path>"
}

// collectDocLinks walks a result doc and returns every attachment link
// it surfaces: the top-level attachments array plus every folded step
// child under steps/setup/teardown (recursively).
func collectDocLinks(doc map[string]any) []attLink {
	var out []attLink
	linkOf := func(m map[string]any, context string) (attLink, bool) {
		if t, _ := m["type"].(string); t != "attachment" {
			return attLink{}, false
		}
		l, ok := m["link"].(map[string]any)
		if !ok {
			return attLink{}, false
		}
		name, _ := l["originalFileName"].(string)
		id, _ := l["id"].(string)
		size, _ := l["contentLength"].(float64)
		missed, _ := l["missed"].(bool)
		return attLink{name: name, id: id, missed: missed, size: int64(size), context: context}, true
	}
	if arr, ok := doc["attachments"].([]any); ok {
		for _, raw := range arr {
			if m, ok := raw.(map[string]any); ok {
				if l, ok := linkOf(m, "attachments"); ok {
					out = append(out, l)
				}
			}
		}
	}
	var walk func(nodes []any, path string)
	walk = func(nodes []any, path string) {
		for _, raw := range nodes {
			m, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if l, ok := linkOf(m, "steps:"+path); ok {
				out = append(out, l)
			}
			name, _ := m["name"].(string)
			sub, _ := m["steps"].([]any)
			p := path
			if p != "" {
				p += "/"
			}
			walk(sub, p+name)
		}
	}
	for _, key := range []string{"steps", "setup", "teardown"} {
		if arr, ok := doc[key].([]any); ok {
			walk(arr, key)
		}
	}
	return out
}

// TestAttachmentConservationEveryFieldClass is the Tier 1.4 invariant:
// nothing ingested is lost (every ref class surfaces), and nothing
// surfaced is fabricated (every link id is byte-exact ingested content).
func TestAttachmentConservationEveryFieldClass(t *testing.T) {
	e := newReportEnv(t)
	files, contents := attConsFixture(t)
	res, aerr := e.svc.IngestBatch(e.ctx, ingest.BatchRequest{
		Project: "attcons", ExternalRef: "att-cons-run", Files: files})
	if aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	snap := e.build(res.TestRunID)

	byName := map[string]string{} // result name -> row id
	for i := range snap.Latest {
		byName[snap.Latest[i].Name] = snap.Latest[i].ID
	}
	// Per-result expectation: source file -> the link names it must
	// surface under (the alias class shares one source under two names).
	want := map[string]map[string][]string{
		"classic nested attachments": {
			"att-a.txt": {"top-level log", "alias same-bytes"},
			"att-b.txt": {"step log"},
			"att-c.txt": {"deep log"},
		},
		"staged nested attachments": {
			"att-d.txt": {"setup log"},
			"att-e.txt": {"install log"},
			"att-f.txt": {"body log"},
			"att-g.txt": {"click log"},
			"att-h.txt": {"teardown log"},
		},
	}
	// Step-scoped names must surface INLINE (folded into their own
	// step's children), not only in the flat attachments array.
	wantInline := map[string][]string{
		"classic nested attachments": {"step log", "deep log"},
		"staged nested attachments":  {"setup log", "install log", "body log", "click log", "teardown log"},
	}

	for resultName, perSource := range want {
		rowID, ok := byName[resultName]
		if !ok {
			t.Fatalf("result %q missing from the snapshot (have %v)", resultName, keysOf(byName))
		}
		data, derr := snap.Data("data/test-results/" + rowID + ".json")
		if derr != nil {
			t.Fatalf("result doc for %q: %v", resultName, derr)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("parse doc for %q: %v", resultName, err)
		}
		links := collectDocLinks(doc)

		// Forward: every ingested source surfaces under ALL its names.
		for source, names := range perSource {
			sum := sha256.Sum256(contents[source])
			hash := hex.EncodeToString(sum[:])
			for _, name := range names {
				found := false
				for _, l := range links {
					if l.id == hash && l.name == name {
						found = true
						if l.missed {
							t.Errorf("%q link %q marked missed — blob was ingested in the same batch", resultName, name)
						}
						if l.size != int64(len(contents[source])) {
							t.Errorf("%q link %q contentLength = %d, want %d", resultName, name, l.size, len(contents[source]))
						}
						break
					}
				}
				if !found {
					t.Errorf("CONSERVATION BROKEN: %q ingested ref %q (source %s, hash %s) surfaces nowhere in the doc (links: %v)",
						resultName, name, source, hash, describeLinks(links))
				}
			}
		}

		// Backward: every surfaced link id is byte-exact ingested content.
		byHash := map[string][]byte{}
		for _, content := range contents {
			sum := sha256.Sum256(content)
			byHash[hex.EncodeToString(sum[:])] = content
		}
		for _, l := range links {
			want, ok := byHash[l.id]
			if !ok {
				t.Errorf("%q surfaces link %q with id %s — NOT an ingested blob (fabricated or drifted hash)", resultName, l.name, l.id)
				continue
			}
			rc, gerr := e.st.Get(e.ctx, "blobs/"+l.id)
			if gerr != nil {
				t.Errorf("%q link %q: blob %s unreadable: %v", resultName, l.name, l.id, gerr)
				continue
			}
			got, _ := io.ReadAll(rc)
			_ = rc.Close()
			if string(got) != string(want) {
				t.Errorf("%q link %q blob bytes differ from the ingested %q content", resultName, l.name, l.name)
			}
		}

		// Inline folding: the step-scoped classes render inside their
		// step's children (the context records the tree path).
		for _, name := range wantInline[resultName] {
			inline := false
			for _, l := range links {
				if l.name == name && strings.HasPrefix(l.context, "steps:") {
					inline = true
					break
				}
			}
			if !inline {
				t.Errorf("%q: step-scoped attachment %q never folds inline (contexts: %v) — the viewer's step tree loses it",
					resultName, name, contextsOf(links))
			}
		}
	}

	// Dedup conservation: the alias (same source, second name) shares
	// ONE blob — exactly one blobs/ key per distinct content.
	if n := len(contents); n != 8 {
		t.Fatalf("fixture drift: %d sources, want 8", n)
	}
	sum := sha256.Sum256(contents["att-a.txt"])
	hash := hex.EncodeToString(sum[:])
	for _, other := range []string{"att-b.txt", "att-c.txt", "att-d.txt", "att-e.txt", "att-f.txt", "att-g.txt", "att-h.txt"} {
		o := sha256.Sum256(contents[other])
		if hex.EncodeToString(o[:]) == hash {
			t.Fatalf("fixture drift: %s collides with att-a.txt — dedup assertion is vacuous", other)
		}
	}
}

func keysOf(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func describeLinks(links []attLink) string {
	parts := make([]string, 0, len(links))
	for _, l := range links {
		parts = append(parts, fmt.Sprintf("%s@%s", l.name, l.context))
	}
	return strings.Join(parts, ", ")
}

func contextsOf(links []attLink) []string {
	out := make([]string, 0, len(links))
	for _, l := range links {
		out = append(out, l.name+"->"+l.context)
	}
	return out
}
