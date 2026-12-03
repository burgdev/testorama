package tracker

import (
	"errors"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/triage"
)

func TestParseFileDefsDefaultsAndSecrets(t *testing.T) {
	t.Parallel()
	defs, err := ParseFileDefs([]map[string]any{
		{"name": "gh-main", "type": "github", "repo": "org/repo",
			"token": "ghp_secret", "webhook_secret": "whsec_1"},
	})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	d := defs[0]
	if !d.Locked || d.Origin != "file" {
		t.Fatalf("layering flags: locked=%v origin=%s", d.Locked, d.Origin)
	}
	if d.Token != "ghp_secret" || d.WebhookSecret != "whsec_1" {
		t.Fatal("file layer must accept secrets")
	}
	if d.BaseURL != DefaultGitHubBase {
		t.Fatalf("github base default: %s", d.BaseURL)
	}
	if d.CreateOn != triage.StateKnown {
		t.Fatalf("create_on default: %s", d.CreateOn)
	}
	if d.CloseMap["fixed"] != "closed" || d.StateMap["closed"] != triage.StateFixed {
		t.Fatalf("map defaults: close=%v state=%v", d.CloseMap, d.StateMap)
	}
	if d.TimeoutMS != DefaultTimeoutMS || d.RatePerMin != DefaultRatePerMin {
		t.Fatalf("knob defaults: %d/%d", d.TimeoutMS, d.RatePerMin)
	}
	if !strings.Contains(d.IssueBody, "{defect.id}") {
		t.Fatalf("default body template: %s", d.IssueBody)
	}
}

func TestParseFileDefsRejectsBad(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		raw  map[string]any
		want string
	}{
		{"dup name", nil, "duplicate"},
		{"unknown key", map[string]any{"name": "x", "type": "github", "repo": "o/r", "bogus": 1}, "unknown key"},
		{"github needs repo", map[string]any{"name": "x", "type": "github"}, "repo"},
		{"jira needs project", map[string]any{"name": "x", "type": "jira", "base_url": "https://j"}, "project"},
		{"jira needs base", map[string]any{"name": "x", "type": "jira", "project": "QA"}, "base_url"},
		{"bad type", map[string]any{"name": "x", "type": "gitlab", "repo": "o/r"}, "github or jira"},
		{"bad template ns", map[string]any{"name": "x", "type": "github", "repo": "o/r",
			"issue_title": "{nope.key}"}, "namespace"},
		{"bad state map target", map[string]any{"name": "x", "type": "github", "repo": "o/r",
			"state_map": map[string]string{"closed": "zapped"}}, "defect state"},
		{"timeout cap", map[string]any{"name": "x", "type": "github", "repo": "o/r",
			"timeout_ms": 999999}, "caps"},
	}
	for _, tc := range cases {
		if tc.raw == nil {
			if _, err := ParseFileDefs([]map[string]any{
				{"name": "dup", "type": "github", "repo": "o/r"},
				{"name": "dup", "type": "github", "repo": "o/r"},
			}); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%s: %v", tc.name, err)
			}
			continue
		}
		if _, err := ParseFileDefs([]map[string]any{tc.raw}); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: %v", tc.name, err)
		}
	}
}

func TestParseBodyDefRefusesSecrets(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"token", "webhook_secret", "password"} {
		_, err := ParseBodyDef(map[string]any{"name": "x", "type": "github", "repo": "o/r", key: "s3cret"})
		apiErr := &ingest.APIError{}
		if ok := errors.As(err, &apiErr); !ok || apiErr.Status != 400 { // ParseBodyDef answers the typed error bare
			t.Fatalf("%s: want 400 APIError, got %v", key, err)
		}
		if !strings.Contains(apiErr.Message, "secret") || !strings.Contains(apiErr.Guidance, "TESTORAMA_TRACKER") {
			t.Fatalf("%s: message %q / guidance %q", key, apiErr.Message, apiErr.Guidance)
		}
	}
}

func TestViewRedactsSecrets(t *testing.T) {
	t.Parallel()
	d, err := ParseFileDefs([]map[string]any{{"name": "gh", "type": "github", "repo": "o/r", "token": "t"}})
	if err != nil {
		t.Fatal(err)
	}
	v := d[0].View()
	if !v.HasToken || v.HasWebhookSecret {
		t.Fatalf("has flags: %+v", v)
	}
	if v.Projects == nil || v.Labels == nil {
		t.Fatal("nil-slice hygiene: lists must render as []")
	}
}

func TestAppliesTo(t *testing.T) {
	t.Parallel()
	d := Def{Projects: []string{"acme"}}
	if !d.AppliesTo("acme") || d.AppliesTo("other") {
		t.Fatal("allowlist")
	}
	empty := Def{}
	if !empty.AppliesTo("anything") {
		t.Fatal("empty allowlist = all projects")
	}
}

func TestEnvKeyMapping(t *testing.T) {
	t.Parallel()
	if got := envKey("gh-main", envTokenSuffix); got != "TESTORAMA_TRACKER_GH_MAIN_TOKEN" {
		t.Fatalf("env key: %s", got)
	}
	if got := envKey("Jira Ops", envWebhookSuffix); got != "TESTORAMA_TRACKER_JIRA_OPS_WEBHOOK_SECRET" {
		t.Fatalf("env key: %s", got)
	}
}

// TestBaseURLSchemeGate (catch-up review #4 F2): validate() is the one
// gate BOTH layers parse through, so non-http(s) base_urls must refuse
// identically from trackers.yaml entries and API bodies — the same
// http(s)-only family the link-template scheme gate enforces.
func TestBaseURLSchemeGate(t *testing.T) {
	t.Parallel()
	good := []string{
		"https://jira.example.com",             // canonical https
		"http://jira.internal:8080",            // plain http, on-prem port
		"https://gh.enterprise.example/api/v3", // path suffix is fine
	}
	for _, base := range good {
		for _, path := range []string{"file", "api"} {
			var err error
			if path == "file" {
				_, err = ParseFileDefs([]map[string]any{
					{"name": "jira-1", "type": "jira", "project": "QA", "base_url": base}})
			} else {
				_, err = ParseBodyDef(map[string]any{
					"name": "jira-1", "type": "jira", "project": "QA", "base_url": base})
			}
			if err != nil {
				t.Errorf("%s layer accepted nothing — %q must pass: %v", path, base, err)
			}
		}
	}
	bad := []string{
		"javascript:alert(1)",   // script scheme
		"data:text/plain,boom",  // data scheme
		"ftp://files.example/x", // other network scheme
		"file:///etc/hostname",  // local file scheme
		"//jira.example.com",    // protocol-relative (schemeless)
		"https://",              // scheme but no host
	}
	for _, base := range bad {
		for _, path := range []string{"file", "api"} {
			var err error
			if path == "file" {
				_, err = ParseFileDefs([]map[string]any{
					{"name": "jira-1", "type": "jira", "project": "QA", "base_url": base}})
			} else {
				_, err = ParseBodyDef(map[string]any{
					"name": "jira-1", "type": "jira", "project": "QA", "base_url": base})
			}
			if err == nil {
				t.Errorf("%s layer accepted %q — must refuse", path, base)
				continue
			}
			var be *BadBaseURLError
			if !errors.As(err, &be) {
				t.Errorf("%s layer: %q refusal is %T, want *BadBaseURLError", path, base, err)
				continue
			}
			if be.Tracker != "jira-1" || !strings.Contains(err.Error(), "http(s)") {
				t.Errorf("%s layer: error %q must name the def and the http(s) rule", path, err)
			}
		}
	}
}

// TestBaseURLSchemeGateGithubExplicit: github base_url defaults to
// https, but an EXPLICIT base_url gets the identical gate — the check
// runs post-ApplyDefaults on the effective URL either way.
func TestBaseURLSchemeGateGithubExplicit(t *testing.T) {
	t.Parallel()
	if _, err := ParseBodyDef(map[string]any{
		"name": "gh", "type": "github", "repo": "o/r", "base_url": "//gh.enterprise"}); err == nil {
		t.Fatal("schemeless explicit github base_url accepted")
	}
	// no base_url → the https default must keep passing the gate
	defs, err := ParseFileDefs([]map[string]any{{"name": "gh", "type": "github", "repo": "o/r"}})
	if err != nil {
		t.Fatalf("default github base must pass the gate: %v", err)
	}
	if err := defs[0].validate(); err != nil { // idempotent on re-validate
		t.Fatalf("re-validate: %v", err)
	}
}
