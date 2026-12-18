package config

// config_provision_test.go — the just-in-time provisioning keys' pins
// (openspec add-oidc-jit-provisioning, design §10): P17 the boot matrix
// (a malformed value fails the boot naming its key — never a sign-in),
// P18 the schema golden's companions (the TOML spelling, the export law
// per surface, the import preview's lines), and the defaults keeping
// today's law.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/auth"
)

// oidcProvisioningEnvKeys are the six keys' environment spellings plus
// the pair: every case starts from a clean slate.
var oidcProvisioningEnvKeys = []string{
	"TESTORAMA_AUTH", "TESTORAMA_OIDC_ISSUER_URL", "TESTORAMA_OIDC_CLIENT_ID", "TESTORAMA_OIDC_SCOPES",
	"TESTORAMA_OIDC_AUTO_CREATE_USERS", "TESTORAMA_OIDC_ROLES_CLAIM", "TESTORAMA_OIDC_ORG_ROLE_MAP",
	"TESTORAMA_OIDC_DEFAULT_ROLE", "TESTORAMA_OIDC_REQUIRE_CLAIM", "TESTORAMA_OIDC_TAKEOVER_EXISTING",
}

func clearOIDCProvisioningEnv() {
	for _, k := range oidcProvisioningEnvKeys {
		os.Unsetenv(k)
	}
}

// TestOIDCProvisioningDefaultsKeepTodaysLaw: with none of the six keys
// set, every provision is off and the default role is viewer (the
// config letter's "The defaults keep today's law").
func TestOIDCProvisioningDefaultsKeepTodaysLaw(t *testing.T) {
	clearOIDCProvisioningEnv()
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if c.OIDCAutoCreateUsers || c.OIDCRolesClaim != "" || c.OIDCOrgRoleMap != "" ||
		c.OIDCRequireClaim != "" || c.OIDCTakeoverExisting || c.OIDCDefaultRole != auth.OrgViewer {
		t.Fatalf("provisioning defaults = %+v, want every provision off and the default role viewer", c)
	}
}

// TestOIDCProvisioningEnvValidationMatrix is P17: the boot matrix over
// the MERGED view — every malformed map shape (the trailing comma
// included), the cross-key laws, the pair law, the claim name and the
// required value's shapes, the default role's vocabulary, and the
// fully-set configuration that must boot. A malformed value fails the
// boot naming its key, never a sign-in (M17: validation deferred to the
// sign-in reds this).
func TestOIDCProvisioningEnvValidationMatrix(t *testing.T) {
	setOn := func(t *testing.T) {
		t.Helper()
		t.Setenv("TESTORAMA_AUTH", "keys")
		t.Setenv("TESTORAMA_OIDC_ISSUER_URL", "https://sso.example.com")
		t.Setenv("TESTORAMA_OIDC_CLIENT_ID", "testorama")
	}
	setMap := func(t *testing.T) {
		t.Helper()
		t.Setenv("TESTORAMA_OIDC_ROLES_CLAIM", "groups")
		t.Setenv("TESTORAMA_OIDC_ORG_ROLE_MAP", "platform-admin=owner,team-*-admin=maintainer,team-*-dev=developer")
	}
	cases := []struct {
		name    string
		set     func(t *testing.T)
		wantErr string // "" = must succeed
	}{
		{"all six set boots", func(t *testing.T) {
			setOn(t)
			setMap(t)
			t.Setenv("TESTORAMA_OIDC_AUTO_CREATE_USERS", "true")
			t.Setenv("TESTORAMA_OIDC_DEFAULT_ROLE", "developer")
			t.Setenv("TESTORAMA_OIDC_REQUIRE_CLAIM", "testorama-users")
			t.Setenv("TESTORAMA_OIDC_TAKEOVER_EXISTING", "true")
		}, ""},
		{"map entry without =", func(t *testing.T) {
			setOn(t)
			setMap(t)
			t.Setenv("TESTORAMA_OIDC_ORG_ROLE_MAP", "platform-admin,team-dev=developer")
		}, "TESTORAMA_OIDC_ORG_ROLE_MAP"},
		{"map entry with an unknown role", func(t *testing.T) {
			setOn(t)
			setMap(t)
			t.Setenv("TESTORAMA_OIDC_ORG_ROLE_MAP", "team-dev=superuser")
		}, "unknown org role \"superuser\""},
		{"map with an empty entry", func(t *testing.T) {
			setOn(t)
			setMap(t)
			t.Setenv("TESTORAMA_OIDC_ORG_ROLE_MAP", "a=viewer,,b=viewer")
		}, "entry 2 is empty"},
		{"map with a trailing comma", func(t *testing.T) {
			setOn(t)
			setMap(t)
			t.Setenv("TESTORAMA_OIDC_ORG_ROLE_MAP", "a=viewer,b=viewer,")
		}, "entry 3 is empty"},
		{"map with one pattern twice", func(t *testing.T) {
			setOn(t)
			setMap(t)
			t.Setenv("TESTORAMA_OIDC_ORG_ROLE_MAP", "team-*=viewer,team-*=developer")
		}, "written twice"},
		{"the map needs the claim", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ORG_ROLE_MAP", "platform-admin=owner")
		}, "TESTORAMA_OIDC_ORG_ROLE_MAP (or auth.oidc_org_role_map) needs the claim"},
		{"the required value needs the claim", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_REQUIRE_CLAIM", "testorama-users")
		}, "TESTORAMA_OIDC_REQUIRE_CLAIM (or auth.oidc_require_claim) needs the claim"},
		{"the take-over flag needs the map", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ROLES_CLAIM", "groups")
			t.Setenv("TESTORAMA_OIDC_TAKEOVER_EXISTING", "true")
		}, "TESTORAMA_OIDC_TAKEOVER_EXISTING (or auth.oidc_takeover_existing) needs the role map"},
		{"a claim name with a space", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ROLES_CLAIM", "the groups")
		}, "TESTORAMA_OIDC_ROLES_CLAIM"},
		{"a required value with a glob", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ROLES_CLAIM", "groups")
			t.Setenv("TESTORAMA_OIDC_REQUIRE_CLAIM", "team-*")
		}, "never a glob"},
		{"a default role outside the five", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_DEFAULT_ROLE", "superuser")
		}, "TESTORAMA_OIDC_DEFAULT_ROLE"},
		{"a key with the door off: auto-create", func(t *testing.T) {
			t.Setenv("TESTORAMA_AUTH", "keys")
			t.Setenv("TESTORAMA_OIDC_AUTO_CREATE_USERS", "true")
		}, "TESTORAMA_OIDC_AUTO_CREATE_USERS (or auth.oidc_auto_create_users)"},
		{"a key with the door off: the map", func(t *testing.T) {
			t.Setenv("TESTORAMA_AUTH", "keys")
			t.Setenv("TESTORAMA_OIDC_ROLES_CLAIM", "groups")
			t.Setenv("TESTORAMA_OIDC_ORG_ROLE_MAP", "a=viewer")
		}, "need the single sign-on pair"},
		{"the claim alone boots (read for the gate, no re-roling)", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_ROLES_CLAIM", "groups")
		}, ""},
		{"owner is a valid default role", func(t *testing.T) {
			setOn(t)
			t.Setenv("TESTORAMA_OIDC_DEFAULT_ROLE", "owner")
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearOIDCProvisioningEnv()
			tc.set(t)
			_, err := FromEnv()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("FromEnv: %v", err)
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
	// The merged values land on Config as written.
	clearOIDCProvisioningEnv()
	setOn(t)
	setMap(t)
	t.Setenv("TESTORAMA_OIDC_AUTO_CREATE_USERS", "true")
	t.Setenv("TESTORAMA_OIDC_DEFAULT_ROLE", "developer")
	t.Setenv("TESTORAMA_OIDC_REQUIRE_CLAIM", "testorama-users")
	t.Setenv("TESTORAMA_OIDC_TAKEOVER_EXISTING", "true")
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	pol, err := auth.BuildOIDCProvisioning(c.OIDCAutoCreateUsers, c.OIDCRolesClaim, c.OIDCOrgRoleMap, c.OIDCDefaultRole, c.OIDCRequireClaim, c.OIDCTakeoverExisting)
	if err != nil {
		t.Fatalf("BuildOIDCProvisioning: %v", err)
	}
	if !pol.AutoCreate || !pol.SyncOn() || pol.DefaultRole != "developer" || pol.RequireClaim != "testorama-users" || !pol.TakeoverExisting || len(pol.Roles) != 3 {
		t.Fatalf("policy = %+v, want the six keys as set", pol)
	}
}

// TestOIDCProvisioningTOMLFileSpelling is P18's TOML leg: the file
// spelling reaches Config through the mirror and the overlay, the file
// context names a malformed map, and the environment overlays the file
// per key (the config letter's "The environment overlays the file").
func TestOIDCProvisioningTOMLFileSpelling(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) string {
		t.Helper()
		p := filepath.Join(dir, "testorama.toml")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	clearOIDCProvisioningEnv()

	t.Run("the file spelling reaches Config", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
mode = "keys"
oidc_issuer_url = "https://sso.example.com"
oidc_client_id = "testorama"
oidc_auto_create_users = true
oidc_roles_claim = "groups"
oidc_org_role_map = "platform-admin=owner,team-*-dev=developer"
oidc_default_role = "developer"
oidc_require_claim = "testorama-users"
oidc_takeover_existing = true
`))
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if !c.OIDCAutoCreateUsers || c.OIDCRolesClaim != "groups" ||
			c.OIDCOrgRoleMap != "platform-admin=owner,team-*-dev=developer" ||
			c.OIDCDefaultRole != "developer" || c.OIDCRequireClaim != "testorama-users" || !c.OIDCTakeoverExisting {
			t.Fatalf("the file spelling does not reach Config (the auth.oidc_* overlay in internal/config/file.go): %+v", c)
		}
	})

	t.Run("a malformed map in the file fails the boot naming the key", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
mode = "keys"
oidc_issuer_url = "https://sso.example.com"
oidc_client_id = "testorama"
oidc_roles_claim = "groups"
oidc_org_role_map = "team-dev=superuser"
`))
		_, err := FromEnv()
		if err == nil || !strings.Contains(err.Error(), "oidc_org_role_map") || !strings.Contains(err.Error(), "superuser") {
			t.Fatalf("malformed map accepted from the file: %v", err)
		}
	})

	t.Run("env overlays the file per key", func(t *testing.T) {
		useConfigFile(t, write(`
[auth]
mode = "keys"
oidc_issuer_url = "https://sso.example.com"
oidc_client_id = "testorama"
oidc_default_role = "developer"
`))
		t.Setenv("TESTORAMA_OIDC_DEFAULT_ROLE", "viewer")
		c, err := FromEnv()
		if err != nil {
			t.Fatalf("FromEnv: %v", err)
		}
		if c.OIDCDefaultRole != auth.OrgViewer {
			t.Fatalf("env did not win: default role = %q, want viewer", c.OIDCDefaultRole)
		}
	})
}

// TestOIDCProvisioningExports is P18's export leg — THE EXPORT LAW PER
// SURFACE (design §2, D4): TOML and JSON print the two flags and the
// default role with their defaults under a configured pair and the
// claim, the map and the required value only when set; the commented
// block names the six when the pair is off; the env export prints every
// key always; the import preview carries one line per key (M18b: an
// import that turns the map on shows no diff line).
func TestOIDCProvisioningExports(t *testing.T) {
	on := Defaults()
	on.AuthMode = AuthKeys
	on.OIDCIssuerURL = "https://sso.example.com"
	on.OIDCClientID = "testorama"
	on.OIDCScopes = DefaultOIDCScopes

	tomlPlain := string(ExportTOML(on))
	for _, line := range []string{"oidc_auto_create_users = false", `oidc_default_role = "viewer"`, "oidc_takeover_existing = false"} {
		if !strings.Contains(tomlPlain, line) {
			t.Fatalf("TOML export (pair on, provisions unset) misses %q:\n%s", line, tomlPlain)
		}
	}
	for _, key := range []string{"oidc_roles_claim", "oidc_org_role_map", "oidc_require_claim"} {
		if strings.Contains(tomlPlain, key+" =") {
			t.Fatalf("TOML export prints the optional key %s unset:\n%s", key, tomlPlain)
		}
	}

	full := *on
	full.OIDCAutoCreateUsers = true
	full.OIDCRolesClaim = "groups"
	full.OIDCOrgRoleMap = "platform-admin=owner,team-*-dev=developer"
	full.OIDCDefaultRole = "developer"
	full.OIDCRequireClaim = "testorama-users"
	full.OIDCTakeoverExisting = true
	tomlFull := string(ExportTOML(&full))
	for _, line := range []string{"oidc_auto_create_users = true", `oidc_roles_claim = "groups"`,
		`oidc_org_role_map = "platform-admin=owner,team-*-dev=developer"`, `oidc_default_role = "developer"`,
		`oidc_require_claim = "testorama-users"`, "oidc_takeover_existing = true"} {
		if !strings.Contains(tomlFull, line) {
			t.Fatalf("TOML export (all set) misses %q:\n%s", line, tomlFull)
		}
	}
	// The exported file must itself boot through the loader.
	p := filepath.Join(t.TempDir(), "export.toml")
	if err := os.WriteFile(p, []byte(tomlFull), 0o600); err != nil {
		t.Fatal(err)
	}
	clearOIDCProvisioningEnv()
	useConfigFile(t, p)
	if _, err := FromEnv(); err != nil {
		t.Fatalf("exported TOML does not load: %v", err)
	}

	off := Defaults()
	off.AuthMode = AuthNone
	tomlOff := string(ExportTOML(off))
	for _, key := range []string{"oidc_auto_create_users", "oidc_roles_claim", "oidc_org_role_map", "oidc_default_role", "oidc_require_claim", "oidc_takeover_existing"} {
		if !strings.Contains(tomlOff, "# "+key+" = ") {
			t.Fatalf("OFF export's commented block does not name %s:\n%s", key, tomlOff)
		}
		if strings.Contains(tomlOff, "\n"+key+" = ") {
			t.Fatalf("OFF export carries an active %s line:\n%s", key, tomlOff)
		}
	}

	envOut := string(ExportEnv(&full))
	for _, line := range []string{"TESTORAMA_OIDC_AUTO_CREATE_USERS='true'", "TESTORAMA_OIDC_ROLES_CLAIM='groups'",
		"TESTORAMA_OIDC_ORG_ROLE_MAP='platform-admin=owner,team-*-dev=developer'", "TESTORAMA_OIDC_DEFAULT_ROLE='developer'",
		"TESTORAMA_OIDC_REQUIRE_CLAIM='testorama-users'", "TESTORAMA_OIDC_TAKEOVER_EXISTING='true'"} {
		if !strings.Contains(envOut, line) {
			t.Fatalf("env export misses %q:\n%s", line, envOut)
		}
	}
	envPlain := string(ExportEnv(on))
	for _, line := range []string{"TESTORAMA_OIDC_AUTO_CREATE_USERS='false'", "TESTORAMA_OIDC_ROLES_CLAIM=''", "TESTORAMA_OIDC_TAKEOVER_EXISTING='false'"} {
		if !strings.Contains(envPlain, line) {
			t.Fatalf("env export (unset) misses %q — every key always, unset included:\n%s", line, envPlain)
		}
	}

	var doc map[string]any
	if err := json.Unmarshal([]byte(ExportJSON(&full)), &doc); err != nil {
		t.Fatalf("JSON export: %v", err)
	}
	oidcObj, _ := doc["auth"].(map[string]any)["oidc"].(map[string]any)
	for k, want := range map[string]any{"auto_create_users": true, "default_role": "developer", "takeover_existing": true,
		"roles_claim": "groups", "org_role_map": "platform-admin=owner,team-*-dev=developer", "require_claim": "testorama-users"} {
		if got, ok := oidcObj[k]; !ok || got != want {
			t.Fatalf("JSON export (all set) %s = %v (%T), want %v", k, got, got, want)
		}
	}
	if err := json.Unmarshal([]byte(ExportJSON(on)), &doc); err != nil {
		t.Fatalf("JSON export: %v", err)
	}
	oidcObj, _ = doc["auth"].(map[string]any)["oidc"].(map[string]any)
	for k, want := range map[string]any{"auto_create_users": false, "default_role": "viewer", "takeover_existing": false} {
		if got, ok := oidcObj[k]; !ok || got != want {
			t.Fatalf("JSON export (unset) %s = %v, want %v", k, got, want)
		}
	}
	for _, k := range []string{"roles_claim", "org_role_map", "require_claim"} {
		if _, ok := oidcObj[k]; ok {
			t.Fatalf("JSON export prints the optional key %s unset", k)
		}
	}

	// The import preview: one line per key (M18b).
	diff := DiffSummary(&Snapshot{Eff: on}, &Snapshot{Eff: &full})
	want := []string{"auth.oidc_auto_create_users: false → true", "auth.oidc_roles_claim:  → groups",
		"auth.oidc_org_role_map:  → platform-admin=owner,team-*-dev=developer", "auth.oidc_default_role: viewer → developer",
		"auth.oidc_require_claim:  → testorama-users", "auth.oidc_takeover_existing: false → true"}
	joined := strings.Join(diff, "\n")
	for _, w := range want {
		if !strings.Contains(joined, w) {
			t.Fatalf("DiffSummary misses %q:\n%s", w, joined)
		}
	}
}
