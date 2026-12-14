package plugin

// format.go — the host side of format conversion (openspec:
// add-plugin-platform): the provider:results.format capability's hook
// surface plus the claim-check orchestration.
//
// CONTROL PLANE / DATA PLANE SPLIT: format.convert's wire result is a
// SMALL JSON summary (counts, warnings, checksums). The batch itself
// rides the FILESYSTEM: the host creates a per-call scratch directory,
// the plugin writes a native allure-results layout into it, the host
// validates that layout adversarially (scratch.go) and hands the caller
// the validated file set for Emitter/batch ingest. The host deletes the
// scratch dir when the caller releases the outcome.
//
// OPERATIONAL RULES (review round 1):
//   - format.convert runs on a LARGE budget (DefaultConvertTimeout, not
//     DefaultCallTimeout); plugin progress notifications reset the
//     deadline; a host cancel notification aborts. A slow healthy
//     convert never trips the hang breaker — only silence does.
//   - a down/crashed plugin surfaces as FormatUnavailableError (503
//     semantics), never a generic unknown-format, never fallthrough.
//   - scratchDir is per-call, host-created, host-cleaned; the host
//     validates layout, size + file-count caps, rejects symlinks and
//     schema-validates every *-result.json before ingest.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// Format-provider budgets and scratch caps (Options override; see
// host.go). The convert budget is deliberately huge — a big JUnit/OTR
// tree converts for many minutes; the hang breaker must not fire on a
// healthy run, and PROGRESS, not elapsed time, is the liveness signal.
const (
	DefaultConvertTimeout = 15 * time.Minute
	DefaultDetectTimeout  = 10 * time.Second
	// DefaultDetectReadBytes bounds one format.detect probe read
	// (mirrors the importfmt sniff bound: 64 KiB is enough to see any
	// root element that ever mattered).
	DefaultDetectReadBytes = 64 << 10
	// Scratch output caps (adversarial plugin defense): counts and sizes
	// a hostile plugin may not exceed in one convert.
	DefaultScratchMaxFiles      = 200_000
	DefaultScratchMaxFileBytes  = 512 << 20 // one file (huge attachments)
	DefaultScratchMaxTotalBytes = 8 << 30   // whole output (matches MaxTotalBytes default)
)

// NegotiatedAtLeast reports whether a negotiated plugin API version is
// at least min (string forms; both must parse).
func NegotiatedAtLeast(negotiated, min string) bool {
	n, err := parseSemver(negotiated)
	if err != nil {
		return false
	}
	m, err := parseSemver(min)
	if err != nil {
		return false
	}
	return n.compare(m) >= 0
}

// FormatProvider is one running plugin's format surface (the host-side
// hook, like Transform/IssueTemplate). A plugin serving several formats
// exposes one provider whose Describe lists them all; Detect/Convert
// name the format explicitly.
type FormatProvider interface {
	// ID is the plugin id.
	ID() string
	// Describe returns the formats this plugin serves.
	Describe(ctx context.Context) ([]FormatDescriptor, error)
	// Detect classifies one local path (file or directory) for formatID.
	Detect(ctx context.Context, formatID, path string) (FormatDetectResult, error)
	// Convert converts path into a NATIVE allure-results layout and
	// returns the validated outcome. The caller MUST call
	// outcome.Release when done (the scratch dir is host-cleaned).
	Convert(ctx context.Context, formatID, path string) (*ConvertOutcome, error)
}

// ConvertOutcome is one validated convert: the summary from the wire
// plus the scratch dir the caller reads the batch from. Files are the
// validated, checksum-verified, FLAT allure-results file names.
type ConvertOutcome struct {
	PluginID string
	FormatID string
	Summary  FormatConvertResult
	// Dir is the scratch directory (native allure-results layout,
	// validated). Valid until Release.
	Dir string
	// Files are the file names inside Dir (slash-free, flat), sorted.
	Files []string
	// Sizes maps each file name to its byte size.
	Sizes map[string]int64
	// Release removes the scratch dir. Idempotent.
	Release func()
}

// ReadFile returns one scratch file's bytes (name from Files). The
// plugin process is STILL ALIVE and shares the filesystem, so this
// revalidates before reading: the file must still be a regular file
// (not a swapped-in symlink or device) and no larger than the size
// recorded at validation time (a post-validation rewrite of the
// same name must not smuggle unvalidated bytes past the caps).
func (o *ConvertOutcome) ReadFile(name string) ([]byte, error) {
	if !o.validName(name) {
		return nil, fmt.Errorf("plugin: scratch file %q is not in the validated set", name)
	}
	fi, err := os.Lstat(filepath.Join(o.Dir, name))
	if err != nil {
		return nil, fmt.Errorf("plugin: scratch file %s vanished: %w", name, err)
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("plugin: scratch file %s is no longer a regular file (mode %s)", name, fi.Mode())
	}
	if fi.Size() > o.Sizes[name] {
		return nil, fmt.Errorf("plugin: scratch file %s grew after validation (%d > %d bytes)", name, fi.Size(), o.Sizes[name])
	}
	return os.ReadFile(filepath.Join(o.Dir, name)) //nolint:gosec // name is validated against the adversarially-checked scratch set (validName) and Dir is the host-private scratch
}

// validName checks membership in the validated set.
func (o *ConvertOutcome) validName(name string) bool {
	for _, f := range o.Files {
		if f == name {
			return true
		}
	}
	return false
}

// formatProvider adapts one running pluginState to FormatProvider.
type formatProvider struct {
	p *pluginState
}

func (f formatProvider) ID() string { return f.p.manifest.ID }

func (f formatProvider) Describe(ctx context.Context) ([]FormatDescriptor, error) {
	if f.p.curState() != StateRunning {
		return nil, f.p.formatUnavailableError()
	}
	raw, err := f.p.callHook(ctx, MethodFormatDescribe, map[string]any{})
	if err != nil {
		return nil, err
	}
	var out formatDescribeResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, &ProtocolError{PluginID: f.ID(), Detail: fmt.Sprintf("%s result is not valid JSON: %v", MethodFormatDescribe, err)}
	}
	return out.Formats, nil
}

func (f formatProvider) Detect(ctx context.Context, formatID, path string) (FormatDetectResult, error) {
	if f.p.curState() != StateRunning {
		return FormatDetectResult{}, f.p.formatUnavailableError()
	}
	if !f.p.servesFormat(formatID) {
		return FormatDetectResult{}, &ProtocolError{PluginID: f.ID(), Detail: fmt.Sprintf("format %q is not served by this plugin", formatID)}
	}
	params := FormatDetectParams{Format: formatID, Path: path, MaxReadBytes: DefaultDetectReadBytes}
	raw, err := f.p.callMethod(ctx, MethodFormatDetect, params, f.p.detectTimeout())
	if err != nil {
		return FormatDetectResult{}, err
	}
	var out FormatDetectResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return FormatDetectResult{}, &ProtocolError{PluginID: f.ID(), Detail: fmt.Sprintf("%s result is not valid JSON: %v", MethodFormatDetect, err)}
	}
	if out.Detected && (out.Confidence < 0 || out.Confidence > 1) {
		return FormatDetectResult{}, &ProtocolError{PluginID: f.ID(), Detail: fmt.Sprintf("%s returned confidence %v outside [0,1]", MethodFormatDetect, out.Confidence)}
	}
	return out, nil
}

// Convert runs one claim-check convert: scratch dir → longCall with a
// progress-resettable deadline → adversarial validation → outcome.
func (f formatProvider) Convert(ctx context.Context, formatID, path string) (*ConvertOutcome, error) {
	if f.p.curState() != StateRunning {
		return nil, f.p.formatUnavailableError()
	}
	if !f.p.servesFormat(formatID) {
		return nil, &ProtocolError{PluginID: f.ID(), Detail: fmt.Sprintf("format %q is not served by this plugin", formatID)}
	}
	// A deliberate stop has begun (design 2.1): refused before a scratch
	// dir is made, like every other call surface. The gate repeats at the
	// write below: the mark may land in between, and a call written then
	// would come back ErrStopped (counted toward nothing) — the second
	// gate spares the write (F-10 pins it).
	if _, st, stopping := f.p.stopGate(); stopping {
		return nil, f.p.refusedWithoutProcess(MethodFormatConvert, st, true)
	}
	if hook := convertBetweenGates.Load(); hook != nil {
		(*hook)()
	}
	h := f.p.host
	scratch, err := os.MkdirTemp("", "testorama-plugin-convert-*")
	if err != nil {
		return nil, fmt.Errorf("plugin %s: scratch dir: %w", f.ID(), err)
	}
	// MkdirTemp yields 0700: the scratch dir is host-private; the
	// plugin process runs as the same OS user in v1 (shared-filesystem
	// assumption) but nothing else on the box should wander in.
	var releaseOnce sync.Once
	release := func() {
		releaseOnce.Do(func() { _ = os.RemoveAll(scratch) })
	}
	out, err := func() (*ConvertOutcome, error) {
		// The gate again, at the write: the mark may have landed since.
		pr, st, stopping := f.p.stopGate()
		if stopping {
			release()
			return nil, f.p.refusedWithoutProcess(MethodFormatConvert, st, true)
		}
		if pr == nil {
			release()
			return nil, f.p.formatUnavailableError()
		}
		raw, err := pr.longCall(ctx, MethodFormatConvert, FormatConvertParams{
			Format: formatID, Path: path, ScratchDir: scratch,
		}, f.p.convertTimeout())
		if err != nil {
			release()
			// The hang breaker feeds from EVERY timed-out call, convert
			// included: a plugin that goes silent three converts in a row
			// is disabled like any hook-hanger (only the CALLER's own
			// cancellation is not the plugin's fault).
			var te *TimeoutError
			if errors.As(err, &te) {
				f.p.breakOnTimeout(pr, te)
			}
			return nil, err
		}
		f.p.resetTimeoutStreak() // a healthy convert clears the hang streak
		var summary FormatConvertResult
		if err := json.Unmarshal(raw, &summary); err != nil {
			release()
			return nil, &ProtocolError{PluginID: f.ID(), Detail: fmt.Sprintf("%s result is not valid JSON: %v", MethodFormatConvert, err)}
		}
		files, sizes, verr := validateScratch(scratch, &summary, h.opts.ScratchMaxFiles, h.opts.ScratchMaxFileBytes, h.opts.ScratchMaxTotalBytes)
		if verr != nil {
			release()
			h.audit(AuditFormatRejected, f.ID(), string(StateRunning), string(StateRunning),
				fmt.Sprintf("format %s: %v", formatID, verr))
			return nil, verr
		}
		if summary.Results == 0 {
			release()
			return nil, &ProtocolError{PluginID: f.ID(), Detail: fmt.Sprintf("format.convert produced no results for %s (the format did not match the source?)", path)}
		}
		return &ConvertOutcome{
			PluginID: f.ID(),
			FormatID: formatID,
			Summary:  summary,
			Dir:      scratch,
			Files:    files,
			Sizes:    sizes,
			Release:  release,
		}, nil
	}()
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FormatRegistration is one format a plugin serves, with the plugin's
// CURRENT state — the discovery surface. A format whose plugin is down
// keeps its registration (the operator can see it) but its provider is
// nil: callers must surface FormatUnavailableError (503), never
// fallthrough to another format and never a silent skip.
type FormatRegistration struct {
	PluginID   string
	Descriptor FormatDescriptor
	State      State
	Provider   FormatProvider // nil when the plugin is not running
}

// FormatRegistrations returns every format served by every LOADED
// plugin (any state), plugin id then format id order. Detection ORDER
// is the caller's contract: core formats first, then plugins by
// descriptor priority (higher first), equal priority by plugin id.
func (h *Host) FormatRegistrations() []FormatRegistration {
	groups := collect(h, func(p *pluginState) bool {
		return p.manifest.HasCapability(CapResultsFormat)
	}, func(p *pluginState) []FormatRegistration {
		p.mu.Lock()
		descs := append([]FormatDescriptor(nil), p.descriptors...)
		legacy := append([]ImportFormat(nil), p.formats...)
		p.mu.Unlock()
		st := p.curState()
		var out []FormatRegistration
		if len(descs) > 0 {
			for _, d := range descs {
				out = append(out, FormatRegistration{PluginID: p.manifest.ID, Descriptor: d, State: st,
					Provider: h.providerFor(p, st)})
			}
			return out
		}
		// 1.0.x plugins: descriptors unknown (id/name only); priority 0.
		for _, f := range legacy {
			out = append(out, FormatRegistration{
				PluginID:   p.manifest.ID,
				Descriptor: FormatDescriptor{ID: f.ID, Name: f.Name},
				State:      st,
				Provider:   h.providerFor(p, st),
			})
		}
		// Never started (or crashed before registration): the MANIFEST's
		// load-time formats: declaration keeps the format discoverable —
		// a down plugin's formats surface the distinct unavailable error,
		// never a silent skip (review round 1).
		if len(out) == 0 {
			for _, fid := range p.manifest.Formats {
				out = append(out, FormatRegistration{
					PluginID:   p.manifest.ID,
					Descriptor: FormatDescriptor{ID: fid},
					State:      st,
					Provider:   h.providerFor(p, st),
				})
			}
		}
		return out
	})
	var out []FormatRegistration
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

// providerFor returns the provider adapter when the plugin is running.
func (h *Host) providerFor(p *pluginState, st State) FormatProvider {
	if st != StateRunning {
		return nil
	}
	return formatProvider{p: p}
}

// FormatProviders returns the running format providers, plugin id order.
func (h *Host) FormatProviders() []FormatProvider {
	return collect(h, func(p *pluginState) bool {
		return p.curState() == StateRunning && p.manifest.HasCapability(CapResultsFormat)
	}, func(p *pluginState) FormatProvider { return formatProvider{p: p} })
}

// --- pluginState helpers -------------------------------------------------------

func (p *pluginState) setDescriptors(d []FormatDescriptor) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.descriptors = d
}

func (p *pluginState) setNegotiated(api string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.negotiated = api
}

// negotiatedAPI returns the handshake-agreed plugin API version (""
// for 1.0.0-era plugins that predate the field).
func (p *pluginState) negotiatedAPI() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.negotiated
}

// servesFormat reports whether the plugin's registered descriptors
// include formatID.
func (p *pluginState) servesFormat(formatID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, d := range p.descriptors {
		if d.ID == formatID {
			return true
		}
	}
	for _, f := range p.formats {
		if f.ID == formatID {
			return true
		}
	}
	return false
}

// formatUnavailableError renders the distinct down-plugin error.
func (p *pluginState) formatUnavailableError() error {
	st := p.curState()
	err := &FormatUnavailableError{PluginID: p.manifest.ID, State: st, LastErr: p.errDetail()}
	// Name a served format so callers can map format→plugin→503: the
	// registration-time descriptors first, then the legacy shapes, then
	// the manifest's load-time declaration (a never-started plugin).
	p.mu.Lock()
	for _, d := range p.descriptors {
		err.FormatID = d.ID
		break
	}
	if err.FormatID == "" {
		for _, f := range p.formats {
			err.FormatID = f.ID
			break
		}
	}
	p.mu.Unlock()
	if err.FormatID == "" {
		for _, f := range p.manifest.Formats {
			err.FormatID = f
			break
		}
	}
	return err
}

// convertTimeout resolves the convert budget. The HOST's convert
// budget applies unconditionally: a per-plugin generic Timeout pins
// short calls (hooks, detect), never convert — an operator capping a
// plugin at 5 s must not silently break its 10-minute converts. The
// convert budget is host-wide (Options.ConvertTimeout) by design.
func (p *pluginState) convertTimeout() time.Duration {
	return p.host.opts.ConvertTimeout
}

// convertBetweenGates is a TEST hook: called between Convert's two
// stopping gates (the one before its scratch dir and the one at the
// write), so a test can land the mark in the window the second gate
// narrows. Nil in production; atomic because a test clears it while a
// convert may be running.
var convertBetweenGates atomic.Pointer[func()]

// detectTimeout resolves the detect budget.
func (p *pluginState) detectTimeout() time.Duration {
	return p.host.opts.DetectTimeout
}

// callMethod is callHook with an explicit per-method budget (detect /
// convert semantics; see format.go's operational rules). Only a
// timeout of the call's OWN budget feeds the hang breaker: a caller
// whose outer context expired earlier is a cancellation, not a hang.
func (p *pluginState) callMethod(ctx context.Context, method string, params any, budget time.Duration) (json.RawMessage, error) {
	pr, st, stopping := p.stopGate()
	if pr == nil || stopping {
		// Refused before any write, like callHook: never ErrPluginDead.
		return nil, p.refusedWithoutProcess(method, st, stopping)
	}
	callCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	raw, err := pr.call(callCtx, method, params)
	if err != nil {
		if isOwnDeadline(err, ctx, callCtx) {
			te := &TimeoutError{PluginID: p.manifest.ID, Method: method, Timeout: budget}
			p.breakOnTimeout(pr, te)
			return nil, te
		}
		return nil, err
	}
	p.resetTimeoutStreak()
	return raw, nil
}

// isOwnDeadline reports whether err is a deadline failure that belongs
// to the call's own budget: a typed *TimeoutError always does; a bare
// context.DeadlineExceeded does only when the budget-derived context
// expired while the PARENT context is still alive (a caller deadline
// firing first is cancellation, not a plugin hang).
func isOwnDeadline(err error, parent, derived context.Context) bool {
	var te *TimeoutError
	if errors.As(err, &te) {
		return true
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	return derived.Err() == context.DeadlineExceeded && parent.Err() == nil
}
