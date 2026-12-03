package importfmt

// pluginadapt.go — the plugin-format seam (openspec:
// add-plugin-platform): importfmt.Format adapters over the host's
// provider:results.format plugins.
//
// DETECTION ORDER (review round 1): core formats first (the registry's
// own order — a report root also lists files that could look like loose
// entries), THEN plugins by declared priority (higher first), equal
// priority by plugin id. When several plugins claim a source the
// HIGHEST confidence wins and a confidence TIE is an error — never
// silent first-wins.
//
// PLUGIN-DOWN LAW: a format whose plugin is down keeps its adapter but
// every operation surfaces plugin.ErrFormatUnavailable (the distinct
// "format plugin X unavailable" — mapped to 503 by the API layer);
// classification ABORTS on it, never falls through to another format,
// never silently skips.
//
// CLAIM CHECK: the wire carries small JSON; the source is STAGED to a
// local directory (bounded by the import caps) once per classify/import,
// format.convert writes native allure-results into the host-validated
// scratch dir, and the Emitter ingests the scratch files as batches.
// Local-directory locations pass through without copying; remote and
// archive sources pay one staging pass (the same fetch caps the import
// would pay; core formats that match first never stage).

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/plugin"
)

// PluginHost is the host surface the adapter consumes (implemented by
// *plugin.Host; the narrow interface keeps the seam testable).
type PluginHost interface {
	FormatRegistrations() []plugin.FormatRegistration
}

// SpawnCLIPlugins spawns every plugin under root and attaches its
// format registrations to reg — the `testo` CLI's path to the SAME
// protocol plugins the server runs (openspec add-plugin-platform:
// the CLI spawns plugins; it carries NO frozen converter copy — a
// quiet trust-tier violation). The caller owns the returned host's
// lifetime (Stop when the import finishes). A missing root returns
// (nil, nil): the CLI degrades to core formats, and a plugin format
// asked for by --import-format then answers the distinct
// unavailable-style unknown-format error (junit/OTR ride plugins).
func SpawnCLIPlugins(ctx context.Context, reg *Registry, root string, opts PluginFormatOptions) (*plugin.Host, error) {
	if root == "" {
		return nil, nil
	}
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		return nil, nil // no bundled plugins: core formats only
	}
	h := plugin.NewHost(plugin.Options{Enabled: true, Dir: root}, nil, nil)
	if err := h.Load(ctx); err != nil {
		return nil, fmt.Errorf("cli plugins: %w", err)
	}
	if err := h.Start(ctx); err != nil {
		return nil, fmt.Errorf("cli plugins: %w", err)
	}
	if err := AttachPluginFormats(ctx, reg, h, opts); err != nil {
		h.Stop(ctx)
		return nil, fmt.Errorf("cli plugins: %w", err)
	}
	return h, nil
}

// PluginFormatOptions tunes the adapter (zero values = defaults).
type PluginFormatOptions struct {
	// Progress, when set, receives convert progress (files converted).
	Progress func(done, total int)
}

// AttachPluginFormats wires every plugin-served format into reg.
// Registrations are ordered by priority (desc) then plugin id then
// format id — the declared detection order. Duplicate format ids are
// rejected (plugin formats and core formats share one namespace).
func AttachPluginFormats(ctx context.Context, reg *Registry, host PluginHost, opts PluginFormatOptions) error {
	if host == nil || reg == nil {
		return nil
	}
	regs := host.FormatRegistrations()
	if len(regs) == 0 {
		return nil
	}
	sort.SliceStable(regs, func(i, j int) bool {
		a, b := regs[i], regs[j]
		if a.Descriptor.Priority != b.Descriptor.Priority {
			return a.Descriptor.Priority > b.Descriptor.Priority
		}
		if a.PluginID != b.PluginID {
			return a.PluginID < b.PluginID
		}
		return a.Descriptor.ID < b.Descriptor.ID
	})
	set := &pluginFormatSet{regs: regs, opts: opts}
	for _, r := range regs {
		f := &pluginFormat{set: set, reg: r}
		if err := reg.registerPlugin(f); err != nil {
			return err
		}
		set.adapters = append(set.adapters, f)
	}
	reg.setPluginClassify(set.classify)
	return nil
}

// pluginFormatSet owns the cross-plugin classification rules.
type pluginFormatSet struct {
	regs     []plugin.FormatRegistration
	opts     PluginFormatOptions
	adapters []*pluginFormat
}

// ClassificationTieError: two plugins claimed the source with the same
// top confidence — never silent first-wins.
type ClassificationTieError struct {
	URL        string
	Confidence float64
	Claims     []string // "format@plugin confidence"
}

func (e *ClassificationTieError) Error() string {
	return fmt.Sprintf("cannot classify %s: plugin formats tied at confidence %v: %s",
		e.URL, e.Confidence, strings.Join(e.Claims, ", "))
}

// classify runs the plugin detection phase (the registry calls this
// AFTER its core formats did not match). The location is staged ONCE;
// every plugin format is asked; a down plugin or a failing detect
// ABORTS (the distinct error surfaces — never a silent skip).
//
// The winner is returned as a PER-CALL bound adapter carrying the
// staging: the shared registry adapters are never mutated (concurrent
// imports must never see each other's stage — the cross-project mix-up
// the review round caught), and the staging is RELEASED on every path:
// here for no-claim/tie/error/down-plugin, and by the bound adapter's
// Import/StreamImport once the convert has consumed it.
func (s *pluginFormatSet) classify(ctx context.Context, loc *Location, opts Options) (Format, error) {
	stage, err := stageLocation(ctx, loc, opts)
	if err != nil {
		return nil, err
	}
	// claim carries the claimant's index into s.regs (NOT its index in
	// claims — the tie error must name the right plugin).
	type claim struct {
		regIdx     int
		confidence float64
	}
	var claims []claim
	for i, r := range s.regs {
		if ctx.Err() != nil {
			stage.release()
			return nil, ctx.Err()
		}
		if r.Provider == nil {
			// The distinct unavailable error, verbatim (503 semantics).
			stage.release()
			return nil, &plugin.FormatUnavailableError{
				FormatID: r.Descriptor.ID, PluginID: r.PluginID,
				State: r.State, LastErr: fmt.Sprintf("plugin state %s while classifying", r.State),
			}
		}
		det, derr := r.Provider.Detect(ctx, r.Descriptor.ID, stage.path)
		if derr != nil {
			stage.release()
			return nil, fmt.Errorf("importfmt: format %s (plugin %s): detection failed: %w",
				r.Descriptor.ID, r.PluginID, derr)
		}
		if det.Detected {
			claims = append(claims, claim{regIdx: i, confidence: det.Confidence})
		}
	}
	if len(claims) == 0 {
		stage.release()
		return nil, &ClassifyError{
			URL: loc.URL.String(), Probes: loc.Probes,
			FormatsTried: []string{"plugin formats: no claims (staged " + stage.path + ")"},
		}
	}
	// Highest confidence wins; a tie is an error.
	best := 0
	for i := 1; i < len(claims); i++ {
		if claims[i].confidence > claims[best].confidence {
			best = i
		}
	}
	var tied []string
	for _, c := range claims {
		if c.confidence == claims[best].confidence {
			tied = append(tied, fmt.Sprintf("%s@%s %v",
				s.regs[c.regIdx].Descriptor.ID, s.regs[c.regIdx].PluginID, c.confidence))
		}
	}
	if len(tied) > 1 {
		stage.release()
		return nil, &ClassificationTieError{URL: loc.URL.String(), Confidence: claims[best].confidence, Claims: tied}
	}
	return &boundFormat{pluginFormat: s.adapters[claims[best].regIdx], stage: stage}, nil
}

// boundFormat is one classify call's winner: the shared adapter plus
// the PER-CALL staging (released when the convert consumed it).
type boundFormat struct {
	*pluginFormat
	stage *stagedSource
}

// Import implements Format over the classify-bound staging.
func (b *boundFormat) Import(ctx context.Context, loc *Location, opts Options) (*Output, error) {
	return b.importStaged(ctx, loc, opts, b.stage)
}

// StreamImport implements StreamingFormat over the classify-bound staging.
func (b *boundFormat) StreamImport(ctx context.Context, loc *Location, opts Options, _ StreamConfig, em *Emitter) (*Output, error) {
	return b.streamStaged(ctx, loc, opts, em, b.stage)
}

// pluginFormat adapts one plugin format registration to importfmt.Format.
// The SHARED instances live in the registry lookup namespace (forced
// --format imports; they stage per call); classify winners get a
// per-call boundFormat wrapper instead (never a mutated shared one).
type pluginFormat struct {
	set *pluginFormatSet
	reg plugin.FormatRegistration
}

// ID implements Format.
func (f *pluginFormat) ID() string { return f.reg.Descriptor.ID }

func (f *pluginFormat) provider() (plugin.FormatProvider, error) {
	if f.reg.Provider == nil {
		return nil, &plugin.FormatUnavailableError{
			FormatID: f.reg.Descriptor.ID, PluginID: f.reg.PluginID, State: f.reg.State,
		}
	}
	return f.reg.Provider, nil
}

// Sniff implements Format: plugin formats classify as a SET (all
// plugins asked, confidence wins, ties error). The first plugin format
// the registry asks therefore runs the set classification and reports
// whether the WINNER is itself. A down plugin aborts here — never a
// silent skip.
func (f *pluginFormat) Sniff(ctx context.Context, loc *Location) (bool, error) {
	// The set-classify path is driven by Registry.Classify (which owns
	// the loc/options). A direct Sniff (forced-format callers probing)
	// runs the bounded single-format detect over a staged copy.
	stage, err := stageLocation(ctx, loc, loc.opts)
	if err != nil {
		return false, err
	}
	defer stage.release()
	p, perr := f.provider()
	if perr != nil {
		return false, perr
	}
	det, derr := p.Detect(ctx, f.reg.Descriptor.ID, stage.path)
	if derr != nil {
		return false, derr
	}
	return det.Detected, nil
}

// Import implements Format (whole-batch through the collector).
func (f *pluginFormat) Import(ctx context.Context, loc *Location, opts Options) (*Output, error) {
	rep := &ImportReport{Format: f.ID()}
	col := NewCollector()
	em := NewEmitter(ctx, opts, CollectorOptions(), col.Sink, rep, nil)
	out, err := f.streamStaged(ctx, loc, opts, em, nil)
	if err != nil {
		return nil, err
	}
	if cerr := em.Close(); cerr != nil {
		return nil, cerr
	}
	out.Files = col.Files()
	return out, nil
}

// StreamImport implements StreamingFormat.
func (f *pluginFormat) StreamImport(ctx context.Context, loc *Location, opts Options, _ StreamConfig, em *Emitter) (*Output, error) {
	return f.streamStaged(ctx, loc, opts, em, nil)
}

// importStaged is Import over an externally supplied (classify-bound)
// staging; the staging is released when the stream consumed it.
func (f *pluginFormat) importStaged(ctx context.Context, loc *Location, opts Options, stage *stagedSource) (*Output, error) {
	rep := &ImportReport{Format: f.ID()}
	col := NewCollector()
	em := NewEmitter(ctx, opts, CollectorOptions(), col.Sink, rep, nil)
	out, err := f.streamStaged(ctx, loc, opts, em, stage)
	if err != nil {
		return nil, err
	}
	if cerr := em.Close(); cerr != nil {
		return nil, cerr
	}
	out.Files = col.Files()
	return out, nil
}

// streamStaged stages (unless a classify-bound staging is handed in),
// converts, and emits every validated scratch file through the
// emitter. The staging — fresh or bound — is released when done.
func (f *pluginFormat) streamStaged(ctx context.Context, loc *Location, opts Options, em *Emitter, stage *stagedSource) (*Output, error) {
	p, perr := f.provider()
	if perr != nil {
		if stage != nil {
			stage.release()
		}
		return nil, perr
	}
	if stage == nil {
		st, err := stageLocation(ctx, loc, opts)
		if err != nil {
			return nil, err
		}
		stage = st
	}
	defer stage.release()
	out, err := p.Convert(ctx, f.reg.Descriptor.ID, stage.path)
	if err != nil {
		return nil, err
	}
	defer out.Release()
	rep := em.Report()
	if rep == nil {
		rep = &ImportReport{Format: f.ID()}
	}
	for _, w := range out.Summary.Warnings {
		rep.addWarning("%s: %s", f.ID(), w)
	}
	total := len(out.Files)
	for i, name := range out.Files {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// Resume: deterministic scratch names mean an already-landed
		// file's key matches across runs — skip before reading.
		if em.Skip(name) {
			continue
		}
		data, rerr := out.ReadFile(name)
		if rerr != nil {
			return nil, fmt.Errorf("importfmt: %s: reading converted output %s: %w", f.ID(), name, rerr)
		}
		if err := em.Add(name, ingest.FileInput{Name: name, Content: data}); err != nil {
			return nil, err
		}
		if strings.HasSuffix(name, "-result.json") {
			rep.Results++
		}
		if f.set.opts.Progress != nil && (i%50 == 0 || i == total-1) {
			f.set.opts.Progress(i+1, total)
		}
	}
	return &Output{Report: rep, SourceURL: loc.URL.String()}, nil
}

// --- staging --------------------------------------------------------------------

// stagedSource is one local materialization of a Location (remote
// sources fetched to disk under the import caps; local directories
// passed through without copying).
type stagedSource struct {
	path    string
	release func()
}

// stageLocation materializes loc as a local directory path. Local-dir
// locations wrap their root (no copy); everything else walks and
// fetches under the Options caps (MaxFiles/MaxTotalBytes/MaxFileBytes).
func stageLocation(ctx context.Context, loc *Location, opts Options) (*stagedSource, error) {
	opts = opts.withDefaults()
	if loc.Kind == KindLocalDir {
		return &stagedSource{path: localRoot(loc), release: func() {}}, nil
	}
	dir, err := os.MkdirTemp("", "testorama-plugin-stage-*")
	if err != nil {
		return nil, fmt.Errorf("importfmt: stage: %w", err)
	}
	released := false
	rel := func() {
		if !released {
			released = true
			_ = os.RemoveAll(dir)
		}
	}
	var files int
	var total int64
	werr := loc.Walk(ctx, "", func(fi FileInfo) error {
		if fi.IsDir {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		files++
		if files > opts.MaxFiles {
			return fmt.Errorf("%w (staging: %d > %d)", ErrTooManyFiles, files, opts.MaxFiles)
		}
		rc, _, oerr := loc.OpenFile(ctx, fi.Path)
		if oerr != nil {
			return oerr
		}
		defer rc.Close()
		dst := filepath.Join(dir, filepath.FromSlash(fi.Path))
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			return err
		}
		n, cerr := copyBounded(rc, dst, fi.Path, opts.MaxFileBytes)
		if cerr != nil {
			return cerr
		}
		total += n
		if total > opts.MaxTotalBytes {
			return fmt.Errorf("%w (staging: %d > %d)", ErrTooManyBytes, total, opts.MaxTotalBytes)
		}
		return nil
	})
	if werr != nil {
		rel()
		if isMissing(werr) {
			return nil, werr
		}
		return nil, fmt.Errorf("importfmt: stage %s: %w", loc.URL, werr)
	}
	return &stagedSource{path: dir, release: rel}, nil
}

// copyBounded copies one file enforcing the single-file cap.
func copyBounded(r io.Reader, dst, name string, cap int64) (int64, error) {
	f, err := os.Create(dst) //nolint:gosec // G304: dst is the staging directory (an os.MkdirTemp under the process's temp dir) joined with fi.Path, a name Location.List re-verified through safeRel at the fetcher boundary before the Walk handed it over (no absolute path, no .. segment, no backslash: TestOpenFileRejectsUnsafePaths, TestHostileArchiveEntriesNeverOpenable) (fix-lint-gosec, R-LG-4)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n, err := io.Copy(f, io.LimitReader(r, cap+1))
	if err != nil {
		return n, fmt.Errorf("%s: %w", name, err)
	}
	if n > cap {
		return n, fmt.Errorf("%s: %w (%d > %d)", name, ErrFileTooLarge, n, cap)
	}
	return n, nil
}

// localRoot extracts a local-dir location's filesystem root.
func localRoot(loc *Location) string {
	if loc.URL != nil && loc.URL.Scheme == "file" {
		return filepath.FromSlash(loc.URL.Path)
	}
	return "."
}
