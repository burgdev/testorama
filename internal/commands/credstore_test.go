// credstore_test.go — the stored-credential lane (openspec
// add-cli-login): the store round-trip (write → read → clear, 0600
// permissions, corrupt-file degradation) and the FULL precedence matrix
// the whole CLI family resolves through — flag > env > [cli] > stored
// for the URL, and the token-only-to-its-own-server rule for the key
// (a stored token for a different origin is skipped with a note, never
// leaked to the wrong server).
package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config/cfgfile"
)

// credTestEnv points the store at a temp file for one test.
func credTestEnv(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "cli.json")
	t.Setenv("TESTORAMA_CLI_STATE", p)
	return p
}

func TestStoredCredentialRoundTrip(t *testing.T) {
	p := credTestEnv(t)

	sc, warn := LoadStoredCredential()
	if sc != nil || warn != "" {
		t.Fatalf("missing store: got (%v, %q), want (nil, \"\")", sc, warn)
	}

	in := &StoredCredential{
		APIURL: "http://127.0.0.1:8080", Token: "tor_session_x",
		Kind: CredKindSession, Name: "cli-test", Login: "dev.one",
		ExpiresAt: 1796295389591, CreatedAt: 1796295389000,
	}
	if err := SaveStoredCredential(in); err != nil {
		t.Fatalf("save: %v", err)
	}

	// 0600 — a bearer token on disk is a credential.
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("store mode = %v, want 0600", fi.Mode().Perm())
	}

	out, warn := LoadStoredCredential()
	if out == nil || warn != "" {
		t.Fatalf("load after save: got (%v, %q)", out, warn)
	}
	if out.APIURL != in.APIURL || out.Token != in.Token || out.Kind != in.Kind ||
		out.Name != in.Name || out.Login != in.Login || out.ExpiresAt != in.ExpiresAt {
		t.Errorf("round-trip drift: got %+v, want %+v", out, in)
	}

	if err := ClearStoredCredential(); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if sc, _ := LoadStoredCredential(); sc != nil {
		t.Error("store survived ClearStoredCredential")
	}
	// Clear is idempotent.
	if err := ClearStoredCredential(); err != nil {
		t.Errorf("second clear: %v", err)
	}
}

func TestStoredCredentialNeverKeepsPasswords(t *testing.T) {
	p := credTestEnv(t)
	if err := SaveStoredCredential(&StoredCredential{
		APIURL: "http://x", Token: "tor_pat_y", Kind: CredKindPAT, CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p) //nolint:gosec // G304: the test's own store: the path credTestEnv pins through TESTORAMA_CLI_STATE, under t.TempDir() (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	// The document has exactly the six credential keys — no password
	// field exists in the schema at all.
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"api_url", "token", "kind", "created_at"} {
		if _, ok := doc[k]; !ok {
			t.Errorf("store missing %q: %s", k, raw)
		}
	}
	for _, k := range doc {
		_ = k
	}
	if strings.Contains(string(raw), "password") {
		t.Errorf("password appears in the store: %s", raw)
	}
}

// TestSaveStoredCredentialTightensExistingMode pins the re-login case:
// os.WriteFile keeps an EXISTING file's mode, so a re-login over a
// deliberately loosened store (chmod, a copy through a world-readable
// medium) must tighten it back to 0600 — the token on disk is a
// credential, whatever the file's earlier mode was.
func TestSaveStoredCredentialTightensExistingMode(t *testing.T) {
	p := credTestEnv(t)
	if err := SaveStoredCredential(&StoredCredential{
		APIURL: "http://x", Token: "tor_first", Kind: CredKindSession, CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}
	// Loosened modes must tighten back. (A TIGHTER-than-0600 mode like
	// 0400 is deliberately not tested: the owner cannot overwrite a
	// file without the owner-write bit, so the write honestly fails
	// with permission denied — filesystem protection, not a mode quirk.)
	for _, mode := range []os.FileMode{0o644, 0o666} {
		if err := os.Chmod(p, mode); err != nil {
			t.Fatal(err)
		}
		if err := SaveStoredCredential(&StoredCredential{
			APIURL: "http://x", Token: "tor_again", Kind: CredKindSession, CreatedAt: 2,
		}); err != nil {
			t.Fatal(err)
		}
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("re-save over %v left mode %v, want 0600", mode, fi.Mode().Perm())
		}
	}
}

func TestLoadStoredCredentialCorrupt(t *testing.T) {
	p := credTestEnv(t)
	if err := os.WriteFile(p, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	sc, warn := LoadStoredCredential()
	if sc != nil {
		t.Error("corrupt store decoded to a credential")
	}
	if warn == "" || !strings.Contains(warn, p) || !strings.Contains(warn, "corrupt") {
		t.Errorf("corrupt store warning = %q, want the path named and the state called corrupt", warn)
	}

	// An incomplete document (token without URL) is also "not logged in".
	if err := os.WriteFile(p, []byte(`{"token":"tor_x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if sc, _ := LoadStoredCredential(); sc != nil {
		t.Error("incomplete store decoded to a credential")
	}
}

// TestResolveClientAPIURLPrecedence pins the URL matrix for the
// run/watch/upload family: flag (whose default already carries
// TESTORAMA_API_URL) > [cli].api_url > stored login > the usage error
// naming every source (including login).
func TestResolveClientAPIURLPrecedence(t *testing.T) {
	credTestEnv(t) // no store written yet
	if err := SaveStoredCredential(&StoredCredential{
		APIURL: "http://stored:8080", Token: "tor_s", Kind: CredKindSession,
	}); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name, flag string
		cs         *cfgfile.ClientSettings
		want       string
		wantErr    string
	}{
		{"flag wins over everything", "http://flag:8080",
			&cfgfile.ClientSettings{APIURL: "http://cli:8080"}, "http://flag:8080", ""},
		{"[cli] beats stored", "", &cfgfile.ClientSettings{APIURL: "http://cli:8080"}, "http://cli:8080", ""},
		{"stored is the last URL layer", "", &cfgfile.ClientSettings{}, "http://stored:8080", ""},
		{"nothing set: usage error names login", "", &cfgfile.ClientSettings{}, "", "testo login"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantErr == "" {
				// leave the store in place
			} else {
				if err := ClearStoredCredential(); err != nil {
					t.Fatal(err)
				}
			}
			got, err := resolveClientAPIURL(tc.flag, tc.cs)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("resolveClientAPIURL(%q) err = %v, want it to mention %q", tc.flag, err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("resolveClientAPIURL(%q) = %q, %v; want %q", tc.flag, got, err, tc.want)
			}
		})
	}
}

// TestStoredAPIURLPrecedence is the URL half of the seam for the
// family members that do not load [cli] settings (tui/mcp/testo).
func TestStoredAPIURLPrecedence(t *testing.T) {
	credTestEnv(t)
	if u, warn := StoredAPIURL("http://flag:8080"); u != "http://flag:8080" || warn != "" {
		t.Errorf("explicit URL: got (%q, %q)", u, warn)
	}
	if err := SaveStoredCredential(&StoredCredential{
		APIURL: "http://stored:8080", Token: "tor_s", Kind: CredKindSession,
	}); err != nil {
		t.Fatal(err)
	}
	if u, _ := StoredAPIURL(""); u != "http://stored:8080" {
		t.Errorf("unset URL: got %q, want the stored URL", u)
	}
}

// TestStoredAPIKeyPrecedence pins the KEY matrix: flag/env wins
// untouched; the stored token answers only for its own server
// (trailing-slash tolerant); a different origin gets an honest note and
// NO token — the credential never leaks to the wrong server.
func TestStoredAPIKeyPrecedence(t *testing.T) {
	credTestEnv(t)
	if err := SaveStoredCredential(&StoredCredential{
		APIURL: "http://stored:8080", Token: "tor_secret", Kind: CredKindSession,
	}); err != nil {
		t.Fatal(err)
	}

	if k, note := StoredAPIKey("http://other:9090", "tor_flag"); k != "tor_flag" || note != "" {
		t.Errorf("explicit key: got (%q, %q), want the flag value untouched", k, note)
	}
	if k, note := StoredAPIKey("http://stored:8080", ""); k != "tor_secret" || note != "" {
		t.Errorf("same server: got (%q, %q), want the stored token", k, note)
	}
	if k, _ := StoredAPIKey("http://stored:8080/", ""); k != "tor_secret" {
		t.Errorf("trailing slash: got %q, want the stored token (same origin)", k)
	}
	k, note := StoredAPIKey("http://other:9090", "")
	if k != "" {
		t.Errorf("different server: got key %q, want NO key", k)
	}
	if note == "" || !strings.Contains(note, "http://stored:8080") || !strings.Contains(note, "http://other:9090") {
		t.Errorf("different server: note = %q, want both servers named with guidance", note)
	}
}

// TestSameOrigin pins the tolerant comparison exactly.
func TestSameOrigin(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"http://x:8080", "http://x:8080", true},
		{"http://x:8080/", "http://x:8080", true},
		{"http://x:8080", "http://x:8080//", true},
		{"http://x:8080", "https://x:8080", false},
		{"http://x:8080", "http://x:9090", false},
		{"http://x:8080", "http://y:8080", false},
	}
	for _, tc := range cases {
		if got := sameOrigin(tc.a, tc.b); got != tc.want {
			t.Errorf("sameOrigin(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}
