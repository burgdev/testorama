package plugin

// scratch.go — adversarial validation of a plugin's scratch-dir output
// (openspec: add-plugin-platform, review round 1).
//
// The scratch dir is the claim-check data plane: the plugin writes the
// native allure-results layout into a host-created directory, and THIS
// file is the trust boundary. A plugin is third-party code — its output
// is validated like untrusted upload data:
//
//   - LAYOUT: flat, regular files only. No subdirectories (native
//     allure-results is flat), no symlinks (a re-pointable path can
//     escape the scratch root between validation and ingest — the same
//     TOCTOU the entrypoint symlink gate refuses), no other irregular
//     files (devices, sockets).
//   - SIZE: per-file, per-dir-total and file-count caps (a hostile
//     plugin must not size the ingest batch or the disk).
//   - SCHEMA: every *-result.json must be a valid allure2 result
//     document (the batch parser's input contract).
//   - INTEGRITY: checksums the plugin reported must match the bytes on
//     disk (silence is allowed; a wrong checksum is a protocol error).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ErrScratchInvalid marks every scratch-validation refusal (the audit
// trail and callers can distinguish plugin OUTPUT refusals from plugin
// PROCESS failures).
var ErrScratchInvalid = errors.New("plugin scratch output rejected")

// scratchResultDoc is the minimal schema an allure2 *-result.json must
// satisfy: a JSON object with a non-empty string name and a status
// string (the batch parser tolerates everything else; these two are the
// load-bearing fields a result cannot exist without). Re-declared here
// so internal/plugin stays independent of the data plane (D-S1.7).
type scratchResultDoc struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// validateScratch walks the scratch dir and enforces every rule. It
// returns the validated flat file list (sorted) and their sizes.
func validateScratch(dir string, summary *FormatConvertResult, maxFiles int, maxFileBytes, maxTotalBytes int64) ([]string, map[string]int64, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: reading scratch dir: %w", ErrScratchInvalid, err)
	}
	reject := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s", ErrScratchInvalid, fmt.Sprintf(format, args...))
	}
	var files []string
	sizes := map[string]int64{}
	var total int64
	resultFiles := 0
	for _, e := range ents {
		name := e.Name()
		fi, err := e.Info()
		if err != nil {
			return nil, nil, reject("stat %s: %v", name, err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, nil, reject("%s is a symlink (symlinked scratch output is refused)", name)
		}
		if !fi.Mode().IsRegular() {
			return nil, nil, reject("%s is not a regular file (mode %s)", name, fi.Mode())
		}
		// Flat layout: a name with separators is unreachable via
		// ReadDir, but the checksum keys and downstream ingest names
		// must be separator-free base names — enforce at the boundary.
		if name != filepath.Base(name) || strings.ContainsAny(name, "/\\") {
			return nil, nil, reject("%q is not a flat base name", name)
		}
		if fi.Size() > maxFileBytes {
			return nil, nil, reject("%s is %d bytes (cap %d)", name, fi.Size(), maxFileBytes)
		}
		total += fi.Size()
		if total > maxTotalBytes {
			return nil, nil, reject("scratch output exceeds total-byte cap %d", maxTotalBytes)
		}
		if len(files)+1 > maxFiles {
			return nil, nil, reject("scratch output exceeds file-count cap %d", maxFiles)
		}
		if strings.HasSuffix(name, "-result.json") {
			resultFiles++
			data, rerr := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // G304: dir is the scratch directory the host created for the plugin's conversion output (its own MkdirTemp under the scratch root) and name a flat base name ReadDir listed from that same directory, refused above unless name == filepath.Base(name); symlinks refused (fix-lint-gosec, R-LG-4)
			if rerr != nil {
				return nil, nil, reject("reading %s: %v", name, rerr)
			}
			var doc scratchResultDoc
			if jerr := json.Unmarshal(data, &doc); jerr != nil {
				return nil, nil, reject("%s is not valid JSON: %v", name, jerr)
			}
			if doc.Name == "" {
				return nil, nil, reject("%s has an empty \"name\" (required by the allure2 result schema)", name)
			}
			// The documented schema also requires a STATUS: an empty one
			// is a malformed result document (the batch parser would have
			// to guess). Any non-empty string passes — downstream
			// normalizes unknown spellings to "unknown".
			if doc.Status == "" {
				return nil, nil, reject("%s has an empty \"status\" (required by the allure2 result schema)", name)
			}
		}
		files = append(files, name)
		sizes[name] = fi.Size()
	}
	// Integrity: every checksum the plugin REPORTED must match the file
	// on disk. (Files without a reported checksum pass — checksums are
	// recommended, not mandatory; a wrong one is a protocol violation.)
	for name, want := range summary.Checksums {
		if _, ok := sizes[name]; !ok {
			return nil, nil, reject("checksum entry %q names a file the scratch dir does not hold", name)
		}
		data, rerr := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // G304: the same scratch directory, and name a checksum key refused on the line above unless the scratch dir holds that exact flat base name (fix-lint-gosec, R-LG-4)
		if rerr != nil {
			return nil, nil, reject("reading %s for checksum: %v", name, rerr)
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != strings.TrimPrefix(want, "sha256:") {
			return nil, nil, reject("%s checksum mismatch: plugin reported %s, disk holds sha256:%s", name, want, got)
		}
	}
	if summary.Files > 0 && summary.Files != len(files) {
		return nil, nil, reject("summary reports %d files but the scratch dir holds %d", summary.Files, len(files))
	}
	// The RESULTS count is checked the same way: the summary's count
	// must match the *-result.json files actually on disk (a plugin
	// over- or under-reporting results is describing a batch it did not
	// write).
	if summary.Results > 0 && summary.Results != resultFiles {
		return nil, nil, reject("summary reports %d results but the scratch dir holds %d result files", summary.Results, resultFiles)
	}
	sort.Strings(files)
	return files, sizes, nil
}
