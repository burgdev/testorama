package tui

// pipe_test.go — one in-process end-to-end drive of the real Program
// (input piped, output discarded): the exact Update path a terminal
// exercises, including the enter key open (this guards the wiring the
// pty smoke test flagged).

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

func TestProgramOpensDetailOnEnter(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/projects/acme/testruns", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"id":"l1","title":"nightly","lifecycle":"finished","verdict":"failed","counters":{"total":1,"newFails":1}}],"page":{"total":1}}`))
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l1", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":{"id":"l1","title":"nightly","lifecycle":"finished","verdict":"failed","counters":{"total":1,"newFails":1},"properties":{}}}`))
	})
	mux.HandleFunc("/api/v1/projects/acme/testruns/l1/results", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"id":"r1","fullName":"acme.Login","status":"failed","duration":10,"message":"boom"}],"page":{"total":1}}`))
	})
	srv := httptest.NewServer(mux)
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
	pw.Write([]byte("\r"))
	time.Sleep(500 * time.Millisecond)
	pw.Write([]byte("\x03"))
	done.Wait()
	pw.Close()

	if final == nil {
		t.Fatal("program did not return the model")
	}
	if final.view != viewDetail || final.detail == nil {
		t.Fatalf("enter: view=%d detail=%v (want the detail pane)", final.view, final.detail)
	}
	if len(final.detail.failures) != 1 || !strings.Contains(final.detail.failures[0].Message, "boom") {
		t.Fatalf("detail failures: %+v", final.detail.failures)
	}
	if !strings.Contains(final.detailPane(), "nightly") {
		t.Fatal("detail pane missing the run title")
	}
}
