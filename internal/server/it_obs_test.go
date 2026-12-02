// Observability integration tests (spec 11, add-observability): scrape
// auth (project keys NEVER reach /metrics), cardinality cap behavior over
// HTTP, readyz failure injection with healthz staying green, OTel
// off-by-default, and the /api/v1/status shape.
package server_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

const scrapeAuth = "tor_metrics_scrape_token_0123456789"

// obsEnv is a dedicated boot (the shared newEnv/authEnv harnesses predate
// the obs knobs and keep their configs minimal).
type obsEnv struct {
	ts     *httptest.Server
	dbh    *db.DB
	srv    *server.Server
	client *http.Client
}

func newObsEnv(t *testing.T, cfg func(*config.Config)) *obsEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	base := &config.Config{
		Addr:       ":0",
		DBURL:      "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL: "fs://" + filepath.Join(dir, "objects"),
		AuthMode:   config.AuthKeys, AdminToken: adminToken,
		KeyPepper: "obs-pepper", MetricsToken: scrapeAuth,
		AutoCreateProjects: true, DiskCapRatio: 0.9,
		Limits: config.Limits{MaxBodyBytes: 1 << 20, MaxFileBytes: 1 << 20,
			MaxMultipartParts: 100, ZipBombFactor: 10},
	}
	if cfg != nil {
		cfg(base)
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true, DiskCapRatio: 0.9})
	srv := server.New(base, d, st, svc, nil)
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	return &obsEnv{ts: ts, dbh: d, srv: srv, client: ts.Client()}
}

// get issues a GET with an optional bearer token, returning status + body.
func (e *obsEnv) get(path, token string) (int, string) {
	t := e.ts.Client()
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+path, nil)
	if err != nil {
		panic(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := t.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// post issues a JSON POST with a bearer token (admin key minting).
func (e *obsEnv) post(path, token, body string) (int, string) {
	req, err := http.NewRequest(http.MethodPost, e.ts.URL+path, strings.NewReader(body))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.ts.Client().Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// mintKey creates a project key through the admin API and returns its
// one-time token.
func (e *obsEnv) mintKey(t *testing.T, body string) string {
	t.Helper()
	status, raw := e.post("/api/v1/admin/keys", adminToken, body)
	if status != http.StatusCreated {
		t.Fatalf("mint key = %d: %s", status, truncate(raw, 200))
	}
	var created struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal([]byte(raw), &created); err != nil || created.Token == "" {
		t.Fatalf("mint key response: %s", truncate(raw, 200))
	}
	return created.Token
}

// otelTracerProvider snapshots the global provider (off-by-default proof).
func otelTracerProvider() interface{} { return otel.GetTracerProvider() }

// --- /metrics scrape auth -----------------------------------------------------

func TestObsMetricsScrapeAuth(t *testing.T) {
	e := newObsEnv(t, nil)

	// Mint a legitimate project key through the admin API.
	projectKey := e.mintKey(t, `{"name":"ci","projects":["proj"],"scopes":["results:write","read:*"]}`)

	cases := []struct {
		name     string
		token    string
		want     int
		wantBody string // substring asserted on success
	}{
		{"project key denied (cross-project leak)", projectKey, http.StatusUnauthorized, ""},
		{"garbage token denied", "tor_not_a_real_key_000000000000000000", http.StatusUnauthorized, ""},
		{"no token denied", "", http.StatusUnauthorized, ""},
		{"scrape token allowed", scrapeAuth, http.StatusOK, "testorama_up"},
		{"admin token allowed", adminToken, http.StatusOK, "testorama_up"},
	}
	for _, c := range cases {
		status, body := e.get("/metrics", c.token)
		if status != c.want {
			t.Errorf("%s: status = %d, want %d (body %s)", c.name, status, c.want, truncate(body, 200))
		}
		if c.wantBody != "" && !strings.Contains(body, c.wantBody) {
			t.Errorf("%s: body missing %q", c.name, c.wantBody)
		}
	}

	// The project key denial must NOT have leaked any series text.
	status, body := e.get("/metrics", projectKey)
	if status == http.StatusOK && strings.Contains(body, "testorama_") {
		t.Error("project-scoped key scraped series")
	}
	_ = status
}

// TestObsMetricsScrapeRateLimit: /metrics sits OUTSIDE the auth middleware
// (Prometheus convention — non-/api/v1 path), so the shared pre-auth per-IP
// limiter cannot cover it; the scrape handler must carry its own pre-auth
// bucket. A hammer from one IP sees 401s while tokens last, then 429 +
// Retry-After — and the cap never poisons other endpoints (own bucket).
func TestObsMetricsScrapeRateLimit(t *testing.T) {
	e := newObsEnv(t, nil)
	saw401, saw429, retryAfter := false, false, ""
	for i := 0; i < 80 && !saw429; i++ {
		req, err := http.NewRequest(http.MethodGet, e.ts.URL+"/metrics", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer tor_junk_scrape_hammer_0000000000")
		resp, err := e.ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		ra := resp.Header.Get("Retry-After")
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			saw401 = true
		case http.StatusTooManyRequests:
			saw429, retryAfter = true, ra
		default:
			t.Fatalf("scrape %d: unexpected status %d", i, resp.StatusCode)
		}
	}
	if !saw401 {
		t.Error("early scrapes must answer 401 (token check), not 429 straight away")
	}
	if !saw429 {
		t.Error("80 scrapes from one IP never hit the per-IP scrape cap")
	}
	if saw429 && retryAfter == "" {
		t.Error("429 carries no Retry-After")
	}
	// The scrape cap is its own bucket: the product plane stays unaffected.
	if s, _ := e.get("/healthz", ""); s != http.StatusOK {
		t.Errorf("healthz = %d after scrape hammering; scrape cap leaked to other endpoints", s)
	}
}

// --- cardinality cap over the scrape path -------------------------------------

func TestObsMetricsCardinalityCapOverHTTP(t *testing.T) {
	// Cap 8 (the code path is threshold-agnostic; obs_test.go drives the
	// 20k default in-process). "Promote a property": distinct label values
	// pour in past the cap.
	e := newObsEnv(t, func(c *config.Config) { c.MetricsMaxSeries = 8 })
	m := e.srv.Metrics()
	for i := 0; i < 12; i++ {
		m.IngestResults.Inc("proj", "device-"+string(rune('a'+i)))
	}
	status, body := e.get("/metrics", scrapeAuth)
	if status != http.StatusOK {
		t.Fatalf("scrape = %d", status)
	}
	if got := strings.Count(body, "testorama_ingest_results_total{"); got > 8 {
		t.Errorf("scraped %d series for a cap of 8", got)
	}
	if !strings.Contains(body, `testorama_metric_series_capped_total{metric="testorama_ingest_results_total"}`) {
		t.Error("capped warning series missing from the scrape")
	}
	// Dropped label values never leak into the scrape.
	if got := strings.Count(body, "device-"); got > 8 {
		t.Errorf("dropped label values leaked into the scrape: %d", got)
	}
}

// --- /healthz + /readyz --------------------------------------------------------

func failingStore() storage.Storage { return &errStore{} }

type errStore struct{}

func (s *errStore) Put(context.Context, string, io.Reader) (storage.Object, error) {
	return storage.Object{}, errUnreachable
}
func (s *errStore) PutIfAbsent(context.Context, string, io.Reader) (storage.Object, bool, error) {
	return storage.Object{}, false, errUnreachable
}
func (s *errStore) Get(context.Context, string) (io.ReadCloser, error) {
	return nil, errUnreachable
}
func (s *errStore) Exists(context.Context, string) (bool, error) { return false, errUnreachable }
func (s *errStore) Delete(context.Context, string) error         { return errUnreachable }
func (s *errStore) List(context.Context, string) ([]storage.Object, error) {
	return nil, errUnreachable
}

var errUnreachable = io.ErrClosedPipe // any non-nil error reads "unreachable"

func TestObsReadyzHealthy(t *testing.T) {
	e := newObsEnv(t, nil)
	status, body := e.get("/readyz", "")
	if status != http.StatusOK {
		t.Fatalf("readyz = %d: %s", status, truncate(body, 300))
	}
	var out struct {
		Status string `json:"status"`
		Checks []struct {
			Check  string `json:"check"`
			Status string `json:"status"`
		} `json:"checks"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if out.Status != "ok" || len(out.Checks) != 4 {
		t.Fatalf("readyz payload = %+v", out)
	}
	for _, c := range out.Checks {
		if c.Status != "ok" {
			t.Errorf("check %s = %s", c.Check, c.Status)
		}
	}
	// healthz answers ok alongside.
	if s, b := e.get("/healthz", ""); s != http.StatusOK || !strings.Contains(b, `"ok"`) {
		t.Errorf("healthz = %d %s", s, b)
	}
}

func TestObsReadyzStorageFailureInjection(t *testing.T) {
	// Storage unreachable → readyz 503 with the storage reason while
	// healthz stays green (liveness is process-only by design).
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	cfg := &config.Config{
		Addr: ":0", AuthMode: config.AuthNone,
		DBURL: "sqlite://" + filepath.Join(dir, "t.db"), StorageURL: "fs://unused",
		AutoCreateProjects: true, Limits: config.Limits{MaxBodyBytes: 1 << 20, MaxFileBytes: 1 << 20},
	}
	svc := ingest.NewService(d, failingStore(), ingest.Options{})
	srv := server.New(cfg, d, failingStore(), svc, nil)
	ts := serveEnv(t, srv)

	resp, err := ts.Client().Get(ts.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("readyz = %d, want 503: %s", resp.StatusCode, truncate(string(body), 300))
	}
	if !strings.Contains(string(body), `"storage"`) ||
		!strings.Contains(string(body), obs.ReasonStorageProbe) {
		t.Fatalf("storage reason code missing: %s", truncate(string(body), 300))
	}
	// db + migrations still diagnosed as ok: one failed dependency must not
	// mask the others.
	if !strings.Contains(string(body), `"db","status":"ok"`) {
		t.Fatalf("db check not reported ok: %s", truncate(string(body), 300))
	}

	hz, err := ts.Client().Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer hz.Body.Close()
	if hz.StatusCode != http.StatusOK {
		t.Fatalf("healthz = %d while storage down — liveness must stay green", hz.StatusCode)
	}
}

func TestObsReadyzDBFailure(t *testing.T) {
	e := newObsEnv(t, nil)
	// Close the pools: readyz must report db-ping; healthz stays 200.
	_ = e.dbh.Read.Close()
	_ = e.dbh.Write.Close()
	status, body := e.get("/readyz", "")
	if status != http.StatusServiceUnavailable {
		t.Fatalf("readyz = %d, want 503", status)
	}
	if !strings.Contains(body, obs.ReasonDBPing) {
		t.Fatalf("db-ping reason missing: %s", truncate(body, 300))
	}
	if s, _ := e.get("/healthz", ""); s != http.StatusOK {
		t.Fatalf("healthz = %d, want 200 (process still up)", s)
	}
}

// --- OTel off by default --------------------------------------------------------

func TestObsOTelOffByDefault(t *testing.T) {
	t.Setenv("TESTORAMA_OTEL", "")
	cfg, err := config.FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if obs.OTelEnabled(cfg.OTelEndpoint) {
		t.Fatalf("TESTORAMA_OTEL unset must leave the SDK off, got %q", cfg.OTelEndpoint)
	}
	// InitOTel with off is a no-op: the global tracer provider is untouched
	// (still the SDK's noop — nothing dialed, nothing registered) and the
	// returned shutdown is inert.
	before := otelTracerProvider()
	sd, err := obs.InitOTel(context.Background(), cfg.OTelEndpoint, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := sd(context.Background()); err != nil {
		t.Fatalf("noop shutdown = %v", err)
	}
	if otelTracerProvider() != before {
		t.Fatal("off-mode InitOTel touched the global tracer provider")
	}
	// Spans started under the noop provider never record — the ingest/SSE
	// call sites cost nothing while off.
	_, span := obs.StartSpan(context.Background(), obs.SpanIngestBatch)
	if span.IsRecording() {
		t.Fatal("span records under a noop provider")
	}
	span.End()
}

// --- /api/v1/status --------------------------------------------------------------

func TestObsStatusEndpointShape(t *testing.T) {
	e := newObsEnv(t, nil)
	status, body := e.get("/api/v1/status", adminToken)
	if status != http.StatusOK {
		t.Fatalf("status = %d: %s", status, truncate(body, 300))
	}
	var out struct {
		Data struct {
			Version              string         `json:"version"`
			SupportedAPIVersions []string       `json:"supported_api_versions"`
			PluginRegistryHealth map[string]any `json:"plugin_registry_health"`
			LastSnapshotAge      *float64       `json:"last_snapshot_age"`
			ConfigDriftFlag      bool           `json:"config_drift_flag"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	d := out.Data
	if d.Version == "" {
		t.Error("version missing")
	}
	if len(d.SupportedAPIVersions) == 0 {
		t.Error("supported_api_versions empty")
	}
	if len(d.PluginRegistryHealth) != 0 {
		t.Errorf("plugin_registry_health = %v, want empty until the registry lands", d.PluginRegistryHealth)
	}
	if d.LastSnapshotAge != nil {
		t.Errorf("last_snapshot_age = %v, want null without a config manager", *d.LastSnapshotAge)
	}
	if d.ConfigDriftFlag {
		t.Error("config_drift_flag true on a static config")
	}

	// Project keys without status coverage are denied: a real, valid key
	// with only results:write cannot read the admin detail — /api/v1/status
	// carries status:read in the auth table. (A viewer wildcard read:*
	// DOES cover status:read scope-wise — but the /status SHAPE DECISION
	// (add-audit-fixes-4 fix-round) makes the lane instance-plane: the
	// payload carries the INSTANCE-WIDE storage usage, and every
	// operator-minted key is org-stamped (the default org — the key
	// create clamp), so the wildcard key is refused by the tenant gate,
	// exactly like the under-scoped one.)
	projectKey := e.mintKey(t, `{"name":"writer","projects":["proj"],"scopes":["results:write"]}`)
	status, kb := e.get("/api/v1/status", projectKey)
	if status != http.StatusForbidden {
		t.Errorf("project key with results:write = %d, want 403 (missing status:read)", status)
	}
	if strings.Contains(kb, "supported_api_versions") {
		t.Error("unauthorized caller received status detail")
	}
	viewerKey := e.mintKey(t, `{"name":"viewer","projects":["proj"],"scopes":["read:*"]}`)
	s, vb := e.get("/api/v1/status", viewerKey)
	if s != http.StatusForbidden {
		t.Errorf("viewer read:* = %d, want 403 (the instance plane — org-stamped key)", s)
	}
	if !strings.Contains(vb, "instance-plane-only") {
		t.Errorf("viewer refusal body = %s, want the instance-plane-only shape (not a scope refusal)", truncate(vb, 200))
	}
}

// --- audit counter (spec 11: audit rows → metric counter) ---------------------

func TestObsAuditActionsMetric(t *testing.T) {
	e := newObsEnv(t, nil)
	// Minting a key writes an audit row (key.create) — the same action
	// must surface on the product plane, scrape-visible.
	e.mintKey(t, `{"name":"ci","projects":["proj"],"scopes":["results:write"]}`)
	status, body := e.get("/metrics", scrapeAuth)
	if status != http.StatusOK {
		t.Fatalf("scrape = %d", status)
	}
	if !strings.Contains(body, `testorama_audit_actions_total{action="key.create"}`) {
		t.Errorf("key.create not counted on the scrape:\n%s", truncate(body, 400))
	}
	// The value must be parseable Prometheus text with a real sample, not
	// just a HELP/HEADER line.
	if !strings.Contains(body, `testorama_audit_actions_total{action="key.create"} 1`) {
		t.Errorf("audit counter sample line missing:\n%s", truncate(body, 400))
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
