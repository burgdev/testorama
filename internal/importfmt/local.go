// local.go — the LOCAL filesystem transport for importfmt (openspec
// add-offline-report task 4): `testo tui PATH` / `testo report PATH`
// ingest a local allure-results directory (or an unpacked A2/A3 report
// tree) in-process, with zero network. The Fetcher contract is the same
// one the listing/archive/manifest transports implement, so format
// sniffing, the walk, the attachment gate and the streaming batch
// emitter all run unchanged over a local tree — one ingest pipeline,
// every transport (the no-drift law this package is built on).
package importfmt

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// KindLocalDir is the local-filesystem transport kind.
const KindLocalDir = "local-dir"

// OpenLocal wraps a LOCAL directory as a Location (KindLocalDir): the
// same registry sniff, the same Import/StreamFormat walk as URL sources,
// no HTTP anywhere. The URL carries scheme file:// + the absolute path
// (provenance in the import report; never dereferenced as a URL).
//
// dir must exist and be a directory — a missing path or a plain file is
// a usage error the caller reports as such. Paths inside the location
// stay location-relative through the same safeRel boundary every other
// transport enforces; the fetcher never joins an absolute or dot-dot
// path onto the root.
func OpenLocal(dir string, opts Options) (*Location, error) {
	opts = opts.withDefaults()
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("importfmt: local path %q: %w", dir, err)
	}
	fi, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("importfmt: local path %q: %w", dir, err)
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("importfmt: local path %q is a file, not a directory (offline mode ingests a results or report directory)", dir)
	}
	u := &url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	loc := &Location{
		URL:  u,
		Kind: KindLocalDir,
		opts: opts,
		// The default client stays unused: Open never goes through
		// httpOpenURL on this transport.
		client: opts.HTTPClient,
		f:      &localFetcher{root: abs},
	}
	loc.Probes = append(loc.Probes, Probe{
		URL: u.String(), Method: "STAT", Outcome: "local-dir",
		Detail: fmt.Sprintf("root=%s", abs),
	})
	return loc, nil
}

// localFetcher is the local-directory transport: List = os.ReadDir,
// Open = os.Open. Paths are slash-separated and relative to the root;
// every path crosses the Location's safeRel boundary before it reaches
// here, and the fetcher re-verifies (defense in depth — a hostile local
// tree with odd entry names must not steer a read above the root).
type localFetcher struct {
	root string
}

// List returns one directory's entries (non-recursive, name-sorted —
// os.ReadDir's own order, the same determinism the listing parser's
// sort gives URL sources).
func (l *localFetcher) List(_ context.Context, dir string) ([]FileInfo, error) {
	full, err := joinLocal(l.root, dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &FetchError{Path: dir, NotFound: true}
		}
		return nil, err
	}
	out := make([]FileInfo, 0, len(entries))
	for _, e := range entries {
		rel := e.Name()
		if dir != "" {
			rel = dir + "/" + e.Name()
		}
		info := FileInfo{Path: rel, Size: -1, IsDir: e.IsDir()}
		if !e.IsDir() {
			if st, serr := e.Info(); serr == nil {
				info.Size = st.Size()
			}
		}
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// Open returns one file's bytes (streamed, with the exact size the stat
// reported — the attachment gate reads it for its initial bound).
func (l *localFetcher) Open(_ context.Context, p string) (io.ReadCloser, int64, error) {
	full, err := joinLocal(l.root, p)
	if err != nil {
		return nil, 0, err
	}
	f, err := os.Open(full) //nolint:gosec // G304: the user's own local results directory (l.root, the path or file URL given to the import) joined with p after safeRel and joinLocal's own Rel re-check under the root (fix-lint-gosec, R-LG-4)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, 0, &FetchError{Path: p, NotFound: true}
		}
		return nil, 0, err
	}
	st, serr := f.Stat()
	if serr != nil {
		_ = f.Close()
		return nil, 0, serr
	}
	if st.IsDir() {
		_ = f.Close()
		return nil, 0, &FetchError{Path: p, Err: fmt.Errorf("%q is a directory, not a file", p)}
	}
	return f, st.Size(), nil
}

// joinLocal resolves one location-relative path under the root and
// verifies it lands inside the root (both by construction — base join,
// no traversal — and by post-join prefix check).
func joinLocal(root, rel string) (string, error) {
	clean, err := safeRel(rel)
	if err != nil {
		return "", err
	}
	full := filepath.Join(root, filepath.FromSlash(clean))
	// Defense in depth: the joined path must stay under root (a
	// separator-confused name cannot escape a base join, but the check
	// is cheap and the failure mode — reading outside the source tree —
	// is exactly what this package refuses everywhere).
	relToRoot, rerr := filepath.Rel(root, full)
	if rerr != nil || relToRoot == ".." || strings.HasPrefix(relToRoot, "..") {
		return "", fmt.Errorf("%w: %q escapes the location root", ErrUnsafePath, rel)
	}
	return full, nil
}
