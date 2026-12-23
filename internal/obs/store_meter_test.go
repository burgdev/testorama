package obs

// The metered store's stored-capability pin (openspec add-ingest-batch-packs,
// design §3): the two forwarded ops land in testorama_storage_ops_total as
// `put` (a pack write is one object write) and `get_range` (one per packed
// member read), each with its outcome, and the metered store itself carries
// the capability so storage.AsStored resolves through it.

import (
	"context"
	"errors"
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
