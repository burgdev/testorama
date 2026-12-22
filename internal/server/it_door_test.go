package server_test

// it_door_test.go — the server's ledger-aware writers pinned (openspec
// fix-storage-trust-registered-blobs, design §8 P15): a run artifact
// (AddRunArtifact), a tus upload, a comment attachment and a space icon
// each issue ZERO storage requests for a registered hash and exactly ONE
// blob write for a new one — never a presence probe. The counting store
// wraps the real fs backend under the whole server (under the metered
// store and the verifying reader); on fs an Exists is a stat and stands
// for S3's HEAD.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// tallyAdminToken is the sweep-shaped env's admin token (tallyAdminToken's
// twin: that constant lives in the package's internal test files).
// tallyAdminToken is the sweep-shaped env's admin token: a fixture
// credential for the local test server this package starts, never deployed.
const tallyAdminToken = "tor_tally_admin_token_0123456789abcdef"

// tallyPNG renders a small solid png (the icon lane's validated bytes).
func tallyPNG(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{R: 0x1f, G: 0xa9, B: 0x6c, A: 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// tallyStore counts storage requests by method, blob keys apart.
type tallyStore struct {
	storage.Storage
	blobPuts, rawPuts, exists, gets atomic.Int64
}

func (t *tallyStore) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	if isBlobKeyForTally(key) {
		t.blobPuts.Add(1)
	} else {
		t.rawPuts.Add(1)
	}
	return t.Storage.Put(ctx, key, r)
}

func (t *tallyStore) Exists(ctx context.Context, key string) (bool, error) {
	t.exists.Add(1)
	return t.Storage.Exists(ctx, key)
}

func (t *tallyStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	t.gets.Add(1)
	return t.Storage.Get(ctx, key)
}

func (t *tallyStore) Unwrap() storage.Storage { return t.Storage }

// isBlobKeyForTally: {org}/blobs/{64 hex} (orgs are not "p").
func isBlobKeyForTally(key string) bool {
	parts := bytes.Split([]byte(key), []byte("/"))
	if len(parts) != 3 || len(parts[0]) == 0 || string(parts[0]) == "p" || string(parts[1]) != "blobs" || len(parts[2]) != 64 {
		return false
	}
	for _, c := range parts[2] {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// newTallyEnv boots a full server over a counting fs store — newEnv's
// shape (auth none), or the sweep shape (auth keys + admin token, the
// first-user bootstrap absorbed) when sweep is set.
func newTallyEnv(t *testing.T, sweep bool) (*env, *tallyStore) {
	t.Helper()
	dir := envTempDir(t)
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	fs, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	tally := &tallyStore{Storage: fs}
	st := storage.Storage(tally)
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Limits: config.Limits{
			MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10,
		},
	}
	if sweep {
		cfg.AuthMode = config.AuthKeys
		cfg.AdminToken = tallyAdminToken
		cfg.KeyPepper = "tally-pepper"
		cfg.RateReadPerMin = 100000
		cfg.RateIngestPerMin = 100000
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true, DiskCapRatio: cfg.DiskCapRatio,
		Disk: ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{IPRatePerMin: -1})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
		_ = d.Close()
	})
	e := &env{ts: ts, srv: srv, dbh: d, store: fs, svc: svc, client: ts.Client()}
	if sweep {
		// The first-user bootstrap absorber (bootSweepEnv's law).
		status, _ := tallyPost(t, e, http.MethodPost, "/api/v1/admin/users", tallyAdminToken,
			map[string]any{"login": "tally.installer", "password": "password-one"})
		if status != http.StatusCreated {
			t.Fatalf("bootstrap absorber: %d", status)
		}
	}
	return e, tally
}

func tallyPost(t *testing.T, e *env, method, path, token string, v any) (int, map[string]any) {
	t.Helper()
	var rd io.Reader
	if v != nil {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.ts.URL+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	if v != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	var parsed map[string]any
	_ = json.Unmarshal(raw, &parsed)
	return resp.StatusCode, parsed
}

func tallyRaw(t *testing.T, e *env, method, path, token, contentType string, body []byte) (int, http.Header, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, e.ts.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, raw
}

var tusLinks atomic.Int64

// tallyRows reads the attachments rows carrying a hash.
func tallyRows(t *testing.T, e *env, hash string) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM attachments WHERE hash = ?`, hash).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func ledgerRow(t *testing.T, e *env, hash string) (ref int64, missing int64, ok bool) {
	t.Helper()
	err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT refcount, missing_at FROM blobs WHERE hash = ?`), hash).Scan(&ref, &missing)
	if err != nil {
		return 0, 0, false
	}
	return ref, missing, true
}

// TestP15ServerWritersThroughTheDoor: a table — for each of the four
// server writers, NEW content lands exactly one blob write and no
// presence probe; the SAME content again (a registered hash) lands zero
// blob writes and zero probes.
func TestP15ServerWritersThroughTheDoor(t *testing.T) {
	t.Parallel()
	type leg struct {
		name string
		run  func(t *testing.T, e *env, content []byte)
	}
	// tallyRunCreate is a per-call counter: every landing of the table
	// gets its OWN run/space, so the second (registered) landing is a real
	// writer's path, not a registry no-op.
	var tallyRunCreate atomic.Int64
	newRun := func(t *testing.T, e *env, project, ref string) string {
		t.Helper()
		status, _, body := postJSON(t, e, "/api/v1/projects/"+project+"/testruns",
			map[string]any{"external_ref": fmt.Sprintf("%s-%d", ref, tallyRunCreate.Add(1))})
		if status != http.StatusCreated && status != http.StatusOK {
			t.Fatalf("create run: %d %v", status, body)
		}
		return body["id"].(string)
	}
	// seedDeclaredResult posts one result declaring an attachment source
	// into a fresh live run (tusSeedResultWithAttachmentRef's shape, with
	// a unique ref per call).
	seedDeclaredResult := func(t *testing.T, e *env, source string) string {
		t.Helper()
		runID := newRun(t, e, "ci", "tally-tus-"+source)
		sum := sha256.Sum256([]byte(source))
		status, _, body := postJSON(t, e, "/api/v1/projects/ci/testruns/"+runID+"/results", map[string]any{
			"uuid":   "9a0f6c3e-" + hex.EncodeToString(sum[:2]) + "-4bbb-9002-" + hex.EncodeToString(sum[2:8]),
			"name":   "upload flow " + source,
			"status": "passed",
			"stage":  "finished",
			"start":  time.Now().UnixMilli() - 1000,
			"stop":   time.Now().UnixMilli(),
			"attachments": []map[string]any{{
				"name": source, "source": source, "type": "video/mp4",
			}},
		})
		if status != http.StatusOK {
			t.Fatalf("post result: %d: %v", status, body)
		}
		return runID
	}
	for _, lg := range []leg{
		{
			name: "run artifact (AddRunArtifact)",
			run: func(t *testing.T, e *env, content []byte) {
				ensureProject(t, e, "acme")
				run := newRun(t, e, "acme", "tally#artifact")
				if status, out := postRunArtifactMultipart(t, e, "acme", run, "", "notes.bin", content); status != http.StatusCreated {
					t.Fatalf("artifact: %d %v", status, out)
				}
			},
		},
		{
			name: "tus upload",
			run: func(t *testing.T, e *env, content []byte) {
				runID := seedDeclaredResult(t, e, "video-1-attachment.mp4")
				tc := tusClient{base: mustURL(t, e.ts.URL), http: e.client}
				sum := sha256.Sum256(content)
				tc.create(t, tusMount("ci", runID), int64(len(content)), tusMeta(
					[2]string{"filename", "video-1-attachment.mp4"},
					[2]string{"mime", "video/mp4"},
					[2]string{"sha256", string(sum[:])},
				), content)
				// The completion is async: the landing happened once THIS
				// run's row stands (one more row per call).
				want := int(tusLinks.Add(1))
				waitFor(t, 15*time.Second, "tus attachment row", func() bool {
					var n int
					if err := e.dbh.Read.QueryRowContext(context.Background(),
						`SELECT COUNT(*) FROM attachments WHERE testrun_id = ? AND hash = ?`, runID, hashBytes(content)).Scan(&n); err != nil {
						return false
					}
					return n >= 1 && tallyRows(t, e, hashBytes(content)) >= want
				})
			},
		},
		{
			name: "comment attachment",
			run: func(t *testing.T, e *env, content []byte) {
				caseID := collabSeedCase(t, e, "acme", "r1", "Tally test")
				status, out := collabComment(t, e, "acme", caseID, "see attached",
					map[string]any{"name": "shot.png", "mime": "image/png", "data": base64.StdEncoding.EncodeToString(content)})
				if status != http.StatusCreated {
					t.Fatalf("comment: %d %v", status, out)
				}
			},
		},
		{
			name: "space icon",
			run: func(t *testing.T, e *env, content []byte) {
				status, body := tallyPost(t, e, http.MethodPost, "/api/v1/admin/spaces", tallyAdminToken,
					map[string]any{"name": fmt.Sprintf("Tally %s %d", hashBytes(content)[:6], tallyRunCreate.Add(1))})
				if status != http.StatusCreated {
					t.Fatalf("space create: %d %v", status, body)
				}
				space, _ := body["data"].(map[string]any)["id"].(string)
				if status, _, _ := tallyRaw(t, e, http.MethodPut, "/api/v1/admin/spaces/"+space+"/icon", tallyAdminToken, "image/png", content); status != http.StatusOK {
					t.Fatalf("icon set: %d", status)
				}
			},
		},
	} {
		lg := lg
		t.Run(lg.name, func(t *testing.T) {
			t.Parallel()
			e, ts := newTallyEnv(t, lg.name == "space icon")
			var content []byte
			if lg.name == "space icon" {
				content = tallyPNG(12, 12)
			} else {
				content = []byte("tally-" + lg.name + "-" + fmt.Sprintf("%d", time.Now().UnixNano()))
			}
			lg.run(t, e, content)
			if ts.blobPuts.Load() != 1 || ts.exists.Load() != 0 {
				t.Fatalf("new content: blob puts=%d exists=%d, want 1 and 0", ts.blobPuts.Load(), ts.exists.Load())
			}
			if ref, _, ok := ledgerRow(t, e, hashBytes(content)); !ok || ref != 1 {
				t.Fatalf("ledger row = (%d, ok=%v), want refcount 1", ref, ok)
			}
			// The same content again: registered — nothing reaches the store.
			lg.run(t, e, content)
			if ts.blobPuts.Load() != 1 || ts.exists.Load() != 0 {
				t.Fatalf("registered content: blob puts=%d exists=%d, want 1 (the first write alone) and 0", ts.blobPuts.Load(), ts.exists.Load())
			}
			if ref, _, ok := ledgerRow(t, e, hashBytes(content)); !ok || ref != 2 {
				t.Fatalf("ledger row after the second landing = (%d, ok=%v), want refcount 2", ref, ok)
			}
		})
	}
}
