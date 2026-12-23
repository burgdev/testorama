// Transparent zstd compression at the Storage boundary (spec 03: "ON by
// default"). Design notes:
//
//   - Hashing/dedup is over UNCOMPRESSED bytes: the wrapper computes the
//     sha256 of the original content and returns it as the object hash, so
//     content addressing (blobs/{sha256}) and rebuild refs stay stable
//     regardless of encoding. Ingest computes its hashes over in-memory
//     bytes anyway — the two agree.
//   - Encoding metadata travels IN the object as a tiny framed header
//     ("TZST1" + zstd frame) instead of backend metadata: identical
//     behavior on fs and S3, no extra Head round-trips on Get.
//   - A type-aware skip-list sniffs magic bytes at Put time (jpeg/png/gif/
//     webp, avif/mp4/mov via the ISOBMFF "ftyp" box, webm/mkv, zip, pdf,
//     woff2, gzip, raw zstd) — already-compressed media is stored
//     byte-identical. Skip-list entries are config-extensible via
//     TESTORAMA_ZSTD_SKIP (known names are no-ops; "hex:<hexbytes>" adds a
//     magic prefix).
//   - Get decompresses transparently (report viewing included); objects
//     written before compression existed carry no header and pass through.
//   - A frame the decoder rejects is marked storage.ErrCorrupt (at the
//     open's reset and in the framed reader's Read); an error of the
//     underlying stream (a transport failure, a cancellation) passes
//     through unmarked. The verifying reader over the server's store
//     (internal/blobstore) reads the mark as a verdict and flags the
//     ledger row (openspec fix-storage-trust-registered-blobs, design
//     §4): presence is never probed for on a write path, so detection
//     is the repair's only trigger.
package storage

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"
)

// zstdFrameMagic marks objects stored by this wrapper. The trailing version
// byte leaves room for a future frame format change without misreading
// existing objects.
var zstdFrameMagic = []byte("TZST1")

// rawZstdMagic is the RFC 8878 frame magic (the "zstd" skip-list entry).
// A framed object is ALWAYS "TZST1" followed by a raw zstd frame, so Get
// requires both magics before treating an object as framed — that second
// check disambiguates user files whose first bytes merely happen to spell
// the ASCII "TZST1" (stored uncompressed via the skip list).
var rawZstdMagic = []byte{0x28, 0xB5, 0x2F, 0xFD}

// sniffLen covers every builtin magic plus slack for the ISOBMFF box header.
const sniffLen = 32

// builtinSkip lists the spec-03 skip-list: content signatures of
// already-compressed formats. The structural matches (RIFF/WEBP, ftyp box)
// are handled in skip(); name entries here double as the accepted values of
// TESTORAMA_ZSTD_SKIP.
var builtinSkip = []struct {
	name   string
	prefix []byte
}{
	{"png", []byte{0x89, 'P', 'N', 'G'}},
	{"jpeg", []byte{0xFF, 0xD8, 0xFF}},
	{"gif", []byte("GIF8")},
	{"webm", []byte{0x1A, 0x45, 0xDF, 0xA3}}, // EBML (webm/mkv)
	{"zip", []byte{'P', 'K', 0x03, 0x04}},
	{"pdf", []byte("%PDF")},
	{"woff2", []byte("wOF2")},
	{"gzip", []byte{0x1F, 0x8B}},
	{"zstd", rawZstdMagic},
	{"testorama", zstdFrameMagic}, // never re-frame our own framed objects
}

// minZstdLevel / maxZstdLevel bound the numeric zstd level knob (mapped to
// the library's encoder presets; the CLI zstd scale is 1..22).
const (
	minZstdLevel = 1
	maxZstdLevel = 22
)

// CompressionOptions tunes the transparent compression layer.
type CompressionOptions struct {
	// Enabled turns compression on (spec default: on).
	Enabled bool
	// Level is the zstd numeric level (spec default 3; decompression speed
	// is level-independent, so reads stay cheap at any level).
	Level int
	// extraSkip holds config-added magic prefixes (TESTORAMA_ZSTD_SKIP).
	extraSkip [][]byte
}

// DefaultCompression is spec 03's default: on, level 3.
func DefaultCompression() CompressionOptions {
	return CompressionOptions{Enabled: true, Level: 3}
}

// CompressionFromEnv resolves TESTORAMA_ZSTD (on|off, default on),
// TESTORAMA_ZSTD_LEVEL (1..22, default 3) and TESTORAMA_ZSTD_SKIP (comma
// list of builtin names — no-ops — and "hex:<hex>" magic prefixes).
// Malformed values fail loudly: a typo must break boot, not silently
// disable compression.
func CompressionFromEnv() (CompressionOptions, error) {
	opts := DefaultCompression()
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TESTORAMA_ZSTD"))) {
	case "", "on", "1", "true":
	case "off", "0", "false":
		opts.Enabled = false
	default:
		return opts, fmt.Errorf("storage: TESTORAMA_ZSTD must be on|off")
	}
	if v := strings.TrimSpace(os.Getenv("TESTORAMA_ZSTD_LEVEL")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < minZstdLevel || n > maxZstdLevel {
			return opts, fmt.Errorf("storage: TESTORAMA_ZSTD_LEVEL must be %d..%d, got %q",
				minZstdLevel, maxZstdLevel, v)
		}
		opts.Level = n
	}
	if v := strings.TrimSpace(os.Getenv("TESTORAMA_ZSTD_SKIP")); v != "" {
		for _, ent := range strings.Split(v, ",") {
			ent = strings.ToLower(strings.TrimSpace(ent))
			if ent == "" {
				continue
			}
			if h, ok := strings.CutPrefix(ent, "hex:"); ok {
				b, err := hex.DecodeString(h)
				if err != nil || len(b) == 0 {
					return opts, fmt.Errorf("storage: TESTORAMA_ZSTD_SKIP entry %q needs non-empty hex bytes", ent)
				}
				opts.extraSkip = append(opts.extraSkip, b)
				continue
			}
			known := false
			for _, m := range builtinSkip {
				if ent == m.name {
					known = true
					break
				}
			}
			if !known {
				return opts, fmt.Errorf("storage: TESTORAMA_ZSTD_SKIP entry %q is not a builtin name (use hex:<bytes> for custom magics)", ent)
			}
		}
	}
	return opts, nil
}

// Compressed is a transparent compression wrapper over any Storage backend;
// it is itself a full Storage, so fs and S3 behave identically through it.
type Compressed struct {
	inner Storage
	opts  CompressionOptions

	encPool sync.Pool // *zstd.Encoder
	decPool sync.Pool // *zstd.Decoder
}

// NewCompressed wraps inner with the zstd layer.
func NewCompressed(inner Storage, opts CompressionOptions) (*Compressed, error) {
	if opts.Level == 0 {
		opts.Level = 3
	}
	c := &Compressed{inner: inner, opts: opts}
	c.encPool.New = func() any {
		e, err := zstd.NewWriter(nil,
			zstd.WithEncoderLevel(zstd.EncoderLevelFromZstd(opts.Level)),
			zstd.WithEncoderConcurrency(1), // deterministic frames, cheap to pool
		)
		if err != nil {
			panic(err) // option error only; construction cannot fail otherwise
		}
		return e
	}
	c.decPool.New = func() any {
		d, err := zstd.NewReader(nil,
			zstd.WithDecoderConcurrency(1),
			zstd.WithDecoderLowmem(true),
		)
		if err != nil {
			panic(err)
		}
		return d
	}
	return c, nil
}

// Unwrap exposes the wrapped backend (type assertions by callers).
func (c *Compressed) Unwrap() Storage { return c.inner }

// skip reports whether head (a sniff of the original bytes) matches the
// skip-list: stored byte-identical, no recompression.
func (c *Compressed) skip(head []byte) bool { return skipListed(head, c.opts.extraSkip) }

// skipListed is the skip-list itself (openspec add-ingest-batch-packs:
// ONE law for the transparent layer's Put and the pack encoder's member
// payloads): the structural matches, the builtin signatures, then the
// config-added prefixes (TESTORAMA_ZSTD_SKIP).
func skipListed(head []byte, extra [][]byte) bool {
	if len(head) >= 12 && bytes.HasPrefix(head, []byte("RIFF")) &&
		bytes.Equal(head[8:12], []byte("WEBP")) {
		return true
	}
	// ISOBMFF "ftyp" box at offset 4: mp4, mov, avif, heic — all already
	// compressed media containers.
	if len(head) >= 8 && bytes.Equal(head[4:8], []byte("ftyp")) {
		return true
	}
	for _, m := range builtinSkip {
		if bytes.HasPrefix(head, m.prefix) {
			return true
		}
	}
	for _, p := range extra {
		if bytes.HasPrefix(head, p) {
			return true
		}
	}
	return false
}

// Put stores content compressed unless the skip-list matches (then the
// bytes pass through untouched). The returned hash is the sha256 of the
// UNCOMPRESSED content in both cases (spec 03: dedup over uncompressed
// bytes); Size is the stored (encoded) size.
func (c *Compressed) Put(ctx context.Context, key string, r io.Reader) (Object, error) {
	br := bufio.NewReaderSize(r, sniffLen)
	head, _ := br.Peek(sniffLen) // short content peeks shorter; that is fine
	if c.skip(head) {
		return c.inner.Put(ctx, key, br)
	}
	h := sha256.New()
	enc := c.encPool.Get().(*zstd.Encoder)
	pr, pw := io.Pipe()
	enc.Reset(pw)
	go func() {
		// ReadFrom streams the whole source through the encoder; Close
		// flushes the final frame block before the pipe signals EOF.
		_, err := enc.ReadFrom(io.TeeReader(br, h))
		if err == nil {
			err = enc.Close()
		}
		c.encPool.Put(enc)
		pw.CloseWithError(err)
	}()
	obj, err := c.inner.Put(ctx, key, io.MultiReader(bytes.NewReader(zstdFrameMagic), pr))
	if err != nil {
		// Unblock the encoder goroutine if Put stopped reading early.
		_ = pr.CloseWithError(err)
		return Object{}, err
	}
	obj.Hash = hex.EncodeToString(h.Sum(nil)) // uncompressed addressing
	return obj, nil
}

// framedLen is one full header sniff: the frame magic plus the raw zstd
// magic that must follow it (len of package slice vars — not a const
// expression, but fixed at init).
var framedLen = len(zstdFrameMagic) + len(rawZstdMagic)

// headerPeek is what Get reads at the open: the two magics, the frame
// header's at most 14 bytes and the first block header's 3, so a frame
// header the decoder rejects is the OPEN's error (a verdict without an
// EOF for the verifying reader), not the first Read's.
var headerPeek = framedLen + zstd.HeaderMaxSize

// Get opens the object, decompressing framed objects transparently.
func (c *Compressed) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	rc, err := c.inner.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	br := bufio.NewReaderSize(&taggedStream{r: rc}, headerPeek)
	head, perr := br.Peek(headerPeek)
	// Ours only when BOTH magics line up: "TZST1" + a raw zstd frame
	// header. The second check is a collision guard: the skip-list stores
	// user files whose first bytes literally spell "TZST1" uncompressed,
	// and stripping their 5-byte prefix to zstd-decode the remainder would
	// corrupt them. (A file crafted as "TZST1" + real zstd bytes stays
	// indistinguishable from a framed object — the accepted cost of
	// in-band framing; the skip-list entry at least keeps such files
	// byte-stable at Put time.)
	if len(head) >= framedLen && bytes.Equal(head[:len(zstdFrameMagic)], zstdFrameMagic) &&
		bytes.Equal(head[len(zstdFrameMagic):framedLen], rawZstdMagic) {
		// The frame header is read AT THE OPEN (the decoder itself reads it
		// lazily, on the first Read): a header it rejects here — a reserved
		// bit, a header cut short by the object's own end — is the open's
		// ErrCorrupt. A stream error that cut the peek short is left to the
		// stream: the first Read answers it, unmarked. (A short object simply
		// peeks short: the header decoder reads what it needs.)
		if perr == nil || !fromStream(perr) {
			var hdr zstd.Header
			if herr := hdr.Decode(head[len(zstdFrameMagic):]); herr != nil {
				_ = rc.Close()
				return nil, markCorrupt("zstd frame header", herr)
			}
		}
		// Ours: drop the frame magic (Peek does not consume) so the decoder
		// starts at the actual zstd frame.
		if _, derr := io.CopyN(io.Discard, br, int64(len(zstdFrameMagic))); derr != nil {
			_ = rc.Close()
			return nil, fmt.Errorf("storage: zstd frame: %w", derr)
		}
		dec := c.decPool.Get().(*zstd.Decoder)
		if err := dec.Reset(br); err != nil {
			c.decPool.Put(dec)
			_ = rc.Close()
			return nil, markCorrupt("zstd reset", err)
		}
		return &framedReadCloser{dec: dec, pool: &c.decPool, orig: rc}, nil
	}
	// Not ours: pass the peeked bytes + the rest through untouched (also
	// covers objects written before compression existed).
	return &plainReadCloser{Reader: br, orig: rc}, nil
}

// Exists delegates unchanged.
func (c *Compressed) Exists(ctx context.Context, key string) (bool, error) {
	return c.inner.Exists(ctx, key)
}

// Delete delegates unchanged.
func (c *Compressed) Delete(ctx context.Context, key string) error {
	return c.inner.Delete(ctx, key)
}

// List delegates unchanged (sizes are stored sizes; ModTime survives).
func (c *Compressed) List(ctx context.Context, prefix string) ([]Object, error) {
	return c.inner.List(ctx, prefix)
}

var _ Storage = (*Compressed)(nil)

// framedReadCloser reads the decoder stream and returns the decoder to the
// pool when the underlying object closes.
type framedReadCloser struct {
	dec  *zstd.Decoder
	pool *sync.Pool
	orig io.ReadCloser
}

func (f *framedReadCloser) Read(p []byte) (int, error) {
	n, err := f.dec.Read(p)
	if err == nil {
		return n, nil
	}
	return n, markCorrupt("zstd frame", err)
}

// ErrCorrupt marks a stored frame the store's own decoder rejects: a bad
// frame header, a block that does not decode, a CRC mismatch, a frame cut
// short at rest. It is a verdict without an EOF for the verifying reader
// over the server's store (internal/blobstore flags the ledger row on
// this sentinel alone). An error of the underlying stream — a transport
// failure, the caller's cancellation — is NOT marked: it carries the
// streamError tag and passes through as the store's own error.
var ErrCorrupt = errors.New("storage: corrupt object")

// streamError tags the errors of the underlying object stream: the
// decoder hands them on untouched, and they are the one class of read
// error that is no evidence about the object.
type streamError struct{ error }

func (e *streamError) Unwrap() error { return e.error }

// taggedStream wraps the object stream so every error it yields but
// io.EOF carries the streamError tag (io.EOF is left alone: the decoder
// reads it as the clean end of a frame, and converts it to
// io.ErrUnexpectedEOF when the frame is cut short — THAT one is the
// object's truncation, the decoder's rejection).
type taggedStream struct{ r io.Reader }

func (t *taggedStream) Read(p []byte) (int, error) {
	n, err := t.r.Read(p)
	if err != nil && err != io.EOF {
		err = &streamError{error: err}
	}
	return n, err
}

func fromStream(err error) bool {
	var se *streamError
	return errors.As(err, &se)
}

// markCorrupt wraps a decoder error: a rejection (anything that is
// neither the stream's own error nor a closed decoder — a pooling bug,
// not the object's state) is marked ErrCorrupt; the stream's error is
// returned unchanged.
func markCorrupt(where string, err error) error {
	if fromStream(err) || errors.Is(err, zstd.ErrDecoderClosed) || errors.Is(err, io.EOF) {
		return err
	}
	return fmt.Errorf("%w: %s: %w", ErrCorrupt, where, err)
}

func (f *framedReadCloser) Close() error {
	// Return the decoder WITHOUT Close: pooled decoders are Reset on next
	// use, but Decoder.Close is permanent — a closed decoder in the pool
	// poisons the next Get with "decoder used after Close" (encoder Close
	// is different: it just flushes, and Close+Reset is the documented
	// pooling pattern there).
	f.pool.Put(f.dec)
	return f.orig.Close()
}

// plainReadCloser closes the underlying object only.
type plainReadCloser struct {
	io.Reader
	orig io.ReadCloser
}

func (p *plainReadCloser) Close() error { return p.orig.Close() }
