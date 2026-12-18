// Package ops implements the M0 disk-hygiene floor (spec 03): a disk-cap
// alarm that pauses ingest rather than silently filling the disk, plus the
// manual-delete path. Full mark-and-sweep GC is a later change
// (add-storage-ops) and deliberately not built here.
package ops

import (
	"context"
	"sync"

	"github.com/burgdev/testorama/internal/ingest"
)

// diskProbe reports filesystem usage for a path. Unix builds swap in a
// statfs-backed probe via init (diskcap_unix.go); other platforms keep the
// no-op default.
var diskProbe = func(path string) (ingest.DiskUsage, error) {
	return ingest.DiskUsage{}, nil
}

// Checker adapts the filesystem probe into the ingest.DiskChecker interface
// and latches the last reading for /api/v1/health reporting.
type Checker struct {
	watched string
	mu      sync.Mutex
	last    ingest.DiskUsage
	ever    bool // the probe has produced a reading
}

// NewChecker builds a checker watching path (the fs storage root).
func NewChecker(path string) *Checker { return &Checker{watched: path} }

// CheckDisk implements ingest.DiskChecker. A nil receiver answers NO CAP —
// the zero DiskUsage and no error (fix-pg-s3-blockers): a typed nil
// *Checker carried in the interface is inert, never fatal. The nil check
// comes first — a nil checker has no context to honour.
func (c *Checker) CheckDisk(ctx context.Context) (ingest.DiskUsage, error) {
	if c == nil {
		return ingest.DiskUsage{}, nil
	}
	if err := ctx.Err(); err != nil {
		return ingest.DiskUsage{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	usage, err := diskProbe(c.watched)
	if err != nil {
		return ingest.DiskUsage{}, err
	}
	c.last = usage
	c.ever = true
	return usage, nil
}

// State is the health-endpoint view of disk pressure.
type State struct {
	Over      bool    `json:"over"` // currently above the configured cap ratio
	UsedRatio float64 `json:"usedRatio"`
	UsedBytes uint64  `json:"usedBytes"`
	Total     uint64  `json:"total"`
	Observed  bool    `json:"observed"` // a reading exists (probe is live)
}

// State returns the latched view against the configured threshold.
func (c *Checker) State(ratio float64) State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return State{
		Over:      c.ever && c.last.UsedRatio >= ratio,
		UsedRatio: c.last.UsedRatio,
		UsedBytes: c.last.UsedBytes,
		Total:     c.last.Total,
		Observed:  c.ever,
	}
}
