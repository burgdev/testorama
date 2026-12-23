package storage_test

// s3_garage_backpressure_test.go — the Garage legs of the write gate (openspec
// add-storage-backpressure, design §9 P14; task 1.6). Garage is the wire's
// truth where the fake is the deterministic oracle: 2,000 small objects at
// max_inflight 2 all land, s3_requests_total{method="put", outcome="ok"}
// reads 2,000, head 0, retries_total 0 and the gate's high-water stays at
// most 2; the throttled run at 1 holds the high-water at 1 and lands all.
// Each leg starts its own disposable Garage through the shared harness
// (storage.GarageEndpoint) and skips ONLY when no docker daemon answers.
// An external test package: the legs read the wire plane's series through
// obs, which imports storage.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/metricread"
)

// garageBackendAt opens the real backend on a Garage endpoint with the
// write gate at maxInflight, its wire reporter on a fresh registry.
func garageBackendAt(t *testing.T, endpoint string, maxInflight int) (storage.Storage, *obs.Metrics) {
	t.Helper()
	st, err := storage.OpenWith("s3://testorama?endpoint="+url.QueryEscape(endpoint)+"&region=garage&pathstyle=1",
		storage.OpenOptions{MaxInflight: maxInflight, InflightWait: 2 * time.Second})
	if err != nil {
		t.Fatalf("open s3 backend: %v", err)
	}
	m := obs.NewMetrics(nil, 0)
	obs.WireStorageMetrics(st, m)
	return st, m
}

// garagePuts lands n small objects from workers, each a plain Put; a write
// the gate refused (ErrBusy: never sent) is re-issued by its worker after a
// pause — the caller's own retry the design names — and counted.
func garagePuts(t *testing.T, st storage.Storage, n, workers int) (refused int) {
	t.Helper()
	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w; i < n; i += workers {
				key := fmt.Sprintf("p/garage/l/run1/raw/%05d.json", i)
				for attempt := 0; ; attempt++ {
					_, err := st.Put(context.Background(), key, bytes.NewReader([]byte(fmt.Sprintf("object %d", i))))
					if err == nil {
						break
					}
					if !errors.Is(err, storage.ErrBusy) || attempt > 200 {
						t.Errorf("put %s: %v", key, err)
						return
					}
					mu.Lock()
					refused++
					mu.Unlock()
					time.Sleep(50 * time.Millisecond)
				}
			}
		}(w)
	}
	wg.Wait()
	return refused
}

// TestP14GarageTwoThousandPutsAtTwoInFlight: the request count at the wire
// on the production shape. Mutant: a HEAD before each Put reds `head`.
func TestP14GarageTwoThousandPutsAtTwoInFlight(t *testing.T) {
	st, m := garageBackendAt(t, storage.GarageEndpoint(t), 2)
	start := time.Now()
	refused := garagePuts(t, st, 2000, 16)
	if refused != 0 {
		t.Logf("%d writes were refused at the gate and re-issued by their workers", refused)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_storage_s3_requests_total", "method", "put", "outcome", "ok"); got != 2000 {
		t.Errorf("s3_requests_total{method=\"put\", outcome=\"ok\"} reads %v, want 2000", got)
	}
	if got := metricread.CounterSum(t, m.Registry(), "testorama_storage_s3_requests_total", "method", "head"); got != 0 {
		t.Errorf("s3_requests_total{method=\"head\"} reads %v over its outcomes, want 0 (no presence probe on a write path)", got)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_storage_s3_retries_total", "method", "put"); got != 0 {
		t.Errorf("s3_retries_total{method=\"put\"} reads %v, want 0", got)
	}
	if hw := storage.GateOf(st).HighWater(); hw > 2 {
		t.Errorf("the gate's high-water reached %d at max_inflight 2, want at most 2", hw)
	}
	t.Logf("2,000 PUTs at max_inflight 2 landed in %s; the gate's high-water %d; %d gate refusals re-issued",
		time.Since(start).Round(time.Millisecond), storage.GateOf(st).HighWater(), refused)
}

// TestP14GarageThrottledToOneInFlight: the throttled run.
func TestP14GarageThrottledToOneInFlight(t *testing.T) {
	st, m := garageBackendAt(t, storage.GarageEndpoint(t), 1)
	const n = 500
	refused := garagePuts(t, st, n, 12)
	if got := metricread.Counter(t, m.Registry(), "testorama_storage_s3_requests_total", "method", "put", "outcome", "ok"); got != n {
		t.Errorf("s3_requests_total{method=\"put\", outcome=\"ok\"} reads %v, want %d", got, n)
	}
	if got := metricread.CounterSum(t, m.Registry(), "testorama_storage_s3_requests_total", "method", "head"); got != 0 {
		t.Errorf("s3_requests_total{method=\"head\"} reads %v over its outcomes, want 0", got)
	}
	if hw := storage.GateOf(st).HighWater(); hw > 1 {
		t.Errorf("the gate's high-water reached %d at max_inflight 1, want at most 1", hw)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_storage_s3_retries_total", "method", "put"); got != 0 {
		t.Errorf("s3_retries_total{method=\"put\"} reads %v, want 0", got)
	}
	t.Logf("%d PUTs at max_inflight 1 all landed; the gate's high-water %d; %d gate refusals re-issued", n, storage.GateOf(st).HighWater(), refused)
}
