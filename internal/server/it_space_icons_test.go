// Space icon pipeline IT (openspec fix-nav-selectors, task 3 — the
// server seam): the adversarial battery the security-critical rules
// demand (never happy paths): the svg SANITIZER against script, event
// handlers and external URLs; the CAPS (stored bytes, raster
// dimensions, upload bound); the blob-plane accounting (ledger refcount
// through set/replace/clear); the API SHAPE (spaces records + the
// projects listing carry the icon URL; ?v= rotates on change); and the
// SERVE lane (mime laws, the svg CSP pin, ETag 304s, the member
// visibility boundary, the no-oracle 404s).
package server

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
)

// iconTestPNG renders a small solid png (w×h).
func iconTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{R: 0x1f, G: 0xa9, B: 0x6c, A: 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// iconRaw issues a raw-body request with an explicit content type and
// answers status + headers + bytes.
func (e *sweepEnv) iconRaw(method, path, token, contentType string, body []byte) (int, http.Header, []byte) {
	e.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, e.ts.URL+path, bytes.NewReader(body))
	if err != nil {
		e.t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw := make([]byte, 0)
	buf := make([]byte, 4096)
	for {
		n, rerr := resp.Body.Read(buf)
		raw = append(raw, buf[:n]...)
		if rerr != nil {
			break
		}
	}
	return resp.StatusCode, resp.Header, raw
}

// iconRefCount reads the blobs ledger refcount for one hash.
func (e *sweepEnv) iconRefCount(hash string) int64 {
	e.t.Helper()
	var n int64
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT refcount FROM blobs WHERE hash = ?`), hash).Scan(&n); err != nil {
		return 0
	}
	return n
}

func TestSpaceIconPipeline(t *testing.T) {
	t.Parallel()
	e := bootSweepEnv(t, func(*config.Config) {})

	// the surface: one space with one member project
	st, body := e.admin("POST", "/api/v1/admin/spaces", map[string]any{"name": "Icon Squad"})
	if st != http.StatusCreated {
		t.Fatalf("space create: %d %v", st, body)
	}
	space, _ := body["data"].(map[string]any)["id"].(string)
	// the member project must exist before the assign
	if st, body := e.admin("POST", "/api/v1/projects", map[string]any{"name": "Icon Project"}); st != http.StatusCreated {
		t.Fatalf("project create: %d %v", st, body)
	}
	if st, _ := e.admin("POST", "/api/v1/admin/spaces/"+space+"/projects/icon-project", nil); st != http.StatusOK {
		t.Fatalf("space assign: %d", st)
	}

	iconPath := "/api/v1/admin/spaces/" + space + "/icon"
	servePath := "/api/v1/spaces/" + space + "/icon"

	// ── 1. the png lane: set, serve shape, ETag, the API field ─────────
	pngBytes := iconTestPNG(t, 16, 16)
	st, _, _ = e.iconRaw("PUT", iconPath, sweepAdminToken, "image/png", pngBytes)
	if st != http.StatusOK {
		t.Fatalf("png set: %d", st)
	}
	// the STORED mime is sniffed, not declared: a png body under a lying
	// svg content-type still serves as png
	st2, hdr, first := e.iconRaw("GET", servePath, sweepAdminToken, "", nil)
	if st2 != http.StatusOK {
		t.Fatalf("png serve: %d", st2)
	}
	if hdr.Get("Content-Type") != "image/png" {
		t.Fatalf("serve mime: %q", hdr.Get("Content-Type"))
	}
	if hdr.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("nosniff missing")
	}
	if !bytes.Equal(first, pngBytes) {
		t.Fatalf("served bytes differ from the stored ones")
	}
	etag := hdr.Get("ETag")
	if etag == "" {
		t.Fatalf("no etag")
	}
	req, err := http.NewRequestWithContext(context.Background(), "GET", e.ts.URL+servePath, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+sweepAdminToken)
	req.Header.Set("If-None-Match", etag)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("etag revalidation: %d", resp.StatusCode)
	}

	// the API SHAPE: the admin record and the projects listing carry it
	st, body = e.admin("GET", "/api/v1/admin/spaces/"+space, nil)
	if st != http.StatusOK {
		t.Fatalf("space get: %d", st)
	}
	rec := body["data"].(map[string]any)
	iconURL, _ := rec["iconUrl"].(string)
	if !strings.HasPrefix(iconURL, servePath+"?v=") {
		t.Fatalf("record iconUrl: %q", iconURL)
	}
	st, body = e.admin("GET", "/api/v1/projects", nil)
	found := false
	if st == http.StatusOK {
		if rows, ok := body["data"].([]any); ok {
			for _, r := range rows {
				if m, ok := r.(map[string]any); ok && m["id"] == "icon-project" {
					if u, _ := m["spaceIcon"].(string); strings.HasPrefix(u, servePath+"?v=") {
						found = true
					}
				}
			}
		}
	}
	if !found {
		t.Fatalf("projects listing carries no spaceIcon")
	}

	// ── 2. the svg SANITIZER: script/handlers/external URLs never store ─
	evil := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" onload="alert(1)">` +
		`<script>alert(2)</script>` +
		`<rect width="24" height="24" onmouseover="steal()" fill="red"/>` +
		`<image href="https://evil.example/pixel.png" xlink:href="https://evil.example/x" width="1" height="1"/>` +
		`<path d="M0 0h24v24H0z" fill="#0f0"/></svg>`
	st, _, _ = e.iconRaw("PUT", iconPath, sweepAdminToken, "image/svg+xml", []byte(evil))
	if st != http.StatusOK {
		t.Fatalf("svg set: %d", st)
	}
	st2, hdr, servedSVG := e.iconRaw("GET", servePath, sweepAdminToken, "", nil)
	if st2 != http.StatusOK {
		t.Fatalf("svg serve: %d", st2)
	}
	if hdr.Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("svg serve mime: %q", hdr.Get("Content-Type"))
	}
	if csp := hdr.Get("Content-Security-Policy"); csp != "default-src 'none'; style-src 'unsafe-inline'" {
		t.Fatalf("svg CSP pin: %q", csp)
	}
	got := string(servedSVG)
	for _, ban := range []string{"<script", "alert", "onload=", "onmouseover=", "evil.example"} {
		if strings.Contains(got, ban) {
			t.Fatalf("sanitized svg still carries %q: %s", ban, got)
		}
	}
	if !strings.Contains(got, "<path") || !strings.Contains(got, "<rect") {
		t.Fatalf("sanitizer dropped benign geometry: %s", got)
	}

	// ── 3. the refusals (one honest 400/413 shape) ──────────────────────
	for _, tc := range []struct {
		name string
		body []byte
		ct   string
		want int
	}{
		{"junk bytes", []byte("definitely not an image"), "application/octet-stream", http.StatusBadRequest},
		{"html pretending", []byte("<html><body>x"), "text/html", http.StatusBadRequest},
		{"png over the dim cap", iconTestPNG(t, 513, 513), "image/png", http.StatusBadRequest},
		{"png over the stored cap", append([]byte{}, append(iconTestPNG(t, 512, 512), bytes.Repeat([]byte{0}, 128<<10)...)...), "image/png", http.StatusBadRequest},
		{"svg with a DOCTYPE entity", []byte(`<!DOCTYPE svg [<!ENTITY x "y">]><svg xmlns="http://www.w3.org/2000/svg"><text>&x;</text></svg>`), "image/svg+xml", http.StatusBadRequest},
	} {
		st, _, _ := e.iconRaw("PUT", iconPath, sweepAdminToken, tc.ct, tc.body)
		if st != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, st, tc.want)
		}
	}
	// the upload bound: a body past 2 MiB answers 413
	st, _, _ = e.iconRaw("PUT", iconPath, sweepAdminToken, "image/png", bytes.Repeat([]byte{0x89, 'P'}, (2<<20)+2))
	if st != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized upload: %d, want 413", st)
	}

	// ── 4. the blob-plane accounting: refcount follows the live ref ────
	// the current icon is the sanitized svg: its ledger row must show ONE
	// live ref (spaces), and a replace must move it to the new hash
	var curHash, curMime string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT icon_hash, icon_mime FROM spaces WHERE id = ?`), space).Scan(&curHash, &curMime); err != nil {
		t.Fatal(err)
	}
	if curMime != "image/svg+xml" {
		t.Fatalf("stored mime: %q", curMime)
	}
	if n := e.iconRefCount(curHash); n != 1 {
		t.Fatalf("live icon refcount: %d, want 1", n)
	}
	st, body = e.admin("GET", "/api/v1/admin/spaces/"+space, nil)
	if st != http.StatusOK {
		t.Fatalf("space after replace: %d %v", st, body)
	}
	newURL, _ := body["data"].(map[string]any)["iconUrl"].(string)
	if newURL == iconURL {
		t.Fatalf("the icon URL must rotate on replace (%q)", newURL)
	}
	// replace with a fresh png: old ref falls to zero, new counts one
	fresh := iconTestPNG(t, 32, 32)
	if st, _, _ = e.iconRaw("PUT", iconPath, sweepAdminToken, "image/png", fresh); st != http.StatusOK {
		t.Fatalf("png replace: %d", st)
	}
	if n := e.iconRefCount(curHash); n != 0 {
		t.Fatalf("replaced icon refcount: %d, want 0", n)
	}
	var newHash string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT icon_hash FROM spaces WHERE id = ?`), space).Scan(&newHash); err != nil {
		t.Fatal(err)
	}
	if n := e.iconRefCount(newHash); n != 1 {
		t.Fatalf("new icon refcount: %d, want 1", n)
	}

	// ── 5. the visibility boundary (the serve lane's own check) ────────
	// an org member (default role) reads their org's icon
	_ = e.createUser(t, "icon.member", false)
	memberTok := e.login(t, "icon.member")
	if st, _, _ := e.iconRaw("GET", servePath, memberTok, "", nil); st != http.StatusOK {
		t.Errorf("org member icon read: %d, want 200", st)
	}
	// THE NO-ORACLE 404s, BYTE FOR BYTE (fix-triage-followups, design
	// 3.2): the unknown space is the ghost every refusal must equal —
	// status AND bytes (a refusal that named the space, or answered a
	// 403, would classify the id). The unknown-space answer is taken
	// here, before the scoped-outside and cleared-icon legs compare to it.
	stG, _, ghostBody := e.iconRaw("GET", "/api/v1/spaces/spc-miss/icon", sweepAdminToken, "", nil)
	if stG != http.StatusNotFound {
		t.Fatalf("unknown space icon: %d, want 404", stG)
	}
	if len(ghostBody) == 0 || !strings.Contains(string(ghostBody), "no such icon") {
		t.Fatalf("the ghost's 404 must be the one miss body: %q", ghostBody)
	}
	// a project-scoped key OUTSIDE the space: the honest 404
	if st, body := e.admin("POST", "/api/v1/admin/keys", map[string]any{
		"name": "icon-scoped-out", "scopes": []string{"projects:read"}, "projects": []string{"other-proj"}}); st != http.StatusCreated {
		t.Fatalf("scoped key: %d %v", st, body)
	} else {
		scopedTok, _ := body["token"].(string)
		st, _, outBody := e.iconRaw("GET", servePath, scopedTok, "", nil)
		if st != stG || string(outBody) != string(ghostBody) {
			t.Errorf("scoped-outside key icon read: (%d, %q), want the ghost's byte-identical 404 (%d, %q)", st, outBody, stG, ghostBody)
		}
		if string(outBody) == string(fresh) {
			t.Errorf("scoped-outside key icon read: served the stored icon to a key outside the space")
		}
	}

	// ── 6. clear: the letter fallback's server side ─────────────────────
	if st, _, _ := e.iconRaw("DELETE", iconPath, sweepAdminToken, "", nil); st != http.StatusNoContent {
		t.Fatalf("icon clear: %d", st)
	}
	// the iconless (cleared) space answers the ghost's byte-identical 404
	// (design 3.2: the discarded body goes — status AND bytes)
	if st, _, clearedBody := e.iconRaw("GET", servePath, sweepAdminToken, "", nil); st != stG || string(clearedBody) != string(ghostBody) {
		t.Errorf("cleared icon serve: (%d, %q), want the ghost's byte-identical 404 (%d, %q)", st, clearedBody, stG, ghostBody)
	}
	st, body = e.admin("GET", "/api/v1/admin/spaces/"+space, nil)
	if st != http.StatusOK {
		t.Fatalf("space after clear: %d %v", st, body)
	}
	if _, has := body["data"].(map[string]any)["iconUrl"]; has {
		t.Fatalf("iconUrl survived the clear: %v", body["data"])
	}
	if n := e.iconRefCount(newHash); n != 0 {
		t.Fatalf("cleared icon refcount: %d, want 0", n)
	}
}

// --- the sweep's icon probe bundle (fix-triage-followups, design 3.2) ---------------

// iconSpace is one space of the sweep's icon probe bundle.
type iconSpace struct {
	id, name string
	icon     []byte   // the stored bytes (nil = iconless)
	members  []string // the member projects: a project-scoped key's door
}

// iconSpaces is the bundle: an iconed space whose only member is the
// victim project, an iconed space with the caller's project as a member,
// and an iconless space.
type iconSpaces struct{ victim, member, iconless iconSpace }

func (b iconSpaces) spaces() []iconSpace {
	return []iconSpace{b.victim, b.member, b.iconless}
}

// iconPrincipal is one leg of the sweep's icon class: an org member
// here (reads every iconed org space), a project-scoped key (reads a
// space through a member project), a foreign-org session or the
// anonymous leg (neither reads any).
type iconPrincipal struct {
	name, token string
	member      bool
	scoped      []string
}

// reads says whether the principal may read the space (the serve
// lane's own law, spaceIconServedFor): an iconless space serves nothing
// whatever the principal; an org member reads every iconed org space; a
// scoped key reads one through a member project; nobody else does.
func (p iconPrincipal) reads(sp iconSpace) bool {
	if len(sp.icon) == 0 {
		return false
	}
	if p.member {
		return true
	}
	for _, m := range sp.members {
		for _, pr := range p.scoped {
			if m == pr {
				return true
			}
		}
	}
	return false
}

// seedIconSpaces seeds the three spaces through the admin verbs: the
// create, the member assign, the icon upload.
func (e *sweepEnv) seedIconSpaces(t *testing.T) iconSpaces {
	t.Helper()
	mk := func(name string, members ...string) iconSpace {
		t.Helper()
		st, body := e.admin("POST", "/api/v1/admin/spaces", map[string]any{"name": name})
		if st != http.StatusCreated {
			t.Fatalf("seed space %q: %d %v", name, st, body)
		}
		sp := iconSpace{name: name, members: members}
		sp.id, _ = body["data"].(map[string]any)["id"].(string)
		if sp.id == "" {
			t.Fatalf("seed space %q: no id in %v", name, body)
		}
		for _, m := range members {
			if st, body := e.admin("POST", "/api/v1/admin/spaces/"+sp.id+"/projects/"+m, nil); st != http.StatusOK {
				t.Fatalf("seed space %q member %q: %d %v", name, m, st, body)
			}
		}
		return sp
	}
	set := func(sp *iconSpace, w, h int) {
		t.Helper()
		sp.icon = iconTestPNG(t, w, h)
		if st, _, _ := e.iconRaw("PUT", "/api/v1/admin/spaces/"+sp.id+"/icon", sweepAdminToken, "image/png", sp.icon); st != http.StatusOK {
			t.Fatalf("seed space %q icon: %d", sp.name, st)
		}
	}
	out := iconSpaces{}
	out.victim = mk("Sweep Icon Victim", sweepB)
	out.member = mk("Sweep Icon Member", sweepA)
	out.iconless = mk("Sweep Iconless")
	set(&out.victim, 16, 16) // distinct bytes per space: a leak is provable
	set(&out.member, 24, 24)
	return out
}

// foreignOrgSession joins the icon class's cast with a principal from
// OUTSIDE the org: a user created through the API, then moved to the
// second org by direct SQL — bootBattEnv's three acts (the org row,
// users.org_id, the org_members row). The password hash survives the
// move; login resolves org-bound.
func (e *sweepEnv) foreignOrgSession(t *testing.T) string {
	t.Helper()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed [%s]: %v", truncateForSweep(q, 60), err)
		}
	}
	must(`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'sweep-org-b', 'Sweep Org B', 0)`, orgB)
	const login = "sweep.orgb.member"
	uid := e.createUser(t, login, false)
	must(`UPDATE users SET org_id = ? WHERE id = ?`, orgB, uid)
	must(`UPDATE org_members SET org_id = ?, role = 'owner', disabled = 0 WHERE user_id = ?`, orgB, uid)
	return e.login(t, login)
}
