package obs

// The metered store's stored-capability pin (openspec add-ingest-batch-packs,
// design §3): the two forwarded ops land in testorama_storage_ops_total as
// `put` (a pack write is one object write) and `get_range` (one per packed
// member read), each with its outcome, and the metered store itself carries
// the capability so storage.AsStored resolves through it.

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/burgdev/testorama/internal/storage"
)

func TestMeteredStoreCountsStoredOps(t *testing.T) {
	ctx := context.Background()
	inner, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatal(err)
	}
	m := NewMetrics(nil, 0)
	ms := NewMeteredStore(inner, "fs", m)

	st, ok := storage.AsStored(ms)
	if !ok {
		t.Fatalf("the metered store over an fs backend must carry the stored capability (%T)", ms)
	}
	const key = "p/demo/l/run_01/packs/0123456789abcdef0123456789abcdef.tpk"
	payload := strings.Repeat("member-bytes;", 40)
	if _, err := st.PutStored(ctx, key, strings.NewReader(payload)); err != nil {
		t.Fatalf("put stored: %v", err)
	}
	if got := testutil.ToFloat64(m.StorageOps.vec.WithLabelValues("fs", "put", "ok")); got != 1 {
		t.Fatalf("a pack write counted %v puts, want 1", got)
	}
	if _, err := st.GetRange(ctx, key, 7, 12); err != nil {
		t.Fatalf("get range: %v", err)
	}
	if got := testutil.ToFloat64(m.StorageOps.vec.WithLabelValues("fs", "get_range", "ok")); got != 1 {
		t.Fatalf("a ranged read counted %v get_range, want 1", got)
	}
	// A miss is counted with its outcome, and is the backend's ErrNotFound.
	if _, err := st.GetRange(ctx, key, int64(len(payload)), 4); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a range past the end = %v, want ErrNotFound", err)
	}
	if got := testutil.ToFloat64(m.StorageOps.vec.WithLabelValues("fs", "get_range", "error")); got != 1 {
		t.Fatalf("a ranged miss counted %v get_range errors, want 1", got)
	}
	// No other op moved: the side door issued exactly the three series above.
	if got := testutil.CollectAndCount(m.StorageOps.vec); got != 3 {
		t.Fatalf("the stored ops left %d series, want exactly the three above", got)
	}
	for _, op := range []string{"get", "exists", "list", "delete", "put_if_absent"} {
		if got := testutil.ToFloat64(m.StorageOps.vec.WithLabelValues("fs", op, "ok")); got != 0 {
			t.Errorf("the stored ops issued %v %s", got, op)
		}
	}
	// A nil-metrics metered store stays transparent on the side door.
	bare := NewMeteredStore(inner, "fs", nil)
	if got, err := bare.GetRange(ctx, key, 0, 6); err != nil || string(got) != "member" {
		t.Fatalf("nil-metrics GetRange = %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(inner.Root(), filepath.FromSlash(key))); err != nil {
		t.Fatalf("the pack object is not on disk where the key says: %v", err)
	}
}

// TestTheNilMetricsStoreStaysTransparentOnEveryOp: the struct's own law —
// "a nil metrics disables counting (transparent pass-through)" — holds on
// every method, the bytes counted at a body's close included (the code
// review's D2: Get's counting body dereferenced the nil *Metrics at
// Close). Each op runs under a recover that FAILS the test naming the
// panic. Mutant: the nil guard dropped from Get's close, the first body
// close panics.
func TestTheNilMetricsStoreStaysTransparentOnEveryOp(t *testing.T) {
	ctx := context.Background()
	inner, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatal(err)
	}
	bare := NewMeteredStore(inner, "fs", nil)
	const payload = "counted-bytes-at-the-close;"
	ops := []struct {
		name string
		run  func() error
	}{
		{"put", func() error { _, err := bare.Put(ctx, "p/1/raw/a.json", strings.NewReader(payload)); return err }},
		{"put_stored", func() error {
			_, err := storage.StoredOr(bare).PutStored(ctx, "p/1/packs/0123456789abcdef0123456789abcdef.tpk", strings.NewReader("pack"))
			return err
		}},
		{"get", func() error {
			rc, err := bare.Get(ctx, "p/1/raw/a.json")
			if err != nil {
				return err
			}
			body, err := io.ReadAll(rc)
			if err != nil {
				return err
			}
			if string(body) != payload {
				return errors.New("the body read back differs from the one written")
			}
			return rc.Close() // the bytes are counted HERE: the nil deref's site
		}},
		{"get_range", func() error {
			got, err := storage.StoredOr(bare).GetRange(ctx, "p/1/packs/0123456789abcdef0123456789abcdef.tpk", 0, 4)
			if err == nil && string(got) != "pack" {
				return errors.New("the range read back differs")
			}
			return err
		}},
		{"exists", func() error { _, err := bare.Exists(ctx, "p/1/raw/a.json"); return err }},
		{"list", func() error { _, err := bare.List(ctx, "p/1/"); return err }},
		{"get_missing", func() error {
			if _, err := bare.Get(ctx, "p/1/raw/missing.json"); errors.Is(err, storage.ErrNotFound) {
				return nil // the error passes through, counted nowhere
			}
			return errors.New("a missing object answered something other than ErrNotFound")
		}},
		{"delete", func() error { return bare.Delete(ctx, "p/1/raw/a.json") }},
	}
	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			defer func() {
				if p := recover(); p != nil {
					t.Fatalf("the nil-metrics store's %s panicked: %v", op.name, p)
				}
			}()
			if err := op.run(); err != nil {
				t.Fatalf("nil-metrics %s: %v", op.name, err)
			}
		})
	}
}
