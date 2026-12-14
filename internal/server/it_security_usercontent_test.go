// it_security_usercontent_test.go — the user-content domain battery
// (openspec add-security-gates task 8.14, web-hardening spec "User
// content on a separate site"): the signed-URL plane on a separate
// registrable domain, SECURITY-CRITICAL per the dispatch —
//
//   - DOMAIN-SCOPED: a token minted for the content domain never
//     authorizes the app domain (the app plane never consults sig/exp;
//     the MAC itself binds the configured host, so a mint from a
//     DIFFERENT configured domain fails verification here);
//   - UNGUESSABLE: HMAC-SHA256 over domain+method+path+expiry with a
//     server key derived from the deployment pepper;
//   - SHORT-LIVED: 5-minute TTL, expired refused;
//   - PATH-BOUND: a tampered path under a stolen signature is refused;
//   - NO API on the content host (a valid signature over an /api path
//     still 404s — the path-family allowlist runs before any
//     signature consideration);
//   - NO COOKIE AUTHORITY: a forged cookie authenticates nothing — the
//     signature is the only authorization on that host;
//   - DEFAULT OFF: no domain configured → every surface byte-for-byte
//     today's behavior (no redirects, no interception, byte-identical
//     CSPs).
//
// INTERNAL test package (like the sweep battery): the honest signer
// ucSig computes signatures through the plane's own signMAC — the
// refusals below are proven about exp/path/domain/method, never about
// key knowledge.
package server

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/web"
)

const (
	ucDomain  = "usercontent.example.test"
	ucDomain2 = "othercontent.example.org"
	ucPepper  = "usercontent-test-pepper"
	ucAdmin   = "tor_uc_admin_token_0123456789abcdef"
)

// ucServer is the internal-package boot (the sweepEnv shape, minus the
// route-table machinery): full production registration path, the
// server object kept for signMAC access.
type ucServer struct {
	ts     *httptest.Server
	srv    *Server
	dbh    *db.DB
	t      *testing.T
	client *http.Client // follows redirects (the seeding uploads)
	// nofollow returns the FIRST response — the redirect seam asserts
	// Location headers instead of dialing the (fake) content domain.
	nofollow *http.Client
}

// ucBoot boots a full server on a scratch sqlite+fs. cfgMutate sets
// the user-content knob (and auth mode when a test needs the app plane
// to demand real credentials).
func ucBoot(t *testing.T, cfgMutate func(*config.Config)) *ucServer {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := openEnvDB(t, ctx, filepath.Join(dir, "uc.db"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "uc.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		RateReadPerMin:     100000,
		RateIngestPerMin:   100000,
		Limits: config.Limits{
			MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10,
		},
	}
	if cfgMutate != nil {
		cfgMutate(cfg)
	}
	// These tests drive the app/content planes through NAMED hosts
	// (app.example.test / usercontent.example.test) — the mode-none
	// Host/Origin gate (fix-b4-musts B4-04) refuses every non-loopback
	// name unless the operator allowlists it, so the none-mode boots do
	// exactly that (the knob under test beside the gate).
	if cfg.AuthMode == "" || cfg.AuthMode == config.AuthNone {
		cfg.AuthAllowedHosts = append(cfg.AuthAllowedHosts,
			"app.example.test", "usercontent.example.test")
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true, DiskCapRatio: cfg.DiskCapRatio,
		Disk: ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := NewWithOptions(cfg, d, st, svc, nil, Options{IPRatePerMin: -1})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
		_ = d.Close()
	})
	nf := ts.Client()
	nf.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &ucServer{ts: ts, srv: srv, dbh: d, t: t, client: ts.Client(), nofollow: nf}
}

// ucSeed uploads the allure2 fixture plus one HTML, one SVG and one
// PNG attachment (all three serving classes) and returns the testRun
// id. POSTs through the real multipart batch path.
func ucSeed(t *testing.T, e *ucServer, project, ref string) string {
	t.Helper()
	files := ucFixture(t)
	page := []byte("<html><body><script>alert('uc')</script>page source</body></html>")
	vector := []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert('uc-svg')"><rect width="9" height="9"/></svg>`)
	files["uc-page-attachment.html"] = page
	files["uc-vector-attachment.svg"] = vector
	var res map[string]any
	if err := json.Unmarshal(files["00-login-passed-result.json"], &res); err != nil {
		t.Fatal(err)
	}
	res["attachments"] = append(res["attachments"].([]any),
		map[string]any{"name": "uc-page", "source": "uc-page-attachment.html", "type": "text/html"},
		map[string]any{"name": "uc-vector", "source": "uc-vector-attachment.svg", "type": "image/svg+xml"})
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	files["00-login-passed-result.json"] = raw

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fw, ferr := mw.CreateFormFile("file", n)
		if ferr != nil {
			t.Fatalf("form file: %v", ferr)
		}
		if _, werr := fw.Write(files[n]); werr != nil {
			t.Fatalf("write part: %v", werr)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		e.ts.URL+"/api/v1/projects/"+project+"/uploads", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Testrun-Ref", ref)
	if tok := e.srv.cfg.AdminToken; tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	rawBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("seed upload = %d: %s", resp.StatusCode, rawBody)
	}
	var out struct {
		TestRunID string `json:"testrunId"`
	}
	if err := json.Unmarshal(rawBody, &out); err != nil || out.TestRunID == "" {
		t.Fatalf("no testRun id in %s", rawBody)
	}
	return out.TestRunID
}

// ucFixture loads the committed allure2 directory (executor.json out —
// the embedFixture shape).
func ucFixture(t *testing.T) map[string][]byte {
	t.Helper()
	dir := filepath.Join("..", "ingest", "testdata", "allure2")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read allure2 fixture: %v", err)
	}
	files := map[string][]byte{}
	for _, en := range entries {
		if en.IsDir() || en.Name() == "executor.json" {
			continue
		}
		data, rerr := os.ReadFile(filepath.Join(dir, en.Name())) //nolint:gosec // G304: the test's own committed allure2 fixture directory, a child name from ReadDir (fix-lint-gosec, R-LG-4)
		if rerr != nil {
			t.Fatalf("read %s: %v", en.Name(), rerr)
		}
		files[en.Name()] = data
	}
	return files
}

// ucHash looks one attachment's content hash up (the viewer URL id).
func ucHash(t *testing.T, e *ucServer, testRun, name string) string {
	t.Helper()
	var hash string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT hash FROM attachments WHERE testrun_id = ? AND name = ?`, testRun, name).Scan(&hash); err != nil {
		t.Fatalf("attachment %s: %v", name, err)
	}
	return hash
}

// ucRef looks one attachment's storage ref up (the /files id).
func ucRef(t *testing.T, e *ucServer, testRun, name string) string {
	t.Helper()
	var ref string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT ref FROM attachments WHERE testrun_id = ? AND name = ?`, testRun, name).Scan(&ref); err != nil {
		t.Fatalf("attachment ref %s: %v", name, err)
	}
	return ref
}

// ucGet fires a GET at the test server with the request HOST overridden
// (the content host is a vhost of the same process) and optional extra
// headers. Returns status, headers, body.
func ucGet(t *testing.T, e *ucServer, host, path string, hdr map[string]string) (int, http.Header, []byte) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, e.ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = host
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return ucDo(t, e, req)
}

func ucDo(t *testing.T, e *ucServer, req *http.Request) (int, http.Header, []byte) {
	t.Helper()
	resp, err := e.nofollow.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, body
}

// ucFollowRedirect extracts the Location and fetches it against the
// same process with the content Host set (what a browser/curl -L does).
func ucFollowRedirect(t *testing.T, e *ucServer, loc string, hdr map[string]string) (int, http.Header, []byte) {
	t.Helper()
	u, err := url.Parse(loc)
	if err != nil {
		t.Fatalf("redirect location %q: %v", loc, err)
	}
	return ucGet(t, e, u.Host, u.RequestURI(), hdr)
}

// ucSig computes a signature the way the plane does (through its own
// signMAC — the honest signer: the refusal proofs below are about
// exp/path/domain, not key knowledge).
func ucSig(e *ucServer, path, exp string) string {
	return hex.EncodeToString(e.srv.content.signMAC(http.MethodGet, path, exp))
}

// ucMintExp is a not-expired exp for the tests.
func ucMintExp() string { return strconv.FormatInt(time.Now().Add(contentSignTTL).Unix(), 10) }

// --- default OFF ---------------------------------------------------------------

// TestSecurityUserContentDefaultOff pins the contract's default: with
// the knob unset there are NO redirects, NO host interception and
// byte-identical CSPs — today's behavior, unchanged.
func TestSecurityUserContentDefaultOff(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, nil)
	id := ucSeed(t, e, "ucoff", "off-run")

	// HTML attachment: inert text/plain served same-origin (8.5 law).
	path := "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page")
	status, hdr, body := ucGet(t, e, "app.example.test", path, nil)
	if status != 200 || hdr.Get("Location") != "" {
		t.Fatalf("html attachment with domain OFF = %d, location %q, body %s — must serve same-origin with no redirect", status, hdr.Get("Location"), body)
	}
	if ct := hdr.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("html attachment stays inert text/plain, got %q", ct)
	}
	if !strings.Contains(string(body), "page source") {
		t.Error("bytes must stream")
	}

	// /files with an html hint: same-origin download, no redirect.
	ref := ucRef(t, e, id, "uc-page")
	status, hdr, _ = ucGet(t, e, "app.example.test", "/files/"+ref+"?type=text/html", nil)
	if status != 200 || hdr.Get("Location") != "" {
		t.Fatalf("/files html with domain OFF = %d, location %q — must serve same-origin", status, hdr.Get("Location"))
	}
	if cd := hdr.Get("Content-Disposition"); cd != "attachment" {
		t.Errorf("/files html disposition = %q, want attachment", cd)
	}

	// An unknown host (a misrouted vhost) falls through to the app tree.
	status, _, _ = ucGet(t, e, ucDomain, path, nil)
	if status != 200 {
		t.Errorf("unknown host must fall through to the app plane, got %d", status)
	}

	// CSPs carry no content origin.
	_, hdr, _ = ucGet(t, e, "app.example.test", "/", nil)
	if csp := hdr.Get("Content-Security-Policy"); strings.Contains(csp, ucDomain) {
		t.Errorf("shell CSP with domain OFF must not mention the content domain: %q", csp)
	}
	if (&Server{}).uiCSP("'self'", "'self'") != uiBaseCSP {
		t.Error("uiCSP with no content domain must be byte-identical to uiBaseCSP")
	}
}

// --- the redirect seam ---------------------------------------------------------

// TestSecurityUserContentRedirectsSeam: with the domain ON, the
// document-capable classes (HTML/SVG) redirect to signed content URLs
// — the /files tree and BOTH viewer attachment styles — while the PNG
// class keeps serving same-origin (the scope law: only document bytes
// move).
func TestSecurityUserContentRedirectsSeam(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
	})
	id := ucSeed(t, e, "ucon", "on-run")
	// A p-tree object with a document EXTENSION (the raw-report shape —
	// uploaded pre-generated report files live under p/…, not blobKey).
	if _, err := e.srv.store.Put(context.Background(), "p/ucon/l/on-run/raw-report.html",
		strings.NewReader("<html><body>raw report</body></html>")); err != nil {
		t.Fatalf("seed p-tree html: %v", err)
	}
	content := "https://" + ucDomain

	for _, tc := range []struct {
		name, path string
		redirect   bool
	}{
		{"viewer html attachment", "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page"), true},
		{"viewer html awesome style", "/testruns/" + id + "/report/awesome/data/attachments/" + ucHash(t, e, id, "uc-page"), true},
		{"viewer svg attachment", "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-vector"), true},
		{"viewer html with vendored ext", "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page") + ".html?attachment", true},
		{"viewer png attachment", "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "screenshot"), false},
		{"/files html by mime hint", "/files/" + ucRef(t, e, id, "uc-page") + "?type=text/html", true},
		{"/files svg by mime hint", "/files/" + ucRef(t, e, id, "uc-vector") + "?type=image/svg%2Bxml", true},
		{"/files p-tree html by extension", "/files/p/ucon/l/on-run/raw-report.html", true},
		{"/files png", "/files/" + ucRef(t, e, id, "screenshot"), false},
	} {
		status, hdr, _ := ucGet(t, e, "app.example.test", tc.path, nil)
		loc := hdr.Get("Location")
		if tc.redirect {
			if status != http.StatusFound || !strings.HasPrefix(loc, content+"/") {
				t.Errorf("%s: want 302 to %s…, got %d %q", tc.name, content, status, loc)
				continue
			}
			if u, err := url.Parse(loc); err != nil || u.RawQuery == "" {
				t.Errorf("%s: location %q carries no query", tc.name, loc)
			}
			if cc := hdr.Get("Cache-Control"); cc != "private, no-store" {
				t.Errorf("%s: redirect Cache-Control = %q, want private, no-store (a cached 302 would serve an expired sig)", tc.name, cc)
			}
		} else if status != 200 || loc != "" {
			t.Errorf("%s: non-document bytes must serve same-origin, got %d %q", tc.name, status, loc)
		}
	}
}

// TestSecurityUserContentRedirectFollows: the minted URL actually
// serves the bytes on the content host — with NO Authorization, NO
// cookie, only exp+sig — under the SAME disposition/CSP laws.
func TestSecurityUserContentRedirectFollows(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
	})
	id := ucSeed(t, e, "ucfollow", "follow-run")

	appPath := "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page")
	status, hdr, _ := ucGet(t, e, "app.example.test", appPath, nil)
	if status != http.StatusFound {
		t.Fatalf("html attachment must redirect, got %d", status)
	}
	status, hdr, body := ucFollowRedirect(t, e, hdr.Get("Location"), nil)
	if status != 200 {
		t.Fatalf("content host serve = %d: %s", status, body)
	}
	if !strings.Contains(string(body), "page source") {
		t.Error("bytes must stream from the content host")
	}
	if ct := hdr.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("content host html content-type = %q, want the same inert text/plain law", ct)
	}
	if cd := hdr.Get("Content-Disposition"); cd != "attachment" {
		t.Errorf("content host html disposition = %q, want attachment", cd)
	}
	if csp := hdr.Get("Content-Security-Policy"); csp != "default-src 'none'" {
		t.Errorf("content host download-path CSP = %q, want default-src 'none'", csp)
	}
	if ns := hdr.Get("X-Content-Type-Options"); ns != "nosniff" {
		t.Errorf("content host response must keep the nosniff baseline, got %q", ns)
	}

	// The SVG inline class keeps its inline CSP pin on the content host.
	appPath = "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-vector")
	_, hdr, _ = ucGet(t, e, "app.example.test", appPath, nil)
	status, hdr, _ = ucFollowRedirect(t, e, hdr.Get("Location"), nil)
	if status != 200 {
		t.Fatalf("svg content serve = %d", status)
	}
	if csp := hdr.Get("Content-Security-Policy"); csp != "default-src 'none'; style-src 'unsafe-inline'" {
		t.Errorf("svg inline CSP on content host = %q, want the script-blocking pin", csp)
	}

	// The .ext + ?attachment vendored variant mints and serves too.
	appPath = "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page") + ".html?attachment"
	_, hdr, _ = ucGet(t, e, "app.example.test", appPath, nil)
	if status, _, _ := ucFollowRedirect(t, e, hdr.Get("Location"), nil); status != 200 {
		t.Errorf("vendored .ext variant must serve through the content plane, got %d", status)
	}
}

// --- the adversarial signature battery (SECURITY-CRITICAL) ---------------------

// TestSecurityUserContentExpiredRefused: an expired exp is refused even
// with a perfectly computed signature.
func TestSecurityUserContentExpiredRefused(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
	})
	id := ucSeed(t, e, "ucexp", "exp-run")
	path := "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page")
	exp := strconv.FormatInt(time.Now().Add(-time.Minute).Unix(), 10)
	status, _, body := ucGet(t, e, ucDomain, path+"?exp="+exp+"&sig="+ucSig(e, path, exp), nil)
	if status != http.StatusForbidden {
		t.Fatalf("expired signed URL = %d (%s), want 403", status, body)
	}
}

// TestSecurityUserContentTamperedPathRefused: a valid signature over
// path A never serves path B (the MAC is path-bound) — nor a different
// attachment, nor an extension-traversal alias.
func TestSecurityUserContentTamperedPathRefused(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
	})
	id := ucSeed(t, e, "uctamper", "tamper-run")
	good := "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page")
	exp := ucMintExp()
	sig := ucSig(e, good, exp)

	for _, probe := range []struct {
		name, path string
		want       int
	}{
		{"same path (control — must serve)", good, 200},
		{"swapped attachment hash", "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-vector"), 403},
		{"extension traversal alias", good + "/../" + ucHash(t, e, id, "uc-vector"), 404},
		{"different testRun", "/testruns/" + id + "x/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page"), 403},
	} {
		status, _, _ := ucGet(t, e, ucDomain, probe.path+"?exp="+exp+"&sig="+sig, nil)
		if status != probe.want {
			t.Errorf("%s = %d, want %d", probe.name, status, probe.want)
		}
	}
}

// TestSecurityUserContentCrossDomainReplayRefused — the dispatch's
// cross-domain law, both halves:
//
//  1. A content-domain token presented to the APP domain authorizes
//     nothing: the app plane never consults sig/exp (keys mode — no
//     credentials is a plain 401; with an admin token it is the
//     redirect — session authority, never the replayed token).
//  2. A token minted by a DIFFERENT configured content domain (same
//     pepper, same path, same exp) fails THIS domain's verification:
//     the configured host is inside the MAC.
//
// TestSecurityUserContentEscapedPathNames: refs containing URL-significant
// characters (?, #, %, spaces, non-ASCII) mint WORKING signed URLs - the
// URL carries the escaped path while the MAC stays over the decoded one
// (the review must: 'report #2.html' used to mint a path ending at
// 'report' with the sig lost in the fragment - fails closed, but real
// files broke).
func TestSecurityUserContentEscapedPathNames(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
	})
	id := ucSeed(t, e, "ucesc", "esc-run")

	for _, name := range []string{
		"report #2.html",        // the fragment character
		"query?mark.html",       // the query separator
		"pct%41enc.html",        // a percent escape (decodes to pctAenc)
		"space name.html",       // a literal space
		"r\u00e9sum\u00e9.html", // non-ASCII
	} {
		path := "/testruns/" + id + "/report/testorama/data/attachments/" + name
		loc := e.srv.contentURL(path)
		u, err := url.Parse(loc)
		if err != nil {
			t.Fatalf("%s: minted URL unparseable: %v", name, err)
		}
		if u.Fragment != "" || u.RawQuery == "" {
			t.Fatalf("%s: name leaked into fragment or lost the query: %s", name, loc)
		}
		// the verifier sees the DECODED path; the MAC covered exactly that
		if u.Path != path {
			t.Fatalf("%s: minted path %q != the ref %q (decode round-trip broken)", name, u.Path, path)
		}
		// the verify: request the minted URL on the content host - the
		// name may not exist as an attachment (404 is honest) but NEVER
		// a 403 signature failure
		full := u.EscapedPath() + "?" + u.RawQuery
		status, _, body := ucGet(t, e, ucDomain, full, nil)
		if status == http.StatusForbidden {
			t.Errorf("%s: content host = 403 (%s) - the signature broke on the escaped name", name, body)
		}
	}
}

func TestSecurityUserContentCrossDomainReplayRefused(t *testing.T) {
	t.Parallel()
	// Half 1: the app plane is signature-blind.
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
		cfg.AuthMode, cfg.AdminToken = config.AuthKeys, ucAdmin
	})
	id := ucSeed(t, e, "ucx1", "x1-run")
	path := "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page")
	exp, sig := ucMintExp(), ""
	sig = ucSig(e, path, exp)
	signed := path + "?exp=" + exp + "&sig=" + sig

	if status, hdr, _ := ucGet(t, e, "app.example.test", signed, nil); status != http.StatusUnauthorized {
		t.Errorf("content token on the app host (no credentials) = %d %q, want 401 — the app plane never consults sig",
			status, hdr.Get("Location"))
	}
	// With app-plane credentials the same path MINTS (session authority —
	// the location is this server's own mint for the reader; two mints
	// inside one second are identical by design, so the mint is compared
	// structurally, not by inequality).
	status, hdr, _ := ucGet(t, e, "app.example.test", path, map[string]string{"Authorization": "Bearer " + ucAdmin})
	if status != http.StatusFound {
		t.Fatalf("app-plane credentialed html attachment = %d, want 302", status)
	}
	if loc := hdr.Get("Location"); !strings.HasPrefix(loc, "https://"+ucDomain+"/testruns/") {
		t.Errorf("credentialed redirect must be a content-domain mint: %q", loc)
	}

	// Half 2: the MAC binds the configured domain.
	e2 := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain2, ucPepper
	})
	ucSeed(t, e2, "ucx2", "x2-run")
	foreign := ucSig(e2, path, exp) // minted under ucDomain2's MAC input
	if status, _, _ := ucGet(t, e, ucDomain, path+"?exp="+exp+"&sig="+foreign, nil); status != http.StatusForbidden {
		t.Errorf("token minted for %s presented under %s = %d, want 403 — the signature is domain-bound",
			ucDomain2, ucDomain, status)
	}
	own := ucSig(e, path, exp)
	if status, _, _ := ucGet(t, e2, ucDomain2, path+"?exp="+exp+"&sig="+own, nil); status != http.StatusForbidden {
		t.Errorf("token minted for %s presented under %s = %d, want 403", ucDomain, ucDomain2, status)
	}
}

// TestSecurityUserContentSignatureGrammar — the malformed-shape
// refusals (all 403, never 500, never bytes).
func TestSecurityUserContentSignatureGrammar(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
	})
	id := ucSeed(t, e, "ucgram", "gram-run")
	path := "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page")
	exp := ucMintExp()
	sig := ucSig(e, path, exp)

	for _, probe := range []struct {
		name, query string
	}{
		{"no query", ""},
		{"exp only", "exp=" + exp},
		{"sig only", "sig=" + sig},
		{"non-numeric exp", "exp=soon&sig=" + sig},
		{"empty exp", "exp=&sig=" + sig},
		{"garbage sig", "exp=" + exp + "&sig=" + strings.Repeat("z", 64)},
		{"short sig", "exp=" + exp + "&sig=abcd"},
		{"wrong sig same length", "exp=" + exp + "&sig=" + strings.Repeat("0", 64)},
		{"far-future exp with stale sig", "exp=999999999999&sig=" + sig},
	} {
		q := probe.query
		if q != "" {
			q = "?" + q
		}
		if status, _, _ := ucGet(t, e, ucDomain, path+q, nil); status != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", probe.name, status)
		}
	}
}

// TestSecurityUserContentNoAPI: the content host serves NO API — an
// /api path 404s EVEN WITH a perfectly valid signature for it (the
// family allowlist runs before verification), and write methods 405.
func TestSecurityUserContentNoAPI(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
	})
	apiPath := "/api/v1/projects"
	exp := ucMintExp()
	sig := ucSig(e, apiPath, exp) // an HONEST signature over an API path

	if status, _, _ := ucGet(t, e, ucDomain, apiPath+"?exp="+exp+"&sig="+sig, nil); status != http.StatusNotFound {
		t.Errorf("signed /api path on the content host = %d, want 404 — no API on this host", status)
	}
	// Same answer unsigned and for the login route: no route oracle.
	if status, _, _ := ucGet(t, e, ucDomain, apiPath, nil); status != http.StatusNotFound {
		t.Errorf("unsigned /api path = %d, want the same 404", status)
	}
	if status, _, _ := ucGet(t, e, ucDomain, "/api/v1/auth/login", nil); status != http.StatusNotFound {
		t.Errorf("/api/v1/auth/login on content host = %d, want 404", status)
	}

	// Write methods are refused before any signature consideration.
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		e.ts.URL+apiPath+"?exp="+exp+"&sig="+sig, strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = ucDomain
	status, hdr, _ := ucDo(t, e, req)
	if status != http.StatusMethodNotAllowed {
		t.Errorf("POST on content host = %d, want 405", status)
	}
	if allow := hdr.Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow = %q, want GET, HEAD", allow)
	}
}

// TestSecurityUserContentCookieIsNotAuth: the content host has no
// cookie authority — a session-looking cookie neither authenticates a
// signature-less request nor interferes with a signed one (the
// signature is the only authorization; the __Host- cookie is host-only
// on the application host and never reaches this vhost in a browser).
func TestSecurityUserContentCookieIsNotAuth(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
	})
	id := ucSeed(t, e, "uccookie", "cookie-run")
	path := "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page")
	cookie := map[string]string{"Cookie": "__Host-session=tor_stolen_session_token; tor_session=legacy"}

	if status, _, _ := ucGet(t, e, ucDomain, path, cookie); status != http.StatusForbidden {
		t.Errorf("cookie without signature = %d, want 403 — cookies are not authority on the content host", status)
	}

	exp := ucMintExp()
	status, _, _ := ucGet(t, e, ucDomain, path+"?exp="+exp+"&sig="+ucSig(e, path, exp), cookie)
	if status != 200 {
		t.Errorf("signed request with a forged cookie = %d, want 200 — the cookie neither helps nor breaks the signature", status)
	}
}

// TestSecurityUserContentHEADAndListing: HEAD rides the GET mint, and
// the API listing (handleResultAttachments) hands out SIGNED content
// URLs that actually serve.
func TestSecurityUserContentHEADAndListing(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
		cfg.AuthMode, cfg.AdminToken = config.AuthKeys, ucAdmin
	})
	id := ucSeed(t, e, "uchead", "head-run")

	// The result id: the fixture's first result (uuid-named) — resolve
	// through the listing route's own 404-free spelling: query the DB.
	var resultID string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? ORDER BY seq LIMIT 1`, id).Scan(&resultID); err != nil {
		t.Fatalf("result id lookup: %v", err)
	}

	status, _, body := ucGet(t, e, "app.example.test",
		"/api/v1/projects/uchead/testruns/"+id+"/results/"+resultID+"/attachments",
		map[string]string{"Authorization": "Bearer " + ucAdmin})
	if status != 200 {
		t.Fatalf("attachments listing = %d: %s", status, body)
	}
	var listing struct {
		Data []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &listing); err != nil {
		t.Fatal(err)
	}
	var minted string
	for _, it := range listing.Data {
		if it.Name == "uc-page" {
			minted = it.URL
		}
	}
	if minted == "" {
		t.Fatalf("no uc-page URL in listing: %s", body)
	}
	if !strings.HasPrefix(minted, "https://"+ucDomain+"/testruns/") || !strings.Contains(minted, "sig=") {
		t.Errorf("listing URL must be a signed content-domain URL, got %q", minted)
	}

	// It serves on the content host, and HEAD answers bodyless.
	u, err := url.Parse(minted)
	if err != nil {
		t.Fatal(err)
	}
	if status, _, _ := ucGet(t, e, u.Host, u.RequestURI(), nil); status != 200 {
		t.Errorf("minted listing URL = %d, want 200", status)
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodHead, e.ts.URL+u.RequestURI(), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = u.Host
	if status, _, _ := ucDo(t, e, req); status != 200 {
		t.Errorf("HEAD on content host = %d, want 200 (the GET mint's bodyless twin)", status)
	}
}

// --- the built product's gate (openspec fix-server-red-set-2, R2) ------------------

// THE LAW: a test that reads the BUILT product — the served bytes of the
// SPA or the viewer shell — SHALL skip, by a named reason, when its
// binary was compiled WITHOUT it, and SHALL never skip when its binary
// was compiled WITH it. The bundle is embedded at COMPILE time through
// the bridge file `just web build` generates (web/distembed_gen.go;
// web.Built() is false without it): a `git archive` extract — the
// committed-tree battery's copy — carries none, and every shell path
// answers the not-built notice, whose CSP is the baseline WITHOUT the
// extras (uiBaseCSP; only the built bundle's path adds them, uiCSPWith).
// The T1 read exactly that as five red CSP lines.
//
// The skip is COUNTED, by test (the env-boot counters' road, through
// export_test.go): TestMain FAILS a binary in which the bundle IS
// embedded and a shell-reading test skipped — a skip may stand only
// where there is nothing to read — and, the bundle absent, the counts'
// line carries the count. One gate for every shell-reading test:
// TestSecurityUserContentCSPExtras below rides it, and — openspec
// fix-micro-2026-12-06, items 2 and 3 — so do TestUIShell (after its four
// not-built notice asserts) and TestUIStorageDeepLink (it_ui_test.go) and
// TestReportStyleTestoramaRootIsTheSPADocument (it_report_styles_test.go),
// through SkipWithoutBundle (export_test.go). Outside it, the ledger's:
// requireWebBundle (it_analytics_test.go) keeps its own gate — a fatal
// under CI, where the bundle is required; its local skip is its own,
// uncounted — and TestWireCompressionStaticAsset (it_compression_test.go)
// skips on its discovery of no hashed asset in the shell.
var (
	shellSkipMu sync.Mutex
	shellSkips  = map[string]int{} // test name -> skips for want of the bundle
)

// skipWithoutBundle is the one road for a test that reads the built
// shells: a no-op in a binary that carries the bundle; else one counted
// skip, by the named reason, naming the remedy.
func skipWithoutBundle(t *testing.T) {
	t.Helper()
	if web.Built() {
		return
	}
	shellSkipMu.Lock()
	shellSkips[t.Name()]++
	shellSkipMu.Unlock()
	t.Skip("web-dist-not-embedded: this test reads the built SPA/viewer shell and the binary was compiled without it (no web/distembed_gen.go); run `just web build` before the battery to pin the committed product")
}

// shellSkipCheck is TestMain's post-run check (the env-boot check's
// twin): the bundle embedded and a shell-reading test skipped is a
// regression the skip hid, and the binary fails on one, naming the tests.
func shellSkipCheck() error {
	if !web.Built() {
		return nil
	}
	shellSkipMu.Lock()
	defer shellSkipMu.Unlock()
	if len(shellSkips) == 0 {
		return nil
	}
	names := make([]string, 0, len(shellSkips))
	for name, n := range shellSkips {
		names = append(names, fmt.Sprintf("%s x%d", name, n))
	}
	sort.Strings(names)
	return fmt.Errorf("shell-reading test skipped with the bundle embedded (%s): the bundle this binary carries went unread — a skip may stand only where there is none; check the test's gate", strings.Join(names, ", "))
}

// shellSkipReport is the clause TestMain appends to the counts' line:
// the skip count when the bundle is absent (the absence is then visible
// wherever the line is), nothing when it is embedded.
func shellSkipReport() string {
	if web.Built() {
		return ""
	}
	shellSkipMu.Lock()
	n := 0
	for _, c := range shellSkips {
		n += c
	}
	shellSkipMu.Unlock()
	return fmt.Sprintf("; shell-reading skips %d — web bundle ABSENT (web-dist-not-embedded)", n)
}

// TestSecurityUserContentCSPExtras: with the domain ON the shell CSPs
// admit the content origin (img-src, connect-src, frame-src on the SPA
// shell; img-src, connect-src on the viewer shell) so the redirect seam
// stays usable; every extra is the EXACT origin, never a wildcard. The
// test reads the BUILT shells (R2): in a binary compiled without the
// bundle it skips by the named reason instead of reading the not-built
// notice's baseline CSP.
func TestSecurityUserContentCSPExtras(t *testing.T) {
	t.Parallel()
	skipWithoutBundle(t)
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
	})
	id := ucSeed(t, e, "uccsp", "csp-run")
	extra := "https://" + ucDomain

	_, hdr, _ := ucGet(t, e, "app.example.test", "/", nil)
	csp := hdr.Get("Content-Security-Policy")
	for _, directive := range []string{"img-src", "connect-src", "frame-src"} {
		seg := cspDirective(t, csp, directive)
		if !strings.Contains(" "+seg+" ", " "+extra+" ") {
			t.Errorf("SPA shell %s must admit %s: %q", directive, extra, csp)
		}
	}

	_, hdr, _ = ucGet(t, e, "app.example.test", "/testruns/"+id+"/report/", nil)
	csp = hdr.Get("Content-Security-Policy")
	for _, directive := range []string{"img-src", "connect-src"} {
		seg := cspDirective(t, csp, directive)
		if !strings.Contains(" "+seg+" ", " "+extra+" ") {
			t.Errorf("viewer shell %s must admit %s: %q", directive, extra, csp)
		}
	}
}

func cspDirective(t *testing.T, csp, directive string) string {
	t.Helper()
	for _, part := range strings.Split(csp, ";") {
		fields := strings.Fields(part)
		if len(fields) > 0 && fields[0] == directive {
			return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), directive))
		}
	}
	t.Fatalf("CSP carries no %s directive: %q", directive, csp)
	return ""
}

// TestSecurityUserContentCORSHandshake: the content host answers the
// CORS handshake ONLY for the deployment's own origins (base_url /
// UI-origin allowlist) — exact echo, credentials allowed (the SPA's
// fetch runs credentials:'include'), never a wildcard, nothing for
// strangers.
func TestSecurityUserContentCORSHandshake(t *testing.T) {
	t.Parallel()
	e := ucBoot(t, func(cfg *config.Config) {
		cfg.UserContentDomain, cfg.KeyPepper = ucDomain, ucPepper
		cfg.BaseURL = "https://app.example.test"
	})
	id := ucSeed(t, e, "uccors", "cors-run")
	path := "/testruns/" + id + "/report/testorama/data/attachments/" + ucHash(t, e, id, "uc-page")
	exp := ucMintExp()
	signed := path + "?exp=" + exp + "&sig=" + ucSig(e, path, exp)

	// The app's own origin: exact echo + credentials.
	status, hdr, _ := ucGet(t, e, ucDomain, signed, map[string]string{"Origin": "https://app.example.test"})
	if status != 200 {
		t.Fatalf("signed content GET = %d", status)
	}
	if ao := hdr.Get("Access-Control-Allow-Origin"); ao != "https://app.example.test" {
		t.Errorf("ACAO = %q, want the exact app origin", ao)
	}
	if ac := hdr.Get("Access-Control-Allow-Credentials"); ac != "true" {
		t.Errorf("ACAC = %q, want true (the fetch follows the redirect with credentials mode include)", ac)
	}

	// A stranger origin: no CORS emission at all (fail-closed).
	_, hdr, _ = ucGet(t, e, ucDomain, signed, map[string]string{"Origin": "https://evil.example.net"})
	if ao := hdr.Get("Access-Control-Allow-Origin"); ao != "" {
		t.Errorf("stranger origin got ACAO %q — the content plane answers only the app's own origins", ao)
	}

	// Preflight from the app's own origin: 204, GET/HEAD only.
	req, err := http.NewRequestWithContext(context.Background(), http.MethodOptions, e.ts.URL+signed, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = ucDomain
	req.Header.Set("Origin", "https://app.example.test")
	req.Header.Set("Access-Control-Request-Method", "GET")
	status, hdr, _ = ucDo(t, e, req)
	if status != http.StatusNoContent {
		t.Errorf("preflight = %d, want 204", status)
	}
	if m := hdr.Get("Access-Control-Allow-Methods"); m != "GET, HEAD" {
		t.Errorf("preflight methods = %q, want GET, HEAD", m)
	}
}

// --- unit battery ---------------------------------------------------------------

// TestParseContentPath exercises the family allowlist table: both
// viewer styles, the per-result scope, the vendored .ext variant, and
// the refusals (API paths, nested hashes, missing pieces).
func TestParseContentPath(t *testing.T) {
	t.Parallel()
	run, hash := "run"+strings.Repeat("a", 26), strings.Repeat("ab", 32)
	for _, tc := range []struct {
		path      string
		fam       contentPathFamily
		run, hash string
	}{
		{"/files/p/x/l/y/f.html", contentFiles, "", ""},
		{"/files/blobs/" + hash, contentFiles, "", ""},
		{"/testruns/" + run + "/report/testorama/data/attachments/" + hash, contentAttachment, run, hash},
		{"/testruns/" + run + "/report/awesome/data/attachments/" + hash, contentAttachment, run, hash},
		{"/testruns/" + run + "/report/testorama/data/attachments/" + hash + ".png", contentAttachment, run, hash},
		{"/testruns/" + run + "/results/res1/report/testorama/data/attachments/" + hash, contentAttachment, run, hash},
		{"/testruns/" + run + "/results/res1/report/awesome/data/attachments/" + hash, contentAttachment, run, hash},
	} {
		fam, _, gotRun, gotHash, ok := parseContentPath(tc.path)
		if !ok || fam != tc.fam || gotRun != tc.run || gotHash != tc.hash {
			t.Errorf("parseContentPath(%q) = %d %q %q %v, want %d %q %q", tc.path, fam, gotRun, gotHash, ok, tc.fam, tc.run, tc.hash)
		}
	}
	for _, bad := range []string{
		"/", "/api/v1/projects", "/api/v1/projects/x/y",
		"/files", "/files/", // bare /files with no ref: no bytes to serve
		"/testruns/", "/testruns/" + run, "/testruns/" + run + "/report/",
		"/testruns/" + run + "/report/testorama/data/attachments/",
		"/testruns/" + run + "/report/testorama/data/attachments/a/b",
		"/testruns/" + run + "/results/report/testorama/data/attachments/" + hash, // empty result id
		"/testruns/" + run + "/results/res1/data/attachments/" + hash,             // missing report/
		"/other/" + hash,
	} {
		if _, _, _, _, ok := parseContentPath(bad); ok {
			t.Errorf("parseContentPath(%q) accepted a non-family path", bad)
		}
	}
}

// TestDocumentCapable pins the scope-law classes: exactly the
// markup/script-capable kinds move; images, video, archives, logs do not.
func TestDocumentCapable(t *testing.T) {
	t.Parallel()
	for _, yes := range []struct{ name, mime string }{
		{"report.html", ""}, {"page.htm", ""}, {"doc.xhtml", ""}, {"vector.svg", ""},
		{"mislabeled.bin", "text/html"}, {"mislabeled2", "application/xhtml+xml"}, {"mislabeled3", "IMAGE/SVG+XML"},
	} {
		if !documentCapableAttachment(yes.name, yes.mime) || !documentCapableFile(yes.name, yes.mime) {
			t.Errorf("(%q, %q) must be document-capable", yes.name, yes.mime)
		}
	}
	for _, no := range []struct{ name, mime string }{
		{"screenshot.png", "image/png"}, {"clip.mp4", "video/mp4"}, {"bundle.zip", "application/zip"},
		{"log.txt", "text/plain"}, {"trace.xml", "application/xml"}, {"", ""},
	} {
		if documentCapableAttachment(no.name, no.mime) || documentCapableFile(no.name, no.mime) {
			t.Errorf("(%q, %q) must NOT be document-capable — only document bytes move", no.name, no.mime)
		}
	}
}
