// usercontent_test.go — the user-content domain knob (openspec
// add-security-gates task 8.14): the registrable-host grammar, the
// SEPARATION law (the content host must share no registrable domain
// with the app — base_url host and the org-host suffix both refuse a
// same-site "separation", which would leave the cookie-tossing /
// SameSite slip the knob exists to close), and the two spellings
// (env + testorama.toml) with env winning per knob.
package config

import (
	"strings"
	"testing"
)

func TestValidateUserContentDomain(t *testing.T) {
	// Grammar + separation table. baseURL/orgHostSuffix only matter for
	// the separation halves; the grammar rows carry them empty.
	for _, tc := range []struct {
		name                      string
		v, baseURL, orgHostSuffix string
		wantErr                   string
	}{
		{name: "empty is off", v: ""},
		{name: "registrable host", v: "usercontent.example.com"},
		{name: "deep host", v: "content.user.example.io"},
		{name: "single label refused", v: "localhost", wantErr: "registrable domain"},
		{name: "bare TLD refused", v: "test", wantErr: "registrable domain"},
		{name: "scheme refused", v: "https://usercontent.example.com", wantErr: "DNS host"},
		{name: "port refused", v: "usercontent.example.com:8443", wantErr: "DNS host"},
		{name: "path refused", v: "usercontent.example.com/x", wantErr: "DNS host"},
		{name: "uppercase refused", v: "UserContent.Example.com", wantErr: "DNS host"},
		{name: "underscore refused", v: "user_content.example.com", wantErr: "DNS host"},
		{name: "leading hyphen refused", v: "-content.example.com", wantErr: "DNS host"},
		{
			name: "equals the base_url host", v: "app.example.test", baseURL: "https://app.example.test",
			wantErr: "must differ from the base_url host",
		},
		{
			name: "inside the base_url host", v: "cdn.app.example.test", baseURL: "https://app.example.test",
			wantErr: "must differ from the base_url host",
		},
		{
			name: "same host different scheme still refuses", v: "app.example.test", baseURL: "http://app.example.test:8080",
			wantErr: "must differ from the base_url host",
		},
		{
			name: "equals the org-host suffix", v: "testorama.io", orgHostSuffix: "testorama.io",
			wantErr: "org-host suffix",
		},
		{
			name: "inside the org-host suffix", v: "usercontent.testorama.io", orgHostSuffix: "testorama.io",
			wantErr: "org-host suffix",
		},
		{
			// The LAWFUL SaaS shape: a different registrable domain with
			// orgs on a suffix.
			name: "separate registrable domain beside the suffix", v: "usercontent.example.io",
			orgHostSuffix: "testorama.io",
		},
	} {
		err := ValidateUserContentDomain(tc.v, tc.baseURL, tc.orgHostSuffix)
		if tc.wantErr == "" {
			if err != nil {
				t.Errorf("%s: ValidateUserContentDomain(%q, %q, %q) = %v, want nil", tc.name, tc.v, tc.baseURL, tc.orgHostSuffix, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s: ValidateUserContentDomain(%q, %q, %q) = %v, want error naming %q", tc.name, tc.v, tc.baseURL, tc.orgHostSuffix, err, tc.wantErr)
		}
	}
}

func TestUserContentDomainEnv(t *testing.T) {
	t.Setenv("TESTORAMA_USER_CONTENT_DOMAIN", "usercontent.example.test")
	c, err := FromEnvOnly()
	if err != nil {
		t.Fatal(err)
	}
	if c.UserContentDomain != "usercontent.example.test" {
		t.Fatalf("env spelling did not reach the config: %q", c.UserContentDomain)
	}

	t.Setenv("TESTORAMA_USER_CONTENT_DOMAIN", "usercontent.example.test:8443")
	if _, err := FromEnvOnly(); err == nil || !strings.Contains(err.Error(), "TESTORAMA_USER_CONTENT_DOMAIN") {
		t.Fatalf("a malformed domain must fail at boot naming the setting, got %v", err)
	}
}

// TestUserContentDomainFileKey pins the TOML spelling: [server]
// user_content_domain reaches the resolved config with FileSet
// attribution, and env still wins over the file.
func TestUserContentDomainFileKey(t *testing.T) {
	path := writeConfigFile(t, "usercontent.toml", `
[server]
user_content_domain = "usercontent.example.test"
`)
	useConfigFile(t, path)
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if c.UserContentDomain != "usercontent.example.test" {
		t.Fatalf("server.user_content_domain did not reach the resolved config: %q", c.UserContentDomain)
	}
	if !c.FileSet["TESTORAMA_USER_CONTENT_DOMAIN"] {
		t.Fatal("server.user_content_domain not attributed in FileSet")
	}
	// Env beats the file (12-factor layering).
	t.Setenv("TESTORAMA_USER_CONTENT_DOMAIN", "content.other.example.org")
	c, err = FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if c.UserContentDomain != "content.other.example.org" {
		t.Fatal("TESTORAMA_USER_CONTENT_DOMAIN must win over server.user_content_domain")
	}
}
