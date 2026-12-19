package plugin

// rearm_dump_test.go — THE STATE DUMP ON A TIMED-OUT ATTACH WAIT, and the
// static pins on the re-arm test's anchors (openspec
// fix-test-mechanics-batch-9, item 2; design §2.3 and §2.4).
//
// ONE WAIT HELPER waits for an attach in the re-arm test — waitAttach — and
// its failing path dumps the plugin host's state before it fails with the
// test's own message. The dump reads only what the host already holds, under
// the locks it already has, and the operating system: per plugin its state,
// last error, the spawn epoch against the anchor, the loop generation, the
// stopping mark, the restarts and streaks, and the attached process (pid,
// dead or alive and its cause, the stop cause, the negotiated API, the
// calls in flight, the attach's age); this host's own supervise and
// spawnAndHandshake frames (the labelled count) with the whole process's
// beside them; the children of the test process (/proc, by parent — where
// /proc cannot be read the line says so); the audit rows since the last
// plugin.api_enabled, with their times; and the test's own facts (shape,
// cycle, anchor, budget, elapsed). THE PHASE MARKERS stand where a per-call
// record would — the host keeps no per-call timing and none is added: the
// negotiated API is initialize answered, a described detector set is
// detector.describe answered, running is the spawn path complete; their
// times are the rows' (the test's sink stamps each row).
//
// THREE SIGNATURES the dump tells apart at a timed-out attach wait:
//
//   - THE ANCHOR PAST THE ATTACH (the test's own race, the first case): the
//     process attached, the epoch EQUAL to the anchor, no spawnAndHandshake
//     frame in the plain shape (one in the gated shape, whose loop sits in
//     its handshake), rows through plugin.started after the last
//     api_enabled. The wait could never hold.
//   - A SLOW SPAWN: starting, the epoch unmoved, no attached process, a
//     spawnAndHandshake frame, the rows ending at api_enabled. The budget
//     is the runner's.
//   - A LOST SPAWN: loaded or starting, the epoch unmoved, no process, no
//     child, no frame, the rows ending at api_enabled. The loop never
//     spawned or ended silently: a product defect to route.
//
// THE STATIC PINS (each failure names its file and position):
//
//   - P2-a: in the re-arm test's cycle loop, the assignment that feeds the
//     ready hook's comparison precedes the iteration's EnablePlugin call
//     (through enablePluginLabelled) in statement order. The anchor read
//     after the enable is the defect this change cures: the moved anchor
//     reds this read naming the order.
//   - P2-c: every wait for an attach in the re-arm test file is waitAttach's
//     call (no polling of SpawnEpoch through waitUntil beside it), and
//     waitAttach's failing path names the dump before its failing call.

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strings"
	"testing"
	"time"
)

// rearmAttachBound bounds waitAttach (law L3, at its definition). Quiet box:
// the attach lands 0.6 ms after EnablePlugin returned (p50; p90 0.9 ms);
// under the rig (scripts/stress-run.sh, one hog per core) p50 6.8 ms, p90
// 13 ms (fix-test-mechanics-batch-9, 2026-12-19). The bound proves the
// re-armed loop's FIRST attach — the fork, the exec and attachIfCurrent of
// the double — and is a multiple of about 380 of the rig's p90. It was not
// widened by that change: the budget was never the defect (the anchor read
// after the enable was). The 200 ms budgets elsewhere in this package are
// the hang and wedge rows' per-call budgets, other tests'; no method call
// precedes the attach this wait is for.
const rearmAttachBound = 5 * time.Second

// rearmWait polls at this interval: the dump's and the test's own cadence.
const rearmWaitPoll = 10 * time.Millisecond

// waitAttach waits, bounded, for the plugin's spawn epoch to pass anchor —
// the attach of the arm the test waits for — and on a timeout logs the
// host's state and fails with the test's own message (CI greps it). THE ONE
// wait for an attach in the re-arm test (P2-c).
func waitAttach(t *testing.T, h *Host, sink *auditSink, label, shape string, cycle int, anchor int64) {
	t.Helper()
	began := time.Now()
	deadline := began.Add(rearmAttachBound)
	for time.Now().Before(deadline) {
		if h.SpawnEpoch(detPluginID) > anchor {
			return
		}
		time.Sleep(rearmWaitPoll)
	}
	t.Log(rearmHostState(h, sink, label, shape, cycle, anchor, rearmAttachBound, time.Since(began)))
	t.Fatalf("timed out waiting for the previous enable's attach")
}

// rearmHostState renders the plugin host's state for a wait that timed out:
// the facts of this file's header, one line each, as key=value tokens a
// reader and a cell can both read.
func rearmHostState(h *Host, sink *auditSink, label, shape string, cycle int, anchor int64, budget, elapsed time.Duration) string {
	var b strings.Builder
	fmt.Fprintf(&b, "THE PLUGIN HOST AT A TIMED-OUT ATTACH WAIT: shape=%q cycle=%d label=%q anchor=%d budget=%s elapsed=%s\n",
		shape, cycle, label, anchor, budget, elapsed.Round(time.Millisecond))
	h.mu.Lock()
	plugins := append([]*pluginState(nil), h.plugins...)
	h.mu.Unlock()
	for _, p := range plugins {
		p.mu.Lock()
		st, lastErr := p.state, p.lastErr
		epoch, gen, stopping := p.epoch, p.loopGen, p.stopping
		restarts, consec, consecTO := p.restarts, p.consec, p.consecTO
		pr := p.proc
		var upAgo string
		if p.upSince.IsZero() {
			upAgo = "never"
		} else {
			upAgo = time.Since(p.upSince).Round(time.Millisecond).String()
		}
		p.mu.Unlock()
		fmt.Fprintf(&b, "plugin %s: state=%s lastError=%q epoch=%d epoch-anchor=%d loopGen=%d stopping=%v restarts=%d consec=%d consecTO=%d",
			p.manifest.ID, st, lastErr, epoch, epoch-anchor, gen, stopping, restarts, consec, consecTO)
		if pr == nil {
			b.WriteString(" attached=false\n")
			continue
		}
		pr.mu.Lock()
		deathErr, stopCause, pending := pr.deathErr, pr.stopCause, len(pr.pending)
		negotiated := pr.negotiated.String()
		if pr.negotiated == (semver{}) {
			negotiated = "" // nothing handshaken yet: the initialize call is in flight or never made
		}
		pr.mu.Unlock()
		pid := 0
		if pr.cmd.Process != nil {
			pid = pr.cmd.Process.Pid
		}
		fmt.Fprintf(&b, " attached=true pid=%d dead=%v deathErr=%v stopCause=%v negotiated=%q pending=%d attachedAgo=%s\n",
			pid, deathErr != nil, deathErr, stopCause, negotiated, pending, upAgo)
	}
	own, all := labelledLoopFrames(label), processLoopFrames()
	fmt.Fprintf(&b, "frames of this host (label %s): supervise=%d spawnAndHandshake=%d; frames in the whole process: supervise=%d spawnAndHandshake=%d\n",
		label, own.supervise, own.spawnAndHandshake, all.supervise, all.spawnAndHandshake)
	fmt.Fprintf(&b, "children of the test process: %s\n", childrenOfThisProcess())
	fmt.Fprintf(&b, "audit rows since the last %s: %s\n", AuditAPIEnabled, auditRowsSince(sink, AuditAPIEnabled))
	return b.String()
}

// auditRowsSince renders the sink's rows from the last one of `action`
// onwards, each with its time since that row; the last rows when the action
// never came; a word when there is no sink.
func auditRowsSince(sink *auditSink, action string) string {
	if sink == nil {
		return "(no sink)"
	}
	ev := sink.events()
	last := -1
	for i, e := range ev {
		if e.Action == action {
			last = i
		}
	}
	var rows []AuditEvent
	var t0 time.Time
	switch {
	case last >= 0:
		rows, t0 = ev[last:], ev[last].Time
	case len(ev) > 5:
		rows = ev[len(ev)-5:]
	default:
		rows = ev
	}
	if len(rows) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(rows))
	for _, e := range rows {
		at := ""
		if !t0.IsZero() {
			at = fmt.Sprintf(" +%s", e.Time.Sub(t0).Round(time.Millisecond))
		}
		parts = append(parts, fmt.Sprintf("%s (%s->%s %q)%s", e.Action, e.From, e.To, e.Detail, at))
	}
	return strings.Join(parts, "; ")
}

// childrenOfThisProcess lists the direct children of the test process from
// /proc by parent pid (pid, state, command line); where /proc cannot be
// read — not Linux — the line says so instead of passing for a proof.
func childrenOfThisProcess() string {
	me := os.Getpid()
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return "not read (/proc: " + err.Error() + ")"
	}
	var out []string
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		stat, err := os.ReadFile(filepath.Join("/proc", ent.Name(), "stat"))
		if err != nil {
			continue
		}
		// … ) S ppid …: the command name may hold spaces and parentheses,
		// so the fields are read after the LAST closing parenthesis.
		i := strings.LastIndex(string(stat), ") ")
		if i < 0 {
			continue
		}
		fields := strings.Fields(string(stat[i+2:]))
		if len(fields) < 2 || fields[1] != fmt.Sprint(me) {
			continue
		}
		cmd, _ := os.ReadFile(filepath.Join("/proc", ent.Name(), "cmdline"))
		out = append(out, fmt.Sprintf("pid=%s state=%s cmd=%q", ent.Name(), fields[0], strings.ReplaceAll(string(cmd), "\x00", " ")))
	}
	if len(out) == 0 {
		return "(none)"
	}
	return strings.Join(out, "; ")
}

// TestRearmDumpNamesEachPhase is P2-b: the dump names each phase's facts.
// The host is held in the three phases a timed-out attach wait can meet —
// held before its attach (testHoldBeforeAttach), attached and held in its
// handshake (the double's start gate), running — and the dump is read
// against each. A fact dropped from the dump reds at that fact.
func TestRearmDumpNamesEachPhase(t *testing.T) {
	label := t.Name()
	opts := func(o *Options) {
		o.Backoff = 20 * time.Millisecond
		o.HandshakeTimeout = 5 * time.Second
	}

	// PHASE 1 — held BEFORE the attach: starting, the epoch unmoved, a child
	// spawned and not attached, the loop inside spawnAndHandshake.
	hold := installHold(t, &testHoldBeforeAttach)
	h := detectorHost(t, "ok", nil, opts, nil, nil)
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	started := make(chan error, 1)
	pprof.Do(context.Background(), pprof.Labels(rearmLabelKey, label), func(ctx context.Context) {
		go func() { started <- h.Start(ctx) }() // the loop begun inside Start inherits the label
	})
	hold.waitHeld(t)
	d := rearmHostState(h, nil, label, "held before the attach", 1, 0, 0, 0)
	for _, fact := range []string{
		`shape="held before the attach" cycle=1`,
		"state=starting",
		"epoch=0 epoch-anchor=0",
		"attached=false",
		"frames of this host (label " + label + "): supervise=1 spawnAndHandshake=1;",
	} {
		if !strings.Contains(d, fact) {
			t.Errorf("the dump held before the attach lacks %q:\n%s", fact, d)
		}
	}
	hold.letGo()
	if err := <-started; err != nil {
		t.Fatalf("Start after the release: %v", err)
	}
	waitRunning(t, h)

	// PHASE 2 — attached, held IN ITS HANDSHAKE: starting, the epoch moved
	// past the anchor, the process attached and alive with its initialize
	// call in flight, the loop still inside spawnAndHandshake (the handshake
	// is called in its body).
	label2 := t.Name() + "/gated"
	sink := &auditSink{}
	gate := filepath.Join(t.TempDir(), "gate")
	if err := os.WriteFile(gate, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	h2 := startDetectorHostLabelled(label2, t, "ok", map[string]string{"TESTPLUGIN_START_GATE_FILE": gate}, opts, sink, false)
	waitRunning(t, h2)
	if err := os.Remove(gate); err != nil { // closed: the next spawn waits inside initialize
		t.Fatal(err)
	}
	e0 := h2.SpawnEpoch(detPluginID)
	if err := h2.DisablePlugin(detPluginID, "P2-b"); err != nil {
		t.Fatalf("DisablePlugin: %v", err)
	}
	if err := enablePluginLabelled(label2, h2, detPluginID); err != nil {
		t.Fatalf("EnablePlugin: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && h2.SpawnEpoch(detPluginID) <= e0 {
		time.Sleep(rearmWaitPoll)
	}
	d = rearmHostState(h2, sink, label2, "attached, held in its handshake", 1, e0, 0, 0)
	for _, fact := range []string{
		"state=starting",
		"epoch-anchor=1 ",
		"attached=true",
		"dead=false",
		"pending=1", // the initialize call is in flight, held by the gate
		`negotiated=""`,
		"frames of this host (label " + label2 + "): supervise=1 spawnAndHandshake=1;",
	} {
		if !strings.Contains(d, fact) {
			t.Errorf("the dump held in the handshake lacks %q:\n%s", fact, d)
		}
	}
	// PHASE 3 — running: the process attached, nothing in flight, the loop
	// out of spawnAndHandshake, the rows through plugin.started.
	if err := os.WriteFile(gate, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	waitRunning(t, h2)
	d = rearmHostState(h2, sink, label2, "running", 1, e0, 0, 0)
	for _, fact := range []string{
		"state=running",
		"attached=true",
		`negotiated="` + prNegotiated(t, h2) + `"`,
		"pending=0",
		"frames of this host (label " + label2 + "): supervise=1 spawnAndHandshake=0;",
		"plugin.api_enabled (disabled->loaded",
		"plugin.started",
	} {
		if !strings.Contains(d, fact) {
			t.Errorf("the dump of the running host lacks %q:\n%s", fact, d)
		}
	}
	// the process list names the double, or says it could not be read
	childrenNamed := strings.Contains(d, "children of the test process: pid=") && strings.Contains(d, "testplugin")
	childrenNotRead := strings.Contains(d, "children of the test process: not read")
	if !childrenNamed && !childrenNotRead {
		t.Errorf("the dump's process list neither names the double's process nor says it was not read:\n%s", d)
	}
}

// prNegotiated is the live process's negotiated API, read under its lock.
func prNegotiated(t *testing.T, h *Host) string {
	t.Helper()
	pr := h.find(detPluginID).getProc()
	if pr == nil {
		t.Fatal("no process attached")
	}
	pr.mu.Lock()
	defer pr.mu.Unlock()
	return pr.negotiated.String()
}

// TestRearmAnchorIsReadBeforeTheEnable is P2-a: in the re-arm test's cycle
// loop, the assignment that feeds the ready hook's comparison precedes the
// iteration's EnablePlugin call in statement order.
func TestRearmAnchorIsReadBeforeTheEnable(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "detector_rearm_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var test *ast.FuncDecl
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "TestDetectorRearmDisableEnableAtOnceIsNotACrash" {
			test = fn
		}
	}
	if test == nil {
		t.Fatal("detector_rearm_test.go: no test function TestDetectorRearmDisableEnableAtOnceIsNotACrash: the test moved or was renamed, and its anchor is unowned")
	}
	pos := func(n ast.Node) string { return fset.Position(n.Pos()).String() }
	isEnable := func(c *ast.CallExpr) bool {
		switch fun := c.Fun.(type) {
		case *ast.SelectorExpr:
			return fun.Sel.Name == "EnablePlugin"
		case *ast.Ident:
			return fun.Name == "enablePluginLabelled"
		}
		return false
	}
	var loops []*ast.ForStmt
	ast.Inspect(test.Body, func(n ast.Node) bool {
		if loop, ok := n.(*ast.ForStmt); ok {
			loops = append(loops, loop)
		}
		return true
	})
	found := 0
	for _, loop := range loops {
		// The ready hook's call, the enable's call and the assignments to the
		// anchor, anywhere under the loop (the hook's call sits in an if); the
		// assignment is read among the loop body's own statements.
		var readyCall, enableCall *ast.CallExpr
		var enableStmt ast.Node
		var anchorName string
		ast.Inspect(loop.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "ready" && readyCall == nil {
				readyCall = c
				for _, a := range c.Args {
					if id, ok := a.(*ast.Ident); ok {
						anchorName = id.Name
					}
				}
			}
			if isEnable(c) {
				if enableCall != nil {
					t.Errorf("%s: the cycle loop enables the plugin twice (%s and %s): the anchor's law reads ONE enable per cycle", pos(loop), pos(enableCall), pos(c))
				}
				enableCall, enableStmt = c, c
			}
			return true
		})
		if readyCall == nil || enableCall == nil {
			continue // not the cycle loop
		}
		found++
		if anchorName == "" {
			t.Errorf("%s: the ready hook is called without the anchor as an argument: the wait compares against a value the loop does not name. %s", pos(readyCall), anchorNote)
			continue
		}
		var anchorStmt *ast.AssignStmt
		for _, st := range loop.Body.List {
			as, ok := st.(*ast.AssignStmt)
			if !ok || len(as.Lhs) != 1 {
				continue
			}
			if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Name == anchorName {
				if anchorStmt != nil {
					t.Errorf("%s: the anchor %s is assigned twice in the cycle loop's own statements (%s and %s): the law reads ONE assignment. %s", pos(loop), anchorName, pos(anchorStmt), pos(as), anchorNote)
				}
				anchorStmt = as
			}
		}
		switch {
		case anchorStmt == nil:
			t.Errorf("%s: the cycle loop's own statements never assign the anchor %s: the next cycle would compare against a stale epoch. %s", pos(loop), anchorName, anchorNote)
		case anchorStmt.Pos() > enableCall.Pos():
			t.Errorf("%s: the anchor %s is read AFTER the enable (%s follows %s): the enable's own goroutine can attach before this read, the anchor then already holds the attach the next wait awaits, and the wait is unsatisfiable at any budget — CI's `timed out waiting for the previous enable's attach`. Read the anchor before the enable: between the disable and the enable the epoch is stable. %s",
				pos(anchorStmt), anchorName, pos(anchorStmt), pos(enableStmt), anchorNote)
		case anchorStmt.Pos() < readyCall.Pos():
			t.Errorf("%s: the anchor %s is read BEFORE the ready hook's call (%s precedes %s): the hook would wait for an attach the anchor already holds. %s", pos(anchorStmt), anchorName, pos(anchorStmt), pos(readyCall), anchorNote)
		default:
			t.Logf("the anchor %s is read after the ready hook's call and before the enable (%s, between %s and %s)", anchorName, pos(anchorStmt), pos(readyCall), pos(enableStmt))
		}
	}
	if found == 0 {
		t.Fatalf("detector_rearm_test.go: no cycle loop with both a ready hook call and an EnablePlugin call under %s: the loop moved or was reshaped, and the anchor's order is unowned. %s", test.Name.Name, anchorNote)
	}
}

// anchorNote closes every failure of the anchor's rule.
const anchorNote = "an equivalent anchor (a fact read before the enable and stable until the attach) updates this read in the SAME change, under review"

// TestRearmWaitsForAnAttachThroughTheDumpingHelper is P2-c: every wait for
// an attach in the re-arm test file is waitAttach's call, and waitAttach's
// failing path names the dump before its Fatal.
func TestRearmWaitsForAnAttachThroughTheDumpingHelper(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "detector_rearm_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	pos := func(n ast.Node) string { return fset.Position(n.Pos()).String() }
	// No polling of the spawn epoch through waitUntil beside the helper.
	var inline []string
	ast.Inspect(f, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := c.Fun.(*ast.Ident); !ok || id.Name != "waitUntil" {
			return true
		}
		for _, a := range c.Args {
			if lit, ok := a.(*ast.FuncLit); ok {
				text := exprText(fset, lit)
				if strings.Contains(text, "SpawnEpoch") {
					inline = append(inline, pos(c))
				}
			}
		}
		return true
	})
	for _, p := range inline {
		t.Errorf("%s: a wait for the spawn epoch through waitUntil, beside waitAttach: its timeout fails without the host's state. Every wait for an attach in this file goes through waitAttach, whose failing path dumps first", p)
	}
	// The helper is used.
	uses := 0
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "waitAttach" {
				uses++
			}
		}
		return true
	})
	if uses == 0 {
		t.Errorf("detector_rearm_test.go: no call to waitAttach: the wait for the attach moved away from the helper that dumps on its timeout")
	}
	// The helper's failing path: the dump, then the Fatal.
	gf, err := parser.ParseFile(fset, "rearm_dump_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var helper *ast.FuncDecl
	for _, d := range gf.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "waitAttach" {
			helper = fn
		}
	}
	if helper == nil {
		t.Fatal("rearm_dump_test.go: no package function waitAttach: the re-arm test's one wait for an attach is unowned")
	}
	var dumpAt, fatalAt token.Pos = -1, -1
	var fatalStmt ast.Node
	ast.Inspect(helper.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "rearmHostState" && dumpAt < 0 {
			dumpAt = c.Pos()
		}
		if sel, ok := c.Fun.(*ast.SelectorExpr); ok && (strings.HasPrefix(sel.Sel.Name, "Fatal") || strings.HasPrefix(sel.Sel.Name, "Fail")) && fatalAt < 0 {
			fatalAt, fatalStmt = c.Pos(), c
		}
		return true
	})
	if fatalAt < 0 {
		t.Fatalf("%s: waitAttach never fails: a wait that cannot red waits for nothing", pos(helper))
	}
	if dumpAt < 0 {
		t.Errorf("%s: waitAttach fails without the host's state (its failing path at %s names no rearmHostState): a timeout must dump before it fails, so the anchor's signature is told from a slow spawn and a lost spawn by evidence", pos(helper), pos(fatalStmt))
	} else if dumpAt > fatalAt {
		t.Errorf("%s: waitAttach's dump (%s) follows its Fatal (%s): it never runs", pos(helper), fset.Position(dumpAt).String(), pos(fatalStmt))
	} else {
		t.Logf("waitAttach's failing path: the dump at %s, then the Fatal at %s", fset.Position(dumpAt).String(), pos(fatalStmt))
	}
}

// exprText renders n as the source a reader knows, for a message or a scan.
func exprText(fset *token.FileSet, n ast.Node) string {
	var sb strings.Builder
	if err := printer.Fprint(&sb, fset, n); err != nil {
		return "<unprintable>"
	}
	return sb.String()
}
