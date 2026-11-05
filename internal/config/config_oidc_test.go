// config OIDC tests (openspec add-mcp-oidc task 1.1): the
// server.auth.oidc_* family through the house pattern — env overlay
// (validated loudly, OFF by default), the TOML mirror (KeySet,
// file-context errors, secret-shaped refusal), env-wins-over-file
// precedence, and the export surfaces (TOML/JSON/env carry the public
// values; OFF exports as comments, never empty boot-failing lines).
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config/cfgfile"
)

// TestOIDCOffByDefault: zero config = OIDC off, nothing validated.
func TestOIDCOffByDefault(t *testing.T) {
	for _, k := range []string{
		"TESTORAMA_OIDC_ISSUER_URL", "TESTORAMA_OIDC_CLIENT_ID", "TESTORAMA_OIDC_SCOPES",
		"TESTORAMA_AUTH", "TESTORAMA_ADDR", "TESTORAMA_DB", "TESTORAMA_STORAGE",
	} {
		os.Unsetenv(k)
	}
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if c.OIDCConfigured() {
		t.Fatal("OIDC must be off with no knobs set")
	}
	if c.OIDCIssuerURL != "" || c.OIDCClientID != "" || c.OIDCScopes != nil {
		t.Fatalf("OIDC fields = %q %q %v, want zero", c.OIDCIssuerURL, c.OIDCClientID, c.OIDCScopes)
	}
}

// TestOIDCEnvValidationMatrix: the loud validations — pair, issuer
// shape, scope law, auth-mode dependency — and the ON normalization
// (default scopes filled when unset).
func TestOIDCEnvValidationMatrix(t *testing.T) {
	setOn := func(t *testing.T) {
		t.Helper()
		t.Setenv("TESTORAMA_AUTH", "keys")
		t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "https://sso.example.com")
		t.Setenv("TESTORAMA_OIDC_CLIENT_ID", "testorama")
	}
	cases := []struct {
		name    string
		set     func(t *testing.T)
		wantErr string // "" = must succeed
	}{
		{"on defaults", setOn, ""},
		{"client without issuer", func(t *testing.T) {
			t.Setenv("TESTORAMA_AUTH", "keys")
			t.Setenv("TESTORAMA_OIDC_CLIENT_ID", "testorama")
		}, "must be set together"},
		{"issuer without client", func(t *testing.T) {
			t.Setenv("TESTORAMA_AUTH", "keys")
			t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "https://sso.example.com")
		}, "must be set together"},
		{"http issuer", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "http://sso.example.com")
		}, "https URL"},
		{"http loopback issuer ok", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "http://127.0.0.1:9999")
		}, ""},
		{"issuer with query", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "https://sso.example.com?x=1")
		}, "no query string or fragment"},
		{"issuer with userinfo", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "https://u:p@sso.example.com")
		}, "userinfo"},
		{"issuer with path ok", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "https://kc.example.com/realms/acme")
		}, ""},
		{"scopes without openid", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_SCOPES", "profile,email")
		}, "include \"openid\""},
		{"scopes comma-separated", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_SCOPES", "openid,email")
		}, ""},
		{"env scopes tolerate comma spaces", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_SCOPES", "openid, profile")
		}, ""},
		{"auth none refuses", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_AUTH", "none")
		}, "needs the user login plane"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, k := range []string{
				"TESTORAMA_AUTH", "TESTORAMA_OIDC_ISSUER_URL",
				"TESTORAMA_OIDC_CLIENT_ID", "TESTORAMA_OIDC_SCOPES",
			} {
				os.Unsetenv(k)
			}
			tc.set(t)
			c, err := FromEnv()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("FromEnv: %v", err)
				}
				if !c.OIDCConfigured() {
					t.Fatal("expected OIDC on")
				}
				return
			}
			if err == nil {
				t.Fatalf("accepted, want error containing %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not carry %q", err.Error(), tc.wantErr)
			}
		})
	}
}

// TestOIDCDefaultScopesFilled: ON without scopes = the default set.
func TestOIDCDefaultScopesFilled(t *testing.T) {
	t.Setenv("TESTORAMA_AUTH", "keys")
	t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "https://sso.example.com")
	t.Setenv("TESTORAMA_OIDC_CLIENT_ID", "testorama")
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.OIDCScopes, ",") != strings.Join(DefaultOIDCScopes, ",") {
		t.Fatalf("scopes = %v, want the default %v", c.OIDCScopes, DefaultOIDCScopes)
	}
}

// TestOIDCTOMLMirror: the [auth] TOML spellings load, validate with
// file context, refuse unknown/secret keys, and env wins per knob.
func TestOIDCTOMLMirror(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) string {
		p := filepath.Join(dir, "testorama.toml")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	os.Unsetenv("TESTORAMA_AUTH")
	os.Unsetenv("TESTORAMA_OIDC_ISSUER_URL")
	os.Unsetenv("TESTORAMA_OIDC_CLIENT_ID")
	os.Unsetenv("TESTORAMA_OIDC_SCOPES")

	t.Run("loads and validates", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
mode = "keys"
oidc_issuer_url = "https://sso.example.com"
oidc_client_id = "testorama"
oidc_scopes = ["openid", "email"]
`))
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if !c.OIDCConfigured() || c.OIDCClientID != "testorama" ||
			strings.Join(c.OIDCScopes, ",") != "openid,email" {
			t.Fatalf("OIDC = %+v", c)
		}
		if !c.FileSet["TESTORAMA_OIDC_ISSUER_URL"] {
			t.Fatal("FileSet lacks the issuer key (source attribution)")
		}
	})

	t.Run("pair violation names the file", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
mode = "keys"
oidc_issuer_url = "https://sso.example.com"
`))
		_, err := FromEnv()
		if err == nil || !strings.Contains(err.Error(), "must be set together") {
			t.Fatalf("lone issuer accepted: %v", err)
		}
	})

	t.Run("empty value refused", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
oidc_issuer_url = ""
`))
		_, err := FromEnv()
		if err == nil || !strings.Contains(err.Error(), "oidc_issuer_url must not be empty") {
			t.Fatalf("empty issuer accepted: %v", err)
		}
	})

	t.Run("typo suggests the key", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
oidc_issur_url = "https://sso.example.com"
`))
		_, err := FromEnv()
		if err == nil || !strings.Contains(err.Error(), "oidc_issuer_url") {
			t.Fatalf("typo not suggested: %v", err)
		}
	})

	t.Run("client secret refused as secret-shaped", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
oidc_issuer_url = "https://sso.example.com"
oidc_client_id = "testorama"
oidc_client_secret = "hunter2"
`))
		_, err := FromEnv()
		if err == nil || !strings.Contains(err.Error(), "secret") {
			t.Fatalf("client secret accepted in the file: %v", err)
		}
	})

	// Whitespace INSIDE one scope token is a file-layer error (the env
	// layer's comma-split trims around commas — house convention).
	t.Run("file scope token with inner space refused", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
mode = "keys"
oidc_issuer_url = "https://sso.example.com"
oidc_client_id = "testorama"
oidc_scopes = ["openid", "pro file"]
`))
		_, err := FromEnv()
		if err == nil || !strings.Contains(err.Error(), "whitespace") {
			t.Fatalf("scope token with a space accepted: %v", err)
		}
	})

	t.Run("env wins over file", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
mode = "keys"
oidc_issuer_url = "https://file.example.com"
oidc_client_id = "file-client"
`))
		t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "https://env.example.com")
		c, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if c.OIDCIssuerURL != "https://env.example.com" || c.OIDCClientID != "file-client" {
			t.Fatalf("env overlay = %q %q, want env issuer + file client", c.OIDCIssuerURL, c.OIDCClientID)
		}
	})
}

// TestOIDCExports: ON exports values in every format; OFF exports
// comments (TOML) — never an empty `oidc_issuer_url = ""` line that
// would fail the not-empty-boot-value contract on re-boot.
func TestOIDCExports(t *testing.T) {
	// Both configs derive from defaultConfig() so the export carries a
	// bootable baseline (a hand-built zero Config exports addr="" which
	// is a different contract's failure).
	on := Defaults()
	on.AuthMode = AuthKeys
	on.OIDCIssuerURL = "https://sso.example.com"
	on.OIDCClientID = "testorama"
	on.OIDCScopes = DefaultOIDCScopes
	tomlOn := string(ExportTOML(on))
	if !strings.Contains(tomlOn, `oidc_issuer_url = "https://sso.example.com"`) ||
		!strings.Contains(tomlOn, `oidc_client_id = "testorama"`) ||
		!strings.Contains(tomlOn, `oidc_scopes = ["openid", "profile", "email"]`) {
		t.Fatalf("TOML export (on) misses the OIDC values:\n%s", tomlOn)
	}
	// The exported file must itself boot: reload it through the loader.
	p := filepath.Join(t.TempDir(), "export.toml")
	if err := os.WriteFile(p, []byte(tomlOn), 0o600); err != nil {
		t.Fatal(err)
	}
	useConfigFile(t, p)
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("exported TOML does not load: %v", err)
	}
	if !c.OIDCConfigured() {
		t.Fatal("exported TOML lost the OIDC configuration")
	}

	off := Defaults()
	off.AuthMode = AuthNone
	tomlOff := string(ExportTOML(off))
	if strings.Contains(tomlOff, `oidc_issuer_url = ""`) {
		t.Fatal("OFF export carries an empty issuer line that fails boot")
	}
	if !strings.Contains(tomlOff, "OIDC single sign-on is OFF") {
		t.Fatalf("OFF export lacks the commented block:\n%s", tomlOff)
	}

	envOut := string(ExportEnv(on))
	if !strings.Contains(envOut, "TESTORAMA_OIDC_ISSUER_URL='https://sso.example.com'") ||
		!strings.Contains(envOut, `TESTORAMA_OIDC_SCOPES='openid,profile,email'`) {
		t.Fatalf("env export misses the OIDC lines:\n%s", envOut)
	}

	jsonOut := string(ExportJSON(on))
	if !strings.Contains(jsonOut, `"issuer_url": "https://sso.example.com"`) {
		t.Fatalf("JSON export misses the OIDC object:\n%s", jsonOut)
	}
	if strings.Contains(string(ExportJSON(off)), "issuer_url") {
		t.Fatal("JSON export (off) leaks an oidc object")
	}
}

// TestValidateOIDCIssuerShapes pins the shared validator directly (the
// file and env layers both route through it).
func TestValidateOIDCIssuerShapes(t *testing.T) {
	bad := []string{
		"", "not a url", "ftp://sso.example.com", "//sso.example.com",
		"https://", "https://sso.example.com/x?code=1", "https://sso.example.com#f",
	}
	for _, raw := range bad {
		if err := cfgfile.ValidateOIDCIssuer(raw); err == nil {
			t.Errorf("issuer %q accepted", raw)
		}
	}
	good := []string{
		"https://sso.example.com",
		"https://sso.example.com/",
		"https://kc.example.com/realms/acme",
		"http://localhost:8888", "http://127.0.0.1:8888",
	}
	for _, raw := range good {
		if err := cfgfile.ValidateOIDCIssuer(raw); err != nil {
			t.Errorf("issuer %q refused: %v", raw, err)
		}
	}
}
