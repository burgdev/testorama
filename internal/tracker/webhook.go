// Webhook IN: verified tracker events → defect notes/state. Signature
// scheme: HMAC-SHA256 over the RAW body, header X-Hub-Signature-256
// ("sha256=<hex>") — GitHub's native scheme; Jira deployments front it
// through a proxy/automation rule that adds the same header (Atlassian
// itself does not sign). No secret configured → 401 for that tracker (the
// signature IS the auth — the route is public to the key middleware).
//
// Replay safety: (tracker, external event id) is deduped in
// tracker_webhook_events — GitHub's X-GitHub-Delivery is stable across
// redeliveries; Jira events identify by a body hash (identical
// redeliveries dedupe; a genuinely different change carries a different
// changelog). A replay answers 200 {duplicate:true} and applies nothing.
//
// Delivery semantics are at-least-once IN: the seen row is recorded only
// AFTER the apply committed, so a transient failure mid-apply answers 5xx
// and the tracker's retry re-processes the event (marking first would
// swallow it behind duplicate:true). The cost: a crash between apply and
// seen-write — or two racing deliveries of one event — may apply twice;
// state transitions are machine-idempotent and the worst case is a
// duplicated note, mirroring the outbound lane's documented semantics.
package tracker

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/triage"
)

// SignatureHeader is the one header consulted for verification.
const SignatureHeader = "X-Hub-Signature-256"

// VerifySignature checks "sha256=<hex>" HMAC over the raw body in constant
// time. Empty secret/header → false (the caller answers with a distinct 401
// for the no-secret case).
func VerifySignature(secret, header string, body []byte) bool {
	if secret == "" || header == "" {
		return false
	}
	header = strings.TrimSpace(header)
	const prefix = "sha256="
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return false
	}
	given, err := hex.DecodeString(header[len(prefix):])
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(given, mac.Sum(nil))
}

// WebhookEvent is the normalized inbound event.
type WebhookEvent struct {
	Kind       string // "comment" | "state" | "other"
	IssueKey   string
	IssueURL   string
	IssueState string // normalized state key for StateMap (closed|reopened|open|done|…)
	Body       string // issue body (marker matching)
	Comment    string // comment text when Kind == "comment"
}

// markerRe finds the defect marker in an issue body. The id class
// carries underscores: defect ids are dfc_-prefixed grammar ids
// (model.NewID — dfc_ + 26-char ULID body), not the pre-grammar
// 32-hex mints; pure [A-Za-z0-9] stopped at the prefix underscore.
var markerRe = regexp.MustCompile(regexp.QuoteMeta(triage.MarkerPrefix) + `([A-Za-z0-9_]+)` + `\s*-->`)

// DefectFromMarker extracts the defect id from the LAST marker in an
// issue body. RenderIssue appends the authoritative marker at the END of
// the body; anything earlier may be untrusted text (a defect title or
// failure message quoted into the template) — a forged marker naming a
// different defect must never redirect adoption away from the real one.
func DefectFromMarker(body string) string {
	ms := markerRe.FindAllStringSubmatch(body, -1)
	if len(ms) == 0 {
		return ""
	}
	return ms[len(ms)-1][1]
}

// eventID builds the dedupe identity: the delivery header when present
// (github), else a body hash (jira).
func eventID(kind, delivery string, body []byte) string {
	if delivery != "" {
		return kind + ":" + delivery
	}
	sum := sha256.Sum256(body)
	return kind + ":" + hex.EncodeToString(sum[:16])
}

// --- payload parsing --------------------------------------------------------------

// ParseGitHub normalizes a GitHub `issues`/`issue_comment` webhook body.
// Comment events win (an issue_comment payload carries both the comment
// and the issue); state events normalize reopened/closed to the action
// name so StateMap keys stay vocabulary-free ("reopened", not "open").
func ParseGitHub(body []byte) (*WebhookEvent, error) {
	var p struct {
		Action string `json:"action"`
		Issue  struct {
			Number  int    `json:"number"`
			State   string `json:"state"`
			Title   string `json:"title"`
			Body    string `json:"body"`
			HTMLURL string `json:"html_url"`
		} `json:"issue"`
		Comment struct {
			Body string `json:"body"`
		} `json:"comment"`
	}
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("bad github payload: %w", err)
	}
	if p.Issue.Number == 0 {
		return nil, errors.New("github payload carries no issue number")
	}
	ev := &WebhookEvent{IssueKey: fmt.Sprintf("%d", p.Issue.Number),
		IssueURL: p.Issue.HTMLURL, Body: p.Issue.Body, Comment: p.Comment.Body}
	switch {
	case p.Comment.Body != "":
		ev.Kind = "comment"
	case p.Action == "closed", p.Action == "reopened":
		ev.Kind, ev.IssueState = "state", p.Action
	case p.Action == "opened":
		ev.Kind, ev.IssueState = "state", "open"
	default:
		ev.Kind = "other" // assigned/labeled/… — not ours to act on
	}
	return ev, nil
}

// ParseJira normalizes a jira:issue_updated / comment webhook body.
func ParseJira(body []byte) (*WebhookEvent, error) {
	var p struct {
		IssueEventTypeName string `json:"issue_event_type_name"`
		WebhookEvent       string `json:"webhookEvent"`
		Issue              struct {
			Key    string `json:"key"`
			Fields struct {
				Summary     string `json:"summary"`
				Description string `json:"description"`
				Status      struct {
					Name string `json:"name"`
				} `json:"status"`
			} `json:"fields"`
		} `json:"issue"`
		Comment struct {
			Body string `json:"body"`
		} `json:"comment"`
		Changelog struct {
			Items []struct {
				Field    string `json:"field"`
				ToString string `json:"toString"`
			} `json:"items"`
		} `json:"changelog"`
	}
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("bad jira payload: %w", err)
	}
	if p.Issue.Key == "" {
		return nil, errors.New("jira payload carries no issue key")
	}
	ev := &WebhookEvent{IssueKey: p.Issue.Key, Body: p.Issue.Fields.Description,
		Comment: p.Comment.Body}
	// The status change (if any) rides the changelog; toString is the fresh
	// state ("Done", "In Review"…) — that, not fields.status (which may be
	// stale in redeliveries), is the transition signal.
	status := ""
	for _, it := range p.Changelog.Items {
		if it.Field == "status" && it.ToString != "" {
			status = normalizeState(it.ToString)
		}
	}
	switch {
	case p.Comment.Body != "":
		ev.Kind = "comment"
	case status != "":
		ev.Kind, ev.IssueState = "state", status
	default:
		ev.Kind = "other"
	}
	return ev, nil
}

// HandleWebhook runs the IN pipeline: resolve def → verify → dedupe →
// parse → apply → mark seen. It returns (applied, duplicate, apiErr);
// duplicate=true answers 200 {duplicate:true} to keep trackers from
// retry storms. The seen row lands only after a successful apply
// (at-least-once — see the package note above).
func (p *Plane) HandleWebhook(ctx context.Context, trackerName, sigHeader, delivery string, body []byte) (applied bool, duplicate bool, err error) {
	// PUBLIC plane (no principal): the resolution stays name-keyed over
	// the whole instance — trackers.name is a global primary key, so the
	// match is unambiguous, and the HMAC signature over the def's own
	// secret IS the auth (add-audit-followups' per-site ruling: no caller
	// org exists to scope by; the cross-org bound lives in the marker
	// adoption gate below — applyWebhook — and in the job lane's
	// defect-org scoping — runJob).
	def, ok := p.store.Def(ctx, "", trackerName)
	if !ok || !def.Enabled {
		return false, false, notFound("tracker", trackerName)
	}
	if def.WebhookSecret == "" {
		return false, false, &ingest.APIError{Status: 401, Code: "webhook-unauthorized",
			Message:  "tracker " + trackerName + " has no webhook secret configured; refusing unsigned webhooks",
			Guidance: "set webhook_secret in trackers.yaml or TESTORAMA_TRACKER_" + strings.ToUpper(trackerName) + "_WEBHOOK_SECRET"}
	}
	if !VerifySignature(def.WebhookSecret, sigHeader, body) {
		return false, false, &ingest.APIError{Status: 401, Code: "webhook-unauthorized",
			Message: "signature verification failed (X-Hub-Signature-256)"}
	}
	kind := "gh"
	if def.Type == TypeJira {
		kind = "jira"
	}
	eid := eventID(kind, delivery, body)
	seen, err := p.store.WebhookSeen(ctx, def.Name, eid)
	if err != nil {
		return false, false, err
	}
	if seen {
		return false, true, nil
	}

	var ev *WebhookEvent
	if def.Type == TypeJira {
		ev, err = ParseJira(body)
	} else {
		ev, err = ParseGitHub(body)
	}
	if err != nil {
		return false, false, badReq("%v", err)
	}
	applied, _, aerr := p.applyWebhook(ctx, def, ev)
	if aerr != nil {
		// Not marked seen: the sender's retry re-processes (see package
		// note — marking before apply would swallow the event).
		return false, false, aerr
	}
	if serr := p.store.MarkWebhookSeen(ctx, def.Name, eid); serr != nil {
		return applied, false, serr
	}
	return applied, false, nil
}

// applyWebhook maps the normalized event onto the defect plane.
func (p *Plane) applyWebhook(ctx context.Context, def *Def, ev *WebhookEvent) (bool, bool, error) {
	link, err := p.store.LinkByIssue(ctx, def.Name, ev.IssueKey)
	if err != nil {
		return false, false, err
	}
	if link == nil {
		// Unmapped issue: the marker decides (an issue a human filed
		// through a prefill link). No marker → not ours; 200, applied=false
		// (the tracker did nothing wrong).
		defectID := DefectFromMarker(ev.Body)
		if defectID == "" {
			return false, false, nil
		}
		d, derr := p.store.LoadDefect(ctx, defectID)
		if errors.Is(derr, sql.ErrNoRows) {
			return false, false, nil // unknown defect id in a stale marker — ignore
		}
		if derr != nil {
			return false, false, derr
		}
		// ORG GATE (audit-4 residual, add-audit-followups): an API-layer
		// tracker may only adopt defects in its OWN org — without this, a
		// foreign tenant's tracker (valid signature, its own secret) could
		// adopt ANY defect id via a forged marker and then drive its state
		// through the mapped-link lane. File-layer defs (Org "") are the
		// deployment-wide operator layer and adopt across orgs by design.
		// A foreign marker is simply not-ours: 200, applied=false (the
		// tracker did nothing wrong; no oracle for what exists elsewhere).
		if def.Org != "" {
			dorg, dok, oerr := p.store.DefectOrg(ctx, defectID)
			if oerr != nil {
				return false, false, oerr // store failure: fail closed
			}
			if !dok || dorg != def.Org {
				return false, false, nil
			}
		}
		link, err = p.store.SaveLink(ctx, &IssueLink{
			ProjectID: d.ProjectID, Tracker: def.Name, DefectID: d.ID,
			IssueKey: ev.IssueKey, IssueURL: ev.IssueURL, State: ev.IssueState,
		})
		if err != nil {
			return false, false, err
		}
	}

	// ORG GATE on the MAPPED branch (run-9 MED, fix-audit-run9): the
	// link may predate the def. trackers.name is a GLOBAL primary key,
	// released by DeleteAPI/ReplaceAPI — and a foreign org re-registering
	// a released name used to inherit the first org's (tracker,
	// issue_key) mappings, driving TouchLinkState, triage.Transition and
	// defectNote on the FIRST org's defects through a signed delivery
	// (the secret is name-bound, so genuine redeliveries qualify). The
	// opener now takes a dead name's mappings with it (store.DeleteAPI,
	// ReplaceAPI's dropped names); this gate is the defense in depth for
	// whatever survives — pre-fix rows, crash windows, mappings re-added
	// by hand. Same law as the adoption branch above: an API-layer def
	// acts only on its OWN org's defects; a foreign mapping is
	// not-ours — 200 applied=false, no mutation, no oracle. File-layer
	// defs (Org "") stay the deployment-wide operator layer by design.
	// (defect or project gone → !ok → fail closed; a store error
	// propagates and must never be treated as "gone" — ProjectOrg law.)
	if def.Org != "" {
		lorg, lok, oerr := p.store.DefectOrg(ctx, link.DefectID)
		if oerr != nil {
			return false, false, oerr // store failure: fail closed
		}
		if !lok || lorg != def.Org {
			return false, false, nil
		}
	}

	switch ev.Kind {
	case "comment":
		note := fmt.Sprintf("tracker %s: comment on %s: %s", def.Name, ev.IssueKey, firstLine(ev.Comment, 500))
		return true, false, p.defectNote(ctx, def.Name, link, note)
	case "state":
		if err := p.store.TouchLinkState(ctx, def.Name, ev.IssueKey, ev.IssueState); err != nil {
			return false, false, err
		}
		target, mapped := def.StateMap[ev.IssueState]
		if !mapped {
			// A state we don't map (e.g. "in progress") still lands as a note.
			note := fmt.Sprintf("tracker %s: issue %s → %s", def.Name, ev.IssueKey, ev.IssueState)
			return true, false, p.defectNote(ctx, def.Name, link, note)
		}
		d, err := p.store.LoadDefect(ctx, link.DefectID)
		if errors.Is(err, sql.ErrNoRows) {
			return false, false, nil // defect pruned mid-flight — ignore
		}
		if err != nil {
			return false, false, err
		}
		if d.State == target {
			return true, false, nil // already there — idempotent
		}
		note := fmt.Sprintf("tracker %s: issue %s → %s (state map)", def.Name, ev.IssueKey, ev.IssueState)
		if _, terr := p.tri.Transition(ctx, actorTracker(def.Name), link.ProjectID, link.DefectID, target, note); terr != nil {
			// An illegal hop (e.g. issue reopened while defect is new) is a
			// NOTE, not a failure — the webhook did its job.
			return true, false, p.defectNote(ctx, def.Name, link, note+" — transition refused: "+terr.Error())
		}
		return true, false, nil
	}
	return false, false, nil // "other": acknowledged, nothing to apply
}

// normalizeState lowercases + spaces to underscores for map lookups.
func normalizeState(s string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), " ", "_")
}

// actorTracker is the actor grammar for tracker-driven mutations.
func actorTracker(name string) string { return "tracker:" + name }

// defectNote appends a triage action row + a defect.updated outbox event
// (the note surface webhooks write; direct SQL — the triage action log is
// a shared table by design). The outbox id is TIME-ORDERED (ids.NewEvent,
// the id source of every subscribable writer): the notify router tails the
// outbox by id behind the last routed id, so a random id would either
// strand the note or move the cursor past every later event, and the live
// tail waters at the greatest id (fix-outbox-random-id-strand). The triage
// row's id is an entity id and stays random.
func (p *Plane) defectNote(ctx context.Context, trackerName string, link *IssueLink, note string) error {
	now := nowMillis()
	if _, err := p.db.Write.ExecContext(ctx, p.db.Rebind(
		`INSERT INTO triage (id, project_id, defect_id, result_id, actor, note, created_at)
		 VALUES (?, ?, ?, NULL, ?, ?, ?)`),
		ids.New(), link.ProjectID, link.DefectID, actorTracker(trackerName), note, now); err != nil {
		return err
	}
	payload := map[string]any{"defectId": link.DefectID, "change": "tracker", "tracker": trackerName,
		"note": note}
	raw, err := jsonMarshal(payload)
	if err != nil {
		return err
	}
	_, err = p.db.Write.ExecContext(ctx, p.db.Rebind(
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, ?, ?, '', ?, ?, ?)`),
		ids.NewEvent(), triage.EventDefectUpdated, link.ProjectID, actorTracker(trackerName), raw, now)
	return err
}

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

func firstLine(s string, max int) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if len(s) > max {
		cut := max
		for cut > 0 && s[cut-1] >= 0x80 && s[cut-1] < 0xC0 { // don't split a rune
			cut--
		}
		s = s[:cut] + "…"
	}
	return s
}
