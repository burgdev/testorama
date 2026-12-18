package ops

// diskwire_test.go — the pins of the serve wiring's disk-cap seam
// (fix-pg-s3-blockers; server-ops "The disk checker is a true nil without
// a filesystem"). P2: the pair function under an S3 backend and under a
// filesystem. P3: the nil receiver's answer. The two call sites have their
// own legs (P2b) beside their serves; a nil-safe receiver makes a typed nil
// inert at runtime, so THESE pins read values, never behaviour.

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/storage"
)

// openS3ForTest opens an S3 backend the way serve opens it: credentials
// from the environment, path style, a loopback endpoint nobody answers (the
// client is lazy — no request at open), compression as the environment
// defaults it.
func openS3ForTest(t *testing.T) storage.Storage {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "testorama-test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testorama-test")
	st, err := storage.Open("s3://testorama?region=us-east-1&endpoint=http://127.0.0.1:1&pathstyle=1")
	if err != nil {
		t.Fatalf("storage.Open s3: %v", err)
	}
	return st
}

// TestWireDiskS3YieldsNoChecker (P2): under S3 the ingest service's checker
// is a TRUE nil — the interface compares equal to nil — and the server's
// checker is nil. M2, the typed pointer stored into the interface, reds
// here by the first assertion.
func TestWireDiskS3YieldsNoChecker(t *testing.T) {
	st := openS3ForTest(t)
	if storage.AsFS(st) != nil {
		t.Fatalf("premise: an S3 backend must not resolve to a filesystem")
	}
	if _, wrapped := st.(*storage.Compressed); !wrapped {
		t.Logf("note: the S3 backend is not behind the compression wrapper in this environment (%T)", st)
	}
	w := WireDisk(st)
	if w.Disk != nil {
		t.Fatalf("under S3 the ingest service's checker must be a TRUE nil (the interface == nil); got %#v — a typed nil here is the alpha.2 upload panic", w.Disk)
	}
	if w.Checker != nil {
		t.Fatalf("under S3 the server's checker must be nil; got %#v", w.Checker)
	}
}

// TestWireDiskFSYieldsOneCheckerForBoth (P2): under a filesystem both are
// set, to the SAME checker, and it reads the root.
func TestWireDiskFSYieldsOneCheckerForBoth(t *testing.T) {
	st, err := storage.Open("fs://" + t.TempDir())
	if err != nil {
		t.Fatalf("storage.Open fs: %v", err)
	}
	w := WireDisk(st)
	if w.Checker == nil || w.Disk == nil {
		t.Fatalf("under a filesystem both must be set; got checker=%v disk=%v", w.Checker, w.Disk)
	}
	if w.Disk != ingest.DiskChecker(w.Checker) {
		t.Fatalf("both must be the same checker; got %T and %T", w.Disk, w.Checker)
	}
	if _, err := w.Disk.CheckDisk(t.Context()); err != nil {
		t.Fatalf("CheckDisk over the fs root: %v", err)
	}
}

// typedNilDiskChecker is the pre-change serve's value, made the way the
// serve made it: a nil *Checker carried in the interface — `Disk: checker`
// with checker a nil pointer. The function boundary is deliberate: the
// premise that this value is not the nil interface is a FACT the pin
// establishes below, not a literal a reader can settle by rule.
func typedNilDiskChecker() ingest.DiskChecker {
	var checker *Checker
	return checker
}

// TestCheckerCheckDiskNilReceiverAnswersNoCap (P3): a nil *Checker carried
// in the interface answers the zero DiskUsage and no error, over no
// positive cap, without panicking — the nil check first, so a cancelled
// context changes nothing. M2b, the nil guard removed, reds here by the
// panic.
func TestCheckerCheckDiskNilReceiverAnswersNoCap(t *testing.T) {
	dc := typedNilDiskChecker() // THE HAZARD the law names …
	if dc == nil {
		t.Fatalf("premise: a nil *Checker stored in the interface must not compare equal to nil — the guard under test is what makes it inert")
	}
	usage, err := dc.CheckDisk(t.Context())
	if err != nil {
		t.Fatalf("a nil checker answers no error; got %v", err)
	}
	if usage != (ingest.DiskUsage{}) {
		t.Fatalf("a nil checker answers the zero DiskUsage; got %+v", usage)
	}
	if usage.OverCap(0.9) || usage.OverCap(0.0001) {
		t.Fatalf("the zero usage is over no positive cap; got %+v", usage)
	}
	dead, cancel := context.WithCancel(t.Context())
	cancel()
	if usage, err = dc.CheckDisk(dead); err != nil || usage != (ingest.DiskUsage{}) {
		t.Fatalf("the nil check comes first: a cancelled context changes the answer not; got %+v, %v", usage, err)
	}
}
