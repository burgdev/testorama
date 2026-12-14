// bytes.go — the byte lanes: seeded pattern buffers for binary
// attachments (images, videos) and text builders for logs and metric
// carriers. Nothing here uses crypto or per-pixel work: the pattern pool
// is filled once, and every binary attachment is tiled out of a base
// buffer with slice writes — memcpy speed for a full 1 GB run.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"math"
	"math/rand/v2"
	"strings"
)

// Pattern pool geometry: a handful of 1 MiB bases. The size is a power
// of two so rotations wrap with a mask, and the stride below is odd —
// unique images cycle through every rotation residue before any repeat.
const (
	poolBases = 8
	poolSize  = 1 << 20
	poolMask  = poolSize - 1
	poolStep  = 65537 // odd, coprime with 2^20 → full residue cycle
)

// patternPool is the shared byte source for every binary attachment.
type patternPool struct {
	bases [poolBases][poolSize]byte
}

func newPatternPool(rng *rand.Rand) *patternPool {
	p := &patternPool{}
	// Fill each base 8 bytes per draw (PCG is cheap; the whole pool is
	// 8 MiB and costs milliseconds once per run).
	for b := range p.bases {
		buf := &p.bases[b]
		var cur uint64
		for i := 0; i < poolSize; i += 8 {
			cur = rng.Uint64()
			binary.LittleEndian.PutUint64(buf[i:i+8], cur)
		}
	}
	return p
}

// rotFor returns the deterministic rotation of unique stream idx. Every
// idx maps to a distinct rotation (poolStep is odd and coprime with the
// power-of-two pool size); the product stays far below int64 overflow
// for any realistic stream count.
func rotFor(idx int64) int { return int((idx * poolStep) & poolMask) }

// writePattern streams n bytes of pattern content to w: prefix, then
// base tiled from rotation rot. Each tile is one slice Write; a 5 MB
// image is five writes, an 80 MB video eighty.
func writePattern(w io.Writer, p *patternPool, base, rot int, prefix []byte, n int64) error {
	if len(prefix) > 0 {
		if _, err := w.Write(prefix); err != nil {
			return err
		}
		n -= int64(len(prefix))
	}
	buf := p.bases[base%poolBases][:]
	var written int64
	for written < n {
		off := (int64(rot) + (written & poolMask)) & poolMask
		chunk := int64(poolSize) - off
		if rem := n - written; chunk > rem {
			chunk = rem
		}
		if _, err := w.Write(buf[off : off+chunk]); err != nil {
			return err
		}
		written += chunk
	}
	return nil
}

// Content signatures: real magic bytes so sniffing agrees with the
// declared mime even where a consumer ignores the declaration.
var (
	pngMagic = []byte("\x89PNG\r\n\x1a\n")
	mp4Magic = []byte("\x00\x00\x00\x18ftypisom\x00\x00\x02\x00isomiso2")
)

// logUniform draws size in [min, max] with a uniform distribution over
// the log scale — the realistic shape for durations and file sizes
// (many small, few huge, no hard spike at either end).
func logUniform(rng *rand.Rand, min, max int64) int64 {
	if max <= min {
		return min
	}
	lo, hi := math.Log(float64(min)), math.Log(float64(max))
	return int64(math.Exp(lo+rng.Float64()*(hi-lo)) + 0.5)
}

// writeLog emits a small text log (KB range): a header plus seeded
// lines — timestamps advance monotonically from start, levels weight to
// WARN/ERROR on failing runs. This is also the "small attachment" class.
func writeLog(w io.Writer, rng *rand.Rand, c *logContext) error {
	var b strings.Builder
	fmt.Fprintf(&b, "=== %s ===\n", c.title)
	fmt.Fprintf(&b, "host=%s thread=%s suite=%s\n", c.host, c.thread, c.suite)
	ts := c.startMs
	for i := 0; i < c.lines; i++ {
		ts += int64(rng.IntN(400)) + 25
		lvl := "INFO"
		switch {
		case c.errors && i == c.lines-1:
			lvl = "ERROR"
		case c.warnings && rng.IntN(5) == 0:
			lvl = "WARN"
		}
		fmt.Fprintf(&b, "%s %s %s\n", formatMs(ts), lvl, c.line(i))
		if int64(b.Len()) >= c.maxBytes {
			break
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// logContext parameterizes one log attachment.
type logContext struct {
	title    string
	host     string
	thread   string
	suite    string
	startMs  int64
	lines    int
	maxBytes int64
	warnings bool
	errors   bool
	// line renders line i; logs vary per case and per retry attempt so
	// re-executions never collide byte-wise.
	line func(i int) string
}

var logVerbPhrases = []string{
	"resolved fixture ids", "warmed the browser context", "reset the shard db",
	"loaded page /checkout", "waited for network idle", "submitted the form",
	"polled the queue until drained", "validated the receipt payload",
	"checked the audit trail", "compared the golden screenshot",
	"retired the stale session", "flushed metric counters",
}

// writeMetrics emits the long-CSV metric carrier (Testorama metrics
// plane: header `metric,value` — unit and t columns optional). A few
// scalar points per result; declared as text/csv.
func writeMetrics(w io.Writer, rng *rand.Rand, name string) error {
	var b strings.Builder
	b.WriteString("metric,value,unit\n")
	fmt.Fprintf(&b, "cpu_ms,%d.%d,ms\n", 90+rng.IntN(900), rng.IntN(10))
	fmt.Fprintf(&b, "rss_mb,%d.%d,MB\n", 120+rng.IntN(640), rng.IntN(10))
	fmt.Fprintf(&b, "p95_latency_ms,%d.%d,ms\n", 30+rng.IntN(420), rng.IntN(10))
	fmt.Fprintf(&b, "requests_sent,%d,\n", 60+rng.IntN(2400))
	fmt.Fprintf(&b, "transfer_kb,%d.%d,KB\n", 400+rng.IntN(24000), rng.IntN(10))
	fmt.Fprintf(&b, "fixture_case,%s,\n", name)
	_, err := io.WriteString(w, b.String())
	return err
}

// formatMs renders unix milliseconds as a log timestamp.
func formatMs(ms int64) string {
	sec, milli := ms/1000, ms%1000
	// Fixed epoch-relative rendering keeps logs deterministic and short.
	return fmt.Sprintf("t+%d.%03ds", sec%100000, milli)
}

// shaCounter pairs an io.Writer with a running sha256 (the generator's
// dedup accounting — hashing 1 GB of host bytes costs ~1s and gives the
// proof its distinct-content number).
// pi-lens-ignore: unused
type shaCounter struct {
	w io.Writer
	h hash.Hash
	n int64
}

func newShaCounter(w io.Writer) *shaCounter {
	return &shaCounter{w: w, h: sha256.New()}
}

func (c *shaCounter) Write(p []byte) (int, error) {
	if _, err := c.h.Write(p); err != nil {
		return 0, err
	}
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
