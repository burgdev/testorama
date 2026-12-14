package dbtemplate

// The helper's unit tests: the oracles of design 11 as the task names them,
// O1 to O6. THE ORDER IS THE FILE'S, and the file's order is the binary's:
// the first test reads the package before any ask (Remove before a build),
// the parallel askers of O4 make the first ask (the build runs while they
// wait), and the last test removes the root (O5); a test that asked after
// the removal would build a second template, which Remove's re-arm allows
// and no test here does.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"golang.org/x/sys/unix"
)

// TestRemoveBeforeAnyBuildIsNoop is O5's first clause: before any build,
// Remove is a no-op. It reads the package before any ask, which is why it
// is the file's first test.
func TestRemoveBeforeAnyBuildIsNoop(t *testing.T) {
	if st := state.Load(); st != nil {
		t.Fatalf("a build stands before this test (root %s): the suite's order is the file's, and this test reads the package before any ask", st.root)
	}
	if err := Remove(); err != nil {
		t.Fatalf("Remove before any build: %v", err)
	}
	if st := state.Load(); st != nil {
		t.Fatalf("Remove before any build published a record: %+v", st)
	}
}

// TestKeyDiffersForEveryChange is O1 (a), in tree and deterministic (design
// 3 and 11): the key takes the set as an fs.FS, and two sets that differ in
// ONE existing file's bytes, then in a file's name (a rename), then in an
// added file read three keys that each differ from the first set's.
//
// THE NAMED MUTANT (law L4): a key that returns db.LatestEmbeddedMigration()
// alone reads EQUAL on the edit and on the rename, and this test goes red
// on both; planted in tree on the key, its red is recorded in the change.
// To re-plant it, make key return strconv.Itoa(db.LatestEmbeddedMigration())
// for any set.
func TestKeyDiffersForEveryChange(t *testing.T) {
	base := fstest.MapFS{
		"00001_a.sql":          {Data: []byte("CREATE TABLE a (id TEXT);\n")},
		"00002_b.sqlite.sql":   {Data: []byte("CREATE TABLE b (id TEXT);\n")},
		"00003_c.postgres.sql": {Data: []byte("CREATE TABLE c (id TEXT);\n")},
		"README.txt":           {Data: []byte("not a migration: the key never reads it\n")},
	}
	edited := cloneSet(t, base)
	edited["00002_b.sqlite.sql"].Data = []byte("CREATE TABLE b (id TEXT, n INT);\n")
	renamed := cloneSet(t, base)
	renamed["00002_b2.sqlite.sql"] = renamed["00002_b.sqlite.sql"]
	delete(renamed, "00002_b.sqlite.sql")
	added := cloneSet(t, base)
	added["00004_d.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE d (id TEXT);\n")}
	untouched := cloneSet(t, base)
	untouched["README.txt"].Data = []byte("edited, and still not a migration\n")

	want, err := key(base)
	if err != nil {
		t.Fatalf("the key of the first set: %v", err)
	}
	if len(want) != sha256.Size*2 {
		t.Errorf("the key is %d hex characters, not a SHA-256's %d: %q", len(want), sha256.Size*2, want)
	}
	for name, set := range map[string]fstest.MapFS{
		"one existing file's bytes edited": edited,
		"a file renamed":                   renamed,
		"a file added":                     added,
	} {
		got, err := key(set)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got == want {
			t.Errorf("%s: the key reads EQUAL (%s) to the first set's: two different sets share one template name", name, got)
		}
		t.Logf("%s: %s (first set: %s)", name, got, want)
	}
	// The set is what the migration library runs: a file it would not run
	// is not in the key, so editing the README changes nothing.
	if got, err := key(untouched); err != nil || got != want {
		t.Errorf("a non-migration file's edit changed the key: got %s, %v; want %s", got, err, want)
	}
	// And the key is a function of the set alone: the same set reads the same.
	if again, err := key(base); err != nil || again != want {
		t.Errorf("the key is not deterministic: %s then %s (%v)", want, again, err)
	}
}

// TestKeyOfTheEmbeddedSet records the key of the set this binary embeds,
// with the file count the key read: the committed tree's key, which a
// scratch copy's added migration must change (O1 (b), read there).
func TestKeyOfTheEmbeddedSet(t *testing.T) {
	set, err := db.MigrationsFS(db.DialectSQLite)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := key(set)
	if err != nil {
		t.Fatal(err)
	}
	ents, err := fs.ReadDir(set, ".")
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range ents {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	if len(files) == 0 || files[0] != "00001_core.sql" {
		t.Fatalf("the SQLite set's first file is %q (%d files), not the core migration the key must start from", files[0], len(files))
	}
	t.Logf("the key of the embedded SQLite set: %s over %d .sql files (%s to %s), the largest version %d",
		digest, len(files), files[0], files[len(files)-1], db.LatestEmbeddedMigration())
}

// TestParallelCopiesOneBuild is O4 under -race: 64 tests marked Parallel
// (the field's shape: query's 178 calls) ask from their own goroutines while
// the build runs; the build count reads one more, every copy's SHA-256
// equals the template's, and the detector reports nothing (a report fails
// the binary). The parent's cleanup runs after its parallel subtests.
func TestParallelCopiesOneBuild(t *testing.T) {
	before := builds
	const askers = 64
	var (
		mu     sync.Mutex
		hashes = make([]string, 0, askers)
		sizes  = make([]int64, 0, askers)
	)
	if st := state.Load(); st != nil {
		t.Fatalf("a build stands before this test (root %s): the suite's order is the file's, and this test makes the first ask, so the build runs while the askers wait", st.root)
	}
	for i := range askers {
		t.Run(fmt.Sprintf("asker-%02d", i), func(t *testing.T) {
			t.Parallel()
			path := Copy(t, t.TempDir(), "db.sqlite3")
			sum, size := sha256Of(t, path)
			mu.Lock()
			hashes = append(hashes, sum)
			sizes = append(sizes, size)
			mu.Unlock()
		})
	}
	// The parent's cleanup runs after its parallel subtests have completed.
	t.Cleanup(func() {
		if got := builds; got != before+1 {
			t.Errorf("%d askers built %d templates: the once builds one", askers, got-before)
		}
		st := state.Load()
		if st == nil || st.err != nil {
			// Errorf, never Fatalf, in a cleanup: a Goexit here would skip the
			// report of this test and of every asker (their --- FAIL lines).
			t.Errorf("the askers' build did not land: %v", buildError(st))
			return
		}
		wantSum, wantSize := sha256Of(t, st.template)
		mu.Lock()
		defer mu.Unlock()
		if len(hashes) != askers {
			t.Errorf("%d of %d askers reported a hash", len(hashes), askers)
		}
		for i, h := range hashes {
			if h != wantSum || sizes[i] != wantSize {
				t.Errorf("asker %d's copy is not the template: %s (%d bytes) against %s (%d bytes)", i, h, sizes[i], wantSum, wantSize)
			}
		}
		distinct := map[string]bool{}
		for _, h := range hashes {
			distinct[h] = true
		}
		if len(distinct) != 1 {
			t.Errorf("%d distinct hashes among %d copies: the copies are not one template", len(distinct), len(hashes))
		}
		t.Logf("O4: %d askers, %d build(s) in all (one of theirs), %d distinct hash, %s", askers, builds, len(distinct), wantSum)
	})
}

// TestCopyIsTheTemplateByteForByte is O2: after the first ask every ask
// copies (no build of its own), and the copy's size and SHA-256 equal the
// template's. It also reads the build's facts: the root's naming and place,
// the owner file's pid, the read-only template with no WAL file beside it,
// the writable copy.
func TestCopyIsTheTemplateByteForByte(t *testing.T) {
	before := builds
	path := Copy(t, t.TempDir(), "db.sqlite3")
	st := state.Load()
	if st == nil || st.err != nil {
		t.Fatalf("the first ask did not build: %v", buildError(st))
	}
	if st.template == "" || filepath.Dir(st.template) != st.root {
		t.Fatalf("the template %q is not inside the root %q", st.template, st.root)
	}
	if !strings.HasPrefix(filepath.Base(st.root), rootPrefix) || filepath.Dir(st.root) != os.TempDir() {
		t.Errorf("the root %s is not a %s* directory under the temp root %s", st.root, rootPrefix, os.TempDir())
	}
	if !strings.HasPrefix(filepath.Base(st.template), "template-") || !strings.HasSuffix(st.template, ".sqlite3") {
		t.Errorf("the template's name %s is not template-<key>.sqlite3", st.template)
	}
	if builds != before {
		t.Errorf("this ask built a template of its own (%d builds in all): after the first, an ask copies", builds)
	}
	// The owner file names this binary's pid, one line (O5 counts by it).
	owner, err := os.ReadFile(filepath.Join(st.root, ownerFile))
	if err != nil {
		t.Fatalf("the owner file: %v", err)
	}
	if got, want := strings.TrimSpace(string(owner)), strconv.Itoa(os.Getpid()); got != want {
		t.Errorf("the owner file names pid %q, this binary is %s", got, want)
	}
	// The template is one read-only file: no WAL, no shared-memory file.
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(st.template + suffix); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s%s stands beside the template (%v)", st.template, suffix, err)
		}
	}
	if info, err := os.Stat(st.template); err != nil {
		t.Fatal(err)
	} else if info.Mode().Perm() != 0o444 {
		t.Errorf("the template's mode is %o, want 444", info.Mode().Perm())
	}
	if info, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if info.Mode().Perm() != 0o644 {
		t.Errorf("the copy's mode is %o, want 644: the test writes to it", info.Mode().Perm())
	}
	wantSum, wantSize := sha256Of(t, st.template)
	gotSum, gotSize := sha256Of(t, path)
	if gotSum != wantSum || gotSize != wantSize {
		t.Errorf("the copy is not the template byte for byte: copy %s (%d bytes), template %s (%d bytes)", gotSum, gotSize, wantSum, wantSize)
	}
	t.Logf("the template %s is %d bytes, sha256 %s; the copy %s equals it", st.template, wantSize, wantSum, path)
}

// TestCopyEqualsAFreshMigration is O3: a copy's sqlite_master rows (type,
// name, table, SQL), sorted, its goose_db_version rows (version_id,
// is_applied: never tstamp, which goose sets to the current time at each
// run), sorted, and its file-level pragmas equal a file migrated freshly
// through db.Open and Migrate in this test.
func TestCopyEqualsAFreshMigration(t *testing.T) {
	copyDB := openCopy(t, Copy(t, t.TempDir(), "copy.sqlite3"))
	freshDB := openFresh(t, filepath.Join(t.TempDir(), "fresh.sqlite3"))

	const schema = `SELECT type || ' ' || name || ' ' || tbl_name || ' ' || COALESCE(sql, '') FROM sqlite_master ORDER BY type, name, tbl_name`
	const versions = `SELECT version_id || ' ' || is_applied FROM goose_db_version ORDER BY version_id`
	for _, q := range []struct{ what, sql string }{
		{"sqlite_master rows (type, name, table, SQL)", schema},
		{"goose_db_version rows (version_id, is_applied)", versions},
	} {
		fresh, copyRows := rowsOf(t, freshDB, q.sql), rowsOf(t, copyDB, q.sql)
		if len(fresh) == 0 {
			t.Fatalf("%s: the fresh file's query returned nothing", q.what)
		}
		if !equalStrings(fresh, copyRows) {
			t.Errorf("%s differ between the copy and the fresh migration:\n fresh (%d): %q\n copy (%d): %q", q.what, len(fresh), fresh, len(copyRows), copyRows)
		} else {
			t.Logf("%s: %d rows, equal", q.what, len(fresh))
		}
	}
	for _, p := range []string{"journal_mode", "auto_vacuum", "page_size", "encoding", "user_version", "application_id"} {
		fresh, copyRows := rowsOf(t, freshDB, "PRAGMA "+p), rowsOf(t, copyDB, "PRAGMA "+p)
		if len(fresh) != 1 || len(copyRows) != 1 {
			t.Fatalf("PRAGMA %s: fresh %q, copy %q", p, fresh, copyRows)
		}
		if fresh[0] != copyRows[0] {
			t.Errorf("PRAGMA %s: the copy reads %q, the fresh migration %q", p, copyRows[0], fresh[0])
		} else {
			t.Logf("PRAGMA %s: %s on both", p, fresh[0])
		}
	}
}

// TestCopyCarriesNoTestRow is O6: a copy's counts in every table equal a
// fresh migration's, and a row written to one copy is absent from the next.
func TestCopyCarriesNoTestRow(t *testing.T) {
	ctx := context.Background()
	freshDB := openFresh(t, filepath.Join(t.TempDir(), "fresh.sqlite3"))
	freshCounts := tableCounts(t, freshDB)
	if len(freshCounts) == 0 {
		t.Fatal("the fresh file lists no table")
	}

	first := openCopy(t, Copy(t, t.TempDir(), "first.sqlite3"))
	if got := tableCounts(t, first); !equalMaps(freshCounts, got) {
		t.Errorf("the first copy's row counts differ from the fresh migration's:\n fresh: %v\n copy: %v", freshCounts, got)
	}
	// A seed written after the copy, into this copy alone (the routed
	// helpers' shape: their projects, runs and jobs go in after the open).
	const probe = "org_dbtemplate_probe_0000000000000000"
	if _, err := first.Write.ExecContext(ctx,
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, 'dbtemplate probe', 1)`, probe, "dbtemplate-probe"); err != nil {
		t.Fatalf("writing a row into the first copy: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second := openCopy(t, Copy(t, t.TempDir(), "second.sqlite3"))
	var n int
	if err := second.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM orgs WHERE id = ?`, probe).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("the row written to the first copy is in the second (%d rows name it)", n)
	}
	if got := tableCounts(t, second); !equalMaps(freshCounts, got) {
		t.Errorf("the second copy's row counts differ from the fresh migration's:\n fresh: %v\n copy: %v", freshCounts, got)
	} else {
		t.Logf("%d tables with the fresh migration's counts on both copies; the probe row is absent from the second", len(freshCounts))
	}
}

// TestCopyRefusesAnExistingPath is the spec's refusal: an ask at a path that
// exists fails naming the path, and the file is left as it was. The
// mechanism is read without a Fatal, since a Fatal ends its test; Copy
// turns the error into the failure.
func TestCopyRefusesAnExistingPath(t *testing.T) {
	st := state.Load()
	if st == nil || st.err != nil {
		t.Fatalf("no template stands: %v", buildError(st))
	}
	path := filepath.Join(t.TempDir(), "taken.sqlite3")
	const keep = "the test's own file, written before the ask"
	if err := os.WriteFile(path, []byte(keep), 0o600); err != nil {
		t.Fatal(err)
	}
	err := copyTemplate(st.template, path)
	if err == nil {
		t.Fatal("an existing path was copied over")
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("the refusal does not name the path: %v", err)
	}
	got, rerr := os.ReadFile(path) //nolint:gosec // the path this test wrote under its own directory: nothing is tainted
	if rerr != nil {
		t.Fatal(rerr)
	}
	if string(got) != keep {
		t.Errorf("the file was written over: %q", got)
	}
	if info, serr := os.Stat(path); serr == nil && info.Mode().Perm() != 0o600 {
		t.Errorf("the file's mode changed to %o", info.Mode().Perm())
	}
	t.Logf("the refusal: %v", err)
}

// TestScratchMigrationIsListed is O1 (b), read in a SCRATCH COPY of the tree
// (a git archive under $TMPDIR, never the shared tree): with a scratch
// migration 00060_scratch.sql added, one table, the key differs from the
// committed tree's (TestKeyOfTheEmbeddedSet logs each) and a copy's
// sqlite_master lists the scratch table. DBTEMPLATE_SCRATCH_TABLE names the
// table; unset, the test skips, since the committed set has no scratch
// migration to find.
func TestScratchMigrationIsListed(t *testing.T) {
	table := os.Getenv("DBTEMPLATE_SCRATCH_TABLE")
	if table == "" {
		t.Skip("O1 (b) is read in a scratch copy with a scratch migration: DBTEMPLATE_SCRATCH_TABLE names its table")
	}
	if !strings.HasPrefix(table, "scratch_") {
		t.Fatalf("DBTEMPLATE_SCRATCH_TABLE=%q: a scratch table is named scratch_*", table)
	}
	copyDB := openCopy(t, Copy(t, t.TempDir(), "scratch.sqlite3"))
	var n int
	if err := copyDB.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("the copy's sqlite_master lists the scratch table %q %d times: the copy was not built from the scratch set", table, n)
	}
	var version int
	if err := copyDB.Read.QueryRowContext(context.Background(),
		`SELECT MAX(version_id) FROM goose_db_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	t.Logf("O1 (b): the copy lists %q; its goose_db_version tops at %d; the key is in the template's name %s", table, version, filepath.Base(state.Load().template))
}

// TestSweepRemovesDeadOwnersRoots is O5's sweep, by its unit test with the
// facts planted under the temp root: a root whose owner lock is free and a
// root with no owner file older than a minute are removed at the sweep; a
// root whose lock is held (by a child process the test starts and ends) is
// left, whatever its age; a young root with no owner file, which a binary
// may be making, is left, and so is a young root WITH an owner file: the
// state acquireOwnerLock stands in between the file's creation and its
// flock, a live binary's for a microsecond (the fix round's pin: the
// sweep's grace comes before its lock probe); a directory of another
// naming is never touched.
func TestSweepRemovesDeadOwnersRoots(t *testing.T) {
	plant := func(prefix string) string {
		t.Helper()
		dir, err := os.MkdirTemp("", prefix)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		return dir
	}
	free := plant(rootPrefix + "sweep-free-")
	ownerless := plant(rootPrefix + "sweep-ownerless-")
	held := plant(rootPrefix + "sweep-held-")
	young := plant(rootPrefix + "sweep-young-")
	// A young root WITH an owner file: what acquireOwnerLock stands in
	// between the file's creation and its flock, a live binary's for a
	// microsecond.
	making := plant(rootPrefix + "sweep-making-")
	other := plant("testorama-notemplate-")
	for _, dir := range []string{free, held, making} {
		if err := os.WriteFile(filepath.Join(dir, ownerFile), []byte("1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// The dead roots are older than the grace; the young ones are not.
	old := time.Now().Add(-2 * ownerlessGrace)
	for _, dir := range []string{free, ownerless, held} {
		if err := os.Chtimes(dir, old, old); err != nil {
			t.Fatal(err)
		}
	}
	stop := startLockHolder(t, filepath.Join(held, ownerFile))

	if err := sweepDeadRoots(); err != nil {
		t.Fatalf("the sweep: %v", err)
	}
	for name, dir := range map[string]string{"the free-locked root": free, "the old ownerless root": ownerless} {
		if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s stands after the sweep: %s (%v)", name, dir, err)
		}
	}
	for name, dir := range map[string]string{"the held root": held, "the young ownerless root": young, "the young root with an owner file": making, "the directory of another naming": other} {
		if _, err := os.Stat(dir); err != nil {
			t.Errorf("%s did not survive the sweep: %s (%v)", name, dir, err)
		}
	}
	t.Logf("sweep: removed %s and %s; left %s (held), %s (young), %s (young, with an owner file: its maker pre-lock) and %s", free, ownerless, held, young, making, other)

	// The held root reads as dead once its holder ends: the next sweep takes it.
	stop()
	if err := sweepDeadRoots(); err != nil {
		t.Fatalf("the sweep after the holder ended: %v", err)
	}
	if _, err := os.Stat(held); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the held root stands after its holder ended: %s (%v)", held, err)
	}
}

// startLockHolder starts this test binary again as a child that takes an
// exclusive flock on path and holds it until the returned stop function
// runs (the testing package's helper-process shape: the child's EOF on
// stdin ends it). It returns once the child holds the lock.
func startLockHolder(t *testing.T, path string) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestHelperProcess$") //nolint:gosec // this suite's own binary, run again as the lock holder the sweep test needs; nothing else is run
	cmd.Env = append(os.Environ(), "DBTEMPLATE_LOCK_HOLDER="+path)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	reader := bufio.NewReader(stdout)
	line, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "locked" {
		_ = stdin.Close()
		cancel()
		t.Fatalf("the lock holder did not report its lock: line %q, %v\n%s", line, err, stderr.String())
	}
	go func() { _, _ = io.Copy(io.Discard, reader) }() // drain what the child prints after
	return func() {
		if err := stdin.Close(); err != nil { // EOF: the holder returns, and the lock frees with its exit
			t.Errorf("ending the lock holder: %v", err)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("the lock holder: %v\n%s", err, stderr.String())
			}
		case <-time.After(time.Minute):
			cancel()
			if err := <-done; err != nil {
				t.Logf("the lock holder, killed after a minute: %v", err)
			}
			t.Errorf("the lock holder did not end on EOF; killed after a minute\n%s", stderr.String())
		}
		cancel()
	}
}

// TestHelperProcess is not a test of its own: it is the lock holder the
// sweep test starts in a child process, and it skips in a normal run. With
// DBTEMPLATE_LOCK_HOLDER set it takes an exclusive flock on that path,
// prints one line and holds the lock until its stdin closes.
func TestHelperProcess(t *testing.T) {
	path := os.Getenv("DBTEMPLATE_LOCK_HOLDER")
	if path == "" {
		t.Skip("the lock holder the sweep test starts in a child process; not a test of its own")
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0o644) //nolint:gosec // the path the sweep test named, under a root it planted: nothing is tainted
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	fmt.Println("locked")
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
}

// TestRemoveAfterBuildRemovesTheRootAndTwiceIsNoop is O5's own-binary
// clause, and it is the file's last test because it ends the template:
// after Remove the binary's own root is gone (a stat fails), a second
// Remove is a no-op, and no root of the helper's naming under the temp
// root names this binary's pid in its owner file (the by-pid count O5
// reads per routed package). The root of a FAILED build is removed the
// same way (O8), so this test reads a failed build as a fact and goes on.
func TestRemoveAfterBuildRemovesTheRootAndTwiceIsNoop(t *testing.T) {
	st := state.Load()
	if st == nil {
		t.Fatal("no build ran in this binary: nothing stands to remove, and the suite's order is the file's")
	}
	root := st.root
	if st.err != nil {
		t.Logf("the build failed in this binary (O8's shape): %v", st.err)
	}
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("the root %s does not stand before the removal: %v", root, err)
	}
	if err := Remove(); err != nil {
		t.Fatalf("the first removal: %v", err)
	}
	if _, err := os.Stat(root); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the root %s stands after Remove: %v", root, err)
	}
	if err := Remove(); err != nil {
		t.Fatalf("the second removal: %v", err)
	}
	if _, err := os.Stat(root); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the root %s stands after the second Remove: %v", root, err)
	}
	if st := state.Load(); st != nil {
		t.Errorf("a record stands after the removal: %+v", st)
	}
	if roots := rootsNaming(os.Getpid()); len(roots) > 0 {
		t.Errorf("roots under %s naming this binary's pid %d after the removal: %v", os.TempDir(), os.Getpid(), roots)
	}
	t.Logf("the root %s is gone after Remove; no root names pid %d", root, os.Getpid())
}

// rootsNaming lists every root of the helper's naming under the temp root
// whose owner file names the pid, one line.
func rootsNaming(pid int) []string {
	ents, err := os.ReadDir(os.TempDir())
	if err != nil {
		return []string{fmt.Sprintf("reading %s: %v", os.TempDir(), err)}
	}
	var found []string
	for _, e := range ents {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), rootPrefix) {
			continue
		}
		path := filepath.Join(os.TempDir(), e.Name(), ownerFile)
		data, err := os.ReadFile(path) //nolint:gosec // a path under the temp root, joined from a fixed file name: nothing is tainted
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(data)) == strconv.Itoa(pid) {
			found = append(found, path)
		}
	}
	return found
}

// --- the tests' own helpers -------------------------------------------------

// cloneSet copies a MapFS so one change does not leak into the next set.
func cloneSet(t *testing.T, set fstest.MapFS) fstest.MapFS {
	t.Helper()
	out := make(fstest.MapFS, len(set))
	for name, f := range set {
		copied := *f
		copied.Data = append([]byte(nil), f.Data...)
		out[name] = &copied
	}
	return out
}

// sha256Of returns the file's hex SHA-256 and its size.
func sha256Of(t *testing.T, path string) (string, int64) {
	t.Helper()
	f, err := os.Open(path) //nolint:gosec // the path this test's own Copy returned, or the template this process built: nothing is tainted
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(h.Sum(nil)), n
}

// openFresh migrates a fresh file through the production path: the oracle
// every copy is read against.
func openFresh(t *testing.T, path string) *db.DB {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatalf("opening the fresh file: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrating the fresh file: %v", err)
	}
	return d
}

// openCopy opens a copy the way a routed test does: db.Open, no Migrate.
func openCopy(t *testing.T, path string) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("opening the copy %s: %v", path, err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

// rowsOf runs the query and returns every row as one string, in the
// database's order (the queries sort).
func rowsOf(t *testing.T, d *db.DB, query string) []string {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(), query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return out
}

// tableCounts counts the rows of every user table (sqlite_* excluded).
func tableCounts(t *testing.T, d *db.DB) map[string]int {
	t.Helper()
	ctx := context.Background()
	rows, err := d.Read.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	_ = rows.Close()
	out := make(map[string]int, len(tables))
	for _, table := range tables {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM "`+strings.ReplaceAll(table, `"`, `""`)+`"`).Scan(&n); err != nil {
			t.Fatalf("counting %s: %v", table, err)
		}
		out[table] = n
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalMaps[K comparable, V comparable](a, b map[K]V) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		if vb, ok := b[k]; !ok || va != vb {
			return false
		}
	}
	return true
}
