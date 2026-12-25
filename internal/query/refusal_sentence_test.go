package query

import (
	"regexp"
	"testing"
)

// TestFilterRefusalSentences pins the two sentence forms the web's inline
// refusal line reads (`lib/errorText.ts`, openspec simplify-filter-field, R6):
// the bar's host hands it the server's message as plain text.
func TestFilterRefusalSentences(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ filter, code, form string }{
		{"status==nope", "bad-filter", `^malformed filter: .+ at position \d+$`},
		{"(status==open", "bad-filter", `^malformed filter: .+ at position \d+$`},
		{"flavor==salty", "unknown-field", `^unknown filter field "flavor"$`},
	} {
		_, _, aerr := CompileDefectFilter(tc.filter)
		if aerr == nil || aerr.Status != 400 || aerr.Code != tc.code {
			t.Fatalf("%q: want 400 %s, got %v", tc.filter, tc.code, aerr)
		}
		if !regexp.MustCompile(tc.form).MatchString(aerr.Message) {
			t.Errorf("%q: the sentence %q lost its form %s", tc.filter, aerr.Message, tc.form)
		}
	}
}
