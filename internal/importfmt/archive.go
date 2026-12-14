package importfmt

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
)

// openArchive indexes the URL as a zip or tar.gz. A zip on a
// range-serving host is indexed through the central directory over
// Range requests — no staging, bounded disk (add-streaming-import);
// everything else downloads the whole URL (bounded by MaxFileBytes) to
// a temp file. Zip needs random access (central directory at the
// end), tar.gz is streamed per open; staging keeps arbitrarily-shaped
// archives working without buffering memory.
func (l *Location) openArchive(ctx context.Context, target string, zipMagic bool) (*Location, error) {
	if zipMagic {
		// Range-served zip: index the members through the central
		// directory — a multi-GB archive never stages.
		if z, ok, _ := openZipRange(ctx, l, target); ok {
			l.Kind = KindArchive
			l.f = z
			return l, nil
		}
		// No ranges (or the directory would not parse): the staged
		// download below, bounded by MaxFileBytes as ever.
	}
	// fetchFile streams to memory here; for large archives stage to disk.
	tmp, err := os.CreateTemp("", "testorama-import-*.bin")
	if err != nil {
		return nil, fmt.Errorf("importfmt: stage archive: %w", err)
	}
	cctx, cancel := context.WithTimeout(ctx, l.opts.RequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, target, nil)
	if err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, err
	}
	resp, err := l.client.Do(req)
	if err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, fmt.Errorf("importfmt: fetch archive: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, fmt.Errorf("GET %s: %s", target, resp.Status)
	}
	written, cerr := io.Copy(tmp, io.LimitReader(resp.Body, l.opts.MaxFileBytes+1))
	if cerr != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, fmt.Errorf("importfmt: download archive: %w", cerr)
	}
	if written > l.opts.MaxFileBytes {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, fmt.Errorf("%w (archive %s: %d > %d bytes)", ErrFileTooLarge, target, written, l.opts.MaxFileBytes)
	}
	st, _ := tmp.Stat()
	size := st.Size()

	// Zip sniff first (magic works regardless of extension); gzip assumed
	// to carry a tar (the artifact-server shape). Anything else: refuse.
	if _, rerr := tmp.Seek(0, io.SeekStart); rerr != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, fmt.Errorf("importfmt: rewind staged archive: %w", rerr)
	}
	var f Fetcher
	head := make([]byte, 4)
	if _, herr := io.ReadFull(tmp, head); herr != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, fmt.Errorf("importfmt: staged archive too short: %w", herr)
	}
	_, _ = tmp.Seek(0, io.SeekStart)
	switch {
	case head[0] == 'P' && head[1] == 'K':
		zr, zerr := zip.NewReader(tmp, size)
		if zerr != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return nil, fmt.Errorf("importfmt: zip index: %w", zerr)
		}
		entries, eerr := zipEntries(zr)
		if eerr != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return nil, eerr
		}
		idx, aerr := indexEntries(entries)
		if aerr != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return nil, aerr
		}
		f = &zipFetcher{idx: idx, reader: zr, file: tmp}
	case head[0] == 0x1f && head[1] == 0x8b:
		idx, aerr := tarIndex(tmp)
		if aerr != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return nil, aerr
		}
		f = &tarFetcher{idx: idx, file: tmp}
	default:
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, fmt.Errorf("importfmt: %s is neither zip nor tar.gz", target)
	}
	l.Kind = KindArchive
	l.f = f
	return l, nil
}

// archiveEntry is one indexed regular file. orig keeps the on-disk name
// (pre path-rewrite) so Open can find it in the archive; meta carries
// the central-directory record on range-served zips (nil on staged
// archives — the staged reader finds members by name).
type archiveEntry struct {
	path string // rewritten, relative to the (possibly stripped) base
	orig string
	size int64
	meta *zipRangeEntry
}

// indexEntries rewrites archive paths: unsafe names are skipped (zip-slip
// defense — safeRel rejects absolute, `..` and backslash forms); when
// every entry shares ONE top-level directory it is stripped (the
// "allure-results/…" wrapper CI archives usually carry).
func indexEntries(raw []FileInfo) ([]archiveEntry, error) {
	usable := func(p string) bool {
		c, err := safeRel(p)
		return err == nil && c != ""
	}
	var out []archiveEntry
	var tops = map[string]bool{}
	for _, e := range raw {
		if !usable(e.Path) {
			continue // unsafe or non-file
		}
		seg := strings.SplitN(e.Path, "/", 2)
		tops[seg[0]+"/"] = true
	}
	strip := ""
	if len(tops) == 1 && len(raw) > 1 {
		for top := range tops {
			strip = top
		}
	}
	for _, e := range raw {
		if !usable(e.Path) {
			continue
		}
		p := e.Path
		if strip != "" {
			p = strings.TrimPrefix(p, strip)
		}
		if p == "" {
			continue
		}
		out = append(out, archiveEntry{path: p, orig: e.Path, size: e.Size})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].path < out[j].path })
	if len(out) == 0 {
		return nil, fmt.Errorf("importfmt: archive contains no usable files")
	}
	return out, nil
}

// zipEntries indexes a staged zip's regular files. A member whose
// declared uncompressed size is above MaxInt64 is a corrupt entry: the
// archive is refused whole at indexing (fix-lint-gosec, R-LG-1), never
// indexed with a size the conversion would wrap negative (the member
// then failing only at Open, as a misleading "not found").
func zipEntries(zr *zip.Reader) ([]FileInfo, error) {
	var out []FileInfo
	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		if zf.UncompressedSize64 > math.MaxInt64 {
			return nil, fmt.Errorf("importfmt: zip entry %q declares an uncompressed size above MaxInt64: a corrupt entry", zf.Name)
		}
		// The conversion below is bounded by that check (gosec reads the
		// guard on the line above): no directive.
		out = append(out, FileInfo{Path: zf.Name, Size: int64(zf.UncompressedSize64)})
	}
	return out, nil
}

// dirChildren computes the direct children of dir from a flat index.
func dirChildren(entries []archiveEntry, dir string) []FileInfo {
	var out []FileInfo
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	seen := map[string]bool{}
	for _, e := range entries {
		if !strings.HasPrefix(e.path, prefix) {
			continue
		}
		rest := e.path[len(prefix):]
		if rest == "" {
			continue
		}
		name, isDir := cutFirst(rest)
		id := name + fmt.Sprint(isDir)
		if seen[id] {
			continue
		}
		seen[id] = true
		full := name
		if dir != "" {
			full = dir + "/" + name
		}
		out = append(out, FileInfo{Path: full, IsDir: isDir, Size: entrySize(entries, full, isDir)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func cutFirst(rest string) (name string, isDir bool) {
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		return rest[:i], true
	}
	return rest, false
}

// entrySize resolves a file entry's size (dirs: -1).
func entrySize(entries []archiveEntry, full string, isDir bool) int64 {
	if isDir {
		return -1
	}
	for _, e := range entries {
		if e.path == full {
			return e.size
		}
	}
	return -1
}

// zipFetcher reads indexed entries from the staged zip.
type zipFetcher struct {
	idx    []archiveEntry
	reader *zip.Reader
	file   *os.File
}

func (z *zipFetcher) List(_ context.Context, dir string) ([]FileInfo, error) {
	d, err := safeRel(dir)
	if err != nil {
		return nil, err
	}
	return dirChildren(z.idx, d), nil
}

func (z *zipFetcher) Open(_ context.Context, p string) (io.ReadCloser, int64, error) {
	want, err := safeRel(p)
	if err != nil {
		return nil, 0, err
	}
	size := entrySize(z.idx, want, false)
	if size < 0 {
		return nil, 0, &FetchError{Path: want, NotFound: true}
	}
	for _, e := range z.idx {
		if e.path != want {
			continue
		}
		for _, zf := range z.reader.File {
			if zf.Name != e.orig {
				continue
			}
			rc, oerr := zf.Open()
			if oerr != nil {
				return nil, 0, &FetchError{Path: want, Err: oerr}
			}
			return rc, size, nil
		}
	}
	return nil, 0, &FetchError{Path: want, NotFound: true}
}

func (z *zipFetcher) Close() error {
	if err := z.file.Close(); err != nil {
		return err
	}
	return os.Remove(z.file.Name())
}

// tarIndex streams the staged tar.gz once, collecting entries.
func tarIndex(f *os.File) ([]archiveEntry, error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("importfmt: gunzip: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var files []FileInfo
	for {
		hd, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("importfmt: tar: %w", err)
		}
		if hd.Typeflag != tar.TypeReg {
			continue
		}
		files = append(files, FileInfo{Path: hd.Name, Size: hd.Size})
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("importfmt: tar.gz contains no regular files")
	}
	return indexEntries(files)
}

// tarFetcher re-streams the staged tar.gz for each Open (tar has no
// index). Open is serialized by a mutex: the one shared *os.File is
// Seek(0)'d and re-streamed per call, so overlapping Opens would race
// the file offset and interleave members — the walk pool never
// overlaps a staged archive (see newOrderedPool), and the mutex keeps
// the transport safe for any other concurrent caller.
type tarFetcher struct {
	idx  []archiveEntry
	file *os.File
	mu   sync.Mutex
}

func (t *tarFetcher) List(_ context.Context, dir string) ([]FileInfo, error) {
	d, err := safeRel(dir)
	if err != nil {
		return nil, err
	}
	return dirChildren(t.idx, d), nil
}

func (t *tarFetcher) Open(_ context.Context, p string) (io.ReadCloser, int64, error) {
	want, err := safeRel(p)
	if err != nil {
		return nil, 0, err
	}
	t.mu.Lock()
	// Every failure path releases the lock here; the happy path
	// TRANSFERS it to the returned reader (its Close releases both).
	fail := func(e error) (io.ReadCloser, int64, error) {
		t.mu.Unlock()
		return nil, 0, e
	}
	size := entrySize(t.idx, want, false)
	if size < 0 {
		return fail(&FetchError{Path: want, NotFound: true})
	}
	if _, err := t.file.Seek(0, io.SeekStart); err != nil {
		return fail(&FetchError{Path: want, Err: err})
	}
	gz, err := gzip.NewReader(t.file)
	if err != nil {
		return fail(&FetchError{Path: want, Err: err})
	}
	tr := tar.NewReader(gz)
	for {
		hd, herr := tr.Next()
		if herr == io.EOF {
			break
		}
		if herr != nil {
			_ = gz.Close() // an abort path: the tar error is returned; the gzip stream is a read-side close
			return fail(&FetchError{Path: want, Err: herr})
		}
		if hd.Typeflag == tar.TypeReg && hd.Name == want {
			// The entry body reads through the tar reader (bounded to the
			// entry); Close releases the gzip stream AND the fetcher lock
			// — the staged file stays open for the next Open (Close() owns
			// it), and the Open→Close span never overlaps another (the
			// shared file is Seek(0)'d per Open).
			return &tarEntryRC{tf: t, gz: gz, tr: tr}, size, nil
		}
	}
	_ = gz.Close() // the member was not found: the NotFound error is returned; the gzip stream is a read-side close
	return fail(&FetchError{Path: want, NotFound: true})
}

// tarEntryRC exposes one tar entry body as an io.ReadCloser. It holds
// the fetcher's lock from Open to Close — the body streams through the
// shared staged file.
type tarEntryRC struct {
	tf *tarFetcher
	gz *gzip.Reader
	tr *tar.Reader
}

func (t *tarEntryRC) Read(p []byte) (int, error) { return t.tr.Read(p) }

func (t *tarEntryRC) Close() error {
	err := t.gz.Close()
	t.tf.mu.Unlock()
	return err
}

// openManifest wires the manifest transport. Every entry is validated
// against the strict manifest charset BEFORE it can reach a path: a
// hostile manifest (../ escapes, absolute paths, off-origin URLs,
// backslashes, percent-encoded traversal) is refused whole, with
// ErrUnsafePath — never partially followed.
func (l *Location) openManifest(root *url.URL, files []string, detail string) (*Location, error) {
	for _, f := range files {
		if !validManifestEntry(f) {
			return nil, fmt.Errorf("%w: manifest entry %q", ErrUnsafePath, f)
		}
	}
	l.Kind = KindManifest
	l.f = &manifestFetcher{loc: l, root: root, files: files}
	return l, nil
}
