// Package offline implements Testorama's offline report modes (openspec
// add-offline-report tasks 4/4b/4c): `testo tui PATH` and
// `testo report PATH` ingest a LOCAL allure-results directory (or an
// unpacked A2/A3 report tree) in-process — no server to set up, no
// network — and render the SAME views through the SAME synthesis the
// deployed server uses.
//
// The scratch law (the user's own words: "just make sure sqlite is
// removed again on crash or close app"): the workspace is ONE temp dir
// (os.MkdirTemp — the OS-appropriate temp root, portable to Windows)
// holding the SQLite file plus the blobs dir ingest needs; it is
// removed on every exit path (defer + SIGINT/SIGTERM handlers in the
// commands) and stale dirs from crashed sessions are swept on the next
// boot. A heartbeat file keeps long-lived sessions from being swept as
// stale.
//
// Memory law (the proposal's answer to "do we need sqlite or can we
// have it in memory?"): the synthesizer already memoizes the whole
// snapshot per testRun, so the snapshot dominates RSS either way — a
// disk-backed scratch DB adds zero RAM and keeps ONE ingest + synthesis
// path (no drift). The import itself streams in bounded batches, never
// materializing the whole source.
package offline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/importfmt"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// DirPrefix namespaces every offline scratch dir under the OS temp
// root. Sweep matches exactly this prefix — nothing else in the temp
// dir is ever touched.
const DirPrefix = "testorama-offline-"

// ProjectID is the single project the offline workspace serves. The DB
// is ephemeral, so a fixed id is honest: one source dir, one project,
// one (or more) testruns.
const ProjectID = "offline"

// heartbeatFile is touched on a cadence while the workspace is alive so
// Sweep can tell a LIVE session from a crashed one even when the run
// has not written to the DB in hours.
const heartbeatFile = "heartbeat"

// DefaultSweepAge is the boot-sweep threshold: a scratch dir whose last
// mark (heartbeat or mtime) is older than this is a crash's leftovers.
// Generous on purpose — a long browse session heartbeats every few
// minutes and never approaches it.
const DefaultSweepAge = 1 * time.Hour

// heartbeatEvery is the liveness cadence.
const heartbeatEvery = 5 * time.Minute

// Sweep removes stale offline scratch dirs from the OS temp root
// (os.MkdirTemp's root — TMPDIR on unix, %TMP% on Windows): every dir
// named DirPrefix+… whose last liveness mark (heartbeat mtime, else dir
// mtime) is older than maxAge. Live sessions keep their heartbeat
// fresh, so only crashed leftovers go. Best-effort per entry: a dir
// that cannot be removed is logged and skipped, never fatal — the boot
// must not die because someone chmod'd a temp dir.
func Sweep(maxAge time.Duration) int {
	if maxAge <= 0 {
		maxAge = DefaultSweepAge
	}
	root := os.TempDir()
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0
	}
	now := time.Now()
	removed := 0
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || !strings.HasPrefix(name, DirPrefix) {
			continue
		}
		dir := filepath.Join(root, name)
		last := markTime(dir)
		if now.Sub(last) < maxAge {
			continue
		}
		if rerr := os.RemoveAll(dir); rerr != nil {
			slog.Warn("offline sweep: could not remove stale scratch dir",
				"dir", dir, "err", rerr.Error())
			continue
		}
		removed++
		slog.Info("offline sweep: removed stale scratch dir", "dir", dir,
			"last_mark", last.Format(time.RFC3339))
	}
	return removed
}

// markTime is a dir's liveness mark: the heartbeat file's mtime when it
// exists (fresh = alive), else the dir's own mtime.
func markTime(dir string) time.Time {
	if st, err := os.Stat(filepath.Join(dir, heartbeatFile)); err == nil {
		return st.ModTime()
	}
	if st, err := os.Stat(dir); err == nil {
		return st.ModTime()
	}
	return time.Now() // vanished mid-sweep: not ours to remove this pass
}

// BootOptions tunes one offline boot.
type BootOptions struct {
	// FormatID forces the import format (importfmt registry id); ""
	// sniffs the source like every other import lane.
	FormatID string
	// Progress, when set, rides importfmt's per-file callback (count,
	// bytes, current path) — the CLI renders it.
	Progress func(files int, bytes int64, current string)
	// MaxAttachmentBytes gates attachments (0 = no gate).
	MaxAttachmentBytes int64
	// NoSweep skips the boot-time stale sweep (tests with fabricated
	// dirs).
	NoSweep bool
}

// Scratch is one offline workspace: the temp dir (SQLite + blobs), the
// ingest service over it, and the run(s) the import landed. Close is
// the whole-story cleanup: heartbeat stops, DB closes, dir vanishes.
type Scratch struct {
	Dir     string
	DBPath  string
	Store   *storage.FS
	Svc     *ingest.Service
	Project string
	TestRun string
	Ref     string
	Counts  model.Counts
	Report  *importfmt.ImportReport

	dbh *db.DB
	hb  context.CancelFunc
}

// Boot ingests srcDir (an allure-results directory or an unpacked A2/A3
// report tree) into a fresh scratch workspace and finishes the run —
// the offline twin of the server's remote-import lane: the SAME
// streaming walk, the SAME idempotent IngestBatch path, the SAME
// implicit-batch finish. One process, zero network.
func Boot(ctx context.Context, srcDir string, opts BootOptions) (*Scratch, error) {
	if !opts.NoSweep {
		if n := Sweep(DefaultSweepAge); n > 0 {
			slog.Info("offline: swept stale scratch dirs", "count", n)
		}
	}
	dir, err := os.MkdirTemp("", DirPrefix)
	if err != nil {
		return nil, fmt.Errorf("offline: scratch dir: %w", err)
	}
	dbPath := filepath.Join(dir, "report.db")
	d, err := db.Open(ctx, "sqlite://"+dbPath)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, fmt.Errorf("offline: open scratch db: %w", err)
	}
	if err := d.Migrate(ctx); err != nil {
		_ = d.Close()
		_ = os.RemoveAll(dir)
		return nil, fmt.Errorf("offline: migrate scratch db: %w", err)
	}
	blobs := filepath.Join(dir, "blobs")
	// EPHEMERERAL storage (NewFSEphemeral): the scratch tree is removed
	// on exit, so per-object fsyncs buy nothing and cost minutes at 16k
	// results — same layout, same atomic rename, no crash durability for
	// a tree that dies with the process (the user's law is removal, not
	// durability).
	st, err := storage.NewFSEphemeral(blobs)
	if err != nil {
		_ = d.Close()
		_ = os.RemoveAll(dir)
		return nil, fmt.Errorf("offline: scratch storage: %w", err)
	}
	s := &Scratch{
		Dir:    dir,
		DBPath: dbPath,
		Store:  st,
		Svc: ingest.NewService(d, st, ingest.Options{
			AutoCreateProjects: true,
			Disk:               ops.NewChecker(blobs),
			DiskCapRatio:       config.Defaults().DiskCapRatio,
		}),
		Project: ProjectID,
		dbh:     d,
	}
	// The heartbeat: a touched-file liveness mark so a LATER boot's
	// sweep never reaps THIS session while it idles through a long
	// browse. Its lifetime is the SCRATCH's (Close ends it through
	// s.hb), not Boot's ingest context: the browse phase outlives the
	// ingest, and a caller's ingest budget must never bound it.
	hbCtx, cancel := context.WithCancel(context.Background())
	s.hb = cancel
	go s.heartbeat(hbCtx) //nolint:contextcheck // the heartbeat's lifetime is the scratch's own, ended by Scratch.Close (s.hb), never by Boot's ingest context: the browse phase outlives the ingest, and the callers' signal path cancels Boot's context, then runs the cleanup that closes the scratch (fix-lint-context, R-LC-4)

	if err := s.ingest(ctx, srcDir, opts); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

// heartbeat touches the mark file on a cadence until ctx ends. First
// touch is immediate — a just-booted dir must not look stale.
func (s *Scratch) heartbeat(ctx context.Context) {
	touch := func() {
		now := time.Now()
		if err := os.Chtimes(filepath.Join(s.Dir, heartbeatFile), now, now); err == nil {
			return
		}
		_ = os.WriteFile(filepath.Join(s.Dir, heartbeatFile), nil, 0o600)
	}
	touch()
	t := time.NewTicker(heartbeatEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			touch()
		}
	}
}

// ingest streams the source through the shared import pipeline into the
// scratch DB. Memory stays bounded at one batch (the same property the
// server's import job has); the walk never materializes the source.
func (s *Scratch) ingest(ctx context.Context, srcDir string, opts BootOptions) error {
	loc, err := importfmt.OpenLocal(srcDir, importfmt.Options{
		Progress:           opts.Progress,
		MaxAttachmentBytes: opts.MaxAttachmentBytes,
	})
	if err != nil {
		return err
	}
	defer func() { _ = loc.Close() }()
	reg := importfmt.NewRegistry()
	var f importfmt.Format
	if opts.FormatID != "" {
		gf, ok := reg.Get(opts.FormatID)
		if !ok {
			return fmt.Errorf("offline: unknown import format %q (registered: %s)",
				opts.FormatID, strings.Join(reg.IDs(), ", "))
		}
		f = gf
	} else if f, err = reg.Classify(ctx, loc); err != nil {
		return err
	}

	ref := offlineRef(srcDir)
	// Org via the project chain (slice 2: the scratch workspace's own
	// project — no principal exists in the offline lane).
	org, _, oerr := s.dbh.ProjectOrg(ctx, s.Project)
	if oerr != nil {
		return fmt.Errorf("offline: org resolution: %w", oerr)
	}
	var firstErr error
	sink := func(bctx context.Context, b *importfmt.StreamBatch) error {
		res, aerr := s.Svc.IngestBatch(bctx, org, ingest.BatchRequest{
			Project:     s.Project,
			ExternalRef: ref,
			Live:        true, // the finish is ours, after the last batch
			Source:      "offline:" + srcDir,
			Files:       b.Files,
		})
		if aerr != nil {
			firstErr = aerr
			return errors.New(aerr.Message)
		}
		if s.TestRun == "" {
			s.TestRun = res.TestRunID
		}
		s.Counts = res.Counts
		return nil
	}
	out, err := importfmt.StreamFormat(ctx, f, loc, importfmt.Options{
		Progress:           opts.Progress,
		MaxAttachmentBytes: opts.MaxAttachmentBytes,
	}, importfmt.StreamConfig{}, nil, sink)
	if err != nil {
		if firstErr != nil {
			return fmt.Errorf("offline: ingest: %s", firstErr.Error())
		}
		return fmt.Errorf("offline: import: %w", err)
	}
	s.Report = out.Report
	s.Ref = ref
	if s.TestRun == "" {
		return fmt.Errorf("offline: %s: the source yielded no batches (%d results)",
			f.ID(), out.Report.Results)
	}
	// Implicit-batch finish — the same normative finish a project-level
	// upload gets. Conflict (already finished) is success.
	if _, ferr := s.Svc.FinishTestRun(ctx, org, s.Project, s.TestRun, events.ReasonImplicitBatch, nil); ferr != nil && ferr.Status != http.StatusConflict {
		return fmt.Errorf("offline: finish: %s", ferr.Message)
	}
	slog.Info("offline: ingested", "source", srcDir, "format", f.ID(),
		"results", out.Report.Results, "attachments", out.Report.Attachments,
		"testrun", s.TestRun)
	return nil
}

// offlineRef derives the offline testrun's external ref from the source
// dir's base name (sanitized to the ref charset): the run row reads
// "offline/<name>" in every list surface.
func offlineRef(srcDir string) string {
	base := filepath.Base(filepath.Clean(srcDir))
	var b strings.Builder
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	name := strings.Trim(b.String(), "-.")
	if name == "" {
		name = "report"
	}
	return "offline/" + name
}

// Close tears the workspace down completely: heartbeat stops, DB
// closes, the whole scratch dir is removed. Safe to call twice; the
// second call is a no-op (RemoveAll of a missing dir).
func (s *Scratch) Close() error {
	if s.hb != nil {
		s.hb()
	}
	var err error
	if s.dbh != nil {
		err = s.dbh.Close()
		s.dbh = nil
	}
	if rerr := os.RemoveAll(s.Dir); rerr != nil && err == nil {
		err = rerr
	}
	return err
}

// Listener is the ephemeral offline server: the FULL Testorama server
// (embedded SPA + public v1 API + report mounts) on a kernel-picked
// loopback port. "No server" is the user-facing law — no setup, no
// config, nothing listening that outlives the process; internally the
// same Handler the deployed server runs, so the TUI and the web render
// through the identical surface with zero drift. Close closes the
// Testorama server too (add-full-server-close R-F2): this is the stop
// path's place for its teardown, ordered before the scratch database by
// the callers' own LIFO (ln.Close before scratch.Close).
type Listener struct {
	Base string // http://127.0.0.1:<port>
	// server is the Testorama server behind hs — its planes (the jobs
	// registry, the live tailer, the triage consumer, the tracker plane,
	// the hostless plugin plane, the tus pool) end at Close; hs serves
	// its Handler.
	server *server.Server
	hs     *http.Server
	ln     net.Listener
}

// Listen boots the ephemeral server on 127.0.0.1 with a random port under
// ctx and starts serving. Close shuts it down gracefully and closes the
// server. The socket is bound via server.ListenTCP BEFORE the server is
// built (add-full-server-close R-F2; fix-guards-complete-legible): a
// cancelled or nil ctx refuses the bind immediately before bind(2) and
// leaves no server behind to close.
func (s *Scratch) Listen(ctx context.Context) (*Listener, error) {
	cfg := config.Defaults()
	cfg.Addr = "127.0.0.1:0"
	cfg.DBURL = "sqlite://" + s.DBPath
	cfg.StorageURL = "fs://" + filepath.Join(s.Dir, "blobs")
	ln, err := server.ListenTCP(ctx, cfg.Addr)
	if err != nil {
		return nil, fmt.Errorf("offline: listen: %w", err)
	}
	srv := server.New(cfg, s.dbHandle(), s.Store, s.Svc, ops.NewChecker(filepath.Join(s.Dir, "blobs"))) //nolint:contextcheck // server.New owns its own lifecycle closed by Listener.Close (l.server.Close); ctx bounds the TCP bind only and New takes no context (fix-lint-context, R-LC-4)
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = hs.Serve(ln) }()
	return &Listener{Base: "http://" + ln.Addr().String(), server: srv, hs: hs, ln: ln}, nil
}

// Close gracefully shuts the listener down (bounded wait), then closes
// the Testorama server, then the socket. The server's Close runs AFTER
// the http.Server's Shutdown and BEFORE the socket closes
// (add-full-server-close R-F2): its planes settle — bounded, at most
// 37 s worst case (the shutdown grace for accepted batches, the tus drain,
// the detached ingests, the plugin plane and the analytics loop, then the
// access recorder's final flush), milliseconds healthy — while the scratch database is still
// open (the callers' LIFO runs this before scratch.Close), instead of
// ticking against a closed database until the process exits.
func (l *Listener) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := l.hs.Shutdown(ctx)
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	l.server.Close() // the Testorama server: the planes settle (bounded, 37 s worst case)
	// The http.Server's Shutdown above already closed the listener, so its
	// close here is the idempotent case (a Listener whose hs never served,
	// or a second Close), not an error to hand the caller.
	if cerr := l.ln.Close(); cerr != nil && !errors.Is(cerr, net.ErrClosed) && err == nil {
		err = cerr
	}
	return err
}

// dbHandle exposes the open DB for server construction (nil after
// Close — Listen after Close is a programming error).
func (s *Scratch) dbHandle() *db.DB { return s.dbh }

// CountsJSON is a tiny convenience for commands that print the landed
// counters (kept here so the JSON shape is defined once).
func (s *Scratch) CountsJSON() json.RawMessage {
	b, _ := json.Marshal(s.Counts)
	return b
}
