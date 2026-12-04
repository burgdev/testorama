package importfmt

// journal.go — the on-disk resume journal for streaming imports
// (openspec add-streaming-import): a small JSON file in the spool dir
// records which source files already LANDED (their batch committed),
// keyed by the source URL + per-file key, so an interrupted import
// re-runs without re-fetching completed files and a fully-completed
// re-run no-ops (server-side ingest idempotency makes any re-upload
// harmless; the journal is an efficiency + bounded-work contract, not
// a correctness one).
//
// Durability: every MarkUploaded writes the whole journal through a
// temp file + rename (atomic on POSIX), so a crash mid-write never
// leaves a torn file — the worst case re-uploads files that had
// landed, which dedupe. A hostile or corrupt journal file fails the
// import with the parse error rather than being silently discarded
// (an operator who resumes expects either their journal or an
// explanation).

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Journal keys are the streaming walk's emission keys (source paths,
// plus qualified keys for derived emissions — "<case>#<uid>" retry
// orphans). The journal is bound to ONE source URL: the file records
// it, and opening a journal written for another source is an error
// (the dir belongs to that import). It also records the testrun REF
// the marks landed under: a re-run with a DIFFERENT ref resets the
// marks ("already landed" is a claim about one run, not the server —
// the same URL imported under a new ref re-imports in full, server
// idempotency making that harmless) while the same ref resumes.
type Journal struct {
	mu       sync.Mutex
	path     string
	source   string
	ref      string
	uploaded map[string]bool
	skipped  int // skips served this run (resume evidence)
}

// journalFile is the on-disk shape.
type journalFile struct {
	Source   string         `json:"source"`
	Ref      string         `json:"ref,omitempty"`
	Uploaded map[string]any `json:"uploaded"`
}

// journalReadCap bounds the journal read (a hostile spool dir must not
// size memory): 64 MiB is far beyond any honest journal.
const journalReadCap = 64 << 20

// OpenJournal loads (or creates) the journal for sourceURL inside dir
// (created when missing): dir/journal.json. A journal for a DIFFERENT
// source URL is an error naming the file — the operator pointed two
// imports at one spool dir. A journal recorded under a different ref
// resets its marks (a fresh import is wanted for the new ref).
func OpenJournal(dir, sourceURL, ref string) (*Journal, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("importfmt: journal dir: %w", err)
	}
	j := &Journal{
		path:     filepath.Join(dir, "journal.json"),
		source:   sourceURL,
		ref:      ref,
		uploaded: map[string]bool{},
	}
	// Stat BEFORE the read (finding 8): a hostile spool dir must not
	// materialize an arbitrarily large journal just to learn it is over
	// the cap — the size decides first, the bytes never load.
	if st, serr := os.Stat(j.path); serr == nil {
		if st.Size() > journalReadCap {
			return nil, fmt.Errorf("importfmt: journal %s exceeds the %d MiB read cap (not an honest journal)",
				j.path, journalReadCap>>20)
		}
	} else if !os.IsNotExist(serr) {
		return nil, fmt.Errorf("importfmt: stat journal: %w", serr)
	}
	raw, err := os.ReadFile(j.path)
	if os.IsNotExist(err) {
		return j, nil
	}
	if err != nil {
		return nil, fmt.Errorf("importfmt: read journal: %w", err)
	}
	if int64(len(raw)) > journalReadCap {
		return nil, fmt.Errorf("importfmt: journal %s exceeds the %d MiB read cap (not an honest journal)",
			j.path, journalReadCap>>20)
	}
	var file journalFile
	if uerr := json.Unmarshal(raw, &file); uerr != nil {
		return nil, fmt.Errorf("importfmt: journal %s is corrupt: %w", j.path, uerr)
	}
	if file.Source != "" && file.Source != sourceURL {
		return nil, fmt.Errorf("importfmt: journal %s belongs to source %s, not %s — use a fresh spool dir",
			j.path, file.Source, sourceURL)
	}
	if file.Ref != "" && file.Ref != ref {
		// Different ref: the marks landed under another run — start a
		// fresh import for this one (persist immediately so the reset
		// survives an early crash).
		if perr := j.persistLocked(); perr != nil {
			return nil, perr
		}
		return j, nil
	}
	for k := range file.Uploaded {
		j.uploaded[k] = true
	}
	return j, nil
}

// Skip reports whether key already landed in a previous batch (and
// counts the skip for this run — the run's report surfaces it).
func (j *Journal) Skip(key string) bool {
	if j == nil {
		return false
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.uploaded[key] {
		j.skipped++
		return true
	}
	return false
}

// MarkUploaded records keys as landed and persists atomically.
func (j *Journal) MarkUploaded(keys ...string) error {
	if j == nil {
		return nil
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, k := range keys {
		j.uploaded[k] = true
	}
	return j.persistLocked()
}

// persistLocked writes the journal through a temp file + rename.
func (j *Journal) persistLocked() error {
	file := journalFile{Source: j.source, Ref: j.ref, Uploaded: map[string]any{}}
	for k := range j.uploaded {
		file.Uploaded[k] = true
	}
	raw, err := json.Marshal(file)
	if err != nil {
		return err
	}
	tmp := j.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return fmt.Errorf("importfmt: write journal: %w", err)
	}
	if err := os.Rename(tmp, j.path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("importfmt: persist journal: %w", err)
	}
	return nil
}

// UploadedCount reports how many keys are recorded as landed.
func (j *Journal) UploadedCount() int {
	if j == nil {
		return 0
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	return len(j.uploaded)
}

// SkippedThisRun reports how many emissions the journal skipped in
// this run (resume evidence — a fully-skipped re-run is the no-op).
func (j *Journal) SkippedThisRun() int {
	if j == nil {
		return 0
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.skipped
}

// Path is the journal file's location (surfaced in operator output).
func (j *Journal) Path() string {
	if j == nil {
		return ""
	}
	return j.path
}
