package main

// config_test.go — the credential strictness table: every key parsed,
// every malformed shape refused loudly (a typo must never read as
// "poster off"), defaults, and the per-project override resolution.

import (
	"errors"
	"strings"
	"testing"
)

func baseVals() map[string]string {
	return map[string]string{
		"api_url":      "http://127.0.0.1:8080",
		"api_key":      "tor_k",
		"github_token": "ghs_x",
	}
}

func TestConfigDefaults(t *testing.T) {
	s, err := parseSettings("ci-feedback", baseVals())
	if err != nil {
		t.Fatal(err)
	}
	if !s.Enabled || s.Unstable != unstableNeutral || s.MaxTransportAttempts != defaultMaxTransportAttempts {
		t.Fatalf("defaults wrong: %+v", s)
	}
	if s.GitHubAPIURL != defaultGitHubAPIURL || s.GitLabAPIURL != defaultGitLabAPIURL {
		t.Fatalf("api urls wrong: %s %s", s.GitHubAPIURL, s.GitLabAPIURL)
	}
	if s.GitHubCheckName != "testorama" || s.GitLabStatusName != "testorama" {
		t.Fatalf("surface names wrong: %s %s", s.GitHubCheckName, s.GitLabStatusName)
	}
	if !s.anyTargetOn() {
		t.Fatal("github token alone must arm a target")
	}
}

func TestConfigStrictnessTable(t *testing.T) {
	cases := []struct {
		name string
		set  func(m map[string]string)
		want string // "" = must parse
	}{
		{name: "unknown key", set: func(m map[string]string) { m["github_tokn"] = "x" },
			want: `unknown key "github_tokn"`},
		{name: "missing api_url", set: func(m map[string]string) { delete(m, "api_url") },
			want: "api_url is required"},
		{name: "api_url not http", set: func(m map[string]string) { m["api_url"] = "ftp://x" },
			want: "must be an http(s) URL"},
		{name: "api_url trailing slash trimmed", set: func(m map[string]string) { m["api_url"] = "http://x/" }, want: ""},
		{name: "missing api_key", set: func(m map[string]string) { delete(m, "api_key") },
			want: "api_key is required"},
		{name: "no CI target", set: func(m map[string]string) { delete(m, "github_token") },
			want: "no CI target configured"},
		{name: "gitlab token alone arms", set: func(m map[string]string) {
			delete(m, "github_token")
			m["gitlab_token"] = "glpat_x"
		}, want: ""},
		{name: "github_api_url not http", set: func(m map[string]string) { m["github_api_url"] = "github.com" },
			want: "must be an http(s) URL"},
		{name: "check name empty", set: func(m map[string]string) { m["github_check_name"] = " " },
			want: "must not be empty"},
		{name: "check name control char", set: func(m map[string]string) { m["gitlab_status_name"] = "a\nb" },
			want: "control character"},
		{name: "unstable bogus", set: func(m map[string]string) { m["unstable"] = "maybe" },
			want: "want neutral, success or failure"},
		{name: "unstable ok", set: func(m map[string]string) { m["unstable"] = "Failure" }, want: ""},
		{name: "attempts zero", set: func(m map[string]string) { m["max_transport_attempts"] = "0" },
			want: "out of range"},
		{name: "attempts huge", set: func(m map[string]string) { m["max_transport_attempts"] = "999" },
			want: "out of range"},
		{name: "enabled bogus", set: func(m map[string]string) { m["enabled"] = "sometimes" },
			want: "want a boolean"},
		{name: "project override malformed key", set: func(m map[string]string) { m["project.payroll"] = "x" },
			want: "must be project.<projectId>.<setting>"},
		{name: "project unknown setting", set: func(m map[string]string) { m["project.payroll.github"] = "x" },
			want: "unknown project setting"},
		{name: "github repo url form", set: func(m map[string]string) { m["project.payroll.github_repo"] = "https://github.com/acme/x" },
			want: "not an owner/name pair"},
		{name: "github repo empty silently unlocks — rejected", set: func(m map[string]string) { m["project.payroll.github_repo"] = "" },
			want: "must not be empty"},
		{name: "github repo whitespace — same rejection", set: func(m map[string]string) { m["project.payroll.github_repo"] = "  " },
			want: "must not be empty"},
		{name: "gitlab project empty silently unlocks — rejected", set: func(m map[string]string) { m["project.payroll.gitlab_project"] = "" },
			want: "must not be empty"},
		{name: "github repo nested", set: func(m map[string]string) { m["project.payroll.github_repo"] = "a/b/c" },
			want: "not an owner/name pair"},
		{name: "github repo ok", set: func(m map[string]string) { m["project.payroll.github_repo"] = "acme/pay-roll_2" }, want: ""},
		{name: "gitlab project traversal", set: func(m map[string]string) { m["project.payroll.gitlab_project"] = "a/../b" },
			want: "invalid path segment"},
		{name: "gitlab project nested ok", set: func(m map[string]string) { m["project.payroll.gitlab_project"] = "acme/group/pay-roll" }, want: ""},
		{name: "project unstable bogus", set: func(m map[string]string) { m["project.payroll.unstable"] = "wat" },
			want: "want neutral, success or failure"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := baseVals()
			c.set(m)
			s, err := parseSettings("ci-feedback", m)
			if c.want == "" {
				if err != nil {
					t.Fatalf("must parse: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("parsed a malformed credential: %+v", s)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q lacks %q", err.Error(), c.want)
			}
		})
	}
}

func TestConfigStrictnessUnwrapsCause(t *testing.T) {
	// One row per wrap site of setGlobal/setProject (nine): the
	// validator's message is the CAUSE on the chain (errors.Unwrap
	// reaches it), not only text inside the box, so a caller can read
	// the cause without parsing; the box keeps the cause's text.
	cases := []struct{ key, val, cause string }{
		{"github_check_name", "", "must not be empty"},
		{"gitlab_status_name", "", "must not be empty"},
		{"unstable", "wat", "want neutral, success or failure"},
		{"max_transport_attempts", "x", "want an integer"},
		{"enabled", "sometimes", "want a boolean"},
		{"project.payroll.enabled", "sometimes", "want a boolean"},
		{"project.payroll.github_repo", "a/b/c", "not an owner/name pair"},
		{"project.payroll.gitlab_project", "a/../b", "invalid path segment"},
		{"project.payroll.unstable", "wat", "want neutral, success or failure"},
	}
	for _, c := range cases {
		t.Run(c.key+"="+c.val, func(t *testing.T) {
			m := baseVals()
			m[c.key] = c.val
			_, err := parseSettings("ci-feedback", m)
			if err == nil {
				t.Fatalf("%s=%q parsed", c.key, c.val)
			}
			cause := errors.Unwrap(err)
			if cause == nil {
				t.Fatalf("%s=%q: the cause is unreachable: the chain ends at the box (%q)", c.key, c.val, err)
			}
			if !strings.Contains(cause.Error(), c.cause) {
				t.Fatalf("%s=%q: cause %q lacks %q", c.key, c.val, cause, c.cause)
			}
			if !strings.Contains(err.Error(), cause.Error()) {
				t.Fatalf("%s=%q: the box %q lost the cause's text %q", c.key, c.val, err, cause)
			}
		})
	}
}

func TestConfigProjectResolution(t *testing.T) {
	m := baseVals()
	m["unstable"] = "neutral"
	m["project.payroll.github_repo"] = "acme/payroll"
	m["project.payroll.unstable"] = "failure"
	m["project.staging.enabled"] = "false"
	s, err := parseSettings("ci-feedback", m)
	if err != nil {
		t.Fatal(err)
	}
	// Inherit: an untouched project keeps the globals.
	e := s.resolve("other")
	if !e.Enabled || e.GitHubRepo != "" || e.Unstable != unstableNeutral {
		t.Fatalf("inherit resolution wrong: %+v", e)
	}
	// Override: payroll pins repo + unstable policy.
	e = s.resolve("payroll")
	if e.GitHubRepo != "acme/payroll" || e.Unstable != unstableFailure {
		t.Fatalf("payroll resolution wrong: %+v", e)
	}
	// Kill switch.
	if e = s.resolve("staging"); e.Enabled {
		t.Fatalf("staging kill switch lost: %+v", e)
	}
	if got := strings.Join(s.sortedProjectIDs(), ","); got != "payroll,staging" {
		t.Fatalf("sortedProjectIDs = %s", got)
	}
}
