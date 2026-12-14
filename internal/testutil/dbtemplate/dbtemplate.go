// Package dbtemplate runs the embedded migrations ONCE per test binary and
// hands every test a byte-identical copy of the migrated file (openspec
// add-db-template-fixture, design 2 to 7).
//
// THE TEMPLATE IS BUILT BY THE OPEN-AND-MIGRATE PATH PRODUCTION USES, db.Open
// and (*DB).Migrate, and by nothing else (design 5, ruling R-T3): this
// package runs no migration logic of its own, holds no copy of the migration
// list, calls no function of the migration library and would refuse to know
// a table's name. Its one statement of its own is the WAL checkpoint before
// the close, and zone_test.go pins both facts on the sources.
//
// THE KEY is the digest of the migrations set (design 3, ruling R-T2): the
// SHA-256 over the name, the byte length and the bytes of every file
// db.MigrationsFS(db.DialectSQLite) lists, in sorted name order. A migration
// added, renamed or edited changes the key, so the template's name,
// <root>/template-<key>.sqlite3, never names a build of another set.
//
// ONE TEMPLATE PER BINARY, NEVER ACROSS RUNS (ruling R-T1): the first test
// to ask builds it under a once; every test in the binary, the first and
// the parallel ones included, receives a copy under a directory of its own
// and opens it through db.Open as it opened its fresh file, with no
// Migrate. The build runs under context.Background(), never a test's
// context, since the template serves every test in the binary.
//
// THE LIFECYCLE. A test asks through Copy(t, dir, name), which fails the
// test when dir/name exists (nothing is written over it), when the build
// failed (the error names the migration and its error) or when the copy's
// size is not the template's, and returns the copy's path. The root is
// removed on every exit path (design 7): by the routed package's TestMain
// through Remove after m.Run() and before os.Exit, and where the binary
// cannot run it (a test's timeout), by the next build's sweep of the dead
// owners' roots: a root whose owner lock the sweep takes, and a root with
// no owner file past a minute old, are removed before the new root is
// made; a root whose lock is held is a live binary's and is left, whatever
// its age.
//
// THE PACKAGE'S OWN TESTS are a once-per-binary story (dbtemplate_test.go):
// a test binary that runs them twice in one process (go test -count=2)
// finds the package after Remove, which re-arms the build, so the second
// pass builds its own template.
package dbtemplate

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"golang.org/x/sys/unix"
)

// The name the sweep reads under the temp root, the lock file inside a
// root, the grace every root gets before the sweep reads it, and the
// helper's one statement of its own (design 5: the allowlist of
// zone_test.go names exactly this one).
const (
	rootPrefix     = "testorama-dbtemplate-"
	ownerFile      = "owner"
	ownerlessGrace = time.Minute
	checkpoint     = "PRAGMA wal_checkpoint(TRUNCATE)"
)

// buildState is what the build recorded, published as one immutable value:
// the root (recorded before the first fallible step after it, law L5, so a
// failed build's root is still Remove's), the template's path (empty until
// built), the build's error (served to every test that asks) and the owner
// lock's descriptor (never closed while the root stands: the lock frees
// when the binary ends, by any path, SIGKILL included, which is what tells
// the next build its owner is gone).
type buildState struct {
	root     string
	template string
	err      error
	owner    *os.File
}

var (
	// build runs buildTemplate once; Remove re-arms it.
	build = sync.OnceFunc(buildTemplate)
	// state holds the build's record, nil before the build. An atomic so
	// Remove, which TestMain calls from the main goroutine, reads the root
	// without a data race whatever the build's state.
	state atomic.Pointer[buildState]
	// builds counts the templates this process built. Written inside the
	// once and read after it; O4 reads one build for many copies.
	builds int
)

// Copy returns the path of dir/name, a file holding a byte-identical copy of
// the template the binary built once (design 2): the first test of the
// binary to ask builds the template through db.Open and Migrate, and every
// test, that one included, receives a copy. The test opens the copy as it
// opened its fresh file, db.Open(ctx, "sqlite://"+path), with no Migrate.
//
// The ask fails the test, naming the reason, when dir/name exists (nothing
// is written over it: a helper routed onto a restart path fails loudly
// instead of resetting the test's state), when the build failed (the error
// names the migration and its error; an empty or a partial template is
// never served) or when the copy's size is not the template's. The copy is
// mode 0o644, since the test writes to it; the template is never written
// after its build.
func Copy(t testing.TB, dir, name string) string {
	t.Helper()
	if dir == "" {
		t.Fatal("dbtemplate: Copy needs the test's own directory (t.TempDir()), not an empty one")
	}
	build()
	st := state.Load()
	if st == nil || st.err != nil {
		t.Fatalf("dbtemplate: the template's build failed, so every test that asks fails with it: %v", buildError(st))
	}
	path := filepath.Join(dir, name)
	if err := copyTemplate(st.template, path); err != nil {
		t.Fatal(err)
	}
	return path
}

// Remove removes the binary's own root and no other. The routed package's
// TestMain calls it after m.Run() and before os.Exit, prints a returned
// error to stderr and turns a zero exit code into one (design 7): a leak of
// this binary's own root is its failure, not a warning. Before any build,
// and twice, it is a no-op. A successful removal re-arms the build, so a
// test that asks afterwards builds a new template rather than copying a
// file that is gone.
func Remove() error {
	st := state.Load()
	if st == nil {
		return nil
	}
	if err := os.RemoveAll(st.root); err != nil {
		return fmt.Errorf("dbtemplate: removing the template's root %s: %w", st.root, err)
	}
	state.Store(nil)
	build = sync.OnceFunc(buildTemplate)
	if st.owner != nil {
		_ = st.owner.Close() // the root is gone; the lock's work is done
	}
	return nil
}

// buildError names the build's failure for the record st; a nil record
// cannot follow a build and is worded as the impossibility it is.
func buildError(st *buildState) error {
	if st == nil || st.err == nil {
		return errors.New("no template was built")
	}
	return st.err
}

// buildTemplate is the once's body (design 2, step 2), in this order: the
// sweep of the dead owners' roots; the root, recorded at once; its owner
// lock with the pid written in; the key of the migrations set; the build
// through the production path, under a context of its own; the checkpoint,
// the close, the check that no WAL file remains, the read-only mode. Every
// failure is recorded and served to every caller; a partial template is
// never served.
func buildTemplate() {
	builds++
	if err := sweepDeadRoots(); err != nil {
		// The sweep is hygiene: a root it could not handle stays for the
		// next build, and this build goes on.
		fmt.Printf("dbtemplate: the sweep of the dead owners' roots: %v\n", err)
	}
	dir, err := os.MkdirTemp("", rootPrefix)
	if err != nil {
		state.Store(&buildState{err: fmt.Errorf("dbtemplate: making the root: %w", err)})
		return
	}
	var owner *os.File
	fail := func(err error) {
		state.Store(&buildState{root: dir, owner: owner, err: err})
	}
	// Recorded before the first fallible step after the root's creation.
	state.Store(&buildState{root: dir})
	if owner, err = acquireOwnerLock(dir); err != nil {
		fail(err)
		return
	}
	set, err := db.MigrationsFS(db.DialectSQLite)
	if err != nil {
		fail(fmt.Errorf("dbtemplate: the migrations set: %w", err))
		return
	}
	digest, err := key(set)
	if err != nil {
		fail(err)
		return
	}
	template := filepath.Join(dir, "template-"+digest+".sqlite3")
	fmt.Printf("dbtemplate: root %s pid %d\n", dir, os.Getpid())

	// The build: the production path, under a context of its own.
	ctx := context.Background() // the template serves every test in the binary, so the build never rides a test's context (design 2)
	database, err := db.Open(ctx, "sqlite://"+template)
	if err != nil {
		fail(fmt.Errorf("dbtemplate: building the template %s: %w", template, err))
		return
	}
	if err := database.Migrate(ctx); err != nil {
		_ = database.Close()
		fail(fmt.Errorf("dbtemplate: building the template %s: %w", template, err))
		return
	}
	// The one statement of its own: fold the WAL into the file before the
	// close, so the template is one file.
	if _, err := database.Write.ExecContext(ctx, checkpoint); err != nil {
		_ = database.Close()
		fail(fmt.Errorf("dbtemplate: the checkpoint of the template %s: %w", template, err))
		return
	}
	if err := database.Close(); err != nil {
		fail(fmt.Errorf("dbtemplate: closing the template %s: %w", template, err))
		return
	}
	// The last connection's close removes the WAL and the shared-memory
	// file; one that remains means a template copied without its WAL would
	// be a torn schema.
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(template + suffix); err == nil {
			fail(fmt.Errorf("dbtemplate: %s remains beside the template after the close: a copy without it would be a torn schema", template+suffix))
			return
		}
	}
	// Read-only, as defence in depth: nothing opened by path can write into it.
	if err := os.Chmod(template, 0o444); err != nil { //nolint:gosec // read-only on purpose: every opener of the template finds it unwritable (design 2)
		fail(fmt.Errorf("dbtemplate: making the template %s read-only: %w", template, err))
		return
	}
	state.Store(&buildState{root: dir, template: template, owner: owner})
}

// acquireOwnerLock opens <root>/owner without truncation (the inode is the
// lock), takes an exclusive flock on it without waiting and writes the
// binary's pid into it, one line. The lock guards no build (the once does):
// it is the OWNERSHIP fact the sweep reads. The descriptor is returned to
// be held for the process's life and never closed while the root stands.
func acquireOwnerLock(root string) (*os.File, error) {
	path := filepath.Join(root, ownerFile)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644) //nolint:gosec // the root this process just made and a fixed file name: nothing is tainted
	if err != nil {
		return nil, fmt.Errorf("dbtemplate: opening the owner file %s: %w", path, err)
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("dbtemplate: the owner lock of %s does not take: %w", root, err)
	}
	if _, err := fmt.Fprintf(f, "%d\n", os.Getpid()); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("dbtemplate: writing the pid into %s: %w", path, err)
	}
	return f, nil
}

// copyTemplate copies the template's bytes into path, mode 0o644, and checks
// the copy's size against the template's. An existing path is refused
// naming it, and nothing is written over it; the creation is exclusive, so
// a path that appears between the check and the creation is refused too.
func copyTemplate(template, path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("dbtemplate: %s exists: the copy would write over it, so the ask refuses and the file is as it was", path)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("dbtemplate: %s: %w", path, err)
	}
	src, err := os.Open(template) //nolint:gosec // the template's path, which this process built: nothing is tainted
	if err != nil {
		return fmt.Errorf("dbtemplate: opening the template %s: %w", template, err)
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return fmt.Errorf("dbtemplate: the template %s: %w", template, err)
	}
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // the path the asking test named under its own directory: nothing is tainted
	if err != nil {
		return fmt.Errorf("dbtemplate: creating the copy %s: %w", path, err)
	}
	n, copyErr := io.Copy(dst, src)
	if chmodErr := dst.Chmod(0o644); chmodErr != nil { // the mode as given, whatever the umask
		copyErr = errors.Join(copyErr, chmodErr)
	}
	if closeErr := dst.Close(); closeErr != nil {
		copyErr = errors.Join(copyErr, closeErr)
	}
	if copyErr != nil {
		return fmt.Errorf("dbtemplate: copying the template %s into %s after %d of %d bytes: %w", template, path, n, info.Size(), copyErr)
	}
	if n != info.Size() {
		return fmt.Errorf("dbtemplate: the copy %s is %d bytes and the template %s is %d: a torn copy", path, n, template, info.Size())
	}
	return nil
}

// key is the template's key (design 3): the hex SHA-256 over the set, every
// file's name, byte length and bytes fed in sorted name order. The set is
// an fs.FS so a unit test can feed two sets that differ in one respect and
// watch the keys differ (O1); the files are the ones the migration library
// runs, the regular .sql files at the set's root. A key that were the
// largest migration number alone would read equal on an edited and on a
// renamed migration; this one reads different.
func key(set fs.FS) (string, error) {
	ents, err := fs.ReadDir(set, ".")
	if err != nil {
		return "", fmt.Errorf("dbtemplate: reading the migrations set: %w", err)
	}
	files := make([]fs.DirEntry, 0, len(ents))
	for _, e := range ents {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e)
		}
	}
	slices.SortFunc(files, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	h := sha256.New()
	var frame [16]byte
	for _, e := range files {
		data, err := fs.ReadFile(set, e.Name())
		if err != nil {
			return "", fmt.Errorf("dbtemplate: reading %s from the migrations set: %w", e.Name(), err)
		}
		binary.BigEndian.PutUint64(frame[0:8], uint64(len(e.Name())))
		binary.BigEndian.PutUint64(frame[8:16], uint64(len(data)))
		h.Write(frame[:])
		h.Write([]byte(e.Name()))
		h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// sweepDeadRoots removes every root of this helper's naming under the temp
// root whose owner is gone (design 7): a root younger than the grace is
// left whatever its files, a root whose owner lock the sweep
// takes (no process holds it: the binary that made it ended, by any exit,
// a timeout's panic or a SIGKILL included) and a root with no owner file
// past a minute old (never locked: made by hand; a younger one is a root a
// binary is making, its lock not yet taken, and is left) are removed. A
// root whose lock is held is a live binary's and is left, whatever its
// age. The sweep goes on past a root it cannot handle and reports those at
// the end.
func sweepDeadRoots() error {
	tmp := os.TempDir()
	ents, err := os.ReadDir(tmp)
	if err != nil {
		return fmt.Errorf("dbtemplate: reading the temp root %s: %w", tmp, err)
	}
	var errs []error
	for _, e := range ents {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), rootPrefix) {
			continue
		}
		if err := sweepRoot(filepath.Join(tmp, e.Name())); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// sweepRoot applies the sweep's law to one root: a root younger than the
// grace is left whatever its files (its maker may stand anywhere between
// the root's creation and its lock: the owner file is created before it is
// flocked, so a young root with an owner file may be a live binary's);
// past the grace, a root is removed when its owner is gone and left when
// its owner is live.
func sweepRoot(dir string) error {
	info, serr := os.Stat(dir)
	switch {
	case serr == nil:
		if time.Since(info.ModTime()) < ownerlessGrace {
			return nil // a root a binary is making, its lock perhaps not yet taken
		}
	case errors.Is(serr, fs.ErrNotExist):
		return nil // gone meanwhile: its owner is removing it
	default:
		return fmt.Errorf("dbtemplate: the root %s: %w", dir, serr)
	}
	// Opened read-only: the probe needs any descriptor to try the lock.
	f, err := os.Open(filepath.Join(dir, ownerFile)) //nolint:gosec // a path under the temp root, joined from a fixed file name and a prefix-matched directory: nothing is tainted
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// No owner file past the grace: made by hand, never locked.
		if rerr := os.RemoveAll(dir); rerr != nil {
			return fmt.Errorf("dbtemplate: removing the ownerless root %s: %w", dir, rerr)
		}
		return nil
	case err != nil:
		return fmt.Errorf("dbtemplate: opening the owner file of the root %s: %w", dir, err)
	}
	defer f.Close()
	err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	switch {
	case errors.Is(err, unix.EWOULDBLOCK):
		return nil // held: a live binary's root
	case err != nil:
		return fmt.Errorf("dbtemplate: trying the owner lock of the root %s: %w", dir, err)
	}
	// The lock took: the owner is gone.
	if rerr := os.RemoveAll(dir); rerr != nil {
		return fmt.Errorf("dbtemplate: removing the dead owner's root %s: %w", dir, rerr)
	}
	return nil
}
