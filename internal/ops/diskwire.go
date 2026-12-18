// diskwire.go — the serve wiring's disk-cap seam (fix-pg-s3-blockers): the
// ONE place a storage backend becomes the pair of checkers the two server
// constructors take. Both shipped serves call it — the full binary's Serve
// (internal/commands/full) and the serverless flavor's serve
// (cmd/testorama-srv) — so the shape that stores a typed nil into an
// interface cannot be written twice.
package ops

import (
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/storage"
)

// DiskWiring is the disk-cap pair a serve hands on: the checker the server
// takes, and the checker the ingest service takes. Both are nil unless the
// storage backend is, or wraps, a filesystem: S3 has no local volume to
// cap-check, and the alarm stays off there.
type DiskWiring struct {
	// Checker is the server's: a POINTER (server.New's fifth parameter,
	// behind the health handler's own pointer compare).
	Checker *Checker
	// Disk is the ingest service's: an INTERFACE (ingest.Options.Disk, read
	// as `s.opt.Disk != nil`). It is a TRUE nil unless a filesystem was
	// found — never a typed nil pointer in the interface, which does not
	// compare equal to nil and which the next batch dereferenced (the
	// alpha.2 upload panic under S3).
	Disk ingest.DiskChecker
}

// WireDisk derives the disk-cap pair for a storage backend. Both fields are
// set when the backend is, or wraps, a filesystem (the checker watches its
// root), and both stay nil otherwise. The Disk field is an interface-typed
// struct field assigned only on that branch: its zero value is a true nil.
func WireDisk(st storage.Storage) DiskWiring {
	var w DiskWiring
	if fsys := storage.AsFS(st); fsys != nil {
		w.Checker = NewChecker(fsys.Root())
		w.Disk = w.Checker
	}
	return w
}
