package storage

// THE TWO ROOTS (openspec add-cold-storage-tier, design §2). The HOT root
// is the store every caller already holds; the COLD root is an optional
// second one the gc job moves unread objects to. The pair is ONE store
// whose every method acts on the hot root and whose Unwrap leads to it,
// so every signature and every resolver (AsFS, GateOf, BatchWidthOf,
// AsStored, CompressionOf) keeps its meaning: hot. The cold root is
// reached by one explicit resolver behind the wrappers, ColdOf, as GateOf
// reaches the gate: code that was not taught about the tier keeps writing
// hot.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
)

const (
	// ColdMarkerKey is the cold root's marker, written before the first
	// move (design §2.3): an unmounted disk or a mistyped bucket answers
	// not-found for every key, and only the marker tells that from a lost
	// object.
	ColdMarkerKey = "tier/cold-root"
	// coldProbePrefix names the sweep's one-store probe (design §2.1 C3).
	coldProbePrefix = "tier/probe-"
	// coldMarkerBody is the marker's content; nothing reads it.
	coldMarkerBody = "testorama cold storage root\n"

	// coldSetting names the setting and its env in every boot failure.
	coldSetting = "storage.cold_url (TESTORAMA_STORAGE_COLD)"
)

// ErrColdUnavailable is the answer for an object that would be in a cold
// root that is not configured or not available (design §5.3 C19). It is
// never a miss: nothing is flagged on it, and putting the setting or the
// mount back restores the read.
var ErrColdUnavailable = errors.New("storage: the cold root is not configured or not available")

// Tiered is the pair of roots. Its Storage methods act on the hot root.
type Tiered struct {
	Storage
	cold *Cold
}

// Unwrap exposes the hot root: every existing resolver keeps meaning hot.
// Tiered implements no Stored method of its own, so AsStored walks on to
// the hot root's.
func (t *Tiered) Unwrap() Storage { return t.Storage }

// Cold is the cold root of a pair.
type Cold struct {
	store   Storage
	backend string // "fs" or "s3"
	movable bool
	meter   sync.Once
}

// Store is the cold root's store (compressed like the hot one, with its
// own write gate on S3).
func (c *Cold) Store() Storage { return c.store }

// Backend is the cold root's URL scheme, "fs" or "s3".
func (c *Cold) Backend() string { return c.backend }

// Movable reports whether the cold backend can write byte-exact and read
// by range (design §2.2 C4); false turns the moves off.
func (c *Cold) Movable() bool { return c.movable }

// Meter wraps the cold store once (the server's metering, under the
// labels cold-fs and cold-s3). Call before the first request.
func (c *Cold) Meter(wrap func(Storage) Storage) {
	c.meter.Do(func() { c.store = wrap(c.store) })
}

// HasMarker reports whether the cold root's marker stands.
func (c *Cold) HasMarker(ctx context.Context) (bool, error) {
	return c.store.Exists(ctx, ColdMarkerKey)
}

// WriteMarker writes the cold root's marker.
func (c *Cold) WriteMarker(ctx context.Context) error {
	_, err := StoredOr(c.store).PutStored(ctx, ColdMarkerKey, strings.NewReader(coldMarkerBody))
	return err
}

// Probe proves the two roots are not one store under two names (design
// §2.1 C3, two spellings of one endpoint escape the boot's string check):
// a random key is written to the cold root and asked of the hot one, then
// deleted. same=true means one store. An error means nothing was proven.
func (c *Cold) Probe(ctx context.Context, hot Storage) (same bool, err error) {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return false, fmt.Errorf("storage: cold probe: %w", err)
	}
	key := coldProbePrefix + hex.EncodeToString(nonce[:])
	defer func() {
		// The probe key is deleted either way; a delete that fails leaves
		// one small object, reported through err when nothing else did.
		if derr := c.store.Delete(context.WithoutCancel(ctx), key); derr != nil && err == nil {
			err = fmt.Errorf("storage: cold probe delete: %w", derr)
		}
	}()
	if _, err := StoredOr(c.store).PutStored(ctx, key, bytes.NewReader(nonce[:])); err != nil {
		return false, fmt.Errorf("storage: cold probe write: %w", err)
	}
	same, err = hot.Exists(ctx, key)
	if err != nil {
		return false, fmt.Errorf("storage: cold probe read: %w", err)
	}
	return same, nil
}

// ColdOf resolves the cold root behind any wrappers; nil when the store
// has none (the setting is unset, or a bare store).
func ColdOf(s Storage) *Cold {
	for s != nil {
		switch v := s.(type) {
		case *Tiered:
			return v.cold
		case interface{ Unwrap() Storage }:
			s = v.Unwrap()
		default:
			return nil
		}
	}
	return nil
}

// HotOf resolves the pair's hot root behind any wrappers, below the
// server's place-aware reader: the sweep's decoded read of a hot copy.
// s itself when it is no pair.
func HotOf(s Storage) Storage {
	for w := s; w != nil; {
		switch v := w.(type) {
		case *Tiered:
			return v.Storage
		case interface{ Unwrap() Storage }:
			w = v.Unwrap()
		default:
			return s
		}
	}
	return s
}

// NewTiered pairs two opened stores: the constructor OpenPair ends in,
// and the seam a test hands its own backends through. The capability
// check reads the cold BACKEND, never a wrapper (design §2.2 C4:
// Compressed always satisfies Stored through its fallback).
func NewTiered(hot, cold Storage, backend string) *Tiered {
	_, movable := rootOf(cold).(Stored)
	if !movable {
		slog.Warn("storage: the cold root's backend cannot write byte-exact and read by range: nothing moves there (objects already cold stay readable)",
			"setting", coldSetting)
	}
	return &Tiered{Storage: hot, cold: &Cold{store: cold, backend: backend, movable: movable}}
}

// OpenPair opens the hot root and, when coldURL is set, the cold one:
// the two forms of the storage URL, parsed by the same function, with the
// same compression settings and credentials, and one write gate each. An
// unset coldURL answers the hot store alone. A malformed cold URL, or a
// cold root equal to, inside or around the hot root, fails naming the
// setting.
func OpenPair(hotURL, coldURL string, opts OpenOptions) (Storage, error) {
	hot, err := OpenWith(hotURL, opts)
	if err != nil {
		return nil, err
	}
	if coldURL == "" {
		return hot, nil
	}
	cold, err := OpenWith(coldURL, opts)
	if err != nil {
		return nil, fmt.Errorf("storage: %s: %w", coldSetting, err)
	}
	if err := checkDisjoint(hot, hotURL, cold, coldURL); err != nil {
		return nil, fmt.Errorf("storage: %s: %w", coldSetting, err)
	}
	scheme, _, _ := strings.Cut(coldURL, "://")
	if scheme != "s3" {
		scheme = "fs"
	}
	return NewTiered(hot, cold, scheme), nil
}

// checkDisjoint refuses equal or nested roots (design §2.1 C3): a move
// onto the same object would end with deleting it. fs compares the
// resolved real paths; S3 the endpoint, bucket and prefix.
func checkDisjoint(hot Storage, hotURL string, cold Storage, coldURL string) error {
	const refusal = "the cold root must not be the hot root, inside it or around it"
	hf, cf := AsFS(hot), AsFS(cold)
	if hf != nil && cf != nil {
		hp, err := filepath.EvalSymlinks(hf.Root())
		if err != nil {
			return fmt.Errorf("resolve the hot root: %w", err)
		}
		cp, err := filepath.EvalSymlinks(cf.Root())
		if err != nil {
			return fmt.Errorf("resolve the cold root: %w", err)
		}
		if within(filepath.ToSlash(hp), filepath.ToSlash(cp)) || within(filepath.ToSlash(cp), filepath.ToSlash(hp)) {
			return fmt.Errorf("%s (%s and %s)", refusal, hp, cp)
		}
		return nil
	}
	hs, cs := s3Of(hot), s3Of(cold)
	if hs == nil || cs == nil {
		return nil // fs beside s3: two stores by construction
	}
	he, ce := s3Endpoint(hotURL), s3Endpoint(coldURL)
	if he != ce || hs.bucket != cs.bucket {
		return nil
	}
	if within(hs.prefix, cs.prefix) || within(cs.prefix, hs.prefix) {
		return fmt.Errorf("%s (bucket %s, prefixes %q and %q)", refusal, hs.bucket, hs.prefix, cs.prefix)
	}
	return nil
}

// within reports whether path is outer or lies under it. The empty outer
// is a bucket's root: everything is within it.
func within(outer, path string) bool {
	outer = strings.TrimSuffix(outer, "/")
	return outer == "" || path == outer || strings.HasPrefix(path, outer+"/")
}

// s3Endpoint is an s3 URL's ?endpoint= in one spelling: scheme and host
// lower-cased, no trailing slash. "" is the provider's default.
func s3Endpoint(raw string) string {
	_, query, ok := strings.Cut(raw, "?")
	if !ok {
		return ""
	}
	q, err := url.ParseQuery(query)
	if err != nil {
		return ""
	}
	ep := strings.TrimSuffix(q.Get("endpoint"), "/")
	u, err := url.Parse(ep)
	if err != nil || u.Host == "" {
		return strings.ToLower(ep)
	}
	u.Scheme, u.Host = strings.ToLower(u.Scheme), strings.ToLower(u.Host)
	return u.String()
}

// storedGetter is the optional read of an object's STORED bytes.
type storedGetter interface {
	GetStored(ctx context.Context, key string) (io.ReadCloser, error)
}

// GetStored opens key's STORED bytes, never decoded: what a move copies
// and what a pack's sha256 is over. A store with no compression layer
// stores what it serves, so its Get is the answer.
func GetStored(ctx context.Context, s Storage, key string) (io.ReadCloser, error) {
	switch v := s.(type) {
	case storedGetter:
		return v.GetStored(ctx, key)
	case interface{ Unwrap() Storage }:
		return GetStored(ctx, v.Unwrap(), key)
	}
	return s.Get(ctx, key)
}

// GetStored reads below the compression layer: the bytes as they stand.
func (c *Compressed) GetStored(ctx context.Context, key string) (io.ReadCloser, error) {
	return c.inner.Get(ctx, key)
}
