// The interactive create lane (openspec add-defect-issues): the composer
// dialog's "Create issue" button files SYNCHRONOUSLY — the triager wants
// the link back in the response, and unlike the queue's create-on-
// transition (where a tracker outage is visible job status, never a
// failed triage action) this is an explicit human action whose failure
// is theirs to see. Renders live in the caller (the composer engine in
// internal/triage); this method files through the SAME cached client
// lane the queue uses (shared rate pacing + netguard posture) and
// records the link-back mapping so webhook-IN keeps resolving the issue.
//
// Marker law + double-create guard live HERE (not in the HTTP handler) so
// no caller can bypass them: the authoritative marker is always the
// body's trailing token, and one (tracker, defect) never has two creates
// in flight or a second create after a mapping exists.
package tracker

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/burgdev/testorama/internal/triage"
)

// Sentinels the handler maps to 409s (nothing was filed).
var (
	ErrIssueExists    = errors.New("an issue is already linked for this defect on this tracker")
	ErrCreateQueued   = errors.New("a create for this defect is already queued on this tracker")
	ErrCreateInFlight = errors.New("a create for this defect is already in flight on this tracker")
)

// syncCreating serializes the sync lane per (tracker, defect): a double
// click must not file two issues (the queue's pending-job unique index
// does not cover this lane).
var syncCreating sync.Map

// EnsureMarker enforces the marker law: the body's TRAILING token is this
// defect's exact marker. Presence anywhere is not enough — untrusted text
// rendered earlier in the body can carry the genuine marker followed by a
// forged one naming another defect, and DefectFromMarker takes the LAST
// marker (adoption hijack). Same rule as triage.LinkTemplate.Render.
func EnsureMarker(body, defectID string) string {
	marker := triage.MarkerPrefix + defectID + " -->"
	if strings.HasSuffix(strings.TrimRight(body, " \t\r\n"), marker) {
		return body
	}
	if strings.TrimSpace(body) != "" {
		body = strings.TrimRight(body, " \t\r\n") + "\n\n"
	}
	return body + marker
}

// CreateIssueSync files one issue now and records the tracker_issues
// mapping. The marker is appended here (EnsureMarker). A mapping-store
// failure after a successful create is logged, never returned: the issue
// EXISTS on the tracker, so reporting the call failed would be a lie.
// The mapping write is detached from the request context — a client that
// hangs up while the tracker call is in flight must not leave an issue
// with no mapping (the retry would file a duplicate).
func (p *Plane) CreateIssueSync(ctx context.Context, def *Def, projectID, defectID, title, body string) (key, url string, err error) {
	lock := def.Name + "\x00" + defectID
	if _, busy := syncCreating.LoadOrStore(lock, struct{}{}); busy {
		return "", "", ErrCreateInFlight
	}
	defer syncCreating.Delete(lock)
	// Re-check under the lock: a create that finished between the
	// handler's gate and this point already has its mapping.
	if l, lerr := p.store.LinkByDefect(ctx, def.Name, defectID); lerr != nil {
		return "", "", lerr
	} else if l != nil {
		return "", "", ErrIssueExists
	}
	if p.createInFlight(ctx, def.Name, defectID) {
		return "", "", ErrCreateQueued
	}
	key, url, err = p.clientFor(def).CreateIssue(ctx, title, EnsureMarker(body, defectID), def.Labels)
	if err != nil {
		return "", "", err
	}
	if _, serr := p.store.SaveLink(context.WithoutCancel(ctx), &IssueLink{
		ProjectID: projectID, Tracker: def.Name, DefectID: defectID,
		IssueKey: key, IssueURL: url, State: "open",
	}); serr != nil {
		p.log.Error("tracker sync create: link-back mapping failed (issue exists on the tracker)",
			"tracker", def.Name, "defect", defectID, "issue", key, "err", serr.Error())
	}
	return key, url, nil
}
