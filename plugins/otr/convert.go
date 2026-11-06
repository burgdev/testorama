package main

// convert.go — the OTR claim-check convert: parse the report file,
// reconstruct the node tree (either flavor), walk it emitting native
// allure-results into the host-created scratch dir, and answer the
// small wire summary.
//
// Mapping (ported from the oracle, allure3 PR #1117):
//   - CONTAINER nodes with failed/broken status become a run-level
//     warning (global-error flavor); TEST / CONTAINER_AND_TEST nodes —
//     and untyped LEAF nodes — become results.
//   - suite labels from ancestors; tags + source labels + infrastructure
//     labels ride the label set; fullName is the JSON-array form.
//   - attachments: core <data> → JSON attachment, <output> → text
//     attachment, <file> → resolved RELATIVE TO THE REPORT FILE and
//     confined to its directory (missing or escaping files warn and
//     skip, never abort — the oracle's tolerance law).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// convertSummary is the small wire result.
type convertSummary struct {
	Results   int               `json:"results"`
	Files     int               `json:"files"`
	Warnings  []string          `json:"warnings,omitempty"`
	Checksums map[string]string `json:"checksums"`
}

// scratchOut accumulates scratch output + checksums.
type scratchOut struct {
	dir  string
	sums map[string]string
	n    int
}

func (w *scratchOut) write(name string, data []byte) error {
	full := filepath.Join(w.dir, name) //nolint:gosec // plugin-local scratch name (host validates the layout after convert)
	if err := os.WriteFile(full, data, 0o600); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	w.sums[name] = hex.EncodeToString(sum[:])
	w.n++
	return nil
}

// convertOTR converts one OTR source (a report file or a directory
// walked for OTR documents) into scratchDir. Node uuids derive from
// the source-relative path + node path (deterministic, collision-free
// across files).
func convertOTR(path, scratchDir string, cancelled func() bool, prog func(int, int), srvProgress func()) (*convertSummary, error) {
	out := &convertSummary{Checksums: map[string]string{}}
	w := &scratchOut{dir: scratchDir, sums: out.Checksums}

	// Collect OTR documents (file → itself; dir → every matching file).
	type doc struct {
		rel      string
		root     *element
		fullPath string
	}
	var docs []doc
	addDoc := func(full, rel string) error {
		data, err := os.ReadFile(full) //nolint:gosec // full is the host-staged source path (the convert contract input)
		if err != nil {
			return err
		}
		root, err := parseXMLTree(data)
		if err != nil {
			return err
		}
		if reportNodes(root) == nil {
			return nil // not OTR — skipped (detect already filtered)
		}
		docs = append(docs, doc{rel: rel, root: root, fullPath: full})
		return nil
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("otr: source unreadable: %w", err)
	}
	if !fi.IsDir() {
		if err := addDoc(path, filepath.Base(path)); err != nil {
			return nil, fmt.Errorf("otr: parse: %w", err)
		}
	} else {
		var files []string
		_ = filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			files = append(files, p)
			return nil
		})
		sort.Strings(files)
		for _, f := range files {
			if derr := addDoc(f, relPathUnder(path, f)); derr != nil {
				out.Warnings = append(out.Warnings, fmt.Sprintf("skipped %s: %v", f, derr))
			}
		}
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("otr: not an open-test-reporting document (want %s events or %s execution root at schema 0.2.0)", nsEvents, nsHierarchy)
	}

	total := 0
	for _, d := range docs {
		total += countNodes(reportNodes(d.root))
	}
	done := 0
	for _, d := range docs {
		if cancelled() {
			return nil, fmt.Errorf("otr: cancelled")
		}
		convertTree(d.root, d.fullPath, d.rel, w, out, infraDone(0), cancelled, prog, &done, total, srvProgress)
	}
	prog(total, total)
	if out.Results == 0 {
		return nil, fmt.Errorf("otr: no test results in %s", path)
	}
	out.Files = w.n
	return out, nil
}

// infraDone is a zero helper (kept for clarity at call sites).
func infraDone(n int) int { return n }

// relPathUnder renders path relative to root, slash-separated.
func relPathUnder(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.Base(path)
	}
	return filepath.ToSlash(rel)
}

// convertTree walks one document's node tree emitting results.
func convertTree(root *element, fullPath, rel string, w *scratchOut, out *convertSummary, _ int, cancelled func() bool, prog func(int, int), done *int, total int, srvProgress func()) {
	nodes := reportNodes(root)
	infra := infrastructureLabels(root)
	reportDir := filepath.Dir(fullPath)
	var walk func(n *reportNode, ancestors []*reportNode)
	walk = func(n *reportNode, ancestors []*reportNode) {
		if cancelled() {
			return
		}
		*done++
		if *done%10 == 0 {
			prog(*done, total)
			srvProgress()
		}
		pathNodes := append(append([]*reportNode(nil), ancestors...), n)
		names := make([]string, len(pathNodes))
		for i, p := range pathNodes {
			names[i] = p.Name
		}
		typ := nodeType(n)
		switch typ {
		case "CONTAINER":
			// A failed/broken container is a run-level warning (global
			// error flavor); its children still convert.
			if st := nodeStatus(n); st == "failed" || st == "broken" {
				d := resultDetails(resultElement(n))
				msg := d.Message
				if msg == "" {
					msg = st
				}
				out.Warnings = append(out.Warnings, fmt.Sprintf("%s: %s", strings.Join(names, " > "), msg))
			}
		case "TEST", "CONTAINER_AND_TEST":
			writeResult(w, out, pathNodes, names, infra, reportDir, rel)
		default:
			// Untyped: leaf nodes are results; interior nodes group.
			if len(n.Children) == 0 {
				writeResult(w, out, pathNodes, names, infra, reportDir, rel)
			}
		}
		for _, c := range n.Children {
			walk(c, pathNodes)
		}
	}
	for _, n := range nodes {
		walk(n, nil)
	}
}

func countNodes(nodes []*reportNode) int {
	n := 0
	var walk func(list []*reportNode)
	walk = func(list []*reportNode) {
		for _, x := range list {
			n++
			walk(x.Children)
		}
	}
	walk(nodes)
	return n
}

// writeResult emits one allure2 result file (+ attachments).
func writeResult(w *scratchOut, out *convertSummary, pathNodes []*reportNode, names []string, infra []label, reportDir, rel string) {
	n := pathNodes[len(pathNodes)-1]
	srcIdentity, meta := nodeMetadata(pathNodes)
	uuid := resultUUID(rel, names)
	res := map[string]any{
		"uuid":      uuid,
		"historyId": historyID(names),
		"name":      n.Name,
		"fullName":  fullNameFor(srcIdentity, names),
		"status":    nodeStatus(n),
		"stage":     "finished",
	}
	if n.Start != 0 {
		res["start"] = n.Start
	}
	if n.Stop != 0 {
		res["stop"] = n.Stop
	}
	det := resultDetails(resultElement(n))
	if det.Message != "" || det.Trace != "" {
		res["statusDetails"] = map[string]any{"message": det.Message, "trace": det.Trace}
	}
	labels := append(suiteLabels(pathNodes[:len(pathNodes)-1]), infra...)
	labels = append(labels, meta...)
	if len(labels) > 0 {
		res["labels"] = labels
	}
	// Attachments (data/output/file) collected along the path.
	var attachments []map[string]any
	for _, pn := range pathNodes {
		for _, e := range pn.Info {
			if e.Namespace != nsCore || e.Name != "attachments" {
				continue
			}
			for _, a := range e.Children {
				if a.Namespace != nsCore {
					continue
				}
				switch a.Name {
				case "data":
					// The oracle's shape: a JSON ARRAY of {key,value} entry
					// objects, document order preserved (not a map — duplicate
					// keys are legal OTR data).
					entries := a.kids("entry", nsCore)
					type kv struct {
						Key   string `json:"key"`
						Value string `json:"value"`
					}
					arr := make([]kv, 0, len(entries))
					for _, en := range entries {
						if k := en.attr("key"); k != "" {
							arr = append(arr, kv{Key: k, Value: en.Text.String()})
						}
					}
					raw, _ := json.MarshalIndent(arr, "", "  ")
					name := fmt.Sprintf("%s-attachment-data.json", uuid)
					if err := w.write(name, raw); err == nil {
						attachments = append(attachments, map[string]any{
							"name": "Data", "source": name, "type": "application/json"})
					}
				case "output":
					// Without a source attribute there is nothing to name the
					// attachment — the oracle skips it (tolerance law).
					if a.attr("source") == "" {
						continue
					}
					text := a.Text.String()
					name := fmt.Sprintf("%s-attachment-output.txt", uuid)
					if err := w.write(name, []byte(text)); err == nil {
						attachments = append(attachments, map[string]any{
							"name": a.attr("source"), "source": name, "type": "text/plain"})
					}
				case "file":
					rel := a.attr("path")
					if rel == "" {
						continue
					}
					// Path safety: the attachment must stay inside the
					// report's directory (the oracle's confinement law).
					full := filepath.Join(reportDir, filepath.FromSlash(rel))
					if !withinDir(reportDir, full) {
						out.Warnings = append(out.Warnings, fmt.Sprintf("attachment %q escapes the report directory — skipped", rel))
						continue
					}
					content, ferr := os.ReadFile(full) //nolint:gosec // confinement-checked attachment (withinDir gate above)
					if ferr != nil {
						out.Warnings = append(out.Warnings, fmt.Sprintf("attachment %q unreadable — skipped", rel))
						continue
					}
					name := fmt.Sprintf("%s-attachment-file-%s", uuid, sanitizeName(filepath.Base(rel)))
					if err := w.write(name, content); err == nil {
						attachments = append(attachments, map[string]any{
							"name": filepath.Base(rel), "source": name, "type": a.attr("mediaType")})
					}
				}
			}
		}
	}
	if len(attachments) > 0 {
		res["attachments"] = attachments
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return
	}
	if err := w.write(fmt.Sprintf("%s-result.json", uuid), raw); err != nil {
		return
	}
	out.Results++
}

// withinDir reports whether target stays inside dir (no escape).
func withinDir(dir, target string) bool {
	absDir, err1 := filepath.Abs(dir)
	absTarget, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(absDir, absTarget)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// sanitizeName makes a base filename scratch-safe.
func sanitizeName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return b.String()
}

// resultUUID derives the deterministic uuid for one node path (the
// source-relative path disambiguates same-named nodes across files).
func resultUUID(rel string, names []string) string {
	sum := sha256.Sum256([]byte("otr:" + rel + ":" + strings.Join(names, "/")))
	return hex.EncodeToString(sum[:])
}

// historyID derives the deterministic history id.
func historyID(names []string) string {
	sum := sha256.Sum256([]byte("otr-history:" + strings.Join(names, "/")))
	return hex.EncodeToString(sum[:])
}

var _ = sort.Strings
