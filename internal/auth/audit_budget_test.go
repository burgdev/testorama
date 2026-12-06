package auth

// openspec fix-triage-followups, design 2.3: T2 — the audit writer's
// bound (B2). AuditWriter.Record runs InsertAudit under
// auditWriteBudget on the caller's context: a starved write pool (every
// connection held elsewhere; on SQLite the one writer) is given up on
// within the budget, the row is logged `audit: write failed` with the
// action named, and the operation is neither failed nor pinned by the
// wait. The writer stays best-effort. M2b (the bound removed): Record
// never returns under the held writer and the watchdog reds.

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	dbqueries "github.com/burgdev/testorama/internal/db/queries"
)

func TestAuditRecordBounded(t *testing.T) {
	d := testDB(t)
	// NewAuditWriter captures slog.Default() when it is built: the default
	// is set BEFORE the writer; the test is not parallel.
	var buf strings.Builder
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	w := NewAuditWriter(dbqueries.NewRebind(d.Write, d.Rebind))

	prevBudget := auditWriteBudget
	auditWriteBudget = 200 * time.Millisecond
	t.Cleanup(func() { auditWriteBudget = prevBudget })

	// the write pool's one connection, held by the test
	held, err := d.Write.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = held.Rollback() }()
	ch := make(chan time.Duration, 1)
	go func() {
		start := time.Now()
		w.Record(context.Background(), AuditEntry{Actor: "admin", Action: "test.bounded", Target: "starved"})
		ch <- time.Since(start)
	}()
	select {
	case took := <-ch:
		if took < auditWriteBudget {
			t.Fatalf("Record returned before the budget (%v): a write the pool would serve was cut", took)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("watchdog: Record never returned while the writer was held — the bound is not applied")
	}
	if err := held.Rollback(); err != nil {
		t.Fatal(err)
	}
	log := buf.String()
	if !strings.Contains(log, "audit: write failed") || !strings.Contains(log, "action=test.bounded") {
		t.Fatalf("the lost row must be logged loudly with its action:\n%s", log)
	}

	// the writer still serves a write the pool can serve: the bound cuts
	// a starved pool, never a served write.
	buf.Reset()
	w.Record(context.Background(), AuditEntry{Actor: "admin", Action: "test.served", Target: "x"})
	rows, err := w.List(context.Background(), "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	served := false
	for _, r := range rows {
		if r.Action == "test.served" {
			served = true
		}
		if r.Action == "test.bounded" {
			t.Fatalf("the starved write must have written nothing")
		}
	}
	if !served {
		t.Fatalf("a served write lands its row; the log:\n%s", buf.String())
	}
	if strings.Contains(buf.String(), "write failed") {
		t.Fatalf("a served write is not a failure:\n%s", buf.String())
	}
}
