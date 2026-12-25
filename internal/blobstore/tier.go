package blobstore

// THE PLACE-AWARE READ (openspec add-cold-storage-tier, design §5.3): the
// one seam that chooses the root, behind Reader.Get, OpenRef and
// ReadPackBytes. The row names the root; a miss there asks the other root
// once before it means anything (C18); and a miss counts as absence only
// when the cold root could have answered (C5, C19) — otherwise the read
// answers storage.ErrColdUnavailable, which flags nothing, so putting the
// setting or the mount back restores everything. A read never moves an
// object (C20). Without a cold root a read issues no extra query and no
// extra request; only a miss looks at the row.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// openBlob opens a blob key in the root its row names. Its errors are the
// store's own, plus storage.ErrColdUnavailable.
func openBlob(ctx context.Context, store storage.Storage, d *db.DB, log *slog.Logger,
	key, org, hash string) (io.ReadCloser, error) {
	rowCold := func() (bool, error) {
		var place string
		err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT place FROM blobs WHERE org_id = ? AND hash = ?`), org, hash).Scan(&place)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("blobstore: ledger place read: %w", err)
		}
		return place == blobledger.PlaceCold, nil
	}
	return readNamed(ctx, store, d, log, key, rowCold, func(s storage.Storage) (io.ReadCloser, error) {
		return s.Get(ctx, key)
	})
}

// readNamed runs read against the root the row names and, on a miss,
// against the other one. rowCold is asked before the read only when a cold
// root is configured, and after a miss otherwise. The answer for an object
// absent from both is storage.ErrNotFound when that is evidence (the
// caller flags on it) and storage.ErrColdUnavailable when it is not.
func readNamed[T any](ctx context.Context, store storage.Storage, d *db.DB, log *slog.Logger, key string,
	rowCold func() (bool, error), read func(storage.Storage) (T, error)) (T, error) {
	var zero T
	cold := storage.ColdOf(store)
	if cold == nil {
		v, err := read(store)
		if !errors.Is(err, storage.ErrNotFound) {
			return v, err
		}
		isCold, perr := rowCold()
		if perr != nil {
			return zero, perr
		}
		return zero, absent(ctx, d, nil, isCold)
	}
	isCold, err := rowCold()
	if err != nil {
		return zero, err
	}
	first, second := store, cold.Store()
	if isCold {
		first, second = second, first
	}
	v, err := read(first)
	switch {
	case err == nil, errors.Is(err, storage.ErrCorrupt), ctx.Err() != nil:
		return v, err // served, or a verdict on the copy itself, or a caller gone
	case !errors.Is(err, storage.ErrNotFound) && !isCold:
		return v, err // the hot root failing: evidence of nothing, as before
	}
	// THE SECOND LOOK: a miss, or a cold root that did not answer for a
	// cold row — a move that finished after the row was read, a lost
	// commit, a database restored from before the moves.
	v2, err2 := read(second)
	switch {
	case err2 == nil:
		log.Warn("blobstore: object served from the other storage root (the next sweep corrects its row)",
			"key", key, "rowSaysCold", isCold, "err", err.Error())
		return v2, nil
	case errors.Is(err2, storage.ErrCorrupt):
		return v2, err2
	case !errors.Is(err, storage.ErrNotFound):
		return zero, fmt.Errorf("%w: %w", storage.ErrColdUnavailable, err)
	case !errors.Is(err2, storage.ErrNotFound) && !isCold:
		return zero, fmt.Errorf("%w: %w", storage.ErrColdUnavailable, err2)
	case !errors.Is(err2, storage.ErrNotFound):
		return zero, err2
	}
	return zero, absent(ctx, d, cold, isCold)
}

// absent is the verdict on an object no asked root has: storage.ErrNotFound
// when the cold root could have answered for it, storage.ErrColdUnavailable
// when it is unset or without its marker while a row says cold. The marker
// costs one request, on a miss only.
func absent(ctx context.Context, d *db.DB, cold *storage.Cold, rowCold bool) error {
	if cold != nil {
		marked, err := cold.HasMarker(ctx)
		if err != nil {
			return fmt.Errorf("%w: %w", storage.ErrColdUnavailable, err)
		}
		if marked {
			return storage.ErrNotFound
		}
	}
	if !rowCold {
		any, err := blobledger.AnyCold(ctx, d.Read)
		if err != nil {
			return fmt.Errorf("blobstore: cold row read: %w", err)
		}
		if !any {
			return storage.ErrNotFound // nothing was ever moved: the cold root counts as answering absent
		}
	}
	return storage.ErrColdUnavailable
}
