// lint_resources_z4_test.go: the wrapping tests of openspec
// fix-lint-resources, Z4 (internal/snapshot's product files), design 7's
// M-R3. The two `==` comparisons against storage.ErrNotFound became
// errors.Is (store.go Pointer and read); the sentinel one layer wrapped
// matches after and did not before (the two real producers, fs.go and
// s3.go, return it bare, so today's reads match the same either way).
package snapshot_test

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/snapshot"
	"github.com/burgdev/testorama/internal/storage"
)

// z4NotFoundStore answers every Get with the given error; the rest of
// the Storage interface is never reached by the reads under test.
type z4NotFoundStore struct {
	storage.Storage
	err error
}

func (s z4NotFoundStore) Get(context.Context, string) (io.ReadCloser, error) {
	return nil, s.err
}

// TestPointerMatchesWrappedNotFound (M-R3, R-LR-6; store.go Pointer): a
// missing pointer is "no snapshot yet" (nil, nil) whether the storage
// answers the sentinel bare or wrapped one layer; the `==` read the
// wrapped one as a failure.
func TestPointerMatchesWrappedNotFound(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "bare", err: storage.ErrNotFound},
		{name: "wrapped", err: fmt.Errorf("z4-wrapped: %w", storage.ErrNotFound)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := snapshot.NewStore(z4NotFoundStore{err: tc.err})
			p, err := store.Pointer(ctx, "z4p")
			if err != nil || p != nil {
				t.Fatalf("Pointer answered %v, %v for a missing pointer, want nil, nil: the not-found sentinel must match through its wrap", p, err)
			}
		})
	}
}

// TestReadVersionNamesWrappedNotFound (M-R3; store.go read): a missing
// version answers the store's own "not found" error (the caller's 404
// vocabulary), never the storage error as an opaque read failure.
func TestReadVersionNamesWrappedNotFound(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "bare", err: storage.ErrNotFound},
		{name: "wrapped", err: fmt.Errorf("z4-wrapped: %w", storage.ErrNotFound)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := snapshot.NewStore(z4NotFoundStore{err: tc.err})
			_, _, err := store.ReadVersion(ctx, "z4p", 1)
			if err == nil || !strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "z4-wrapped") {
				t.Fatalf("ReadVersion answered %v for a missing version, want the store's own not-found error", err)
			}
		})
	}
}
