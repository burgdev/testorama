package triage

// jshash_boundary_test.go — THE HOST-HASH BOUNDARY at the host's side
// (openspec add-js-detector-runtime, task 12's substrate regression;
// the spec's purity law: "every answer walks ValidProducerKey →
// HostHashKey — readable Keys in, host-side hashes stored — the sandbox
// never sees a hash input").
//
// (1) THE SOURCE SCAN: the package's production code builds a sandbox
//     job in exactly two places (the consumer's/seed's run and the
//     preview), each with a PLAIN identifier as its Inputs — never a
//     call, never a hash — and calls HostHashKey from exactly one file,
//     the facts store, downstream of the run. A third job site, an
//     Inputs expression that computes something, or a second hash site
//     is a decision this pin makes visible.
// (2) THE RUNTIME CAPTURE: the jobs the consumer actually sends carry
//     the adapter's rendering of each failure (it parses back as
//     jsResultInput) with no sha256-shaped run in any input; the stored
//     fact's hash equals HostHashKey over the READABLE key the sandbox
//     answered, and that hash appears in no input the sandbox saw.

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/script"
)

var hex64Run = regexp.MustCompile(`[0-9a-f]{64}`)

func TestTheSandboxNeverSeesAHashInSource(t *testing.T) {
	fset := token.NewFileSet()
	// The production sources, walked by hand: parser.ParseDir is
	// deprecated (Go 1.25: it ignores build tags when grouping files), and
	// this tree's source scans read the directory themselves
	// (env_close_law_test.go, customs_kind_test.go). The same files
	// ParseDir read under the old filter: every .go of this directory
	// that is not a test, parsed one by one.
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	var files []*ast.File
	for _, ent := range entries {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, perr := parser.ParseFile(fset, name, nil, 0)
		if perr != nil {
			t.Fatalf("parse %s: %v", name, perr)
		}
		names = append(names, name)
		files = append(files, f)
	}
	type jobSite struct{ file, inputs string }
	var jobs []jobSite
	var hashSites []string
	for i, f := range files {
		base := names[i]
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "HostHashKey" {
					hashSites = append(hashSites, base)
				}
			case *ast.CompositeLit:
				sel, ok := x.Type.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Job" {
					return true
				}
				for _, elt := range x.Elts {
					kv, ok := elt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					if k, _ := kv.Key.(*ast.Ident); k == nil || k.Name != "Inputs" {
						continue
					}
					ident, ok := kv.Value.(*ast.Ident)
					if !ok {
						t.Errorf("%s: script.Job's Inputs is not a plain identifier (%s): a hash could be computed on the way to the sandbox", base, fset.Position(kv.Value.Pos()))
						continue
					}
					jobs = append(jobs, jobSite{file: base, inputs: ident.Name})
				}
			}
			return true
		})
	}
	// the two production job sites: the consumer's/seed's run, and the preview
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].file < jobs[j].file })
	if len(jobs) != 2 {
		t.Fatalf("sandbox job sites in production: %+v (want exactly two: jsrun.go and jsdetector_service.go)", jobs)
	}
	for _, j := range jobs {
		if strings.Contains(strings.ToLower(j.inputs), "hash") || strings.Contains(strings.ToLower(j.inputs), "sha") {
			t.Errorf("%s: the job's Inputs identifier %q names a hash", j.file, j.inputs)
		}
	}
	// HostHashKey is called from exactly ONE production file — the store
	sort.Strings(hashSites)
	if got := strings.Join(hashSites, ","); got != "facts.go" {
		t.Fatalf("HostHashKey's production call sites: %q (want exactly facts.go — the store, after the run)", got)
	}
}

func TestTheSandboxNeverSeesAHashAtRuntime(t *testing.T) {
	e := newParkEnv(t)
	runner := &fakeJSRunner{key: keyOfMessage}
	w := e.twoOrgWorld(t, runner)
	trace := "at Hash.Code (h.ts:1)\nat Hash.Code (h.ts:2)"
	e.seedResultInOrg(t, "p1", "l1", "h1", "hc1", "failed", "boom hash", trace)
	e.seedResultInOrg(t, "p1", "l1", "h2", "hc2", "failed", "decline boom", trace)
	e.seedResultInOrg(t, "q1", "lq1", "g1", "gc1", "failed", "boom hash", trace)
	e.poll(t)

	runner.mu.Lock()
	jobs := append([]script.Job(nil), runner.jobs...)
	runner.mu.Unlock()
	if len(jobs) == 0 {
		t.Fatal("the consumer sent no sandbox job")
	}
	seen := 0
	for n, j := range jobs {
		for i, in := range j.Inputs {
			seen++
			// every input IS the adapter's rendering of a failure: it parses back
			var parsed jsResultInput
			if err := json.Unmarshal([]byte(in), &parsed); err != nil || parsed.Status == "" {
				t.Fatalf("job %d input %d is not a failure's rendering: %q (%v)", n, i, in, err)
			}
			// …and holds no sha256-shaped run
			if hex64Run.MatchString(in) {
				t.Fatalf("job %d input %d carries a hash-shaped run — the sandbox saw a hash: %q", n, i, in)
			}
		}
	}
	if seen < 3 {
		t.Fatalf("the three failures' inputs were not all sent: %d inputs in %d jobs", seen, len(jobs))
	}

	// THE HASH IS THE HOST'S: the stored fact's hash equals HostHashKey over
	// the READABLE key the sandbox answered — derived here from the very
	// input the sandbox was given (keyOfMessage: "key:" + the message)…
	genA := jsFactGen("hashA", 0)
	facts := e.jsFacts(t, "h1")
	if len(facts) != 1 {
		t.Fatalf("h1's fact: %+v", facts)
	}
	var readable string
	for _, j := range jobs {
		for i, in := range j.Inputs {
			k, _ := keyOfMessage(j, i, in)
			var parsed jsResultInput
			_ = json.Unmarshal([]byte(in), &parsed)
			if parsed.Message == "boom hash" {
				if readable != "" && readable != k {
					t.Fatalf("the same message answered two keys across jobs: %q vs %q", readable, k)
				}
				readable = k
			}
		}
	}
	if readable != "key:boom hash" {
		t.Fatalf("the sandbox's readable key for 'boom hash': %q", readable)
	}
	if want := HostHashKey("js:g.shared", w.rowA, genA, readable); facts[0].hash != want {
		t.Fatalf("the stored hash is the host's hash of the readable key: got %s want %s", facts[0].hash, want)
	}
	// …and neither the host's hash nor the key itself appears in ANY input
	// the sandbox saw: the hash was computed after, from the answer
	for n, j := range jobs {
		for i, in := range j.Inputs {
			if strings.Contains(in, facts[0].hash) || strings.Contains(in, readable) {
				t.Fatalf("job %d input %d carries the host's hash or the key: %q", n, i, in)
			}
		}
	}
}
