//go:build unix

package ops

import (
	"github.com/burgdev/testorama/internal/ingest"
	"golang.org/x/sys/unix"
)

// init swaps the no-op probe for a statfs-backed one.
func init() {
	diskProbe = func(path string) (ingest.DiskUsage, error) {
		var st unix.Statfs_t
		if err := unix.Statfs(path, &st); err != nil {
			return ingest.DiskUsage{}, err
		}
		bs := uint64(st.Bsize) //nolint:gosec // G115: the statfs block size (Bsize) is a positive small integer by construction (the kernel's own f_bsize; the same bound as db/free_unix.go:15) (fix-lint-gosec, R-LG-1)
		total := st.Blocks * bs
		free := st.Bavail * bs // available to unprivileged writes
		if total == 0 {
			return ingest.DiskUsage{}, nil
		}
		return ingest.DiskUsage{
			UsedBytes: total - free,
			Total:     total,
			UsedRatio: float64(total-free) / float64(total),
		}, nil
	}
}
