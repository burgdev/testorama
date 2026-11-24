// Issue/comment rendering through the shared template engine
// (internal/template): {defect.*}, {testrun.*}, {var.*} namespaces, text
// mode (no percent-encoding — RenderOpts encode=false). The defect marker
// (triage.MarkerPrefix) is mandatory in issue bodies: it is the webhook-IN
// matching primitive for issues humans file through a prefill link, so a
// template that omits it gets it appended (same rule as triage prefills).
package tracker

import (
	"context"
	"strings"

	"github.com/burgdev/testorama/internal/template"
	"github.com/burgdev/testorama/internal/triage"
)

// DefectRef is the defect slice of the render context (loaded hand-SQL —
// the tracker package reads, never writes, core tables).
type DefectRef struct {
	ID          string
	ProjectID   string
	Title       string
	State       string
	Category    string
	Fingerprint string
	Message     string
	Occurrences int64
	// FromState/ToState carry the transition for comment renders ("" on
	// issue creation — the default template renders "created").
	FromState string
	ToState   string
}

// TestRunRef is the testrun slice: the defect's latest occurrence's run
// (may be nil — templates use |default:- for a defect with no runs yet).
type TestRunRef struct {
	ID          string
	Title       string
	ExternalRef string
	URL         string
}

// LoadDefect reads one defect row (nil when absent).
func (s *Store) LoadDefect(ctx context.Context, id string) (*DefectRef, error) {
	row := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT id, project_id, title, state, category, COALESCE(fingerprint,''), COALESCE(message,''), occurrences
		 FROM defects WHERE id = ?`), id)
	var d DefectRef
	err := row.Scan(&d.ID, &d.ProjectID, &d.Title, &d.State, &d.Category, &d.Fingerprint, &d.Message, &d.Occurrences)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// LatestTestRun resolves the run of the defect's newest occurrence (nil
// when the defect has no occurrences).
func (s *Store) LatestTestRun(ctx context.Context, defectID, baseURL string) (*TestRunRef, error) {
	var runID string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT o.testrun_id FROM defect_occurrences o
		 LEFT JOIN test_results r ON r.id = o.result_id
		 JOIN testruns l ON l.id = o.testrun_id
		 WHERE o.defect_id = ? AND o.link_kind = 'match' AND (r.id IS NULL OR r.hidden = 0) AND l.hidden = 0
		 ORDER BY o.created_at DESC LIMIT 1`), defectID).Scan(&runID)
	if err != nil {
		return nil, nil // no occurrence (or pruned) — renders with defaults
	}
	var r TestRunRef
	err = s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT COALESCE(external_ref,''), COALESCE(title,'') FROM testruns WHERE id = ? AND hidden = 0`),
		runID).Scan(&r.ExternalRef, &r.Title)
	if err != nil {
		return nil, nil
	}
	r.ID, r.URL = runID, strings.TrimRight(baseURL, "/")+"/testruns/"+runID
	return &r, nil
}

// defectURL links the issue body back to the defect in the UI.
func defectURL(baseURL, project, defectID string) string {
	return strings.TrimRight(baseURL, "/") + "/projects/" + project + "/defects/" + defectID
}

// BuildContext assembles the engine context for one defect.
func BuildContext(d *DefectRef, run *TestRunRef, vars map[string]string) template.Context {
	defect := map[string]any{
		"id": d.ID, "title": d.Title, "state": d.State, "category": d.Category,
		"fingerprint": d.Fingerprint, "message": d.Message,
		"occurrences": d.Occurrences, "from_state": d.FromState, "to_state": d.ToState,
		"url": defectURL("", d.ProjectID, d.ID), // filled by caller when baseURL known
	}
	runNS := map[string]any{}
	if run != nil {
		runNS = map[string]any{"id": run.ID, "title": run.Title,
			"external_ref": run.ExternalRef, "url": run.URL}
	}
	varNS := make(map[string]any, len(vars))
	for k, v := range vars {
		varNS[k] = v
	}
	return template.Context{"defect": defect, "testrun": runNS, "var": varNS}
}

// RenderText renders one template in text mode; missing placeholders
// resolve empty (reported back for previews).
func RenderText(tpl string, ctx template.Context) (string, []string, error) {
	r, err := template.RenderOpts(tpl, ctx, false)
	if err != nil {
		return "", nil, err
	}
	return r.Text, r.Missing, nil
}

// RenderIssue renders a definition's title+body for one defect. The marker
// is appended when the template left THIS defect's exact marker out (a
// marker naming a different defect never suppresses the append — see the
// check below); an empty/unresolving title falls back to the defect title
// (a tracker never receives a titleless issue). baseURL feeds
// {defect.url}/{testrun.url}.
func RenderIssue(def *Def, d *DefectRef, run *TestRunRef, vars map[string]string, baseURL string) (title, body string, missing []string, err error) {
	ctx := BuildContext(d, run, vars)
	ctx["defect"]["url"] = defectURL(baseURL, d.ProjectID, d.ID)
	title, missing, err = RenderText(def.IssueTitle, ctx)
	if err != nil {
		return "", "", nil, err
	}
	if strings.TrimSpace(title) == "" {
		title = d.Title
	}
	body, missBody, err := RenderText(def.IssueBody, ctx)
	if err != nil {
		return "", "", nil, err
	}
	missing = append(missing, missBody...)
	// EXACT-marker check: the body counts as marked only when it carries
	// this defect's marker. A prefix-only match would let a forged marker
	// (embedded in untrusted defect text — titles and failure messages
	// render into the body) suppress the append and hijack adoption; the
	// appended marker then always wins as the LAST one (DefectFromMarker).
	if !strings.Contains(body, triage.MarkerPrefix+d.ID+" -->") {
		if body != "" {
			body += "\n\n"
		}
		body += triage.MarkerPrefix + d.ID + " -->"
	}
	return title, body, missing, nil
}

// RenderComment renders the transition-comment template.
func RenderComment(def *Def, d *DefectRef, run *TestRunRef, vars map[string]string, baseURL string) (string, error) {
	ctx := BuildContext(d, run, vars)
	ctx["defect"]["url"] = defectURL(baseURL, d.ProjectID, d.ID)
	text, _, err := RenderText(def.CommentTpl, ctx)
	return text, err
}
