package tracker

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/triage"
)

func sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySignature(t *testing.T) {
	t.Parallel()
	body := []byte(`{"action":"closed"}`)
	if !VerifySignature("sec", sign("sec", body), body) {
		t.Fatal("valid signature rejected")
	}
	if VerifySignature("sec", sign("other", body), body) {
		t.Fatal("wrong secret accepted")
	}
	if VerifySignature("sec", "sha256=deadbeef", body) {
		t.Fatal("garbage hex accepted")
	}
	if VerifySignature("sec", "md5=abc", body) {
		t.Fatal("wrong scheme accepted")
	}
	if VerifySignature("", sign("sec", body), body) {
		t.Fatal("empty secret accepted")
	}
	if VerifySignature("sec", "", body) {
		t.Fatal("empty header accepted")
	}
	// Tampered body: same signature must not verify.
	if VerifySignature("sec", sign("sec", body), append(body, '}')) {
		t.Fatal("tampered body accepted")
	}
}

func TestParseGitHubKinds(t *testing.T) {
	t.Parallel()
	closed, err := ParseGitHub([]byte(`{"action":"closed","issue":{"number":42,"state":"closed","body":"see <!-- testorama-defect:abc123 -->"}}`))
	if err != nil || closed.Kind != "state" || closed.IssueState != "closed" || closed.IssueKey != "42" {
		t.Fatalf("closed: %+v %v", closed, err)
	}
	if DefectFromMarker(closed.Body) != "abc123" {
		t.Fatalf("marker: %q", DefectFromMarker(closed.Body))
	}
	reopened, _ := ParseGitHub([]byte(`{"action":"reopened","issue":{"number":42,"state":"open"}}`))
	if reopened.Kind != "state" || reopened.IssueState != "reopened" {
		t.Fatalf("reopened normalizes to the action name: %+v", reopened)
	}
	comment, _ := ParseGitHub([]byte(`{"action":"created","issue":{"number":42,"state":"open"},"comment":{"body":"looks fixed"}}`))
	if comment.Kind != "comment" || comment.Comment != "looks fixed" {
		t.Fatalf("comment: %+v", comment)
	}
	other, _ := ParseGitHub([]byte(`{"action":"labeled","issue":{"number":42,"state":"open"}}`))
	if other.Kind != "other" {
		t.Fatalf("labeled: %+v", other)
	}
	if _, err := ParseGitHub([]byte(`{"action":"closed"}`)); err == nil {
		t.Fatal("missing issue number must fail")
	}
}

func TestParseJiraKinds(t *testing.T) {
	t.Parallel()
	updated, err := ParseJira([]byte(`{
		"webhookEvent":"jira:issue_updated","issue_event_type_name":"issue_generic",
		"issue":{"key":"QA-7","fields":{"summary":"s","description":"d","status":{"name":"In Review"}}},
		"changelog":{"items":[{"field":"status","fromString":"Open","toString":"Done"}]}}`))
	if err != nil || updated.Kind != "state" || updated.IssueState != "done" {
		t.Fatalf("updated: %+v %v", updated, err)
	}
	comment, _ := ParseJira([]byte(`{
		"webhookEvent":"comment_created",
		"issue":{"key":"QA-7","fields":{"status":{"name":"Done"}}},
		"comment":{"body":"ship it"}}`))
	if comment.Kind != "comment" || comment.Comment != "ship it" {
		t.Fatalf("comment: %+v", comment)
	}
	noStatus, _ := ParseJira([]byte(`{
		"webhookEvent":"jira:issue_updated",
		"issue":{"key":"QA-7","fields":{"summary":"renamed"}}}`))
	if noStatus.Kind != "other" {
		t.Fatalf("non-status update: %+v", noStatus)
	}
}

func TestMarkerRegex(t *testing.T) {
	t.Parallel()
	body := "Some issue text\n" + triage.MarkerPrefix + "0a1b2c -->\nfooter"
	if got := DefectFromMarker(body); got != "0a1b2c" {
		t.Fatalf("marker extraction: %q", got)
	}
	if got := DefectFromMarker("no marker here"); got != "" {
		t.Fatalf("no marker: %q", got)
	}
	// The marker text itself must not leak into JSON payloads weirdly.
	if strings.Contains(toJSON(t, DefectFromMarker(body)), "marker") {
		t.Fatal("unexpected payload")
	}
}

// TestMarkerLastMatchWins: adoption resolves on the LAST marker — the one
// RenderIssue appends at the end of the body. An earlier forged marker
// (untrusted defect text quoted into a template) must never redirect
// adoption away from the real defect.
func TestMarkerLastMatchWins(t *testing.T) {
	t.Parallel()
	forgedThenReal := "noise " + triage.MarkerPrefix + "evil01 --> middle\n" +
		triage.MarkerPrefix + "real02 -->"
	if got := DefectFromMarker(forgedThenReal); got != "real02" {
		t.Fatalf("last marker must win, got %q", got)
	}
	// Whitespace tolerance unchanged (regex allows spaces before -->).
	spaced := triage.MarkerPrefix + "real02  -->"
	if got := DefectFromMarker(spaced); got != "real02" {
		t.Fatalf("spaced marker: %q", got)
	}
	// A single (forged) marker is still the only adoption signal available —
	// render-time exactness (RenderIssue) is what guarantees the real one.
	if got := DefectFromMarker(triage.MarkerPrefix + "only01 -->"); got != "only01" {
		t.Fatalf("single marker: %q", got)
	}
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	raw, _ := json.Marshal(v)
	return string(raw)
}
