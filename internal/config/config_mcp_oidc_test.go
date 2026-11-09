// config OIDC resource-server tests (openspec add-mcp-remote slice 2):
// the auth.mcp_oidc_* family through the house pattern — env overlay
// (validated loudly, OFF by default), the TOML mirror (file-context
// errors), env-wins-over-file precedence, and the export surfaces (ON
// exports values, OFF exports comments — never empty boot-failing
// lines).
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config/cfgfile"
)

func mcpOIDCBase(t *testing.T) {
	t.Helper()
	t.Setenv("TESTORAMA_AUTH", "keys")
	t.Setenv("TESTORAMA_MCP_OIDC_ISSUER_URL", "https://sso.example.com")
	t.Setenv("TESTORAMA_MCP_OIDC_AUDIENCE", "testorama")
}

// TestMCPOIDCOffByDefault: zero config = the resource server off, the
// loopback/demo posture untouched (slice-1 behavior everywhere).
func TestMCPOIDCOffByDefault(t *testing.T) {
	for _, k := range []string{
		"TESTORAMA_MCP_OIDC_ISSUER_URL", "TESTORAMA_MCP_OIDC_AUDIENCE",
		"TESTORAMA_MCP_OIDC_CLIENT_ID", "TESTORAMA_AUTH", "TESTORAMA_ADDR",
		"TESTORAMA_DB", "TESTORAMA_STORAGE",
	} {
		_ = os.Unsetenv(k)
	}
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if c.MCPOIDCConfigured() {
		t.Fatal("the mcp oidc lane must be off with no knobs set")
	}
	if c.MCPOIDCIssuerURL != "" || c.MCPOIDCAudience != "" || c.MCPOIDCClientID != "" {
		t.Fatalf("mcp oidc fields = %q %q %q, want zero", c.MCPOIDCIssuerURL, c.MCPOIDCAudience, c.MCPOIDCClientID)
	}
}

// TestMCPOIDCEnvValidationMatrix: the loud validations — pair, issuer
// shape (shared law), audience shape, client-id cleanliness, and the
// auth-mode-none refusal (no user plane to map onto).
func TestMCPOIDCEnvValidationMatrix(t *testing.T) {
	cases := []struct {
		name    string
		set     func(t *testing.T)
		wantErr string // "" = must succeed
	}{
		{"on defaults", mcpOIDCBase, ""},
		{"on with client id (introspection fallback)", func(t *testing.T) {
			mcpOIDCBase(t)
			t.Setenv("TESTORAMA_MCP_OIDC_CLIENT_ID", "testorama-mcp")
		}, ""},
		{"issuer without audience", func(t *testing.T) {
			t.Setenv("TESTORAMA_AUTH", "keys")
			t.Setenv("TESTORAMA_MCP_OIDC_ISSUER_URL", "https://sso.example.com")
		}, "must be set together"},
		{"audience without issuer", func(t *testing.T) {
			t.Setenv("TESTORAMA_AUTH", "keys")
			t.Setenv("TESTORAMA_MCP_OIDC_AUDIENCE", "testorama")
		}, "must be set together"},
		{"client id alone is also a half", func(t *testing.T) {
			t.Setenv("TESTORAMA_AUTH", "keys")
			t.Setenv("TESTORAMA_MCP_OIDC_CLIENT_ID", "testorama-mcp")
		}, "must be set together"},
		{"http issuer", func(t *testing.T) {
			mcpOIDCBase(t)
			t.Setenv("TESTORAMA_MCP_OIDC_ISSUER_URL", "http://sso.example.com")
		}, "https URL"},
		{"http loopback issuer ok", func(t *testing.T) {
			mcpOIDCBase(t)
			t.Setenv("TESTORAMA_MCP_OIDC_ISSUER_URL", "http://127.0.0.1:9999")
		}, ""},
		{"issuer with query", func(t *testing.T) {
			mcpOIDCBase(t)
			t.Setenv("TESTORAMA_MCP_OIDC_ISSUER_URL", "https://sso.example.com?x=1")
		}, "no query string or fragment"},
		{"empty audience", func(t *testing.T) {
			mcpOIDCBase(t)
			t.Setenv("TESTORAMA_MCP_OIDC_AUDIENCE", "")
		}, "must be set together"},
		{"audience with whitespace", func(t *testing.T) {
			mcpOIDCBase(t)
			t.Setenv("TESTORAMA_MCP_OIDC_AUDIENCE", "two words")
		}, "whitespace"},
		{"audience padded (env trims — the house law)", func(t *testing.T) {
			mcpOIDCBase(t)
			t.Setenv("TESTORAMA_MCP_OIDC_AUDIENCE", " testorama")
		}, ""},
		{"client id padded (env trims — the house law)", func(t *testing.T) {
			mcpOIDCBase(t)
			t.Setenv("TESTORAMA_MCP_OIDC_CLIENT_ID", " testorama-mcp")
		}, ""},
		{"auth mode none refuses", func(t *testing.T) {
			t.Setenv("TESTORAMA_AUTH", "none")
			t.Setenv("TESTORAMA_MCP_OIDC_ISSUER_URL", "https://sso.example.com")
			t.Setenv("TESTORAMA_MCP_OIDC_AUDIENCE", "testorama")
		}, "auth.mode is none"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.set(t)
			_, err := FromEnv()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("FromEnv: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("FromEnv err = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

// TestMCPOIDCTOMLMirror: the file spelling loads, validates with file
// context, overlays env, and env wins per knob.
func TestMCPOIDCTOMLMirror(t *testing.T) {
	dir := t.TempDir()
	write := func(t *testing.T, body string) {
		t.Helper()
		useConfigFile(t, filepath.Join(dir, "testorama.toml"))
		if err := os.WriteFile(filepath.Join(dir, "testorama.toml"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.Unsetenv("TESTORAMA_MCP_OIDC_ISSUER_URL")
	_ = os.Unsetenv("TESTORAMA_MCP_OIDC_AUDIENCE")
	_ = os.Unsetenv("TESTORAMA_MCP_OIDC_CLIENT_ID")
	t.Run("file-only on", func(t *testing.T) {
		_ = os.Unsetenv("TESTORAMA_MCP_OIDC_ISSUER_URL")
		_ = os.Unsetenv("TESTORAMA_MCP_OIDC_AUDIENCE")
		_ = os.Unsetenv("TESTORAMA_MCP_OIDC_CLIENT_ID")
		t.Setenv("TESTORAMA_AUTH", "keys")
		write(t, "[auth]\nmode = \"keys\"\nmcp_oidc_issuer_url = \"https://sso.example.com\"\nmcp_oidc_audience = \"testorama\"\nmcp_oidc_client_id = \"testorama-mcp\"\n")
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if !c.MCPOIDCConfigured() || c.MCPOIDCClientID != "testorama-mcp" {
			t.Fatalf("merged = %+v", c)
		}
	})
	t.Run("file half pair refuses with file context", func(t *testing.T) {
		write(t, "[auth]\nmode = \"keys\"\nmcp_oidc_issuer_url = \"https://sso.example.com\"\n")
		if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "mcp_oidc") {
			t.Fatalf("err = %v, want mcp_oidc file-context refusal", err)
		}
	})
	t.Run("env wins over file", func(t *testing.T) {
		write(t, "[auth]\nmode = \"keys\"\nmcp_oidc_issuer_url = \"https://file.example.com\"\nmcp_oidc_audience = \"file-aud\"\n")
		t.Setenv("TESTORAMA_MCP_OIDC_ISSUER_URL", "https://env.example.com")
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if c.MCPOIDCIssuerURL != "https://env.example.com" || c.MCPOIDCAudience != "file-aud" {
			t.Fatalf("precedence broken: %+v", c)
		}
	})
}

// TestMCPOIDCValidators: the cfgfile seam directly (shape laws).
func TestMCPOIDCValidators(t *testing.T) {
	if err := cfgfile.ValidateMCPOIDCPair("", ""); err != nil {
		t.Fatal(err)
	}
	if err := cfgfile.ValidateMCPOIDCPair("https://a", "aud"); err != nil {
		t.Fatal(err)
	}
	if err := cfgfile.ValidateMCPOIDCPair("https://a", ""); err == nil {
		t.Fatal("issuer without audience must refuse")
	}
	if err := cfgfile.ValidateMCPOIDCAudience("clean-token"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", " two", "two ", "a b", "tab\there"} {
		if err := cfgfile.ValidateMCPOIDCAudience(bad); err == nil {
			t.Fatalf("audience %q must refuse", bad)
		}
	}
}

// TestMCPOIDCExportSurfaces: ON exports the public values (TOML +
// JSON), OFF exports comments — never empty boot-failing lines.
func TestMCPOIDCExportSurfaces(t *testing.T) {
	c := &Config{AuthMode: "keys"}
	if err := validateMCPOIDCMerged(c); err != nil {
		t.Fatal(err)
	}
	toml := string(ExportTOML(c))
	if strings.Contains(toml, "\nmcp_oidc_issuer_url = \"\"") {
		t.Fatal("OFF must export comments, not empty values")
	}
	if !strings.Contains(toml, "# The OIDC resource-server lane") {
		t.Fatalf("OFF TOML lost the guidance block:\n%s", toml)
	}
	c.MCPOIDCIssuerURL = "https://sso.example.com"
	c.MCPOIDCAudience = "testorama"
	c.MCPOIDCClientID = "testorama-mcp"
	toml = string(ExportTOML(c))
	for _, want := range []string{
		"mcp_oidc_issuer_url = \"https://sso.example.com\"",
		"mcp_oidc_audience = \"testorama\"",
		"mcp_oidc_client_id = \"testorama-mcp\"",
	} {
		if !strings.Contains(toml, want) {
			t.Fatalf("ON TOML missing %q:\n%s", want, toml)
		}
	}
	js := string(ExportJSON(c))
	if !strings.Contains(js, `"mcp_oidc"`) ||
		!strings.Contains(js, `"audience": "testorama"`) {
		t.Fatalf("ON JSON missing the mcp_oidc object: %s", js)
	}
}

// TestMCPOIDCExportRoundTripWithoutClientID: the COMMON JWT-only setup
// (issuer + audience, no client id) must export a file that boots again —
// `mcp_oidc_client_id = ""` trips the not-empty-boot-value contract
// (review finding: the export lane wrote the empty line).
func TestMCPOIDCExportRoundTripWithoutClientID(t *testing.T) {
	for _, k := range []string{
		"TESTORAMA_MCP_OIDC_ISSUER_URL", "TESTORAMA_MCP_OIDC_AUDIENCE",
		"TESTORAMA_MCP_OIDC_CLIENT_ID", "TESTORAMA_AUTH",
	} {
		_ = os.Unsetenv(k)
	}
	c := &Config{AuthMode: "keys", MCPOIDCIssuerURL: "https://sso.example.com", MCPOIDCAudience: "testorama"}
	exported := string(ExportTOML(c))
	if strings.Contains(exported, "mcp_oidc_client_id = \"\"") {
		t.Fatalf("export wrote an empty client id (boot-failing line):\n%s", exported)
	}
	if y := string(ExportYAML(&Snapshot{Eff: c}, false)); strings.Contains(y, "mcp_oidc_client_id: \n") ||
		strings.HasSuffix(strings.TrimSpace(y), "mcp_oidc_client_id:") {
		t.Fatalf("YAML export wrote an empty client id:\n%s", y)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "testorama.toml")
	useConfigFile(t, path)
	if err := os.WriteFile(path, []byte("[auth]\nmode = \"keys\"\nmcp_oidc_issuer_url = \"https://sso.example.com\"\nmcp_oidc_audience = \"testorama\"\n"+
		extractMCPLines(exported)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := FromEnv(); err != nil {
		t.Fatalf("re-loading the exported mcp_oidc lines failed: %v", err)
	}
}

// extractMCPLines returns only the exported uncommented client-id line
// (if any) so the round-trip can append it to a minimal valid file.
func extractMCPLines(exported string) string {
	var out []string
	for _, l := range strings.Split(exported, "\n") {
		if strings.HasPrefix(l, "mcp_oidc_client_id") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n") + "\n"
}
