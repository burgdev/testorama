//go:build !unix

package db

// freeBytes reports no reading on platforms without the statfs probe;
// the VACUUM guard then declines to run (conservative: no conversion
// rather than an unguarded rewrite).
func freeBytes(string) (uint64, error) { return 0, nil }
