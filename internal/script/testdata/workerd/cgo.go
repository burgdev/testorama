//go:build cgo

package main

// cgo.go — compiled only with the cgo build tag (CGO_ENABLED=1), which
// the tests' CGO-LINKED fixture build (internal/script/worker_test.go,
// cgoFixtureWorker) uses: the link mode `just build` gives the server
// wherever a C compiler is. The tag alone is not enough — this fixture
// imports nothing that needs cgo, so CGO_ENABLED=1 without this file
// still produced a STATIC binary (measured: no ld-linux in the ELF) and
// the cgo-linked soak skipped itself on every host, testing nothing.
// The blank import is the smallest thing that puts runtime/cgo — and
// with it glibc's pthreads, each with an 8MB stack charged to the
// worker's address-space cap — in the link (limits.go, the measurement).
// The static fixture (CGO_ENABLED=0) never sees this file.

import _ "runtime/cgo"
