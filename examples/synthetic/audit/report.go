package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// summaryRow is a non-repeated measured fact (confirm-into latency, GC
// sweep, dedup counts) rendered in its own small table.
type summaryRow struct {
	Group string
	Name  string
	Value string
	Pass  bool
}

func mib(b int64) float64 { return float64(b) / (1024 * 1024) }

func humanBytes(b int64) string {
	switch {
	case b >= 1<<20:
		return fmt.Sprintf("%.0f KiB→%.1f MiB", float64(b)/1024, mib(b))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(b)/1024)
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// render prints the full audit report: the ingest table, the HTTP
// budget table, the EXPLAIN table and the summary rows — markdown
// pasteable into the change's evidence.md.
func (a *audit) render(w io.Writer, dir string) {
	fmt.Fprintln(w, "\n## INGEST — wall + peak RSS per shape")
	fmt.Fprintln(w, "\n| shape | files | fixture | wall | MiB/s | client peak | server peak | budget | verdict |")
	fmt.Fprintln(w, "|---|---:|---:|---:|---:|---:|---:|---:|---|")
	for _, r := range a.ingests {
		fmt.Fprintf(w, "| %s | %d | %.0f MiB | %.1fs | %.1f | %.0f MiB | %.0f MiB | %s | %s |\n",
			r.Shape, r.Files, mib(r.Bytes), r.Wall.Seconds(),
			mib(r.Bytes)/r.Wall.Seconds(), mib(r.ClientPK), mib(r.ServerPK),
			r.Budget, verdict(r.Pass))
	}

	fmt.Fprintln(w, "\n## HTTP SURFACES — warm p50 over N reps (budget → verdict)")
	fmt.Fprintln(w, "\n| surface | endpoint | ttfb | p50 | min | max | wire | decoded | reps | budget | verdict |")
	fmt.Fprintln(w, "|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|")
	for _, r := range a.http {
		if r.err != nil {
			fmt.Fprintf(w, "| %s | %s | ERROR | | | | | | | | %v |\n", r.Surface, r.Detail, r.err)
			continue
		}
		fmt.Fprintf(w, "| %s | `%s` | %s | %s | %s | %s | %s | %s | %d | %s | %s |\n",
			r.Surface, r.Detail, ms(r.TTFBmed), ms(r.Med), ms(r.Min), ms(r.Max),
			humanBytes(r.Wire), humanBytes(r.Raw), r.Reps, ms(r.Budget), verdict(r.Pass))
	}

	fmt.Fprintln(w, "\n## DIRECT SQL — EXPLAIN + timed on the scratch DB")
	fmt.Fprintln(w, "\n| surface | anchor | rows | wall | plan | verdict |")
	fmt.Fprintln(w, "|---|---|---:|---:|---|---|")
	for _, r := range a.sql {
		fmt.Fprintf(w, "| %s | %s | %d | %s | `%s` | %s |\n",
			r.Surface, r.Anchor, r.Rows, ms(r.Wall), r.Plan, r.Verdict)
	}

	fmt.Fprintln(w, "\n## SUMMARY — one-shot measurements")
	fmt.Fprintln(w, "\n| group | name | value | verdict |")
	fmt.Fprintln(w, "|---|---|---|---|")
	for _, r := range a.summary {
		fmt.Fprintf(w, "| %s | %s | %s | %s |\n", r.Group, r.Name, r.Value, verdict(r.Pass))
	}
}

func ms(d time.Duration) string { return fmt.Sprintf("%.0fms", float64(d.Microseconds())/1000) }

type snapshotT struct {
	GeneratedAt time.Time    `json:"generated_at"`
	GitSHA      string       `json:"git_sha"`
	Ingest      []ingestRow  `json:"ingest"`
	HTTP        []httpRow    `json:"http"`
	SQL         []sqlRow     `json:"sql"`
	Summary     []summaryRow `json:"summary"`
}

func (h *harness) writeJSON(ctx context.Context, s snapshotT) error {
	sha, _ := h.gitSHA(ctx)
	s.GeneratedAt, s.GitSHA = time.Now().UTC(), sha
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	// 0600: the audit's own JSON snapshot under its 0700 scratch root;
	// the operator who ran the audit reads it (fix-lint-gosec, R-LG-3).
	return os.WriteFile(filepath.Join(h.dir, "results.json"), b, 0o600)
}

func (a *audit) snapshot() snapshotT {
	return snapshotT{Ingest: a.ingests, HTTP: a.http, SQL: a.sql, Summary: a.summary}
}

func (a *audit) passCount() (n int) {
	for _, r := range a.ingests {
		if r.Pass {
			n++
		}
	}
	for _, r := range a.http {
		if r.err == nil && r.Pass {
			n++
		}
	}
	for _, r := range a.summary {
		if r.Pass {
			n++
		}
	}
	return n
}

func (a *audit) budgetCount() int {
	return len(a.ingests) + len(a.http) + len(a.summary)
}

// probe wires the EXPLAIN suite into the phase list (the -only filter
// matches "explain" too).
func (a *audit) probeWithExplain(ctx context.Context, only string) error {
	if err := a.probe(ctx, only); err != nil {
		return err
	}
	if only == "" || strings.Contains("explain", only) {
		fmt.Println("audit: direct SQL probes")
		if err := a.explainSuite(ctx); err != nil {
			return err
		}
	}
	return nil
}
