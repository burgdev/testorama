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
	return uint64(st.Bavail) * uint64(st.Bsize), nil
}
