// Package storage implements the object-storage abstraction of spec 03:
//
//	Storage is the source of truth and is immutable; the DB is a rebuildable
//	index.
//
// Layout (keys are relative paths, opaque to clients):
//
//	p/{project}/l/{launchId}/raw/…      uploaded bytes, unchanged
//	p/{project}/l/{launchId}/quarantine/…  unparsable / rejected files
//	blobs/{sha256}                      content-addressed attachments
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
	"strings"
)

// ErrNotFound is returned by Get/Delete/Exists-style reads for a missing key.
var ErrNotFound = errors.New("storage: object not found")

// Object describes a stored object. Hash is the sha256 hex of the content
// where computable (always for Put/PutIfAbsent results; empty for List on
// backends that do not track it).
type Object struct {
	Key  string `json:"key"`
	Size int64  `json:"size"`
	Hash string `json:"hash,omitempty"`
}

// Storage is the backend-agnostic object store (spec 03 "Abstraction").
type Storage interface {
	// Put writes key with r's content (staging then atomic publish) and
	// returns the object with its sha256.
	Put(ctx context.Context, key string, r io.Reader) (Object, error)
	// PutIfAbsent always writes the content (staging + unconditional
	// publish) and reports whether an object was already present. Presence
	// is never trusted to skip the write: a corrupt or truncated object
	// under a content-addressed key is repaired by construction (spec 03
	// dedup semantics — the sweep race is closed by construction).
	PutIfAbsent(ctx context.Context, key string, r io.Reader) (Object, bool, error)
	// Get opens key for reading.
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	// Exists reports whether key is present.
	Exists(ctx context.Context, key string) (bool, error)
	// Delete removes key (idempotent: missing keys are not an error).
	Delete(ctx context.Context, key string) error
	// List returns objects under prefix in key order (rebuild/GC scans only).
	List(ctx context.Context, prefix string) ([]Object, error)
}

// ValidateKey rejects keys that could escape the layout (path traversal).
func ValidateKey(key string) error {
	if key == "" {
		return fmt.Errorf("storage: empty key")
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

// Open resolves a backend URL: fs://dir or s3://bucket/prefix?region=…&endpoint=…&pathstyle=1.
func Open(raw string) (Storage, error) {
	i := strings.Index(raw, "://")
	if i <= 0 {
		return nil, fmt.Errorf("storage: %q needs a scheme (fs:// or s3://)", raw)
	}
	scheme, rest := raw[:i], raw[i+3:]
	switch scheme {
	case "fs", "file":
		return NewFS(rest)
	case "s3":
		return openS3(rest)
	default:
		return nil, fmt.Errorf("storage: unsupported scheme %q", scheme)
	}
}
