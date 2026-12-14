package importfmt

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"
)

// ErrUnsafePath marks a location-relative path that could resolve outside
// the location root (absolute, `..` segment, backslash, percent-encoded
// traversal, or not already clean). Fetchers refuse these at the boundary.
var ErrUnsafePath = errors.New("importfmt: unsafe location path")

// safeRel validates and normalizes one location-relative path. This is the
// FETCH BOUNDARY check (review fix 1): a path is usable only when
//
//   - it contains no backslash (Windows separator confusion) and no
//     control bytes,
//   - it is not absolute and has no `..` segment,
//   - it carries no percent-escape sequence (any %xx — encoded dots and
//     separators, single- or double-encoded, never reach a URL join),
//   - and path.Clean is a no-op (no './', 'a//b', trailing '/' forms).
//
// Everything a Location.Open/List/Walk accepts funnels through here, so no
// hostile manifest entry, report uid or archive name can steer a fetch
// above the location root.
func safeRel(p string) (string, error) {
	if p == "" {
		return "", nil
	}
	if strings.HasPrefix(p, "//") || strings.HasPrefix(p, "/\\") {
		return "", fmt.Errorf("%w: %q: scheme-relative path", ErrUnsafePath, p)
	}
	if strings.Contains(p, "\\") {
		return "", fmt.Errorf("%w: %q: backslash separator", ErrUnsafePath, p)
	}
	for i := 0; i < len(p); i++ {
		if p[i] < 0x20 || p[i] == 0x7f {
			return "", fmt.Errorf("%w: %q: control byte", ErrUnsafePath, p)
		}
	}
	if strings.HasPrefix(p, "/") || path.IsAbs(p) {
		return "", fmt.Errorf("%w: %q: absolute path", ErrUnsafePath, p)
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return "", fmt.Errorf("%w: %q: '..' segment", ErrUnsafePath, p)
		}
	}
	if hasPercentEscape(p) {
		return "", fmt.Errorf("%w: %q: percent-escape sequence", ErrUnsafePath, p)
	}
	if c := path.Clean(p); c != p {
		return "", fmt.Errorf("%w: %q: not a clean relative path", ErrUnsafePath, p)
	}
	return p, nil
}

// hasPercentEscape reports any %xx escape (hex digits) in s — "double-
// encoded" forms like %252e contain %25 and are caught the same way.
func hasPercentEscape(s string) bool {
	const hex = "0123456789abcdefABCDEF"
	for i := 0; i+2 < len(s); i++ {
		if s[i] == '%' && strings.IndexByte(hex, s[i+1]) >= 0 && strings.IndexByte(hex, s[i+2]) >= 0 {
			return true
		}
	}
	return false
}

// nameCharset is the strict charset for untrusted single path components
// (report uids, manifest entry segments): letters, digits, dot, dash,
// underscore. No separators, no percent escapes, no space — nothing that
// could re-shape a URL.
const nameCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-"

// validUID reports whether s is a safe untrusted component (uid, file base
// name): non-empty, bounded, charset-only, and not a dot-only form.
func validUID(s string) bool {
	if s == "" || len(s) > 128 || s == "." || s == ".." {
		return false
	}
	for _, r := range s {
		if !strings.ContainsRune(nameCharset, r) {
			return false
		}
	}
	return true
}

// validManifestEntry reports whether one manifest.json entry may reach the
// fetch boundary: slash-separated validUID segments only.
func validManifestEntry(p string) bool {
	if p == "" || len(p) > 512 {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if !validUID(seg) {
			return false
		}
	}
	_, err := safeRel(p)
	return err == nil
}

// underRoot reports whether target resolves to a URL under the location
// root directory (same scheme+host, path under the root's directory). This
// is the structural belt behind safeRel: even a path that slipped the
// checks cannot make the fetcher issue a request outside the root.
func underRoot(root *url.URL, target string) error {
	t, err := url.Parse(target)
	if err != nil {
		return fmt.Errorf("%w: unparseable fetch target %q", ErrUnsafePath, target)
	}
	rootDir := *root
	if !strings.HasSuffix(rootDir.Path, "/") {
		rootDir.Path += "/"
	}
	if !strings.EqualFold(t.Scheme, root.Scheme) || !strings.EqualFold(t.Host, rootDir.Host) {
		return fmt.Errorf("%w: %q leaves the location origin", ErrUnsafePath, target)
	}
	if t.Path != rootDir.Path && !strings.HasPrefix(t.Path, rootDir.Path) {
		return fmt.Errorf("%w: %q escapes the location root", ErrUnsafePath, target)
	}
	return nil
}

// FetchError is a typed transport fetch failure. NotFound distinguishes
// "the location does not have this file" (a legitimate absence: widgets
// that were never written, a static host without an index) from
// unavailable (transport errors, 5xx): transient failures must not read
// as absent upstream (review fix 7).
type FetchError struct {
	Path     string
	Status   int  // HTTP status when known; 0 = transport-level failure
	NotFound bool // definitively absent (404 / missing archive entry)
	// RetryAfter is the origin's declared retry delay (the Retry-After
	// header on a throttling status — 429/502/503/504), consumed by the
	// fetch retry loop (retry.go); zero = none declared.
	RetryAfter time.Duration
	Err        error
}

func (e *FetchError) Error() string {
	if e.NotFound {
		return fmt.Sprintf("fetch %s: not found", e.Path)
	}
	if e.Status > 0 {
		return fmt.Sprintf("fetch %s: HTTP %d %s", e.Path, e.Status, httpText(e.Status))
	}
	if e.Err != nil {
		return fmt.Sprintf("fetch %s: %v", e.Path, e.Err)
	}
	return fmt.Sprintf("fetch %s: failed", e.Path)
}

func (e *FetchError) Unwrap() error { return e.Err }

// isMissing reports whether err says "file absent" (as opposed to
// unavailable). Non-FetchError failures are conservatively NOT missing.
func isMissing(err error) bool {
	var fe *FetchError
	if errors.As(err, &fe) {
		return fe.NotFound
	}
	return false
}
