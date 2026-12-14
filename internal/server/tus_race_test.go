// tus race-stress armor (fix-tus-pool-race): regression tests for the
// completion-pool consumer lifecycle. The original symptom was a one-off
// WARNING: DATA RACE attributed to poolConsume's worker closure
// (tus.go:512-514, goroutine created at tus.go:512) at the tail of a
// 600s full-suite -race run — timing-dependent, teardown-shaped: the
// consumer's workers are the only server plane that runs OFF-request
// while owning staging + DB writes, and the pool's lifetime was not
// tied to the server's lifecycle at all (Server.Close cancelled every
// other background plane but left the tus pool running on a closed DB).
//
// These tests hammer exactly that seam: many concurrent completions
// landing while the environment tears down (the in-miniature suite
// end), and a shutdown mid-drain followed by a restart over the same
// staging dir. They run green on the fixed code and serve as -race
// armor for every future lifecycle change to the pool.
package server_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// tusRacePayload builds a per-index pseudo-unique payload (~mib MiB):
// big enough that a worker's finish() (streamed hash + blob copy + rows)
// spans a real time window the teardown can land inside, small enough
// that dozens of iterations stay fast.
func tusRacePayload(i, iter, mib int) []byte {
	return bytes.Repeat([]byte(fmt.Sprintf("tus-race-%d-%d-", iter, i)), mib<<20/20)
}

// fireTusUpload runs ONE creation-with-upload and returns when the HTTP
// response is fully written, with the mount-relative Location (the staged
// upload id is its last segment). The interesting part happens AFTER this
// returns: tusd fires the completion hook inline (unbuffered
// CompleteUploads), the pool dispatcher hands the event to a worker,
// and the worker promotes off-request — so the 201/204 landing does NOT
// mean finish() has run.
func fireTusUpload(t *testing.T, base, mount, filename string, content []byte) (string, error) {
	req, err := http.NewRequest(http.MethodPost, base+mount, bytes.NewReader(content))
	if err != nil {
		return "", err
	}
	req.Header.Set("Tus-Resumable", "1.0.0")
	req.Header.Set("Upload-Length", strconv.Itoa(len(content)))
	req.Header.Set("Upload-Metadata", tusMeta([2]string{"filename", filename}))
	req.Header.Set("Content-Type", "application/offset+octet-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	loc := resp.Header.Get("Location")
	if resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("create = %d: %s", resp.StatusCode, b)
	}
	return loc, nil
}

// TestTusPoolTeardownStress reproduces the original race's shape in
// miniature: a burst of completions enters the pool, and the test ends
// (ts.Close → srv.Close → db.Close → TempDir removal) while the workers
// are still inside finish(). Subtests give every iteration its own
// full teardown, so N iterations == N suite-ends.
func TestTusPoolTeardownStress(t *testing.T) {
	const iters = 8
	const burst = 12
	for iter := 0; iter < iters; iter++ {
		iter := iter
		t.Run(fmt.Sprintf("iter=%d", iter), func(t *testing.T) {
			e := newEnv(t, nil)
			var wg sync.WaitGroup
			errCh := make(chan error, burst)
			for i := 0; i < burst; i++ {
				run := seedResultWithAttachmentRef(t, e, fmt.Sprintf("race-%d-%d-attachment.bin", iter, i))
				content := tusRacePayload(i, iter, 4)
				filename := fmt.Sprintf("race-%d-%d-attachment.bin", iter, i)
				mount := tusMount("ci", run)
				wg.Add(1)
				go func() {
					defer wg.Done()
					_, err := fireTusUpload(t, e.ts.URL, mount, filename, content)
					errCh <- err
				}()
			}
			wg.Wait()
			close(errCh)
			for err := range errCh {
				if err != nil {
					t.Fatal(err)
				}
			}
			// Uploads are HTTP-done; workers are mid-finish. End the
			// subtest NOW: cleanup tears ts/srv/db/TempDir down around
			// the in-flight promotes.
		})
	}
}

// TestTusPoolShutdownMidDrain hits the shutdown window directly: the
// burst lands, then the server is Closed while the pool still holds
// finishes, and a second boot immediately takes over the same staging
// dir (the restart scenario of TestTusResumeAcrossServerRestart, but
// with the first process's pool still draining instead of idle).
//
// MUST 1 pin (fix-tus-pool-race review): the burst rows EVENTUALLY
// appear. Some are promoted by the dying pool (Close now WAITS for the
// drain — MUST 2), the rest are left staged-complete by the cancel and
// are promoted by the SECOND boot's recovery pass over the same staging
// dir. The old tail assertion (staged bytes merely EXIST) was vacuous
// about recovery: the only reader of leftover files was the TTL sweep,
// which deletes them — deferred loss dressed as salvage. 24 MiB payloads
// widen the mid-drain window so the last-handed finishes cannot complete
// between their 201 and the close.
func TestTusPoolShutdownMidDrain(t *testing.T) {
	dir := t.TempDir()
	e1 := bootTusEnv(t, dir)
	const burst = 8
	hashes := make([]string, burst)
	args := make([]any, burst)
	var wg sync.WaitGroup
	errCh := make(chan error, burst)
	for i := 0; i < burst; i++ {
		run := seedResultWithAttachmentRef(t, e1, fmt.Sprintf("drain-%d-attachment.bin", i))
		content := tusRacePayload(i, 99, 24)
		sum := sha256.Sum256(content)
		hashes[i] = fmt.Sprintf("%x", sum)
		args[i] = hashes[i]
		filename := fmt.Sprintf("drain-%d-attachment.bin", i)
		mount := tusMount("ci", run)
		wg.Add(1)
		go func(mount, filename string, content []byte) {
			defer wg.Done()
			_, err := fireTusUpload(t, e1.ts.URL, mount, filename, content)
			errCh <- err
		}(mount, filename, content)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}

	// "Crash-ish" replacement: close transport + server + DB while the
	// completion pool is still promoting the burst, then boot over the
	// same dir immediately. srv.Close cancels the pool AND (MUST 2) waits
	// for its drain before returning, so no e1 worker is alive once the
	// DB closes; whatever the cancel left unfinished sits staged-complete
	// in the shared staging dir.
	e1.ts.CloseClientConnections()
	e1.ts.Close()
	e1.srv.Close()
	_ = e1.dbh.Close()

	e2 := bootTusEnv(t, dir)
	// The new process must be able to stage + complete a fresh upload
	// over the same storage root — including running its boot-recovery
	// pass alongside live traffic.
	run := seedResultWithAttachmentRef(t, e2, "drain-after-attachment.bin")
	content := []byte("post-restart upload while the old pool drains")
	sum := sha256.Sum256(content)
	hashHex := fmt.Sprintf("%x", sum)
	if _, err := fireTusUpload(t, e2.ts.URL, tusMount("ci", run),
		"drain-after-attachment.bin", content); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 10*time.Second, "attachment row after restart-mid-drain", func() bool {
		_, _, _, ok := attachmentRow(t, e2, hashHex)
		return ok
	})

	// NO SILENT LOSS, THE REAL ONE: every burst upload EVENTUALLY becomes
	// an attachment row — promoted before the shutdown landed, or salvaged
	// by e2's boot recovery from the staged bytes the cancel kept. A row
	// that never appears is the deferred loss the review flagged.
	ph := strings.TrimSuffix(strings.Repeat("?,", burst), ",")
	waitFor(t, 20*time.Second, "every burst upload promoted after restart-mid-drain", func() bool {
		var got int
		if err := e2.dbh.Read.QueryRow(
			`SELECT COUNT(1) FROM attachments WHERE hash IN (`+ph+`)`, args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got == burst
	})
}
