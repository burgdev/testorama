//go:build linux || darwin

package commands

// backpressure_terminal_test.go — the storage-slow line under the run
// wrapper's footer (openspec add-storage-backpressure, cli "The client waits
// the header and halves"; the terminal read's F2): the status lane installed
// on a REAL pty (internal/testutil/term) as `testo run` installs it, the
// footer armed, the wrapped command's partial row mid-write; the agent's
// throttle prints its once-line — it takes the footer row and lands in NO
// row the command is writing (the pane's raw bytes carry it only inside a
// cursor save/restore write), and it prints again as an ordinary line at
// the settle, under the command's row. Mutant: the direct stderr write
// restored, the line either never reaches the pane or glues onto the
// command's row.

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/testutil/term"
)

// outsideWrites reports every offset of marker in s that is not inside a
// cursor save/restore write (ESC 7 … ESC 8).
func outsideWrites(s, marker string) []int {
	var out []int
	from := 0
	for {
		i := strings.Index(s[from:], marker)
		if i < 0 {
			return out
		}
		i += from
		if !insideSaveRestore(s, i) {
			out = append(out, i)
		}
		from = i + 1
	}
}

func insideSaveRestore(s string, off int) bool {
	pos := 0
	for {
		i := strings.Index(s[pos:], "\x1b7")
		if i < 0 {
			return false
		}
		j := strings.Index(s[pos+i:], "\x1b8")
		if j < 0 {
			return false
		}
		if off >= pos+i && off < pos+i+j+2 {
			return true
		}
		pos += i + j + 2
	}
}

// settled answers the snapshot once the pane's bytes stopped growing for
// 200ms (the second throttle of a run writes nothing: a wait for a fact
// has nothing to wait for).
func settled(t *testing.T, p *term.Pty) term.Snapshot {
	t.Helper()
	last := -1
	stable := time.Now()
	deadline := time.Now().Add(10 * time.Second)
	for {
		snap := p.Snapshot()
		if n := len(snap.Raw); n != last {
			last, stable = n, time.Now()
		} else if time.Since(stable) >= 200*time.Millisecond {
			return snap
		}
		if time.Now().After(deadline) {
			t.Fatal("the pane's bytes never stopped growing")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// numbered renders the screen's rows with their numbers (a failure's read).
func numbered(rows []string) string {
	var b strings.Builder
	for i, r := range rows {
		fmt.Fprintf(&b, "%2d| %s\n", i+1, r)
	}
	return b.String()
}

func rowsWith(rows []string, s string) []int {
	var out []int
	for i, r := range rows {
		if strings.Contains(r, s) {
			out = append(out, i+1)
		}
	}
	return out
}

func TestTheLineTakesTheFooterRowNeverACommandRow(t *testing.T) {
	const line = "testorama run: the storage is slow; waiting 1s and sending smaller batches"
	p := term.Open(t, 24, 83)
	t.Setenv("TERM", "xterm-256color")
	status := newUploadStatus(p.Slave, "testorama run", nil)
	status.resolve(cli.ProgressOn) // past the CI check alone; the terminal is real
	if !status.wantFooter {
		t.Fatal("the footer did not want a 24×83 terminal")
	}
	status.arm()
	status.started()
	// The wrapped command's partial row, mid-write: the cursor stands in it.
	const childRow = "child partial output without newline"
	p.WriteToSlave(t, childRow)

	pg := &progress{format: "text", w: p.Slave, tw: p.Slave, level: cli.LevelInfo, prefix: "testorama run", status: status}
	a := &agent{pg: pg, embedded: true, pendingSet: map[string]bool{}}
	a.throttle([]string{"r1.json"}, &apiError{Status: http.StatusTooManyRequests, Code: "storage-slow", RetryAfterSeconds: 1})
	// The pane is read asynchronously: wait for the fact (the line on the
	// footer row), then read the same snapshot's negative — the bytes up to
	// that fact are all in. A direct write at the live cursor never puts
	// the line on the footer: the wait times out with the pane's bytes.
	snap := p.WaitFor(t, "the storage-slow line on the footer row", 10*time.Second, func(s term.Snapshot) bool {
		return len(s.Rows) >= 24 && strings.HasPrefix(s.Rows[23], line)
	})
	if snap.Err != nil {
		t.Fatalf("the screen model refused a sequence: %v", snap.Err)
	}
	// The line stands on the footer row alone: the command's row is intact
	// (its text and nothing of testo after it), and no row above the
	// footer carries the line.
	if rows := rowsWith(snap.Rows, "the storage is slow"); len(rows) != 1 || rows[0] != 24 {
		t.Fatalf("the line stands on rows %v, want row 24 (the footer) alone; cursor %d,%d region %d..%d:\n%s\nRAW: %s",
			rows, snap.Row, snap.Col, snap.Top, snap.Bottom, numbered(snap.Rows), term.ShowEscapes(snap.Raw))
	}
	rChild := 0
	for i, r := range snap.Rows {
		if strings.HasPrefix(r, "child partial output") {
			rChild = i + 1
		}
	}
	if rChild == 0 || snap.Rows[rChild-1] != childRow {
		t.Fatalf("the command's partial row = %q, want %q and nothing glued after it:\n%s", snap.Rows[rChild-1], childRow, strings.Join(snap.Rows, "\n"))
	}
	// The raw bytes: after the command's partial row the line lands only
	// inside a cursor save/restore write (the footer's protocol), never at
	// the live cursor.
	raw := string(snap.Raw)
	iChild := strings.Index(raw, childRow)
	if iChild < 0 {
		t.Fatalf("the command's row is not in the pane's bytes:\n%s", term.ShowEscapes(snap.Raw))
	}
	if outside := outsideWrites(raw[iChild:], "the storage is slow"); len(outside) > 0 {
		t.Fatalf("the line landed at the live cursor %d time(s), outside the footer's writes:\n%s", len(outside), term.ShowEscapes(snap.Raw))
	}
	// A second 429 of the same run: still one line, and no event line of
	// the 429 took the footer over the sentence (the throttled event is
	// the json lane's).
	a.throttle([]string{"r2.json"}, &apiError{Status: http.StatusTooManyRequests, Code: "storage-slow", RetryAfterSeconds: 1})
	snap = settled(t, p) // the second 429 prints nothing new: the pane stops growing
	if rows := rowsWith(snap.Rows, "the storage is slow"); len(rows) != 1 || rows[0] != 24 {
		t.Fatalf("after a second 429 the line stands on rows %v, want the footer alone (once per run):\n%s", rows, numbered(snap.Rows))
	}
	// The command exits: the footer lifts, the held line prints as an
	// ordinary line on the row after the command's, once.
	status.exited()
	status.finish()
	snap = p.WaitFor(t, "the settled line under the command's row", 10*time.Second, func(s term.Snapshot) bool {
		return len(rowsWith(s.Rows, "the storage is slow")) == 1 && rowsWith(s.Rows, "the storage is slow")[0] != 24
	})
	rows := rowsWith(snap.Rows, "the storage is slow")
	if len(rows) != 1 || rows[0] != rChild+1 {
		t.Fatalf("at the settle the line stands on rows %v, want the row after the command's (%d) alone:\n%s", rows, rChild+1, strings.Join(snap.Rows, "\n"))
	}
	if !strings.HasPrefix(snap.Rows[rows[0]-1], line) {
		t.Fatalf("the settled line = %q, want %q", snap.Rows[rows[0]-1], line)
	}
	if top, bot := snap.Top, snap.Bottom; top != 1 || bot != 24 {
		t.Fatalf("the region at the end = %d..%d, want the full 24 rows", top, bot)
	}
	for i, r := range snap.Rows {
		if strings.HasPrefix(r, "↷") {
			t.Fatalf("a frame survived the lift on row %d: %q", i+1, r)
		}
	}
	// The raw bytes at the end: the line printed twice in all — the footer's
	// display and the settle's reprint — both lawful (the first inside the
	// footer's writes, the second after the lift).
	raw = string(snap.Raw)
	if n := strings.Count(raw, "the storage is slow"); n != 2 {
		t.Fatalf("the pane carries the line %d times, want 2 (the footer row, then the settle's reprint)", n)
	}
	outside := outsideWrites(raw[iChild:], "the storage is slow")
	if len(outside) != 1 {
		t.Fatalf("outside the footer's writes the line landed %d time(s), want exactly the settle's reprint", len(outside))
	}
	if iLift, iLine := strings.Index(raw, "\x1b7\x1b[r"), outside[0]+iChild; iLift < 0 || iLine < iLift {
		t.Fatalf("the reprint must follow the lift: lift %d, reprint %d", iLift, iLine)
	}
}
