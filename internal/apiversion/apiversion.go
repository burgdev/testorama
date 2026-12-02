// Package apiversion implements the Stripe-style API versioning machinery
// (spec 10, docs/explanation/specs/10-api-versioning.md): a code-defined
// registry of dated versions, effective-version resolution
// (header > key pin > project default > latest), the removal-floor policy,
// deprecation signaling, and the request-upgrader/response-shaper hook
// points that dated versions will register against.
//
// The registry is code, not runtime data. The first dated version
// (2026-11-09) pins the testRun-detail milestone block — the addition
// landed that day (32629a6) and the fixture gate demanded the cut;
// older behavior predates every dated version, so the cut carries no
// shaper/upgrader: the dated view IS the canonical view.
package apiversion

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Request/response headers of the versioning contract (spec 10).
const (
	// HeaderVersion is both the request override and the response echo of
	// the effective version.
	HeaderVersion = "Testorama-Version"
	// HeaderSupported lists supported versions on a 400 rejection.
	HeaderSupported = "Supported-Versions"
	// HeaderFloored marks a response served at the floor because the
	// request's pin named a removed version.
	HeaderFloored = "Testorama-Version-Floored"
	// HeaderDeprecated names a deprecated effective version.
	HeaderDeprecated = "Testorama-Version-Deprecated"
	// HeaderRemoved is the 401-class signal for key pins on removed
	// versions (spec 08; emitted by auth once keys carry pins).
	HeaderRemoved = "Testorama-Version-Removed"
	// HeaderSunset carries the removal date of a deprecated version
	// (RFC 8594).
	HeaderSunset = "Sunset"
)

// LatestCode is the sentinel for the rolling edge: requests that resolve no
// other way are served at the latest canonical semantics. Dated codes are
// YYYY-MM-DD (e.g. "2026-11-14") and always sort before latest.
const LatestCode = "latest"

// Change kinds for changelog entries (spec 10 release policy).
const (
	ChangeAdded      = "added"
	ChangeChanged    = "changed"
	ChangeRemoved    = "removed"
	ChangeDeprecated = "deprecated"
)

// Change is one changelog entry of a dated version.
type Change struct {
	Kind        string `json:"kind"`
	Description string `json:"description"`
}

// Version is one registry entry. Code is "latest" or a YYYY-MM-DD date;
// Deprecated versions keep serving until Sunset (12-month policy), after
// which they move to the registry's removed list.
type Version struct {
	Code       string   `json:"code"`
	Released   string   `json:"released,omitempty"`
	Deprecated bool     `json:"deprecated,omitempty"`
	Sunset     string   `json:"sunset,omitempty"`
	Changelog  []Change `json:"changelog,omitempty"`
}

// Before reports whether v predates other. Dated codes compare as dates;
// latest sorts after every dated version (it is the canonical edge).
func (v Version) Before(other Version) bool {
	if v.Code == other.Code {
		return false
	}
	if v.Code == LatestCode {
		return false
	}
	if other.Code == LatestCode {
		return true
	}
	return v.Code < other.Code
}

// Registry is the ordered set of supported versions (oldest first, latest
// last) plus the removed versions that only the floor policy recognizes.
type Registry struct {
	supported []Version
	removed   []Version
	upgraders map[string]Upgrader
	shapers   map[string]Shaper
}

// New builds a registry. supported must be ordered oldest-first and may be
// empty (latest is always appended); removed lists retired versions whose
// pins floor to the oldest supported one.
func New(supported, removed []Version) *Registry {
	r := &Registry{
		supported: append([]Version{}, supported...),
		removed:   append([]Version{}, removed...),
		upgraders: map[string]Upgrader{},
		shapers:   map[string]Shaper{},
	}
	hasLatest := false
	for _, v := range r.supported {
		if v.Code == LatestCode {
			hasLatest = true
		}
		if err := validCode(v.Code); err != nil {
			panic("apiversion: " + err.Error())
		}
	}
	for _, v := range r.removed {
		if err := validCode(v.Code); err != nil {
			panic("apiversion: " + err.Error())
		}
	}
	if !hasLatest {
		r.supported = append(r.supported, Version{Code: LatestCode})
	}
	return r
}

// Default is the production registry: the first dated version
// (2026-11-09 — the testRun-detail milestone block; additive on the wire,
// cut because the fixture gate pins exact shapes per version) plus the
// rolling latest edge. In alpha this dated version is not frozen: it serves
// the canonical view and carries every change until the first customer
// (the fixture gate's alpha amendment).
func Default() *Registry {
	return New([]Version{{
		Code:     "2026-11-09",
		Released: "2026-11-09",
		Changelog: []Change{{
			Kind:        ChangeAdded,
			Description: "GET /api/v1/projects/{project}/testruns/{testRun} carries the milestone block: the assigned milestone's view (id, name, kind, status, …) or milestone: null when unassigned — the milestone routes' run-detail leg (32629a6)",
		}},
	}}, nil)
}

func validCode(code string) error {
	if code == "" {
		return fmt.Errorf("empty version code")
	}
	if code == LatestCode {
		return nil
	}
	if _, err := time.Parse("2006-01-02", code); err != nil {
		return fmt.Errorf("version code %q must be YYYY-MM-DD or %q", code, LatestCode)
	}
	return nil
}

// Codes lists supported version codes in order (oldest first, latest last).
func (r *Registry) Codes() []string {
	out := make([]string, 0, len(r.supported))
	for _, v := range r.supported {
		out = append(out, v.Code)
	}
	return out
}

// Latest returns the newest supported version.
func (r *Registry) Latest() Version { return r.supported[len(r.supported)-1] }

// Oldest returns the oldest supported version — the floor for pins on
// removed versions.
func (r *Registry) Oldest() Version { return r.supported[0] }

// Get returns the supported version with the given code.
func (r *Registry) Get(code string) (Version, bool) {
	for _, v := range r.supported {
		if v.Code == code {
			return v, true
		}
	}
	return Version{}, false
}

// IsSupported reports whether code names a supported version.
func (r *Registry) IsSupported(code string) bool { _, ok := r.Get(code); return ok }

// IsRemoved reports whether code names a removed version.
func (r *Registry) IsRemoved(code string) bool {
	for _, v := range r.removed {
		if v.Code == code {
			return true
		}
	}
	return false
}

// UnsupportedError rejects a version that is neither supported nor removed.
// Header requests get a 400 with the Supported-Versions list; key pins map
// to the 401-class removed signal (spec 08/10) when Removed is set.
type UnsupportedError struct {
	Requested string
	Supported []string
	Removed   bool
}

func (e *UnsupportedError) Error() string {
	return fmt.Sprintf("unsupported API version %q (supported: %s)",
		e.Requested, strings.Join(e.Supported, ", "))
}

// Resolution is the outcome of resolving a request's effective version.
type Resolution struct {
	Version Version
	// Floored marks a pin on a removed version: the response is served at
	// the oldest supported version and carries Testorama-Version-Floored.
	Floored bool
	// Pin is the removed pin code (set when Floored).
	Pin string
}

// Resolve applies the resolution order (spec 10): header > project default >
// latest. The header is explicit, so an unknown or removed header code is an
// error (no flooring). A default naming a removed version floors (operator
// transitional state); a default that never existed is an error — callers
// validate defaults at startup (config) and treat this as misconfiguration.
// Key pins resolve through ResolvePin once auth lands.
func (r *Registry) Resolve(header, deflt string) (Resolution, error) {
	if h := strings.TrimSpace(header); h != "" {
		if v, ok := r.Get(h); ok {
			return Resolution{Version: v}, nil
		}
		return Resolution{}, r.unsupported(h)
	}
	if d := strings.TrimSpace(deflt); d != "" {
		if v, ok := r.Get(d); ok {
			return Resolution{Version: v}, nil
		}
		if r.IsRemoved(d) {
			return Resolution{Version: r.Oldest(), Floored: true, Pin: d}, nil
		}
		return Resolution{}, r.unsupported(d)
	}
	return Resolution{Version: r.Latest()}, nil
}

// ResolvePin resolves a key-pinned version (spec 08): empty pins serve
// latest; a removed pin floors to the oldest supported version (with the
// 401-class Removed signal on the error path handled by auth); a pin that
// never existed is an UnsupportedError.
func (r *Registry) ResolvePin(pin string) (Resolution, error) {
	if p := strings.TrimSpace(pin); p != "" {
		if v, ok := r.Get(p); ok {
			return Resolution{Version: v}, nil
		}
		if r.IsRemoved(p) {
			return Resolution{Version: r.Oldest(), Floored: true, Pin: p}, nil
		}
		return Resolution{}, r.unsupported(p)
	}
	return Resolution{Version: r.Latest()}, nil
}

// ValidateDefault checks a project-default version: supported or removed
// (floors) are acceptable; anything else fails startup loudly.
func (r *Registry) ValidateDefault(deflt string) error {
	d := strings.TrimSpace(deflt)
	if d == "" || r.IsSupported(d) || r.IsRemoved(d) {
		return nil
	}
	return r.unsupported(d)
}

func (r *Registry) unsupported(code string) error {
	return &UnsupportedError{Requested: code, Supported: r.Codes(), Removed: r.IsRemoved(code)}
}

// --- header helpers -------------------------------------------------------------

// SetVersionHeaders writes the always-on version headers for a resolution:
// the effective-version echo and, when the request's pin was removed, the
// floor marker naming the removed pin.
func SetVersionHeaders(h http.Header, res Resolution) {
	h.Set(HeaderVersion, res.Version.Code)
	if res.Floored {
		h.Set(HeaderFloored, res.Pin)
	}
}

// SetDeprecationHeaders signals a deprecated effective version (spec 10):
// Testorama-Version-Deprecated names the version and Sunset (RFC 8594)
// carries its removal date. No-op for non-deprecated versions.
func SetDeprecationHeaders(h http.Header, v Version) {
	if !v.Deprecated {
		return
	}
	h.Set(HeaderDeprecated, v.Code)
	if v.Sunset != "" {
		h.Set(HeaderSunset, v.Sunset)
	}
}

// --- context --------------------------------------------------------------------

type ctxKey struct{}

// WithVersion carries the effective version through the request context so
// handlers (and future version.Before gates) can read it.
func WithVersion(ctx context.Context, v Version) context.Context {
	return context.WithValue(ctx, ctxKey{}, v)
}

// FromContext returns the effective version; the zero Version when the
// request did not pass through the versioning middleware.
func FromContext(ctx context.Context) Version {
	v, _ := ctx.Value(ctxKey{}).(Version)
	return v
}

// --- upgraders & shapers ----------------------------------------------------------

// Upgrader translates a request body from a dated version's wire shape to
// the canonical (latest) model — applied before handlers (spec 10 §pattern).
type Upgrader func(body []byte) ([]byte, error)

// Shaper translates a canonical JSON response body into a dated version's
// view — applied after handlers, at the middleware edge.
type Shaper func(body []byte) ([]byte, error)

// RegisterUpgrader attaches a request upgrader to a supported version.
func (r *Registry) RegisterUpgrader(code string, u Upgrader) { r.upgraders[code] = u }

// RegisterShaper attaches a response shaper to a supported version.
func (r *Registry) RegisterShaper(code string, s Shaper) { r.shapers[code] = s }

// UpgraderFor returns the version's request upgrader, or nil.
func (r *Registry) UpgraderFor(v Version) Upgrader { return r.upgraders[v.Code] }

// ShaperFor returns the version's response shaper, or nil.
func (r *Registry) ShaperFor(v Version) Shaper { return r.shapers[v.Code] }

// SortedCodes is a helper for deterministic listings (tests, docs).
func (r *Registry) SortedCodes() []string {
	out := append([]string{}, r.Codes()...)
	sort.Strings(out)
	return out
}
