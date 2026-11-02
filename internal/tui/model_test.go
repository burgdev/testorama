package tui

// model_test.go — the ELM reducer under test: list load, quick filters,
// drill-down navigation, SSE folding (progress patch, finish fold, feed
// lines), the help overlay, theme cycling, and quit semantics — all
// through Update with synthetic messages (no terminal needed).

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"
)

func testRows() []RunRow {
	return []RunRow{
		{ID: "l1", Title: "nightly", Lifecycle: "finished", Verdict: "failed",
			CreatedAt: time.Now().Add(-time.Hour).UnixMilli(),
			Counters:  Counts{Passed: 5, Failed: 2, Broken: 0, Skipped: 1, Total: 8, KnownFails: 1, NewFails: 1}},
		{ID: "l2", ExternalRef: "ci#7", Lifecycle: "finished", Verdict: "unstable",
			CreatedAt: time.Now().Add(-2 * time.Hour).UnixMilli(),
			Counters:  Counts{Passed: 9, Failed: 2, Broken: 1, Total: 12, KnownFails: 3, NewFails: 0}},
		{ID: "l3", Title: "smoke", Lifecycle: "live", Verdict: "",
			CreatedAt: time.Now().Add(-time.Minute).UnixMilli(),
			Counters:  Counts{Passed: 1, Total: 1}},
	}
}

// newTestModel builds a model with a plain renderer (deterministic).
func newTestModel() *Model {
	m := New(Config{Base: "http://127.0.0.1:1", Project: "acme", Theme: "dark"})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return m
}

// update drives one Update and returns the model (test sugar).
func update(m *Model, msg tea.Msg) *Model {
	m2, _ := m.Update(msg)
	return m2.(*Model)
}

func key(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestModelLoadsRunsAndFilters(t *testing.T) {
	m := update(newTestModel(), runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
	if len(m.runs) != 3 {
		t.Fatalf("rows: %d", len(m.runs))
	}
	// quick filters: 2 failed · 3 unstable · 4 live · 1 all
	for k, want := range map[string]int{"2": 1, "3": 1, "4": 1, "1": 3} {
		mm := update(m, key(k))
		if got := len(mm.filteredRuns()); got != want {
			t.Errorf("filter %s: %d rows, want %d", k, got, want)
		}
	}
}

func TestModelDetailNavigation(t *testing.T) {
	m := update(newTestModel(), runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
	// cursor on row 0 → enter opens detail
	m = update(m, key("enter"))
	if m.view != viewDetail || m.detail == nil || m.detail.id != "l1" {
		t.Fatalf("enter: view=%d detail=%+v", m.view, m.detail)
	}
	// detail data lands
	d := RunDetail{}
	d.ID = "l1"
	d.Title = "nightly"
	d.Verdict = "failed"
	d.Properties = map[string]string{"executor.type": "jenkins", "build.name": "nightly"}
	m = update(m, detailMsg{id: "l1", run: d,
		failures: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed", Duration: 100, Message: "boom"}}})
	if len(m.detail.failures) != 1 || m.detail.run.Properties["executor.type"] != "jenkins" {
		t.Fatalf("detailMsg: %+v", m.detail)
	}
	// enter on the failure → message pane; esc pops back to detail; esc again to list
	m = update(m, key("enter"))
	if m.view != viewMessage || m.msg == nil || !strings.Contains(m.msg.vp.View(), "boom") {
		t.Fatalf("message pane: %+v", m.msg)
	}
	m = update(m, key("esc"))
	if m.view != viewDetail {
		t.Fatalf("esc from message: %d", m.view)
	}
	m = update(m, key("esc"))
	if m.view != viewList || m.detail != nil {
		t.Fatalf("esc from detail: %d %+v", m.view, m.detail)
	}
	// a stale detail fetch (run popped back mid-flight) must not resurrect
	m = update(m, detailMsg{id: "l9", run: d})
	if m.detail != nil {
		t.Fatal("stale detailMsg resurrected the detail pane")
	}
}

func TestModelSSEProgressPatchesRow(t *testing.T) {
	m := update(newTestModel(), runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
	m = update(m, sseMsg{kind: sseFrame, event: "testrun.progress",
		payload: ssePayload{TestRun: "l3", Passed: 7, Failed: 1, Total: 8}})
	row := m.runByID("l3")
	if row.Counters.Passed != 7 || row.Counters.Total != 8 || row.Counters.Failed != 1 {
		t.Fatalf("progress not folded: %+v", row.Counters)
	}
	if row.Lifecycle != "live" {
		t.Fatal("progress must not touch lifecycle")
	}
}

func TestModelSSEFinishFoldsAndFeeds(t *testing.T) {
	m := update(newTestModel(), runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
	// Wire shape: finished frames carry reason/verdict/counters ONLY —
	// no title/externalRef ever crosses the wire on this event (the
	// server's FinishEventPayload); the label must resolve from the
	// loaded row (l3 is titled "smoke").
	m = update(m, sseMsg{kind: sseFrame, event: "testrun.finished",
		payload: ssePayload{TestRun: "l3", Reason: "explicit", Verdict: "passed",
			Counters: &Counts{Passed: 12, Total: 12, KnownFails: 0, NewFails: 0}}})
	row := m.runByID("l3")
	if row.Lifecycle != "finished" || row.Verdict != "passed" || row.Counters.Passed != 12 || row.FinishReason != "explicit" {
		t.Fatalf("finish not folded: %+v", row)
	}
	if len(m.feed) == 0 || !strings.Contains(m.feed[0].text, "smoke") {
		t.Fatalf("feed line missing the run label: %+v", m.feed)
	}
	// unknown run (not on the loaded page): honest raw-id fallback
	m = update(m, sseMsg{kind: sseFrame, event: "testrun.finished",
		payload: ssePayload{TestRun: "zz9", Verdict: "failed"}})
	if l := m.feed[0].text; !strings.Contains(l, "zz9") {
		t.Fatalf("fallback must show the raw id: %q", l)
	}
	// feed lines accumulate newest-first and cap
	for i := 0; i < feedCap+10; i++ {
		m.pushFeed(feedLine{text: "x"})
	}
	if len(m.feed) != feedCap {
		t.Fatalf("feed cap: %d", len(m.feed))
	}
}

func TestModelSSEIngestFeeds(t *testing.T) {
	m := update(newTestModel(), runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
	m = update(m, sseMsg{kind: sseFrame, event: "result.ingested",
		payload: ssePayload{TestRun: "l1", Name: "acme.Login", Status: "failed"}})
	if len(m.feed) != 1 || m.feed[0].icon != "✗" {
		t.Fatalf("ingest feed: %+v", m.feed)
	}
}

func TestModelSSEStatusRegainTriggersRefetch(t *testing.T) {
	m := newTestModel()
	// initial connect: status recorded, no refetch command
	if cmd := m.applySSEStatus("live"); cmd != nil {
		t.Fatal("initial live must not refetch")
	}
	if m.sseStat != "live" {
		t.Fatal("status not recorded")
	}
	m.applySSEStatus("reconnecting")
	if cmd := m.applySSEStatus("live"); cmd == nil {
		t.Fatal("regained stream must return the refetch command")
	}
}

func TestModelRefetchOnLifecycleTransition(t *testing.T) {
	m := newTestModel()
	if m.refetchOnTransition(sseMsg{kind: sseFrame, event: "testrun.started"}) == nil {
		t.Fatal("started must refetch")
	}
	if m.refetchOnTransition(sseMsg{kind: sseFrame, event: "testrun.progress"}) != nil {
		t.Fatal("progress must not refetch")
	}
	if m.refetchOnTransition(sseMsg{kind: sseStatus}) != nil {
		t.Fatal("status messages must not refetch")
	}
}

func TestModelHelpThemeQuit(t *testing.T) {
	m := newTestModel()
	// ? opens, any key closes
	m = update(m, key("?"))
	if !m.help {
		t.Fatal("help not shown")
	}
	m = update(m, key("x"))
	if m.help {
		t.Fatal("help not closed by any key")
	}
	// theme cycles
	before := m.theme.Mode()
	m = update(m, key("t"))
	if m.theme.Mode() == before {
		t.Fatal("theme did not cycle")
	}
	// q quits from the list; ctrl+c quits anywhere
	m2, cmd := m.Update(key("q"))
	if cmd == nil || !m2.(*Model).quitting {
		t.Fatal("q must quit")
	}
	m3 := update(newTestModel(), tea.KeyMsg{Type: tea.KeyCtrlC})
	if !m3.quitting {
		t.Fatal("ctrl+c must quit")
	}
}

func TestModelSelectedRun(t *testing.T) {
	m := update(newTestModel(), runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
	if r := m.selectedRun(); r == nil || r.ID != "l1" {
		t.Fatalf("selected: %+v", r)
	}
	// filter to live (1 row) with cursor past the end — stays in range
	m = update(m, key("4"))
	if r := m.selectedRun(); r == nil || r.ID != "l3" {
		t.Fatalf("selected after filter: %+v", r)
	}
}

func TestModelEmptyState(t *testing.T) {
	m := newTestModel()
	v := m.View()
	if !strings.Contains(v, "no testruns yet") {
		t.Fatalf("empty state: %q", v)
	}
}

// TestModelSSELongStreamArmsOneRefetchListener pins the review-1 leak:
// every sseMsg used to batch a fresh listenRefetch() command — each a
// goroutine parked on the reader's refetch channel until the next
// resume:reset (which may never come), so a dashboard left open leaked
// one goroutine per frame. The listener is now armed once (Init) and
// re-armed only by refetchMsg. This test drives Update exactly like the
// Bubble Tea event loop — every returned command run in its own
// goroutine, tea.BatchMsg unwrapped and dispatched the same way — over a
// long stream and asserts the goroutine count stays flat.
func TestModelSSELongStreamArmsOneRefetchListener(t *testing.T) {
	m := newTestModel()
	refetch := make(chan struct{}, 1)
	m.sseRefetch = refetch

	// drive mirrors the runtime: run cmd in a goroutine; when it yields
	// a tea.BatchMsg, dispatch every sub-command the same way.
	var drive func(tea.Cmd)
	drive = func(cmd tea.Cmd) {
		if cmd == nil {
			return
		}
		go func() {
			if batch, ok := cmd().(tea.BatchMsg); ok {
				for _, sub := range batch {
					drive(sub)
				}
			}
		}()
	}

	// settle waits for transient goroutines (HTTP dials) to drain:
	// parked listeners never exit, so the count only ever climbs — two
	// equal samples mean everything runnable has run.
	settle := func() int {
		prev := runtime.NumGoroutine()
		for i := 0; i < 100; i++ {
			time.Sleep(10 * time.Millisecond)
			cur := runtime.NumGoroutine()
			if cur == prev {
				return cur
			}
			prev = cur
		}
		return prev
	}

	// arm the listener once, exactly as Init does (fetch + tick omitted —
	// the tick parks for 30s and would muddy the count).
	drive(m.listenRefetch())
	before := settle()

	for i := 0; i < 250; i++ {
		var msg tea.Msg
		switch i % 5 {
		case 0:
			msg = sseMsg{kind: sseFrame, event: "testrun.progress",
				payload: ssePayload{TestRun: "l3", Passed: int64(i), Total: 100}}
		case 1:
			msg = sseMsg{kind: sseFrame, event: "result.ingested",
				payload: ssePayload{TestRun: "l1", Name: "acme.Login", Status: "failed"}}
		case 2:
			msg = sseMsg{kind: sseFrame, event: "testrun.started",
				payload: ssePayload{TestRun: fmt.Sprintf("n%d", i), Title: "nightly"}}
		case 3:
			msg = sseMsg{kind: sseFrame, event: "testrun.finished",
				payload: ssePayload{TestRun: "l3", Verdict: "passed", Reason: "explicit"}}
		default:
			msg = sseMsg{kind: sseStatus, status: "live"}
		}
		m2, cmd := m.Update(msg)
		m = m2.(*Model)
		drive(cmd)
	}

	after := settle()
	t.Logf("goroutines before=%d after=%d over 250 sse messages", before, after)
	if d := after - before; d > 4 {
		t.Fatalf("goroutine leak: +%d over 250 sse messages (before=%d after=%d) — one refetch listener armed per message?", d, before, after)
	}
	if !m.refetchArmed {
		t.Fatal("stream disarmed the refetch listener")
	}

	// The armed listener stays live: a resume:reset signal wakes it, and
	// the resulting refetchMsg re-arms exactly one successor.
	refetch <- struct{}{}
	m3, cmd := m.Update(refetchMsg{})
	if mm := m3.(*Model); !mm.refetchArmed {
		t.Fatal("refetchMsg must re-arm the listener")
	}
	drive(cmd) // park the successor; end of test leaves ONE parked listener
}
