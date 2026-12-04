package importfmt

// ziprange.go — a zip transport over HTTP Range requests (openspec
// add-streaming-import). A multi-GB zip must not be staged whole just
// to read its members: the central directory sits at the END of the
// archive, so a couple of Range requests index the entries exactly,
// and each member is then fetched as its own byte range. Disk stays
// bounded at one batch, per-entry reads stay bounded by the fetch
// caps, and no-range servers fall back to the staged download (the
// honest refusal for a giant archive on a range-incapable host).
//
// Robustness against a hostile central directory: every offset and
// size from the directory is validated before a request is built —
// offsets must land inside the file, sizes must be non-negative and
// consistent (a member's span may never cross the file end), the local
// header's name must match the directory's entry, and decompressed
// output may never exceed the entry's declared uncompressed size (a
// lying entry is a typed error, not a bomb).

import (
	"compress/flate"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strings"
)

// ErrCentralDirTooLarge is the typed refusal for a zip central directory
// over the read cap (a hostile or misdeclared directory — never indexed,
// never fetched).
var ErrCentralDirTooLarge = errors.New("importfmt: zip central directory exceeds the read cap")

// zipCentralDirReadCap bounds the central-directory fetch: honest
// archives sit far below it (a 200k-entry directory is ~20 MiB) and the
// index runs PRE-DOWNLOAD (EstimateSource reaches it from any hostile
// range-serving URL) — the cap keeps a lying cdSize from materializing
// memory before validation can object (review finding 3).
const zipCentralDirReadCap = 64 << 20

// Zip format signatures and fixed sizes.
const (
	zipSigLocal      = 0x04034b50 // PK\x03\x04
	zipSigCentral    = 0x02014b50 // PK\x01\x02
	zipSigEOCD       = 0x06054b50 // PK\x05\x06
	zipSigEOCD64     = 0x06064b50 // PK\x06\x06
	zipSigLocator64  = 0x07064b50 // PK\x06\x07
	zipEOCDLen       = 22
	zipEOCD64Len     = 56
	zipLocator64Len  = 20
	zipCentralHdrLen = 46
	zipLocalHdrLen   = 30
)

// Zip methods the range transport decodes (stdlib archive/zip parity:
// store + deflate; anything else fails that member's OPEN with the
// method named, never silently).
const (
	zipMethodStore   = 0
	zipMethodDeflate = 8
)

// zipRangeEntry is one central-directory record that matters here.
type zipRangeEntry struct {
	name       string // the directory's name (orig, pre-rewrite)
	localOff   int64
	method     uint16
	compSize   int64
	uncompSize int64
}

// zipRangeFetcher serves a zip over Range requests: the entry index
// comes from the central directory (fetched once, tail first); every
// Open is one ranged GET for that member's byte span. The path map and
// the sorted offset list make member lookup and span computation O(log n)
// (200k-entry archives opened member-by-member must not scan the index
// per open — review finding 4).
type zipRangeFetcher struct {
	loc     *Location
	target  string
	total   int64
	idx     []archiveEntry // rewritten paths (strip/sanitize), sorted
	byPath  map[string]int // rewritten path → index into idx
	offsets []int64        // member local offsets, ascending (span ends)
}

// openZipRange indexes target as a zip over Range requests. ok=false
// means the server does not serve ranges (or the directory would not
// parse) — callers fall back to the staged download.
func openZipRange(ctx context.Context, loc *Location, target string) (*zipRangeFetcher, bool, error) {
	idx, total, err := zipRangeIndex(ctx, loc, target)
	if err != nil {
		return nil, false, err
	}
	z := &zipRangeFetcher{
		loc: loc, target: target, total: total, idx: idx,
		byPath:  make(map[string]int, len(idx)),
		offsets: make([]int64, 0, len(idx)),
	}
	for i := range idx {
		z.byPath[idx[i].path] = i
		if m := idx[i].meta; m != nil {
			z.offsets = append(z.offsets, m.localOff)
		}
	}
	sort.Slice(z.offsets, func(a, b int) bool { return z.offsets[a] < z.offsets[b] })
	return z, true, nil
}

// zipRangeIndex Range-fetches the end-of-central-directory (and the
// central directory itself when the tail window does not cover it)
// and returns the sanitized, path-rewritten entry index (each entry
// carrying its directory record) plus the archive's total size.
func zipRangeIndex(ctx context.Context, loc *Location, target string) ([]archiveEntry, int64, error) {
	// 1. Tail probe (suffix range works even when the total is unknown
	//    — the Content-Range reveals it).
	tailN := int64(96 << 10) // generous: EOCD + comment + directory tail
	body, total, ranged := loc.rangeGetSuffix(ctx, target, tailN)
	if !ranged {
		return nil, 0, fmt.Errorf("server does not serve Range requests")
	}
	if total <= 0 {
		return nil, 0, fmt.Errorf("range response carried no total size")
	}
	if int64(len(body)) < zipEOCDLen {
		return nil, 0, fmt.Errorf("range tail too short (%d bytes)", len(body))
	}

	// 2. Find the EOCD scanning backwards (a comment may follow it).
	eocd := findEOCD(body)
	if eocd < 0 {
		return nil, 0, fmt.Errorf("no end-of-central-directory in the tail")
	}
	rec := body[eocd:]
	entries := int64(binary.LittleEndian.Uint16(rec[10:]))
	cdSize := int64(binary.LittleEndian.Uint32(rec[12:]))
	cdOff := int64(binary.LittleEndian.Uint32(rec[16:]))

	// 3. ZIP64: 0xFFFF/0xFFFFFFFF markers mean the real values live in
	//    the ZIP64 EOCD record (located just before the classic EOCD;
	//    fetched by offset when it sits outside the tail window).
	if entries == 0xFFFF || cdSize == 0xFFFFFFFF || cdOff == 0xFFFFFFFF {
		entries, cdSize, cdOff = zip64FromTail(ctx, loc, target, body, eocd, total)
	}
	if entries <= 0 || cdSize <= 0 {
		return nil, 0, fmt.Errorf("empty central directory")
	}

	// 4. Validate the directory span against the file size — a hostile
	//    directory claims offsets outside the archive. SUBTRACTION forms
	//    only (review finding 1): cdOff+cdSize as an additive check wraps
	//    negative when both come from a ZIP64 record near maxINT64 and
	//    sails straight into a slice panic pre-download.
	if cdOff < 0 || cdSize < 0 || cdOff > total || cdSize > total || cdSize > total-cdOff {
		return nil, 0, fmt.Errorf("central directory span %d+%d outside the archive (%d bytes)",
			cdOff, cdSize, total)
	}
	// The directory read is capped (finding 3): a 512 MiB declared
	// cdSize inside an honest-sized file passes the span check above —
	// this is where the preflight memory bomb stops.
	if cdSize > zipCentralDirReadCap {
		return nil, 0, fmt.Errorf("%w (%s declared > %s cap)",
			ErrCentralDirTooLarge, unitsFormat(cdSize), unitsFormat(zipCentralDirReadCap))
	}

	// 5. The directory bytes: already inside the tail window when
	//    covered, else one explicit ranged fetch.
	var cd []byte
	if tailStart := total - int64(len(body)); cdOff >= tailStart {
		start := cdOff - tailStart
		cd = body[start : start+cdSize]
	} else {
		cdb, status, _, rng := loc.rangeGet(ctx, target, cdOff, cdOff+cdSize-1)
		if !rng {
			return nil, 0, fmt.Errorf("central directory range refused (HTTP %d)", status)
		}
		if int64(len(cdb)) != cdSize {
			return nil, 0, fmt.Errorf("central directory range returned %d of %d bytes", len(cdb), cdSize)
		}
		cd = cdb
	}

	// 6. Parse the entries — bounded by the declared count AND the
	//    buffer, so a hostile count cannot loop forever.
	files := make([]FileInfo, 0, min64(entries, 1<<16))
	byOrig := make(map[string]*zipRangeEntry)
	off := 0
	for i := int64(0); i < entries && off+zipCentralHdrLen <= len(cd); i++ {
		if binary.LittleEndian.Uint32(cd[off:]) != zipSigCentral {
			break // not a directory record: the span is corrupt
		}
		method := binary.LittleEndian.Uint16(cd[off+10:])
		comp := int64(binary.LittleEndian.Uint32(cd[off+20:]))
		uncomp := int64(binary.LittleEndian.Uint32(cd[off+24:]))
		nameLen := int(binary.LittleEndian.Uint16(cd[off+28:]))
		extraLen := int(binary.LittleEndian.Uint16(cd[off+30:]))
		commentLen := int(binary.LittleEndian.Uint16(cd[off+32:]))
		localOff := int64(binary.LittleEndian.Uint32(cd[off+42:]))
		end := off + zipCentralHdrLen + nameLen + extraLen + commentLen
		if end > len(cd) {
			return nil, 0, fmt.Errorf("truncated central-directory record")
		}
		name := string(cd[off+zipCentralHdrLen : off+zipCentralHdrLen+nameLen])
		// ZIP64 extras: any saturated 32-bit field is re-read from the
		// record's 0x0001 extra field (fields appear in order, present
		// only for the saturated ones).
		if comp == 0xFFFFFFFF || uncomp == 0xFFFFFFFF || localOff == 0xFFFFFFFF {
			var zerr error
			comp, uncomp, localOff, zerr = zip64Fields(
				cd[off+zipCentralHdrLen+nameLen:off+zipCentralHdrLen+nameLen+extraLen],
				comp, uncomp, localOff)
			if zerr != nil {
				return nil, 0, zerr
			}
		}
		if name != "" && !strings.HasSuffix(name, "/") {
			files = append(files, FileInfo{Path: name, Size: uncomp})
			byOrig[name] = &zipRangeEntry{
				name: name, localOff: localOff, method: method,
				compSize: comp, uncompSize: uncomp,
			}
		}
		off = end
	}
	idx, aerr := indexEntries(files)
	if aerr != nil {
		return nil, 0, aerr
	}
	for i := range idx {
		idx[i].meta = byOrig[idx[i].orig]
	}
	return idx, total, nil
}

// findEOCD scans backwards for the classic EOCD signature.
func findEOCD(b []byte) int {
	for i := len(b) - zipEOCDLen; i >= 0; i-- {
		if binary.LittleEndian.Uint32(b[i:]) == zipSigEOCD {
			return i
		}
	}
	return -1
}

// zip64FromTail reads the ZIP64 EOCD (total entries, cd size, cd
// offset) via the locator record that precedes the classic EOCD; the
// record is fetched by offset when it sits outside the tail window.
// Errors are returned as values (the caller has no fallback).
func zip64FromTail(ctx context.Context, loc *Location, target string, tail []byte, eocd int, total int64) (entries, cdSize, cdOff int64) {
	fail := func() (int64, int64, int64) {
		return 0, 0, 0
	}
	l := eocd - zipLocator64Len
	if l < 0 || binary.LittleEndian.Uint32(tail[l:]) != zipSigLocator64 {
		return fail()
	}
	zoff := int64(binary.LittleEndian.Uint64(tail[l+8:])) //nolint:gosec // G115: a locator offset above MaxInt64 wraps negative and the check below refuses it (zoff < 0); a passing value is within [0, total] (fix-lint-gosec, R-LG-1)
	// Subtraction forms only (finding 1): zoff near maxINT64 wraps the
	// additive check negative — the record offset is refused, not fetched.
	if zoff < 0 || zoff > total || zipEOCD64Len > total-zoff {
		return fail()
	}
	var rec []byte
	if tailStart := total - int64(len(tail)); zoff >= tailStart {
		rec = tail[zoff-tailStart:]
	} else {
		b, _, _, rng := loc.rangeGet(ctx, target, zoff, zoff+zipEOCD64Len-1)
		if !rng {
			return fail()
		}
		rec = b
	}
	if len(rec) < zipEOCD64Len || binary.LittleEndian.Uint32(rec) != zipSigEOCD64 {
		return fail()
	}
	entries = int64(binary.LittleEndian.Uint64(rec[32:])) //nolint:gosec // G115: a count above MaxInt64 wraps negative and the caller refuses it (entries <= 0); the loop is bounded by the buffer as well (fix-lint-gosec, R-LG-1)
	cdSize = int64(binary.LittleEndian.Uint64(rec[40:]))  //nolint:gosec // G115: a size above MaxInt64 wraps negative and the caller refuses it (cdSize <= 0), then bounds it to the archive and the read cap (fix-lint-gosec, R-LG-1)
	cdOff = int64(binary.LittleEndian.Uint64(rec[48:]))   //nolint:gosec // G115: an offset above MaxInt64 wraps negative and the caller refuses it (cdOff < 0), then bounds it to the archive (fix-lint-gosec, R-LG-1)
	return entries, cdSize, cdOff
}

// zip64Field reads one 8-byte ZIP64 field bounded BEFORE its conversion:
// a value above MaxInt64 is a corrupt record, refused here by name
// (fix-lint-gosec, R-LG-1), so the archive is never indexed with a size
// or offset the conversion would wrap negative.
func zip64Field(b []byte, name string) (int64, error) {
	v := binary.LittleEndian.Uint64(b)
	if v > math.MaxInt64 {
		return 0, fmt.Errorf("importfmt: zip64 extra field (%s) above MaxInt64: a corrupt record", name)
	}
	return int64(v), nil // bounded by the check above, which gosec reads: no directive
}

// zip64Fields re-reads saturated 32-bit fields from the 0x0001 extra
// field (present fields appear in order: uncomp, comp, offset, disk),
// each through zip64Field.
func zip64Fields(extra []byte, comp, uncomp, localOff int64) (int64, int64, int64, error) {
	for i := 0; i+4 <= len(extra); {
		id := binary.LittleEndian.Uint16(extra[i:])
		size := int(binary.LittleEndian.Uint16(extra[i+2:]))
		if i+4+size > len(extra) {
			break
		}
		body := extra[i+4 : i+4+size]
		if id == 0x0001 {
			pos := 0
			var err error
			if uncomp == 0xFFFFFFFF && pos+8 <= len(body) {
				if uncomp, err = zip64Field(body[pos:], "uncompressed size"); err != nil {
					return 0, 0, 0, err
				}
				pos += 8
			}
			if comp == 0xFFFFFFFF && pos+8 <= len(body) {
				if comp, err = zip64Field(body[pos:], "compressed size"); err != nil {
					return 0, 0, 0, err
				}
				pos += 8
			}
			if localOff == 0xFFFFFFFF && pos+8 <= len(body) {
				if localOff, err = zip64Field(body[pos:], "local header offset"); err != nil {
					return 0, 0, 0, err
				}
			}
			return comp, uncomp, localOff, nil
		}
		i += 4 + size
	}
	return comp, uncomp, localOff, nil
}

// List serves the rewritten index (the same dirChildren view the
// staged zip fetcher gives).
func (z *zipRangeFetcher) List(_ context.Context, dir string) ([]FileInfo, error) {
	d, err := safeRel(dir)
	if err != nil {
		return nil, err
	}
	return dirChildren(z.idx, d), nil
}

// Open range-fetches one member: a single GET for the member's byte
// span (local header through the next member), header parsed and
// verified on the stream, then store passthrough or a flate reader —
// bounded to the declared compressed AND uncompressed sizes (a lying
// directory entry is a typed error, never a bomb).
func (z *zipRangeFetcher) Open(ctx context.Context, p string) (io.ReadCloser, int64, error) {
	want, err := safeRel(p)
	if err != nil {
		return nil, 0, err
	}
	var e *archiveEntry
	if i, ok := z.byPath[want]; ok {
		e = &z.idx[i]
	}
	if e == nil || e.meta == nil {
		return nil, 0, &FetchError{Path: want, NotFound: true}
	}
	m := e.meta
	if m.method != zipMethodStore && m.method != zipMethodDeflate {
		return nil, 0, &FetchError{Path: want, Err: fmt.Errorf("unsupported zip method %d", m.method)}
	}
	// Subtraction forms only (finding 1's class): additive checks wrap
	// negative for hostile ZIP64-derived offsets/sizes.
	if m.localOff < 0 || m.compSize < 0 || m.uncompSize < 0 ||
		m.localOff > z.total || zipLocalHdrLen+m.compSize > z.total-m.localOff {
		return nil, 0, &FetchError{Path: want, Err: errors.New("member offset/size outside the archive")}
	}
	// The member's span end: the next member's local header (binary
	// search over the index-time sorted offsets — 200k-member archives
	// opened one by one must not rescan the index per open, finding 4)
	// or the file end. The payload read is bounded to compSize
	// regardless — the span only bounds how far the response may run.
	spanEnd := z.total
	if pos := sort.Search(len(z.offsets), func(i int) bool { return z.offsets[i] > m.localOff }); pos < len(z.offsets) {
		spanEnd = z.offsets[pos]
	}

	cctx, cancel := context.WithTimeout(ctx, z.loc.opts.RequestTimeout)
	req, rerr := http.NewRequestWithContext(cctx, http.MethodGet, z.target, nil)
	if rerr != nil {
		cancel()
		return nil, 0, &FetchError{Path: want, Err: rerr}
	}
	req.Header.Set("User-Agent", "testorama-import/1")
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", m.localOff, spanEnd-1))
	resp, derr := z.loc.client.Do(req)
	if derr != nil {
		cancel()
		return nil, 0, &FetchError{Path: want, Err: derr}
	}
	if resp.StatusCode != http.StatusPartialContent {
		defer resp.Body.Close()
		cancel()
		return nil, 0, &FetchError{Path: want, Err: fmt.Errorf("range fetch: HTTP %s", resp.Status)}
	}

	// Parse the local header off the stream; verify the name.
	hdr := make([]byte, zipLocalHdrLen)
	if _, herr := io.ReadFull(resp.Body, hdr); herr != nil {
		_ = resp.Body.Close() // an abort path: the header's read error is returned; the body is a read-side close
		cancel()
		return nil, 0, &FetchError{Path: want, Err: fmt.Errorf("local header: %w", herr)}
	}
	if binary.LittleEndian.Uint32(hdr) != zipSigLocal {
		_ = resp.Body.Close() // an abort path: the signature error is returned; the body is a read-side close
		cancel()
		return nil, 0, &FetchError{Path: want, Err: errors.New("local header signature mismatch")}
	}
	nameLen := int64(binary.LittleEndian.Uint16(hdr[26:]))
	extraLen := int64(binary.LittleEndian.Uint16(hdr[28:]))
	if nameLen < 0 || extraLen < 0 || nameLen > 1<<16 || extraLen > 1<<16 ||
		zipLocalHdrLen+nameLen+extraLen+m.compSize > spanEnd-m.localOff {
		_ = resp.Body.Close() // an abort path: the length error is returned; the body is a read-side close
		cancel()
		return nil, 0, &FetchError{Path: want, Err: errors.New("local header lengths exceed the member span")}
	}
	name := make([]byte, nameLen)
	if _, herr := io.ReadFull(resp.Body, name); herr != nil {
		_ = resp.Body.Close() // an abort path: the name's read error is returned; the body is a read-side close
		cancel()
		return nil, 0, &FetchError{Path: want, Err: fmt.Errorf("local header name: %w", herr)}
	}
	if string(name) != m.name {
		_ = resp.Body.Close() // an abort path: the name mismatch is returned; the body is a read-side close
		cancel()
		return nil, 0, &FetchError{Path: want, Err: fmt.Errorf(
			"local header name %q does not match the directory entry %q", string(name), m.name)}
	}
	if extraLen > 0 {
		if _, herr := io.CopyN(io.Discard, resp.Body, extraLen); herr != nil {
			_ = resp.Body.Close() // an abort path: the extra field's read error is returned; the body is a read-side close
			cancel()
			return nil, 0, &FetchError{Path: want, Err: fmt.Errorf("local header extra: %w", herr)}
		}
	}

	// The payload: exactly compSize bytes off the stream, decoded per
	// the method, bounded to the declared uncompressed size.
	payload := io.LimitReader(resp.Body, m.compSize)
	data := payload // store
	if m.method == zipMethodDeflate {
		data = flate.NewReader(payload)
	}
	bound := &declaredBoundReader{r: data, declared: m.uncompSize, path: want}
	return &zipMemberRC{bound: bound, body: resp.Body, cancel: cancel}, m.uncompSize, nil
}

// Close is a no-op (no staging).
func (z *zipRangeFetcher) Close() error { return nil }

// declaredBoundReader fails the read once more than `declared` bytes
// came out — a central directory that under-reports a member's
// uncompressed size cannot stream a bomb through Open.
type declaredBoundReader struct {
	r        io.Reader
	declared int64
	seen     int64
	path     string
}

func (b *declaredBoundReader) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	b.seen += int64(n)
	if b.seen > b.declared {
		return n, fmt.Errorf("%w (%s: member inflates past its declared %d bytes)",
			ErrFileTooLarge, b.path, b.declared)
	}
	return n, err
}

// zipMemberRC ties the bounded member stream to the HTTP body and its
// cancel func.
type zipMemberRC struct {
	bound  *declaredBoundReader
	body   io.ReadCloser
	cancel context.CancelFunc
}

func (b *zipMemberRC) Read(p []byte) (int, error) { return b.bound.Read(p) }
func (b *zipMemberRC) Close() error {
	err := b.body.Close()
	b.cancel()
	return err
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
