package tui

// pipe_test.go — one in-process end-to-end drive of the real Program
// (input piped, output discarded): the exact Update path a terminal
// exercises, including the enter-key drill-down (runs → run detail →
// result detail) — this guards the wiring the pty smoke test flagged in
// slice 1.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"
)

func pipeServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/projects/acme/testruns", func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte(`{"data":[{"id":"l1","title":"nightly","lifecycle":"finished","verdict":"failed","counters":{"total":1,"newFails":1}}],"page":{"total":1}}`)); err != nil {
			t.Errorf("fixture response: %v", err)
		}
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l1", func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte(`{"data":{"id":"l1","title":"nightly","lifecycle":"finished","verdict":"failed","counters":{"total":1,"newFails":1},"properties":{}}}`)); err != nil {
			t.Errorf("fixture response: %v", err)
		}
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l1/results", func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte(`{"data":[{"id":"r1","fullName":"acme.Login","status":"failed","duration":10,"message":"boom"}],"page":{"total":1}}`)); err != nil {
			t.Errorf("fixture response: %v", err)
		}
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l1/results/r1/document", func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte(`{"id":"r1","name":"Login","status":"failed","steps":[{"name":"submit","status":"failed","steps":[]}]}`)); err != nil {
			t.Errorf("fixture response: %v", err)
		}
	})
	return httptest.NewServer(mux)
}

func TestProgramOpensDetailOnEnter(t *testing.T) {
	srv := pipeServer(t)
	defer srv.Close()

	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	m := New(Config{Base: srv.URL, Project: "acme", Theme: "dark"})
	m.sse = nil // no SSE bridge in this drive
	p := tea.NewProgram(m, tea.WithInput(pr), tea.WithOutput(io.Discard))

	var done sync.WaitGroup
	done.Add(1)
	var final *Model
	go func() {
		defer done.Done()
		pm, _ := p.Run()
		if fm, ok := pm.(*Model); ok {
			final = fm
		}
	}()
	// wait for the list to land, then open the detail; ctrl+c quits from
	// any view (q in the detail pane pops back to the list instead).
	time.Sleep(500 * time.Millisecond)
	if _, err := pw.Write([]byte("\r")); err != nil {
		t.Errorf("input enter: %v", err)
	}
	time.Sleep(500 * time.Millisecond)
	if _, err := pw.Write([]byte("\x03")); err != nil {
		t.Errorf("input ctrl+c: %v", err)
	}
	done.Wait()
	_ = pw.Close() // the input pipe's write end once the program returned: the close only signals EOF and releases the descriptor (fix-lint-gosec, R-LG-2)

	if final == nil {
		t.Fatal("program did not return the model")
	}
	if final.view != viewRunDetail || final.detail == nil {
		t.Fatalf("enter: view=%d detail=%v (want the run detail pane)", final.view, final.detail)
	}
	if len(final.detail.results) != 1 || !strings.Contains(final.detail.results[0].Message, "boom") {
		t.Fatalf("detail results: %+v", final.detail.results)
	}
	if !strings.Contains(final.detailPane(), "nightly") {
		t.Fatal("detail pane missing the run title")
	}
}

// TestProgramDrillsToResultDetail runs the full chain in one program:
// enter (run) → enter (result) → the steps tree loads from the report
// data file.
func TestProgramDrillsToResultDetail(t *testing.T) {
	srv := pipeServer(t)
	defer srv.Close()

	pr, pw, _ := os.Pipe()
	defer pr.Close()
	m := New(Config{Base: srv.URL, Project: "acme", Theme: "dark"})
	m.sse = nil
	p := tea.NewProgram(m, tea.WithInput(pr), tea.WithOutput(io.Discard))
	var done sync.WaitGroup
	done.Add(1)
	var final *Model
	go func() {
		defer done.Done()
		pm, _ := p.Run()
		if fm, ok := pm.(*Model); ok {
			final = fm
		}
	}()
	time.Sleep(500 * time.Millisecond)
	if _, err := pw.Write([]byte("\r")); err != nil {
		t.Errorf("input enter: %v", err)
	}
	time.Sleep(600 * time.Millisecond)
	if _, err := pw.Write([]byte("\r")); err != nil {
		t.Errorf("input enter: %v", err)
	}
	time.Sleep(600 * time.Millisecond)
	if _, err := pw.Write([]byte("\x03")); err != nil {
		t.Errorf("input ctrl+c: %v", err)
	}
	done.Wait()
	_ = pw.Close() // the input pipe's write end once the program returned: the close only signals EOF and releases the descriptor (fix-lint-gosec, R-LG-2)

	if final == nil {
		t.Fatal("program did not return the model")
	}
	if final.view != viewResultDetail || final.result == nil || !final.result.loaded {
		t.Fatalf("drill-down: view=%d result=%+v", final.view, final.result)
	}
	var groups []string
	for _, n := range final.result.tree.roots {
		groups = append(groups, n.label)
	}
	if !strings.Contains(strings.Join(groups, ","), "TEST BODY") {
		t.Fatalf("result detail missing the stage groups: %v", groups)
	}
}
