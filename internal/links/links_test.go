// Unit battery for the links store (openspec add-defect-typed-links):
// the URL parse table moved with the parse (github/gitlab/custom/refuse
// — the store derives tracker+ref on issue-type adds), plus the store
// + registry batteries in the package twin below.
package links

import (
	"strings"
	"testing"
)

func TestParseIssueURL(t *testing.T) {
	table := []struct {
		url          string
		tracker, ref string
		wantErr      bool
	}{
		{"https://github.com/acme/app/issues/142", "github", "acme/app#142", false},
		{"https://github.com/acme/app/issues/142#issuecomment-99", "github", "acme/app#142", false},
		{"http://github.com/acme/app/issues/7/", "github", "acme/app#7", false},
		{"https://gitlab.com/group/proj/-/issues/7", "gitlab", "group/proj#7", false},
		{"https://gitlab.com/acme/app/issues/9", "gitlab", "acme/app#9", false},
		{"https://gitlab.com/g/sub/team/repo/-/issues/31", "gitlab", "g/sub/team/repo#31", false},
		{"https://github.com/acme/app/pull/5", "custom", "", false},
		{"https://github.com/acme/app", "custom", "", false},
		{"https://github.com/acme/app/issues/notanumber", "custom", "", false},
		{"https://mygit.example/acme/app/-/issues/4", "custom", "", false}, // self-hosted: unknowable
		{"https://jira.example/browse/QA-123", "custom", "", false},
		// Adversarial edges (review): shapes that must NOT mint a ref.
		{"https://github.com/acme/app/issues/+5", "custom", "", false}, // Atoi accepts "+5"
		{"https://github.com/acme/app/issues/-5", "custom", "", false},
		{"https://github.com/acme/app/issues/\u0665", "custom", "", false}, // arabic-indic digit
		{"https://github.com/acme/app/issues/\uff15", "custom", "", false}, // fullwidth digit
		{"https://github.com/x/issues/5", "custom", "", false},             // no repo segment
		{"https://github.com/a/b/c/issues/5", "custom", "", false},         // not a github shape
		{"https://github.com/acme//issues/5", "custom", "", false},         // empty segment
		{"https://github.com/acme/app/issues/99999999999999", "custom", "", false},
		{"https://GitHub.COM/acme/app/issues/3", "github", "acme/app#3", false},
		{"https://github.com:8443/acme/app/issues/3", "github", "acme/app#3", false}, // port tolerated (same host)
		{"https://github.com@evil.example/acme/app/issues/3", "", "", true},          // userinfo refused
		{"https://user:pw@github.com/acme/app/issues/3", "", "", true},               // credentials never stored
		{"https://github.com.evil.example/acme/app/issues/3", "custom", "", false},
		{"https://githu\u0062.com.evil.example/acme/app/issues/3", "custom", "", false},
		{"https://g\u0456thub.com/acme/app/issues/3", "custom", "", false}, // cyrillic i homoglyph
		{"https://github.com./acme/app/issues/3", "custom", "", false},
		{"javascript:alert(1)", "", "", true},
		{"ftp://example.com/x", "", "", true},
		{"not a url", "", "", true},
		{"", "", "", true},
		{strings.Repeat("https://x.example/", 200) + "y", "", "", true}, // over-cap
	}
	for i, row := range table {
		tracker, ref, err := ParseIssueURL(row.url)
		if row.wantErr {
			if err == nil {
				t.Errorf("[%d] %q: expected refuse, got %s/%s", i, row.url, tracker, ref)
			}
			continue
		}
		if err != nil {
			t.Errorf("[%d] %q: %v", i, row.url, err)
			continue
		}
		if tracker != row.tracker || ref != row.ref {
			t.Errorf("[%d] %q: got %s/%s want %s/%s", i, row.url, tracker, ref, row.tracker, row.ref)
		}
	}
}
