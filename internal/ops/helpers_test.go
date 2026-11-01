package ops

import (
	"bytes"
	"io"
	"testing"

	"github.com/burgdev/testorama/internal/obs"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func bytesReader(b []byte) io.Reader { return bytes.NewReader(b) }

// bytesOf returns deterministic pseudo-content of n bytes.
func bytesOf(n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = byte('a' + i%26)
	}
	return out
}

func readGCBlobsTotal(t *testing.T, m *obs.Metrics) float64 {
	t.Helper()
	return testutil.ToFloat64(m.GCBlobs)
}
