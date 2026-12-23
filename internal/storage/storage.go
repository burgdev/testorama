// Package storage implements the object-storage abstraction of spec 03:
//
//	Storage is the source of truth and is immutable; the DB is a rebuildable
//	index.
//
// THE BACKENDS WRITE; THE LEDGER DECIDES (openspec
// fix-storage-trust-registered-blobs). A content-addressed blob's write
// asks the blobs ledger first — through internal/blobstore's door — and
// the backends carry no put-if-absent: presence is never probed for on a
// write path (the probe cost one request per blob, and a dedup hit still
// rewrote the whole object). A registered hash lands no request; any
// other hash lands one Put. Presence is verified lazily instead: by the
// verifying read over the server's store (a not-found, a hash mismatch or
// a frame the decoder rejects flags the ledger row) and by the GC's daily
// verify (from the listing it already makes).
//
// Layout (keys are relative paths, opaque to clients):
//
//	p/{project}/l/{testRunId}/raw/…      uploaded bytes, unchanged (at or
//	                                     above the pack ceiling)
//	p/{project}/l/{testRunId}/packs/{batchId}.tpk
//	                                     ONE pack per ingest batch: every
//	                                     file below the pack ceiling as a
//	                                     framed member, indexed in the DB
//	                                     and read by range (add-ingest-
//	                                     batch-packs; storage.Stored)
//	p/{project}/l/{testRunId}/quarantine/…  unparsable / rejected files
//	                                     (written by builds before the
//	                                     packs; a parse failure is a raw
//	                                     member now)
//	blobs/{sha256}                      content-addressed attachments
//	                                     (logical key; the fs backend fans
//	                                     these out on disk as
//	                                     blobs/{sha256[:2]}/{sha256} —
//	                                     256 leaf dirs, Docker-registry
//	                                     style; S3 stores the flat key)
//	tmp/…                               staging; atomic rename into final paths
//
// Backends: fs (default; atomic tmp+rename, fsync on close) and s3
// (aws-sdk-go-v2; sha256 computed client-side). Chosen via TESTORAMA_STORAGE.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
)

// ErrNotFound is returned by Get/Delete/Exists-style reads for a missing key.
var ErrNotFound = errors.New("storage: object not found")

// ErrCorrupt (declared in zstd.go) marks a stored frame the decoder rejects.

// Object describes a stored object. Hash is the sha256 hex of the content
// where computable (always for Put results; empty for List on
// backends that do not track it). ModTime is the backend-reported last
// modification time where available (fs mtime / S3 LastModified; zero when
// unknown) — used by the GC sweep's grace window, never for addressing.
type Object struct {
	Key     string    `json:"key"`
	Size    int64     `json:"size"`
	Hash    string    `json:"hash,omitempty"`
	ModTime time.Time `json:"modTime,omitempty"`
}

// Storage is the backend-agnostic object store (spec 03 "Abstraction").
type Storage interface {
	// Put writes key with r's content (staging then atomic publish) and
	// returns the object with its sha256. It never probes presence: a
	// content-addressed write's dedup is the blobs ledger's verdict
	// (internal/blobstore), not the backend's.
	Put(ctx context.Context, key string, r io.Reader) (Object, error)
	// Get opens key for reading.
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	// Exists reports whether key is present.
	Exists(ctx context.Context, key string) (bool, error)
	// Delete removes key (idempotent: missing keys are not an error).
	Delete(ctx context.Context, key string) error
	// List returns objects under prefix in key order (rebuild/GC scans only).
	List(ctx context.Context, prefix string) ([]Object, error)
}

// ValidateKey rejects keys that could escape the layout (path traversal,
// scheme-relative prefixes, backslashes, NUL bytes, and Windows
// drive/volume prefixes).
func ValidateKey(key string) error {
	if key == "" {
		return fmt.Errorf("storage: empty key")
	}
	if strings.ContainsRune(key, 0) {
		return fmt.Errorf("storage: NUL byte in key %q", key)
	}
	if strings.HasPrefix(key, "//") || strings.HasPrefix(key, "/\\") {
		return fmt.Errorf("storage: scheme-relative key %q", key)
	}
	if strings.Contains(key, "\\") {
		return fmt.Errorf("storage: backslash in key %q", key)
	}
	if filepath.VolumeName(key) != "" || isWindowsDrivePrefix(key) {
		return fmt.Errorf("storage: volume prefix in key %q", key)
	}
	if strings.HasPrefix(key, "/") {
		return fmt.Errorf("storage: absolute key %q", key)
	}
	for _, seg := range strings.Split(key, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("storage: invalid key segment in %q", key)
		}
	}
	return nil
}

// isWindowsDrivePrefix reports an ASCII "<letter>:" prefix (e.g. "C:/..."
// or "C:foo") regardless of host OS — filepath.VolumeName only detects
// drive prefixes on Windows, so this keeps Linux tests and servers enforcing
// the same cross-platform key grammar.
func isWindowsDrivePrefix(key string) bool {
	if len(key) < 2 || key[1] != ':' {
		return false
	}
	c := key[0]
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// BlobKey builds the ORG-SCOPED content-addressed blob key
// {org}/blobs/{sha256} (add-orgs-tenancy rule 7b: the ledger is keyed
// (org_id, hash) and cross-org dedupe is FORBIDDEN — the org prefix in
// the key makes two tenants' identical content two distinct objects).
func BlobKey(orgID, hash string) string { return orgID + "/blobs/" + hash }

// BlobKeyParts parses a blob key into (orgID, hash); ok=false for every
// other key shape.
func BlobKeyParts(key string) (orgID, hash string, ok bool) {
	segs := strings.Split(key, "/")
	if len(segs) != 3 || segs[1] != "blobs" {
		return "", "", false
	}
	return segs[0], segs[2], true
}

// AsFS resolves the *FS root behind any wrappers (compression, metering)
// — nil when the root backend is not fs (disk-cap checks and manual-delete
// paths must survive the default-on compression wrapper).
func AsFS(s Storage) *FS {
	switch v := s.(type) {
	case *FS:
		return v
	case *Compressed:
		return AsFS(v.inner)
	case interface{ Unwrap() Storage }:
		return AsFS(v.Unwrap())
	}
	return nil
}

// Open resolves a backend URL: fs://dir or
// s3://bucket/prefix?region=…&endpoint=…&pathstyle=1[&ambient=1]. S3
// credentials come from env keys by default (AWS_ACCESS_KEY_ID/
// AWS_SECRET_ACCESS_KEY; openspec reduce-srv-binary) — ?ambient=1 opts
// into the SDK's full chain, installed by the fat binary.
// The resolved backend is wrapped with the transparent zstd layer (spec 03:
// compression ON by default; TESTORAMA_ZSTD=off disables, TESTORAMA_ZSTD_LEVEL
// and TESTORAMA_ZSTD_SKIP tune it). Hashing/dedup stays over uncompressed
// bytes — the wrapper addresses objects by the uncompressed sha256.
func Open(raw string) (Storage, error) {
	i := strings.Index(raw, "://")
	if i <= 0 {
		return nil, fmt.Errorf("storage: %q needs a scheme (fs:// or s3://)", raw)
	}
	scheme, rest := raw[:i], raw[i+3:]
	var inner Storage
	var err error
	switch scheme {
	case "fs", "file":
		inner, err = NewFS(rest)
	case "s3":
		inner, err = openS3(rest)
	default:
		return nil, fmt.Errorf("storage: unsupported scheme %q", scheme)
	}
	if err != nil {
		return nil, err
	}
	opts, cerr := CompressionFromEnv()
	if cerr != nil {
		return nil, cerr
	}
	if !opts.Enabled {
		return inner, nil
	}
	return NewCompressed(inner, opts)
}
