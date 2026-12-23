package storage

// THE STORED CAPABILITY (openspec add-ingest-batch-packs, design §3): a
// batch pack must land BYTE-EXACT and be entered by RANGE, two things the
// base Storage cannot promise. The transparent compression layer frames a
// WHOLE object as one zstd stream (TZST1 + the frame), and a zstd stream
// is not seekable: an object written through it cannot be read by member
// range. So the pack takes a side door — Stored — that the real backends
// implement (PutStored is each backend's own Put; GetRange is a read at
// an offset, or a GetObject with a Range header), that the wrappers
// forward without re-framing (Compressed, obs.MeteredStore), and that a
// Storage without the capability resolves to through a fallback which is
// correct on every fake and never a real backend's path.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// Stored is the OPTIONAL byte-exact and ranged capability over Storage.
type Stored interface {
	Storage

	// PutStored writes key BYTE-EXACT: r's bytes land as they are, never
	// framed by a compression layer. The returned Object's Hash and Size
	// are the STORED bytes' (a pack's sha256 is its stored bytes').
	PutStored(ctx context.Context, key string, r io.Reader) (Object, error)

	// GetRange reads exactly length bytes of key from offset: one request
	// on a real backend (a read at an offset on fs; an S3 GetObject with
	// `Range: bytes=offset-(offset+length-1)`). A missing object and a
	// range the object's REAL size does not contain — an unsatisfiable
	// range (S3's 416), a short read of a truncated object, a long body
	// from a server that ignored the Range — both answer ErrNotFound; any
	// other failure flows on as itself, so a cancelled context never
	// reads as a miss. offset must be ≥ 0 and length > 0 (a usage error
	// otherwise, never ErrNotFound).
	GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error)
}

// AsStored resolves the Stored capability behind any wrappers, walking
// Unwrap() as AsFS does. ok=false when no layer carries it.
func AsStored(s Storage) (Stored, bool) {
	switch v := s.(type) {
	case Stored:
		return v, true
	case interface{ Unwrap() Storage }:
		return AsStored(v.Unwrap())
	}
	return nil, false
}

// StoredOr is AsStored with the fallback: a Storage without the capability
// answers through a view that writes with Put and slices a whole Get in
// memory — correct on every fake (the same view reads what it wrote),
// unused by a real backend.
func StoredOr(s Storage) Stored {
	if st, ok := AsStored(s); ok {
		return st
	}
	return fallbackStored{s}
}

// checkRange refuses a malformed request as a usage error, never as a miss.
func checkRange(offset, length int64) error {
	if offset < 0 || length <= 0 {
		return fmt.Errorf("storage: invalid range offset=%d length=%d", offset, length)
	}
	if offset > math.MaxInt64-length {
		return fmt.Errorf("storage: range overflows offset=%d length=%d", offset, length)
	}
	return nil
}

// fallbackStored adapts a plain Storage: PutStored is Put (byte-exact on
// any store that does not frame) and GetRange reads the whole object and
// slices it. It reads one byte past the range so an object that ends
// inside the range is told from one that contains it.
type fallbackStored struct {
	Storage
}

func (f fallbackStored) PutStored(ctx context.Context, key string, r io.Reader) (Object, error) {
	return f.Put(ctx, key, r)
}

func (f fallbackStored) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	if err := checkRange(offset, length); err != nil {
		return nil, err
	}
	rc, err := f.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	buf, err := io.ReadAll(io.LimitReader(rc, offset+length+1))
	if err != nil {
		return nil, fmt.Errorf("storage: range read %q: %w", key, err)
	}
	if int64(len(buf)) < offset+length {
		return nil, ErrNotFound
	}
	return buf[offset : offset+length], nil
}

// FS: the staged write is byte-exact by construction (tmp+rename, no
// framing), and a range is a seek plus one read of exactly length bytes.

// PutStored is FS.Put: the filesystem backend never frames.
func (f *FS) PutStored(ctx context.Context, key string, r io.Reader) (Object, error) {
	return f.Put(ctx, key, r)
}

// GetRange reads length bytes at offset; a file that ends inside the
// range answers ErrNotFound (the range is not inside the object).
func (f *FS) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	if err := checkRange(offset, length); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p, err := f.path(key)
	if err != nil {
		return nil, err
	}
	fh, err := os.Open(p) //nolint:gosec // G304: p is f.path(key), the guarded mapping Get uses (ValidateKey refuses the empty, absolute, dot and dot-dot segments; the root is the operator's TESTORAMA_STORAGE directory) (fix-lint-gosec, R-LG-4)
	if os.IsNotExist(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("storage: open %q: %w", p, err)
	}
	defer fh.Close()
	if _, err := fh.Seek(offset, io.SeekStart); err != nil {
		return nil, fmt.Errorf("storage: seek %q: %w", p, err)
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(fh, buf); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("storage: range read %q: %w", p, err)
	}
	return buf, nil
}

// S3: the spooled upload is byte-exact (S3.Put), and a range is one
// GetObject with a Range header.

// PutStored is S3.Put: the upload never frames.
func (s *S3) PutStored(ctx context.Context, key string, r io.Reader) (Object, error) {
	return s.Put(ctx, key, r)
}

// GetRange issues one GetObject with `Range: bytes=offset-last`. The
// HTTP status is the portable signal: the SDK types a missing key
// (NoSuchKey) but no 416 — portable S3s differ in the error CODE — so an
// unsatisfiable range is read off the status line. The body is read to
// one byte past the range and must be exactly length bytes: a truncated
// object (S3 clamps the end to the object's size and answers 206) and a
// server that ignored the Range (200, the whole object) both miss. Every
// other failure goes through the backend's verdict like the base methods'
// (add-storage-backpressure): a slow storage answers ErrSlow, a cancelled
// caller its own context error.
func (s *S3) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	if err := checkRange(offset, length); err != nil {
		return nil, err
	}
	objKey, err := s.key(key)
	if err != nil {
		return nil, err
	}
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objKey),
		Range:  aws.String(fmt.Sprintf("bytes=%d-%d", offset, offset+length-1)),
	})
	if err != nil {
		var noKey *s3types.NoSuchKey
		if errors.As(err, &noKey) {
			return nil, ErrNotFound
		}
		var re *awshttp.ResponseError
		if errors.As(err, &re) && re.HTTPStatusCode() == httpStatusRequestedRangeNotSatisfiable {
			return nil, ErrNotFound
		}
		return nil, s.verdict(ctx, "get range", key, err)
	}
	defer out.Body.Close()
	buf, err := io.ReadAll(io.LimitReader(out.Body, length+1))
	if err != nil {
		return nil, fmt.Errorf("storage: s3 get range %q: %w", key, err)
	}
	if int64(len(buf)) != length {
		return nil, ErrNotFound
	}
	return buf, nil
}

// httpStatusRequestedRangeNotSatisfiable is RFC 9110's 416 (named here
// so the S3 backend need not import net/http for one constant).
const httpStatusRequestedRangeNotSatisfiable = 416

// Compressed forwards both WITHOUT re-framing: PutStored goes to the
// wrapped backend's own byte-exact writer (never through the framing
// Put), GetRange to its ranged read (never through the un-framing Get,
// which would strip a TZST1 head the pack does not carry and hand back
// bytes at the wrong offsets).

func (c *Compressed) PutStored(ctx context.Context, key string, r io.Reader) (Object, error) {
	return StoredOr(c.inner).PutStored(ctx, key, r)
}

func (c *Compressed) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	return StoredOr(c.inner).GetRange(ctx, key, offset, length)
}

// CompressionOf reports the transparent layer's settings where a pack
// writer stands: ok=false when no layer under s compresses (TESTORAMA_ZSTD
// is off — every member is stored raw), true with the level and the extra
// skip-list otherwise. A member's payload follows the wrapper's own law.
func CompressionOf(s Storage) (opts CompressionOptions, ok bool) {
	switch v := s.(type) {
	case *Compressed:
		return v.opts, true
	case interface{ Unwrap() Storage }:
		return CompressionOf(v.Unwrap())
	}
	return CompressionOptions{}, false
}

var _ Stored = (*FS)(nil)
var _ Stored = (*S3)(nil)
var _ Stored = (*Compressed)(nil)
