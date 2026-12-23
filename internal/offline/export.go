// export.go — the static awesome export (openspec add-offline-report
// task 4c): `testo report PATH --export DIR` writes the synthesized A2
// data files plus the vendored shell into a plain static folder —
// allure-generate parity, hostable on any static server or CI artifact.
//
// Scope honesty (the proposal's law): the export carries the A2 data
// model ONLY — the same file set the report mount synthesizes for the
// vendored viewer, nothing Testorama-only (no compare, no triage, no
// verdicts beyond the A2 model). file:// is NOT supported — the vendored
// shell fetches its data over HTTP, exactly like `allure generate`
// output (which needs `allure open` or a static host); serve the folder
// with any static server.
package offline

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/reports"
)

// dataFiles is the synthesized file set the vendored shell fetches —
// the golden fetch-contract paths (internal/reports/testdata/
// golden-fetch-paths.json) minus the per-result/per-attachment files,
// which are enumerated from the snapshot itself.
var dataFiles = []string{
	"summary.json",
	"test-results.json",
	"widgets/globals.json",
	"widgets/statistic.json",
	"widgets/environments.json",
	"widgets/allure_environment.json",
	"widgets/tree-filters.json",
	"widgets/quality-gate.json",
	"widgets/categories.json",
	"widgets/nav.json",
	"widgets/charts.json",
	"widgets/variables.json",
	"widgets/timeline.json",
	"widgets/pie_chart.json",
	"widgets/resolution-categories.json",
	"widgets/metrics.json",
	"widgets/search-index.json",
	"widgets/tree.json",
	"widgets/default/tree.json",
	"widgets/default/statistic.json",
	"widgets/default/search-index.json",
	"widgets/default/nav.json",
	"widgets/default/categories.json",
	"widgets/default/variables.json",
	"widgets/default/pie_chart.json",
	"widgets/default/resolution-categories.json",
	"data/history-trend.json",
}

// Export writes the static report folder for the ingested testrun into
// dst: the shell (index.html + vendored assets + brand assets), every
// synthesized data file, one test-results/{id}.json per attempt, one
// test-env-groups/{caseId}.json per case, and every attachment blob
// (hash-named, extension from the original file — the shape the
// vendored build requests).
//
// The destination is created when missing; an existing non-empty dir is
// refused (a re-export into a polluted folder is how stale files end up
// served — generate parity is a fresh dir).
func (s *Scratch) Export(ctx context.Context, dst string) error {
	if s.TestRun == "" {
		return fmt.Errorf("offline export: no ingested testrun")
	}
	if err := checkExportDst(dst); err != nil {
		return err
	}
	// The report and the attachment copy read through the server's
	// verifying store (openspec add-ingest-batch-packs, design §5): a ref
	// opens by its shape — a blob key through Get, a pack member through
	// the index and one ranged read — where the bare fs store would miss
	// every packed attachment of a run ingested by a packing server.
	reader := blobstore.NewReader(s.Store, s.dbHandle())
	syn := reports.NewSynthesizer(s.dbHandle(), reader)
	snap, err := syn.SnapshotFor(ctx, s.Project, s.TestRun)
	if err != nil {
		return fmt.Errorf("offline export: synthesize: %w", err)
	}
	w := &exportWriter{root: dst}
	// 1. the shell
	if err := w.write("index.html", reports.ShellHTML(reports.ShellOptions{
		ReportName:  snap.ReportName(),
		CacheKey:    snap.ETag(),
		CreatedAt:   snap.FinishedOrCreated(),
		ReportUUID:  snap.Meta.ID,
		Start:       snap.Meta.StartedAt,
		Stop:        snap.Meta.EndedAt,
		Duration:    snap.Duration(),
		ExecutorURL: snap.Meta.Prop("build.url"),
		Executor:    firstNonEmpty(snap.Meta.Prop("build.name"), snap.Meta.Prop("executor.name")),
		BuildOrder:  parseI64(snap.Meta.Prop("build.order")),
		// No nonce: the static export is served without our CSP header —
		// which is exactly why the inline boot scripts' VALUES must be
		// script-context-safe by construction (run-5 fix): Executor and
		// ExecutorURL ARE uploader-controlled (build.name / executor.name /
		// build.url ride testrun properties), and ShellHTML marshals the
		// options object with encoding/json's HTML escaping so no value can
		// break out of the inline <script>. Never relax that back to fmt %q
		// interpolation — the offline shell has no nonce CSP to fall back on.
	})); err != nil {
		return err
	}
	// 2. the vendored shell assets (content-hashed webpack outputs)
	if names, aerr := reports.AssetNames(); aerr == nil {
		for _, name := range names {
			b, ct, ok := reports.VendoredFile(name)
			if !ok {
				continue
			}
			if err := w.writeCT(name, ct, b); err != nil {
				return err
			}
		}
	}
	// 3. the injected branding assets (brand.css + self-hosted fonts)
	if names, aerr := reports.BrandAssetNames(); aerr == nil {
		for _, name := range names {
			b, ct, ok := reports.BrandFile(name)
			if !ok {
				continue
			}
			if err := w.writeCT(name, ct, b); err != nil {
				return err
			}
		}
	}
	// 4. the synthesized data files (the golden fetch-contract set)
	for _, p := range dataFiles {
		data, derr := snap.Data(p)
		if derr != nil {
			// A dims-free snapshot synthesizes the full set; a miss here
			// is a contract gap the mount would also 404 on — surface it
			// loudly instead of writing a broken report silently.
			return fmt.Errorf("offline export: synthesize %s: %w", p, derr)
		}
		if err := w.write(p, data); err != nil {
			return err
		}
	}
	// 5. per-result documents (every attempt, retries included) and the
	// env-group documents the result details reference — under the 3.34.1
	// address (the result's retryHash, `<testCaseHash>.<parametersHash>`:
	// what the viewer asks data/test-env-groups/ for) and under the bare
	// case id (the 3.16.0 viewer's `testCase.id` form; the mount answers
	// both).
	envGroups := map[string]bool{}
	for i := range snap.Results {
		r := &snap.Results[i]
		if data, derr := snap.Data("data/test-results/" + r.ID + ".json"); derr == nil {
			if err := w.write("data/test-results/"+r.ID+".json", data); err != nil {
				return err
			}
		}
		if r.CaseID == "" {
			continue
		}
		for _, name := range []string{reports.RetryHash(r), r.CaseID} {
			if envGroups[name] {
				continue
			}
			envGroups[name] = true
			if data, derr := snap.Data("data/test-env-groups/" + name + ".json"); derr == nil {
				if err := w.write("data/test-env-groups/"+name+".json", data); err != nil {
					return err
				}
			}
		}
	}
	// 6. attachment blobs (hash-named with the original extension — the
	// exact path the vendored build requests; pruned blobs are skipped,
	// their links already carry missed:true placeholders).
	written := map[string]bool{}
	for i := range snap.Results {
		for _, a := range snap.Results[i].Attachments {
			if a.Missing || a.Hash == "" || written[a.Hash] {
				continue
			}
			written[a.Hash] = true
			rc, gerr := reader.Get(ctx, a.Ref)
			if gerr != nil {
				continue // placeholder link already says missed
			}
			name := "data/attachments/" + a.Hash + strings.ToLower(path.Ext(a.Name))
			werr := w.writeStream(name, rc)
			_ = rc.Close() // a read-side close: the blob stream was copied to its end or the copy's own error is returned; the close only releases the reader (fix-lint-gosec, R-LG-2)
			if werr != nil {
				return werr
			}
		}
	}
	return nil
}

// checkExportDst guards the destination: creatable when missing,
// usable when an EMPTY dir (allure generate parity — a fresh folder),
// refused otherwise.
func checkExportDst(dst string) error {
	fi, err := os.Stat(dst)
	if os.IsNotExist(err) {
		return os.MkdirAll(dst, 0o755) //nolint:gosec // G301: the user's own export destination (testorama report --export DIR), created for the user's browser, static server or artifact collector to read: 0755 is the user's mkdir default for a tree handed to other tools, not the service's own directory (fix-lint-gosec, R-LG-3)
	}
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("offline export: %s is a file, not a directory", dst)
	}
	entries, err := os.ReadDir(dst)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("offline export: %s is not empty (export into a fresh directory — stale files would be served next to the new report)", dst)
	}
	return nil
}

// exportWriter materializes the report tree on disk.
type exportWriter struct {
	root string
}

func (w *exportWriter) write(rel string, data []byte) error {
	return w.writeCT(rel, "", data)
}

func (w *exportWriter) writeCT(rel, ctype string, data []byte) error {
	full := filepath.Join(w.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil { //nolint:gosec // G301: a subdirectory of the user's own export tree (data, widgets, ...), read by the user's browser or static server: the same reader and default as the destination itself (fix-lint-gosec, R-LG-3)
		return err
	}
	if err := os.WriteFile(full, data, 0o644); err != nil { //nolint:gosec // G306: a file of the user's own static export (the shell, an asset, a data file), read by the user's browser, a static server or an artifact collector: 0644 is the user's default for a tree handed to other tools (fix-lint-gosec, R-LG-3)
		return fmt.Errorf("offline export: write %s: %w", rel, err)
	}
	return nil
}

func (w *exportWriter) writeStream(rel string, r io.Reader) error {
	full := filepath.Join(w.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil { //nolint:gosec // G301: a subdirectory of the user's own export tree (data/attachments), read by the user's browser or static server: the same reader and default as the destination itself (fix-lint-gosec, R-LG-3)
		return err
	}
	f, err := os.Create(full) //nolint:gosec // G304: full is the user's own export destination (testorama report --export DIR) joined with a relative name of the report's own contract: a constant of dataFiles, an embedded asset name, a result or case id read from the database, or an attachment's blob hash (a sha256 hex the ingest computed) with the extension path.Ext keeps inside one element (fix-lint-gosec, R-LG-4)
	if err != nil {
		return fmt.Errorf("offline export: write %s: %w", rel, err)
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return fmt.Errorf("offline export: write %s: %w", rel, err)
	}
	return nil
}

// firstNonEmpty mirrors the server's helper of the same name (kept
// local: one tiny string helper is not an import).
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// parseI64 reads a decimal int64 from a property, best-effort (provenance):
// "" and garbage are 0, and a LEADING integer is read ("12x" is 12, "-4"
// is -4), where the mount's own parse (routes_reports.go's parseI64) is
// stricter and answers 0 for any non-digit.
func parseI64(s string) int64 {
	var n int64
	// A parse failure IS the 0 answer here (the mount's parse, routes_reports.go's
	// parseI64, answers 0 for any non-digit): the error carries nothing.
	_, _ = fmt.Sscanf(strings.TrimSpace(s), "%d", &n)
	return n
}
