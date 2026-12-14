//go:build unix

package db

import "golang.org/x/sys/unix"

// freeBytes reports the filesystem space available to unprivileged
// writes at path (0, nil on platforms without the probe — the VACUUM
// guard then declines to run, the conservative direction).
func freeBytes(path string) (uint64, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return 0, err
	}
	return uint64(st.Bavail) * uint64(st.Bsize), nil //nolint:gosec // G115: the statfs block size (Bsize) is a positive small integer by construction (the kernel's own f_bsize; the same bound as ops/diskcap_unix.go:17) (fix-lint-gosec, R-LG-1)
}
