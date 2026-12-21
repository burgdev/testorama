package auth

import (
	"net/http"
	"sort"
	"strings"
)

// RouteKind tells the middleware how a route's project is resolved.
type RouteKind int

const (
	// KindProject: project is the {project} path segment.
	KindProject RouteKind = iota
	// KindUploadStatus: project resolved by DB lookup of the batch id
	// (unknown batches pass through — the handler's own 404 answers).
	KindUploadStatus
	// KindEvents: SSE stream — project comes from ?topics=project.<id>.
	KindEvents
	// KindSuggest: project from the ?project= query param when present.
	KindSuggest
	// KindProjectList: GET /api/v1/projects — the handler filters the list
	// to the principal's projects (trivial, display-only handler change).
	KindProjectList
	// KindGlobal: no project context (admin surface) — scope check only.
	KindGlobal
	// KindOrgGov: the ORG-GOVERNANCE plane (add-rbac-model) — members,
	// groups, org-role writes. Users/groups routes: the check is
	// plane-pure (Principal.GovGrants) — content scopes, stars included,
	// never open membership management; instance-admin carries the
	// global user-operations lane; queries org-scope through the stamp.
	KindOrgGov
	// KindSelf: the principal IS the resource (own prefs — add-project-
	// properties "settings:self" semantics): authenticated requests pass
	// without a scope check; the handler binds every read/write to the
	// caller's own row, so nothing beyond self-service is reachable.
	KindSelf
	// KindCapability: unguessable-id path (exports) — scope check only.
	KindCapability
	// KindPublic: no auth at all (liveness probe).
	KindPublic
)

// Route is one protected endpoint: the required scope plus how its project
// resolves. This table IS the enforcement surface — handlers never
// scope-check (spec 08: single middleware enforcement).
type Route struct {
	Method string
	Scope  Scope
	Kind   RouteKind
}

// routeSpec matches path segments: literals or "{name}" params.
type routeSpec struct {
	segs   []string // literal segment or "{project}"/"{testRun}"/"{id}"
	method string
	route  Route
}

// param names used in segs.
const (
	pProject = "{project}"
	pID      = "{id}"
)

// specs mirrors the mounted ServeMux patterns (server.go routes(),
// routesQuery, routesLive, routesAdmin). Unknown /api/v1 paths deny by
// default; unknown /files refs fall to the capability rule.
var specs = buildSpecs()

func buildSpecs() []routeSpec {
	spSegs := func(method string, scope Scope, kind RouteKind, segs []string) routeSpec {
		return routeSpec{method: method, segs: segs, route: Route{Method: method, Scope: scope, Kind: kind}}
	}
	sp := func(method string, scope Scope, kind RouteKind, segs ...string) routeSpec {
		return spSegs(method, scope, kind, segs)
	}
	api := []string{"api", "v1"}
	proj := func(rest ...string) []string {
		return append(append(append([]string{}, api...), "projects", pProject), rest...)
	}
	testRun := func(rest ...string) []string {
		return append(append(proj(), "testruns", "{testRun}"), rest...)
	}
	return []routeSpec{
		sp(http.MethodGet, Scope{}, KindPublic, "api", "v1", "health"),

		spSegs(http.MethodPost, Scope{"results", "write"}, KindProject, proj("testruns")), // CI lane: create testRun by external_ref
		spSegs(http.MethodGet, Scope{"testruns", "read"}, KindProject, proj("testruns")),
		spSegs(http.MethodGet, Scope{"testruns", "read"}, KindProject, testRun()),
		spSegs(http.MethodPost, Scope{"results", "write"}, KindProject, testRun("uploads")),
		// Landed-hash probe (add-chunked-uploads B5-02): the resume seam
		// rides the uploader plane — results:write like the batches it
		// resumes (a read-shaped route scoped to the pushing identity).
		spSegs(http.MethodPost, Scope{"results", "write"}, KindProject, testRun("uploads", "landed")),
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, testRun("results")),
		spSegs(http.MethodPost, Scope{"results", "write"}, KindProject, testRun("results")),
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, testRun("results", "tree")),                    // grouped results tree (add-ui-refactor)
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, testRun("results", "{result}", "attachments")), // result attachment listing (add-ui-complete)

		// Run-level artifacts (openspec add-run-artifacts): the Allure-3
		// globals plane — global errors + global attachments at the RUN
		// level. Writes ride results:write (the CI key that uploads
		// results registers its crash globals — the testo lane); reads
		// ride results:read like the result-attachment surfaces (the
		// handlers add the org/run-visibility boundaries).
		spSegs(http.MethodPost, Scope{"results", "write"}, KindProject, testRun("artifacts")),
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, testRun("artifacts")),
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, testRun("artifacts", pID)),
		// per-result document API (openspec add-offline-report task 1):
		// the synthesized document + attachment bytes — same plane and scope
		// as the listing route; the handlers add the run-visibility boundary.
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, testRun("results", "{result}", "document")),
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, testRun("results", "{result}", "attachments", "{hash}")),
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, testRun("compare")),        // run-pairing compare (add-report-v3 C3)
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, testRun("failure-groups")), // failure-reason census (analytics §2/§4b — the Failures tab)
		spSegs(http.MethodPost, Scope{"results", "write"}, KindProject, testRun("finish")),       // agent finishes its CI testRun
		spSegs(http.MethodPost, Scope{"testruns", "write"}, KindProject, testRun("close")),       // management: finished → closed
		spSegs(http.MethodDelete, Scope{"testruns", "write"}, KindProject, testRun("storage")),
		spSegs(http.MethodPost, Scope{"results", "write"}, KindProject, testRun("heartbeat")), // agent liveness
		// Upload lease begin/refresh (openspec add-upload-lease): the
		// uploader handshake rides the ingest write plane like the batches
		// it guards — results:write, not a scope of its own.
		spSegs(http.MethodPost, Scope{"results", "write"}, KindProject, testRun("upload-lease")),
		spSegs(http.MethodGet, Scope{"testruns", "read"}, KindProject, testRun("report")), // report viewer status (add-reports)

		// Deletion & hiding (openspec add-deletion-hiding): run/result
		// actions need testruns:hide (the maintainer+admin bundles; a
		// viewer/editor key must not rewrite history), case actions
		// testcases:hide (the editor+ bundles — a case is a triage object).
		// DELETE aliases are the same scopes: delete = hide + purge intent.
		spSegs(http.MethodPost, Scope{"testruns", "hide"}, KindProject, testRun("hide")),
		spSegs(http.MethodPost, Scope{"testruns", "hide"}, KindProject, testRun("unhide")),
		spSegs(http.MethodDelete, Scope{"testruns", "hide"}, KindProject, testRun()),
		spSegs(http.MethodPost, Scope{"testruns", "hide"}, KindProject, testRun("results", "{result}", "hide")),
		spSegs(http.MethodPost, Scope{"testruns", "hide"}, KindProject, testRun("results", "{result}", "unhide")),
		spSegs(http.MethodDelete, Scope{"testruns", "hide"}, KindProject, testRun("results", "{result}")),
		spSegs(http.MethodPost, Scope{"testcases", "hide"}, KindProject, proj("testcases", "{case}", "hide")),
		spSegs(http.MethodPost, Scope{"testcases", "hide"}, KindProject, proj("testcases", "{case}", "unhide")),
		spSegs(http.MethodDelete, Scope{"testcases", "hide"}, KindProject, proj("testcases", "{case}")),

		// Retention pin rung (add-storage-analytics-retention): pin/unpin
		// are run-lifecycle management — the testruns:write lane (the same
		// scope as close), not the hide bundle: a pin changes retention
		// policy for the run, not its visibility or history.
		spSegs(http.MethodPost, Scope{"testruns", "write"}, KindProject, testRun("pin")),
		spSegs(http.MethodPost, Scope{"testruns", "write"}, KindProject, testRun("unpin")),

		// report view settings (report-integration slice 2): the default
		// group_by for the test-selection hierarchy — reads ride testruns:read
		// (viewer), writes need testruns:write (project management)
		spSegs(http.MethodGet, Scope{"testruns", "read"}, KindProject, proj("report", "settings")),
		spSegs(http.MethodPut, Scope{"testruns", "write"}, KindProject, proj("report", "settings")),
		spSegs(http.MethodPost, Scope{"results", "write"}, KindProject, proj("uploads")),

		// remote-import plane (add-remote-import D3/D5): the server-side URL
		// pull, its job status and the client-side report-snapshot upload all
		// carry imports:write — a CI-plane surface (a viewer wildcard must
		// never reach it: imports trigger server-side fetches with
		// server-held credentials). {ref} in the URL is the testRun's
		// external ref; the status route's {id} is the job id.
		spSegs(http.MethodPost, Scope{"imports", "write"}, KindProject, testRun("remote-import")),
		spSegs(http.MethodGet, Scope{"imports", "write"}, KindProject, testRun("remote-import", pID)),
		spSegs(http.MethodPost, Scope{"imports", "write"}, KindProject, testRun("remote-import", "snapshot")),
		// Project-scoped identity lane (openspec add-remote-import-identity):
		// the caller names no run — the ref resolves by tier during the
		// import, so ownership binds by project only. Same CI-plane scope.
		spSegs(http.MethodPost, Scope{"imports", "write"}, KindProject, proj("remote-import")),
		spSegs(http.MethodGet, Scope{"imports", "write"}, KindProject, proj("remote-import", pID)),

		// tus resumable-upload plane (add-tus-uploads): the whole protocol
		// mount — creation, per-upload HEAD/PATCH/DELETE, OPTIONS discovery
		// — carries the testruns:write scope. It is an upload plane: even
		// HEAD (offset queries mid-resume) is a write-session operation, and
		// viewer keys must not resume or probe another session's upload.
		// The {id} here is the server-issued tus id (one opaque segment —
		// the server wrapper rejects anything but server-shaped ids before
		// tusd's filestore ever joins it into a path).
		spSegs(http.MethodPost, Scope{"testruns", "write"}, KindProject, testRun("attachments", "upload")),
		spSegs(http.MethodHead, Scope{"testruns", "write"}, KindProject, testRun("attachments", "upload", pID)),
		spSegs(http.MethodPatch, Scope{"testruns", "write"}, KindProject, testRun("attachments", "upload", pID)),
		spSegs(http.MethodDelete, Scope{"testruns", "write"}, KindProject, testRun("attachments", "upload", pID)),
		spSegs(http.MethodOptions, Scope{"testruns", "write"}, KindProject, testRun("attachments", "upload")),
		spSegs(http.MethodOptions, Scope{"testruns", "write"}, KindProject, testRun("attachments", "upload", pID)),

		spSegs(http.MethodGet, Scope{"testcases", "read"}, KindProject, proj("testcases")),
		// TRUE STATUS TOTALS (openspec add-web-scale): the cases view's
		// counts histogram — the list's own read scope, its own route
		spSegs(http.MethodGet, Scope{"testcases", "read"}, KindProject, proj("testcases", "counters")),
		spSegs(http.MethodGet, Scope{"testcases", "read"}, KindProject, proj("testcases", "{case}", "results")),
		// the autolink resolver (openspec fix-case-view task 3b): serves the
		// case-comment chips — rides the case read bundle (viewer+)
		spSegs(http.MethodGet, Scope{"testcases", "read"}, KindProject, proj("resolve")),
		spSegs(http.MethodGet, Scope{"properties", "read"}, KindProject, proj("properties")),
		spSegs(http.MethodGet, Scope{"facets", "read"}, KindProject, proj("facets")),

		// metric history (add-metric-history slice 1): registry/series read
		// by the viewer wildcard (read:* covers metrics:read); settings and
		// chart preferences need the explicit write scope.
		spSegs(http.MethodGet, Scope{"metrics", "read"}, KindProject, proj("metrics")),
		spSegs(http.MethodGet, Scope{"metrics", "read"}, KindProject, proj("metrics", "settings")),
		spSegs(http.MethodPut, Scope{"metrics", "write"}, KindProject, proj("metrics", "settings")),
		spSegs(http.MethodGet, Scope{"metrics", "read"}, KindProject, proj("metrics", "series")),
		spSegs(http.MethodGet, Scope{"metrics", "read"}, KindProject, proj("metrics", "{name}", "chart")),
		spSegs(http.MethodPut, Scope{"metrics", "write"}, KindProject, proj("metrics", "{name}", "chart")),

		// state snapshots (add-state-snapshots): export reads the project's
		// full human state (triager scale — read:* covers it); import
		// rewrites it (admin scale — mint an explicit snapshots:write key).
		spSegs(http.MethodGet, Scope{"snapshots", "read"}, KindProject, proj("snapshot")),
		spSegs(http.MethodPost, Scope{"snapshots", "write"}, KindProject, proj("snapshot", "import")),

		// triage surface (spec 12) — triager role: read:* + defects:write +
		// triage:write + mutes:write; viewer covers the reads via read:*
		spSegs(http.MethodGet, Scope{"triage", "read"}, KindProject, proj("triage", "queue")),
		spSegs(http.MethodPost, Scope{"triage", "write"}, KindProject, proj("triage", "queue", "bulk")),
		// detail-v2 subject surfaces (add-defect-view-refactoring V2-B1..B3):
		// the suggestion detail (root-cause twin + anchor), its occurrence
		// feed and its activity feed ride the queue's read scope; the mute
		// activity feed rides the mutes read plane (the same scope
		// GET /mutes carries — viewer+ via read:*).
		spSegs(http.MethodGet, Scope{"triage", "read"}, KindProject, proj("triage", "queue", "{id}")),
		// The lifecycle verbs (fix-suggestion-lifecycle): the row's PATCH
		// and the dismiss/reopen pair ride triage:write (triager+), the
		// same plane the confirm carries.
		spSegs(http.MethodPatch, Scope{"triage", "write"}, KindProject, proj("triage", "queue", "{id}")),
		spSegs(http.MethodPost, Scope{"triage", "write"}, KindProject, proj("triage", "queue", "{id}", "confirm")),
		spSegs(http.MethodPost, Scope{"triage", "write"}, KindProject, proj("triage", "queue", "{id}", "dismiss")),
		spSegs(http.MethodPost, Scope{"triage", "write"}, KindProject, proj("triage", "queue", "{id}", "reopen")),
		spSegs(http.MethodGet, Scope{"triage", "read"}, KindProject, proj("triage", "queue", "{id}", "occurrences")),
		spSegs(http.MethodGet, Scope{"triage", "read"}, KindProject, proj("triage", "queue", "{id}", "activity")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("defects")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("defects", "bulk")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", "{id}")),
		// S0 defect-view surfaces (add-defect-view-refactoring): reads ride
		// defects:read (viewer+ via read:*), the PATCH/merge writes ride
		// defects:write (developer+) - the content-plane law, no admin-ish
		// special casing. The literal /defects/timeline (batched sparkline
		// source) sits beside resolution-policy; both would also fall
		// through to {id} with the same scope, the literal keeps the table
		// honest.
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", "timeline")),
		spSegs(http.MethodPatch, Scope{"defects", "write"}, KindProject, proj("defects", "{id}")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "merge")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", "{id}", "occurrences")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", "{id}", "timeline")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", "{id}", "activity")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", "{id}", "compare")),
		// D0 defect-view reads (add-defect-view-refactoring R1): the
		// pattern preview is a POST that writes nothing (the "Check on
		// server" layer rides the read plane — viewer+ via read:*), and
		// case-runs is the grouped compare rail's read. Both keep the
		// content-plane law: no admin-ish special casing.
		spSegs(http.MethodPost, Scope{"defects", "read"}, KindProject, proj("defects", "{id}", "pattern", "preview")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", "{id}", "case-runs")),
		// The fingerprint registry (fix-suggestion-lifecycle): readers see
		// the Signature tab's claim list; the remove verb (the split) is a
		// triager write on the defect plane.
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", "{id}", "fingerprints")),
		spSegs(http.MethodDelete, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "fingerprints", "{fingerprint}")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "transition")),
		// resolution policies (add-resolution-policies): the effective
		// read rides the defects plane (readers see the provenance);
		// the per-defect override is a triager write. The GLOBAL policy
		// lives on the admin settings surface (triage/resolution-policy).
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", "resolution-policy")),
		spSegs(http.MethodPut, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "resolution-policy")),
		spSegs(http.MethodDelete, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "resolution-policy")),
		sp(http.MethodGet, Scope{"settings", "read"}, KindGlobal, "api", "v1", "admin", "triage", "resolution-policy"),
		sp(http.MethodPut, Scope{"settings", "write"}, KindGlobal, "api", "v1", "admin", "triage", "resolution-policy"),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "links")),
		spSegs(http.MethodDelete, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "links", "{case}")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "scopes")),
		spSegs(http.MethodDelete, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "scopes", "{sid}")),
		// pattern overrides (add-triage-signature-ux): the editable
		// match pattern — same defect-management scale as the rest of the
		// defect plane (defects:write; triager role).
		spSegs(http.MethodPut, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "pattern")),
		spSegs(http.MethodDelete, Scope{"defects", "write"}, KindProject, proj("defects", "{id}", "pattern")),
		// custom patterns (add-custom-patterns): the tier-0 authoring
		// surface — triage role (defects:write; the triager authors
		// routing rules). The preview is POST but write-free (the same
		// "Check on server" shape the defect pattern preview carries).
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("custom-patterns")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("custom-patterns")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("custom-patterns", "preview")),
		// plugin rules (add-plugin-supplied-rules, R-R6 and R-R10): the two
		// human verbs ride defects:write like the authoring surface; the
		// opt-in read rides defects:read and is listed BEFORE the {id} read
		// (the defects/timeline precedent: ResolveRoute takes the first
		// match and {id} would take the literal); the opt-in write rides
		// plugins:write AT THE PROJECT PLANE — the project admin's flat
		// wildcard grants it there and no other project role carries it
		// (REVIEW ROUND 1, Q-R3). The plugin-id segment is the pID token
		// (ResolveRoute treats only its listed tokens as params: FIX 9c).
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("custom-patterns", pID, "accept")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("custom-patterns", pID, "revoke")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("custom-patterns", "plugin-opt-ins")),
		spSegs(http.MethodPut, Scope{"plugins", "write"}, KindProject, proj("custom-patterns", "plugin-opt-ins", pID)),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("custom-patterns", "{id}")),
		spSegs(http.MethodPatch, Scope{"defects", "write"}, KindProject, proj("custom-patterns", "{id}")),
		spSegs(http.MethodDelete, Scope{"defects", "write"}, KindProject, proj("custom-patterns", "{id}")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("custom-patterns", "{id}", "backfill")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("custom-patterns", "{id}", "backfill")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("custom-patterns", "{id}", "backfill", "cancel")),
		// the manual secondary defect links (add-custom-patterns §7):
		// a second defect on a result by hand — triage role, audited.
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("results", "{id}", "defects")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("results", "{id}", "defects")),
		spSegs(http.MethodDelete, Scope{"defects", "write"}, KindProject, proj("results", "{id}", "defects", "{defect}")),
		spSegs(http.MethodGet, Scope{"mutes", "read"}, KindProject, proj("mutes")),
		spSegs(http.MethodPost, Scope{"mutes", "write"}, KindProject, proj("mutes")),
		spSegs(http.MethodDelete, Scope{"mutes", "write"}, KindProject, proj("mutes", "{id}")),
		spSegs(http.MethodGet, Scope{"mutes", "read"}, KindProject, proj("mutes", "{id}", "activity")),

		// requirements & traceability (add-requirements-traceability):
		// reads ride read:* (viewer); writes need requirements:write (mint
		// explicitly — same posture as tracker/snapshots scopes; no default
		// role carries them yet). The named-sources surface (add-settings-ux
		// G1-G3) registers BEFORE the {id} shapes — ResolveRoute matches
		// specs in order, and "sources" must not satisfy {id}.
		spSegs(http.MethodGet, Scope{"requirements", "read"}, KindProject, proj("requirements")),
		spSegs(http.MethodPost, Scope{"requirements", "write"}, KindProject, proj("requirements")),
		spSegs(http.MethodGet, Scope{"requirements", "read"}, KindProject, proj("requirements", "sources")),
		spSegs(http.MethodPost, Scope{"requirements", "write"}, KindProject, proj("requirements", "sources")),
		spSegs(http.MethodPatch, Scope{"requirements", "write"}, KindProject, proj("requirements", "sources", pID)),
		spSegs(http.MethodDelete, Scope{"requirements", "write"}, KindProject, proj("requirements", "sources", pID)),
		spSegs(http.MethodPost, Scope{"requirements", "write"}, KindProject, proj("requirements", "sources", pID, "hide")),
		spSegs(http.MethodPost, Scope{"requirements", "write"}, KindProject, proj("requirements", "sources", pID, "unhide")),
		spSegs(http.MethodGet, Scope{"requirements", "read"}, KindProject, proj("requirements", "config")),
		spSegs(http.MethodPut, Scope{"requirements", "write"}, KindProject, proj("requirements", "config")),
		spSegs(http.MethodGet, Scope{"requirements", "read"}, KindProject, proj("requirements", "matrix")),
		spSegs(http.MethodGet, Scope{"requirements", "read"}, KindProject, proj("requirements", "scan-notes")),
		spSegs(http.MethodGet, Scope{"requirements", "read"}, KindProject, proj("requirements", "{id}")),
		spSegs(http.MethodPatch, Scope{"requirements", "write"}, KindProject, proj("requirements", "{id}")),
		spSegs(http.MethodDelete, Scope{"requirements", "write"}, KindProject, proj("requirements", "{id}")),
		spSegs(http.MethodPost, Scope{"requirements", "write"}, KindProject, proj("requirements", "{id}", "links")),
		spSegs(http.MethodDelete, Scope{"requirements", "write"}, KindProject, proj("requirements", "{id}", "links", "{case}")),
		spSegs(http.MethodGet, Scope{"links", "read"}, KindProject, proj("links")),
		spSegs(http.MethodGet, Scope{"links", "read"}, KindProject, proj("testcases", "{case}", "prefill")),

		// case collaboration (openspec add-case-collaboration): reads
		// ride read:* (viewer — comments/members/changelog are case-plane
		// reads, not the admin audit surface); writes need comments:write
		// (the editor bundle — editor+ roles comment; membership rides the
		// same bundle). Attachment bytes ride comments:read like the
		// listing they hang off.
		spSegs(http.MethodGet, Scope{"comments", "read"}, KindProject, proj("testcases", "{case}", "comments")),
		spSegs(http.MethodPost, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "comments")),
		spSegs(http.MethodPatch, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "comments", "{id}")),
		spSegs(http.MethodDelete, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "comments", "{id}")),
		spSegs(http.MethodGet, Scope{"comments", "read"}, KindProject, proj("testcases", "{case}", "comments", "{id}", "attachments", "{hash}")),
		spSegs(http.MethodGet, Scope{"comments", "read"}, KindProject, proj("testcases", "{case}", "members")),
		spSegs(http.MethodPut, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "members", "{user}")),
		spSegs(http.MethodDelete, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "members", "{user}")),
		spSegs(http.MethodGet, Scope{"comments", "read"}, KindProject, proj("testcases", "{case}", "changelog")),
		// Case descriptions (fix-case-description-routes): the same
		// case-collaboration bundle — the description is collaborative
		// triage content. Reads testcases:read (viewer via read:*);
		// the manual edit and the reset are comments:write (editor+ —
		// the same audience that comments a case edits its description).
		spSegs(http.MethodGet, Scope{"testcases", "read"}, KindProject, proj("testcases", "{case}", "description")),
		spSegs(http.MethodPut, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "description")),
		spSegs(http.MethodPost, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "description", "reset")),

		spSegs(http.MethodGet, Scope{"filters", "read"}, KindProject, proj("filters")),
		spSegs(http.MethodPost, Scope{"filters", "write"}, KindProject, proj("filters")),
		spSegs(http.MethodGet, Scope{"filters", "read"}, KindProject, proj("filters", "{fid}")),
		spSegs(http.MethodPut, Scope{"filters", "write"}, KindProject, proj("filters", "{fid}")),
		spSegs(http.MethodDelete, Scope{"filters", "write"}, KindProject, proj("filters", "{fid}")),

		// custom dashboards (openspec add-dashboards, slice 1): reads ride
		// read:* (viewer); writes carry dashboards:write (the editor bundle,
		// same lane as filters:write — personal dashboards for everyone who
		// can save a filter; project dashboards are maintainer-gated at the
		// service seam). The widget-data plane is a READ surface (POST body,
		// batched queries).
		spSegs(http.MethodGet, Scope{"dashboards", "read"}, KindProject, proj("dashboards")),
		spSegs(http.MethodPost, Scope{"dashboards", "write"}, KindProject, proj("dashboards")),
		spSegs(http.MethodGet, Scope{"dashboards", "read"}, KindProject, proj("dashboards", "templates")),
		spSegs(http.MethodPost, Scope{"dashboards", "read"}, KindProject, proj("dashboards", "data")),
		spSegs(http.MethodGet, Scope{"dashboards", "read"}, KindProject, proj("dashboards", "{id}")),
		spSegs(http.MethodPut, Scope{"dashboards", "write"}, KindProject, proj("dashboards", "{id}")),
		spSegs(http.MethodDelete, Scope{"dashboards", "write"}, KindProject, proj("dashboards", "{id}")),

		// project schedules (openspec add-scheduling): reads ride read:*
		// (viewer); writes carry schedules:write — the MAINTAINER bundle
		// (a schedule fires server-side fetches with server-held
		// credentials on its own cadence — the imports:write sensitivity,
		// not an editor-plane save). Enable/disable are writes.
		spSegs(http.MethodGet, Scope{"schedules", "read"}, KindProject, proj("schedules")),
		spSegs(http.MethodPost, Scope{"schedules", "write"}, KindProject, proj("schedules")),
		spSegs(http.MethodGet, Scope{"schedules", "read"}, KindProject, proj("schedules", "{id}")),
		spSegs(http.MethodPut, Scope{"schedules", "write"}, KindProject, proj("schedules", "{id}")),
		spSegs(http.MethodDelete, Scope{"schedules", "write"}, KindProject, proj("schedules", "{id}")),
		spSegs(http.MethodPost, Scope{"schedules", "write"}, KindProject, proj("schedules", "{id}", "enable")),
		spSegs(http.MethodPost, Scope{"schedules", "write"}, KindProject, proj("schedules", "{id}", "disable")),

		// The project repository pair (openspec add-project-git-link, design
		// §4): the pair rides the project ROW, never the KV ladder — one
		// PUT to set (the pair judged by internal/repo, R0 to R13), one
		// DELETE to clear. Scope project-settings:write, KindProject, the
		// settings class (never projects:write, the admin plane's create
		// lane); registered ahead of the settings shapes below.
		spSegs(http.MethodPut, Scope{"project-settings", "write"}, KindProject, proj("repo")),
		spSegs(http.MethodDelete, Scope{"project-settings", "write"}, KindProject, proj("repo")),

		// project settings plane (add-project-properties): the surface the
		// requirements config started, generalized — project KV properties,
		// the label-kind registry, filter groups, project template vars,
		// effective-settings resolution and the versioned export/import.
		// project-settings is a PROJECT resource (not the admin settings
		// table): reads ride read:* for viewers; writes need an explicit
		// project-settings:write key (mint one — no default role carries it).
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("settings")),
		spSegs(http.MethodPut, Scope{"project-settings", "write"}, KindProject, proj("settings")),
		spSegs(http.MethodDelete, Scope{"project-settings", "write"}, KindProject, proj("settings", "{key}")),
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("settings", "label-kinds")),
		spSegs(http.MethodPut, Scope{"project-settings", "write"}, KindProject, proj("settings", "label-kinds", "{kind}")),
		spSegs(http.MethodDelete, Scope{"project-settings", "write"}, KindProject, proj("settings", "label-kinds", "{kind}")),
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("settings", "filter-groups")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("settings", "filter-groups")),
		spSegs(http.MethodPatch, Scope{"project-settings", "write"}, KindProject, proj("settings", "filter-groups", "{id}")),
		spSegs(http.MethodDelete, Scope{"project-settings", "write"}, KindProject, proj("settings", "filter-groups", "{id}")),
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("settings", "effective")),
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("settings", "export")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("settings", "import")),

		// The detection policy's two reads (openspec add-policy-picker
		// D5/D6): the effective policy with per-field provenance, and the
		// candidates a plane may name (the one detector read OUTSIDE the
		// authorship filter — what the PLANE may name, metadata only).
		// Settings reads: project-settings:read (viewer-reachable via
		// read:*), the scope GET /settings rides.
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("detection-policy")),
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("detection-policy", "candidates")),

		// gate policy (openspec add-quality-gates): a project setting —
		// reads ride project-settings:read (read:* for viewers), writes
		// the explicit project-settings:write class (maintainer bundle).
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("gates")),
		spSegs(http.MethodPut, Scope{"project-settings", "write"}, KindProject, proj("gates")),
		spSegs(http.MethodDelete, Scope{"project-settings", "write"}, KindProject, proj("gates")),

		// Milestones + typed-dimension registry (openspec add-analytics-
		// foundations §1/§4): reads ride the CONTENT plane — milestone
		// entities/census on testruns:read (they organize runs), the
		// registry on properties:read, the re-derive PREVIEW on
		// project-settings:read (a POST that writes nothing — the
		// dashboards/data + defects/pattern-preview precedent) — all
		// read:* for viewers. Writes (entity CRUD, merge, assign/clear,
		// the audited re-derive apply, registry overrides and the scan)
		// carry project-settings:write: milestones are project-management
		// entities on the maintainer lane, and the combobox's
		// create+assign flow needs one coherent write scope. The org
		// admin stays content-blind (403) on all of it. The literal
		// re-derive shapes register BEFORE the {id} family — ResolveRoute
		// matches specs in order, and "re-derive" must not satisfy {id}.
		spSegs(http.MethodGet, Scope{"testruns", "read"}, KindProject, proj("milestones")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("milestones")),
		// Milestone source rules (analytics S4c): the project plane's own
		// adds + inherited globals with hide state. Reads ride the content
		// plane like every milestone read; writes (add/update/delete/
		// hide/unhide — project-management config) carry the settings
		// write scope like every milestone write. The literal "sources"
		// shapes register BEFORE the {id} family — same ordering law as
		// re-derive above (ResolveRoute matches specs in order).
		spSegs(http.MethodGet, Scope{"testruns", "read"}, KindProject, proj("milestones", "sources")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("milestones", "sources")),
		spSegs(http.MethodPost, Scope{"project-settings", "read"}, KindProject, proj("milestones", "re-derive", "preview")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("milestones", "re-derive")),
		spSegs(http.MethodGet, Scope{"testruns", "read"}, KindProject, proj("milestones", pID)),
		spSegs(http.MethodPatch, Scope{"project-settings", "write"}, KindProject, proj("milestones", pID)),
		spSegs(http.MethodDelete, Scope{"project-settings", "write"}, KindProject, proj("milestones", pID)),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("milestones", pID, "merge")),
		spSegs(http.MethodGet, Scope{"testruns", "read"}, KindProject, proj("milestones", pID, "cases")),
		spSegs(http.MethodPatch, Scope{"project-settings", "write"}, KindProject, proj("milestones", "sources", pID)),
		spSegs(http.MethodDelete, Scope{"project-settings", "write"}, KindProject, proj("milestones", "sources", pID)),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("milestones", "sources", pID, "hide")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("milestones", "sources", pID, "unhide")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, testRun("milestone")),
		spSegs(http.MethodGet, Scope{"properties", "read"}, KindProject, proj("property-keys")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("property-keys", "scan")),
		spSegs(http.MethodPut, Scope{"project-settings", "write"}, KindProject, proj("property-keys", "{key}", "type")),
		spSegs(http.MethodPut, Scope{"project-settings", "write"}, KindProject, proj("property-keys", "{key}", "visibility")),
		spSegs(http.MethodPut, Scope{"project-settings", "write"}, KindProject, proj("settings", "label-kinds", "{kind}", "type")),

		// grouping presets (fix-dashboards-grouping): the saved-filter
		// plane applied to grouping favorites/templates — reads ride the
		// filters:read scope (the picker fetches them like saved filters),
		// writes filters:write (personal favorites; project templates are
		// maintainer-gated in the service seam, not the scope).
		spSegs(http.MethodGet, Scope{"filters", "read"}, KindProject, proj("grouping-presets")),
		spSegs(http.MethodPost, Scope{"filters", "write"}, KindProject, proj("grouping-presets")),
		spSegs(http.MethodPatch, Scope{"filters", "write"}, KindProject, proj("grouping-presets", pID)),
		spSegs(http.MethodDelete, Scope{"filters", "write"}, KindProject, proj("grouping-presets", pID)),

		// JS detector authoring (openspec add-js-detector-runtime task 9,
		// Zone D): the authoring lifecycle hangs off the VANTAGE project.
		// Writes ride project-settings:write — the maintainer+ FLOOR (the
		// org admin is content-blind there, never developer/triage); the
		// tier narrows inside the handler through the domain's authorship
		// check (org tier: the owner only; space tier: an unfiltered space
		// admin). Reads ride project-settings:read (viewer-reachable via
		// read:*); the handler scopes listings to what the caller could
		// author. The preview and activate verbs are POSTs under the same
		// write scope (the preview executes author code in the sandbox and
		// is rate-limited; activation re-checks authorship and notifies).
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("detectors")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("detectors")),
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("detectors", pID)),
		spSegs(http.MethodPatch, Scope{"project-settings", "write"}, KindProject, proj("detectors", pID)),
		spSegs(http.MethodDelete, Scope{"project-settings", "write"}, KindProject, proj("detectors", pID)),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("detectors", pID, "drafts")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("detectors", pID, "preview")),
		spSegs(http.MethodPost, Scope{"project-settings", "write"}, KindProject, proj("detectors", pID, "activate")),

		// results-tree group_by options (registry-backed; the query plane's
		// helper for the tree tabs — viewer-readable like the tree itself).
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, proj("results", "group-by")),
		// settings-derived grouping tabs (add-grouping-settings): the tab
		// list every report surface renders — viewer-readable like the tree.
		spSegs(http.MethodGet, Scope{"results", "read"}, KindProject, proj("results", "groupings")),

		// project template vars ({var.*} project scope over the global
		// config surface; the global lane above stays admin-scoped).
		spSegs(http.MethodGet, Scope{"project-settings", "read"}, KindProject, proj("config", "vars")),
		spSegs(http.MethodPut, Scope{"project-settings", "write"}, KindProject, proj("config", "vars")),
		spSegs(http.MethodDelete, Scope{"project-settings", "write"}, KindProject, proj("config", "vars", "{name}")),

		// global-plane settings export/import (add-project-properties): the
		// global plane IS the admin surface — same scopes as /settings.
		sp(http.MethodGet, Scope{"settings", "read"}, KindGlobal, "api", "v1", "settings", "export"),
		sp(http.MethodPost, Scope{"settings", "write"}, KindGlobal, "api", "v1", "settings", "import"),

		// user plane: per-principal prefs, "settings:self" semantics — the
		// principal IS the resource (KindSelf skips the scope check; the
		// handler binds every read/write to the caller's own row).
		sp(http.MethodGet, Scope{}, KindSelf, "api", "v1", "me", "prefs"),
		sp(http.MethodPut, Scope{}, KindSelf, "api", "v1", "me", "prefs"),
		sp(http.MethodDelete, Scope{}, KindSelf, "api", "v1", "me", "prefs"),
		sp(http.MethodDelete, Scope{}, KindSelf, "api", "v1", "me", "prefs", "{key}"),
		sp(http.MethodGet, Scope{}, KindSelf, "api", "v1", "me", "prefs", "export"),
		sp(http.MethodPost, Scope{}, KindSelf, "api", "v1", "me", "prefs", "import"),
		// nav badges (add-ux-overhaul G6): the me plane's aggregate read —
		// KindSelf like the prefs surface; the handler runs its own project
		// isolation (AllowedProject + the no-leak 404) because the self
		// lane carries no {project} segment for the middleware to gate.
		sp(http.MethodGet, Scope{}, KindSelf, "api", "v1", "me", "nav-badges"),

		// notification subscriptions — self plane (add-notifications):
		// notify:self semantics (the prefs precedent — the principal is the
		// resource; handlers bind every row to user:<caller>). channels
		// registers BEFORE the {id} shapes: ResolveRoute matches specs in
		// order and "channels" would otherwise satisfy {id}.
		sp(http.MethodGet, Scope{}, KindSelf, "api", "v1", "me", "notifications"),
		sp(http.MethodPost, Scope{}, KindSelf, "api", "v1", "me", "notifications"),
		sp(http.MethodGet, Scope{}, KindSelf, "api", "v1", "me", "notifications", "channels"),
		sp(http.MethodGet, Scope{}, KindSelf, "api", "v1", "me", "notifications", pID),
		sp(http.MethodPut, Scope{}, KindSelf, "api", "v1", "me", "notifications", pID),
		sp(http.MethodDelete, Scope{}, KindSelf, "api", "v1", "me", "notifications", pID),
		// notification subscriptions — admin manage plane: any audience,
		// other people's addresses — explicit notify:read / notify:write
		// keys (read:* never unlocks it; notify is an admin resource).
		sp(http.MethodGet, Scope{"notify", "read"}, KindGlobal, "api", "v1", "notifications"),
		sp(http.MethodPost, Scope{"notify", "write"}, KindGlobal, "api", "v1", "notifications"),
		sp(http.MethodGet, Scope{"notify", "read"}, KindGlobal, "api", "v1", "notifications", pID),
		sp(http.MethodPut, Scope{"notify", "write"}, KindGlobal, "api", "v1", "notifications", pID),
		sp(http.MethodDelete, Scope{"notify", "write"}, KindGlobal, "api", "v1", "notifications", pID),

		// user management (add-user-management): login is PUBLIC to the
		// scope middleware (the handler self-guards: dedicated per-IP login
		// limiter, bcrypt check, one honest 401 — the tracker-webhook
		// precedent for mount-public routes). The me-plane and session
		// self-service are KindSelf (the principal IS the resource); the
		// management surface is admin-scoped — users/groups are admin
		// resources, read:* never unlocks them (scope.go adminResources).
		sp(http.MethodPost, Scope{}, KindPublic, "api", "v1", "auth", "login"),
		// OIDC single sign-on (add-mcp-oidc): the browser-facing flow on
		// the login plane — start (302 to the issuer), callback (302 back
		// to the SPA with an httpOnly session cookie) and the cookie→
		// bearer claim (the SPA fills its Bearer slot after SSO). All
		// KindPublic like auth/login: self-guarded by the SAME per-IP
		// login limiter, and inert (503) unless the operator configured
		// an issuer — OIDC is OFF by default.
		sp(http.MethodGet, Scope{}, KindPublic, "api", "v1", "auth", "oidc", "status"),
		sp(http.MethodGet, Scope{}, KindPublic, "api", "v1", "auth", "oidc", "login"),
		sp(http.MethodGet, Scope{}, KindPublic, "api", "v1", "auth", "oidc", "callback"),
		sp(http.MethodPost, Scope{}, KindPublic, "api", "v1", "auth", "oidc", "session"),
		sp(http.MethodGet, Scope{}, KindSelf, "api", "v1", "me"),
		sp(http.MethodPut, Scope{}, KindSelf, "api", "v1", "me", "password"),
		// personal access tokens (PAT slice): me-plane key minting capped at
		// the caller's own effective scopes at mint time — KindSelf like the
		// rest of the me plane (the handler binds every row to the caller).
		sp(http.MethodPost, Scope{}, KindSelf, "api", "v1", "me", "tokens"),
		sp(http.MethodGet, Scope{}, KindSelf, "api", "v1", "me", "tokens"),
		sp(http.MethodDelete, Scope{}, KindSelf, "api", "v1", "me", "tokens", pID),
		sp(http.MethodGet, Scope{}, KindSelf, "api", "v1", "auth", "sessions"),
		sp(http.MethodDelete, Scope{}, KindSelf, "api", "v1", "auth", "sessions", pID),
		sp(http.MethodPost, Scope{}, KindSelf, "api", "v1", "auth", "logout"),
		sp(http.MethodPost, Scope{"users", "write"}, KindOrgGov, "api", "v1", "admin", "users"),
		sp(http.MethodGet, Scope{"users", "read"}, KindOrgGov, "api", "v1", "admin", "users"),
		sp(http.MethodGet, Scope{"users", "read"}, KindOrgGov, "api", "v1", "admin", "users", pID),
		sp(http.MethodPut, Scope{"users", "write"}, KindOrgGov, "api", "v1", "admin", "users", pID),
		sp(http.MethodDelete, Scope{"users", "write"}, KindOrgGov, "api", "v1", "admin", "users", pID),
		// {project} names the assigned project — captured but unused for a
		// governance route; the literal spelling keeps the surface readable.
		sp(http.MethodPut, Scope{"users", "write"}, KindOrgGov, "api", "v1", "admin", "users", pID, "roles", pProject),
		sp(http.MethodDelete, Scope{"users", "write"}, KindOrgGov, "api", "v1", "admin", "users", pID, "roles", pProject),
		// org-role write (add-rbac-model): the membership seam — the
		// handler enforces the escalation ladder (only owners assign
		// admins/owners; org admins assign ≤ maintainer; the instance
		// plane assigns anything, every write audited).
		sp(http.MethodPut, Scope{"users", "write"}, KindOrgGov, "api", "v1", "admin", "users", pID, "org-role"),
		sp(http.MethodPost, Scope{"groups", "write"}, KindOrgGov, "api", "v1", "admin", "groups"),
		sp(http.MethodGet, Scope{"groups", "read"}, KindOrgGov, "api", "v1", "admin", "groups"),
		sp(http.MethodGet, Scope{"groups", "read"}, KindOrgGov, "api", "v1", "admin", "groups", pID),
		sp(http.MethodPut, Scope{"groups", "write"}, KindOrgGov, "api", "v1", "admin", "groups", pID),
		sp(http.MethodDelete, Scope{"groups", "write"}, KindOrgGov, "api", "v1", "admin", "groups", pID),
		sp(http.MethodPost, Scope{"groups", "write"}, KindOrgGov, "api", "v1", "admin", "groups", pID, "members", "{member}"),
		sp(http.MethodDelete, Scope{"groups", "write"}, KindOrgGov, "api", "v1", "admin", "groups", pID, "members", "{member}"),
		sp(http.MethodPut, Scope{"groups", "write"}, KindOrgGov, "api", "v1", "admin", "groups", pID, "roles", pProject),
		sp(http.MethodDelete, Scope{"groups", "write"}, KindOrgGov, "api", "v1", "admin", "groups", pID, "roles", pProject),

		// Spaces (openspec add-spaces): single-level project containers —
		// CRUD + membership on the admin plane (spaces:read|write,
		// admin-bundled — read:* never unlocks them, scope.go
		// adminResources). Assign/unassign move a project between the
		// root and exactly one space; the space-role lanes mirror the
		// 00019 project-role lanes (group + user). The space settings KV
		// is the middle plane of the effective-settings resolution.
		sp(http.MethodPost, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "spaces"),
		sp(http.MethodGet, Scope{"spaces", "read"}, KindGlobal, "api", "v1", "admin", "spaces"),
		sp(http.MethodGet, Scope{"spaces", "read"}, KindGlobal, "api", "v1", "admin", "spaces", pID),
		sp(http.MethodPut, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "spaces", pID),
		sp(http.MethodDelete, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "spaces", pID),
		// the icon lanes (fix-nav-selectors): admin writes beside the
		// space's own writes; the content-plane serve rides the projects
		// read scope with KindCapability semantics — the handler's own
		// org stamp + member-project check IS the boundary (a space icon
		// is navigation chrome every project reader of the space sees)
		sp(http.MethodPut, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "spaces", pID, "icon"),
		sp(http.MethodDelete, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "spaces", pID, "icon"),
		sp(http.MethodGet, Scope{"projects", "read"}, KindCapability, "api", "v1", "spaces", pID, "icon"),
		sp(http.MethodPost, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "spaces", pID, "projects", pProject),
		sp(http.MethodDelete, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "spaces", pID, "projects", pProject),
		sp(http.MethodGet, Scope{"spaces", "read"}, KindGlobal, "api", "v1", "admin", "spaces", pID, "settings"),
		sp(http.MethodPut, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "spaces", pID, "settings"),
		sp(http.MethodDelete, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "spaces", pID, "settings", "{key}"),
		// {space} names the assigned space on the role lanes (the literal
		// "space-roles" segment cannot collide with the project-role
		// "roles" routes — segment count and position differ).
		sp(http.MethodPut, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "users", pID, "space-roles", "{space}"),
		sp(http.MethodDelete, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "users", pID, "space-roles", "{space}"),
		sp(http.MethodPut, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "groups", pID, "space-roles", "{space}"),
		sp(http.MethodDelete, Scope{"spaces", "write"}, KindGlobal, "api", "v1", "admin", "groups", pID, "space-roles", "{space}"),

		// virtual projects (add-virtual-projects): instance-level read-only
		// views over member projects — admin-plane CRUD (a virtual project
		// spans projects; only the global plane has that reach) + the
		// partial-visibility audit (effective member coverage per user and
		// per group — the exclamation-marker data). The two-level
		// …/{id}/visibility path never conflicts with …/{id}: ResolveRoute
		// matches on segment count too.
		sp(http.MethodPost, Scope{"virtual-projects", "write"}, KindGlobal, "api", "v1", "admin", "virtual-projects"),
		sp(http.MethodGet, Scope{"virtual-projects", "read"}, KindGlobal, "api", "v1", "admin", "virtual-projects"),
		sp(http.MethodGet, Scope{"virtual-projects", "read"}, KindGlobal, "api", "v1", "admin", "virtual-projects", pID),
		sp(http.MethodGet, Scope{"virtual-projects", "read"}, KindGlobal, "api", "v1", "admin", "virtual-projects", pID, "visibility"),
		sp(http.MethodPut, Scope{"virtual-projects", "write"}, KindGlobal, "api", "v1", "admin", "virtual-projects", pID),
		sp(http.MethodDelete, Scope{"virtual-projects", "write"}, KindGlobal, "api", "v1", "admin", "virtual-projects", pID),

		// Orgs (openspec add-orgs-tenancy slice 3): the ROOT plane — org
		// CRUD + the list — rides the INSTANCE operations plane (orgs:read|
		// write: the landed instance_admin set; an org owner's content
		// wildcard NEVER opens it — the KindGlobal star gate). The slug is
		// the URL identity (≤ 20 chars, the DNS-label grammar); a slug
		// rename changes the HOST and writes the root-plane redirect table.
		sp(http.MethodPost, Scope{"orgs", "write"}, KindGlobal, "api", "v1", "admin", "orgs"),
		sp(http.MethodGet, Scope{"orgs", "read"}, KindGlobal, "api", "v1", "admin", "orgs"),
		sp(http.MethodPut, Scope{"orgs", "write"}, KindGlobal, "api", "v1", "admin", "orgs", pID),
		sp(http.MethodDelete, Scope{"orgs", "write"}, KindGlobal, "api", "v1", "admin", "orgs", pID),
		// The ORG ADMIN surface (org-governance plane, task 3.3): one
		// org's detail, members, the settings tier (task 3.2) and its
		// PATs. Org-bound owner/admin reach their OWN org only (the
		// handler 404s a foreign id — no existence oracle); the instance
		// plane reaches any. Groups stay at /admin/groups (permission
		// containers, org-scoped through the stamp — never URL-navigable
		// outside this admin plane).
		sp(http.MethodGet, Scope{"org-settings", "read"}, KindOrgGov, "api", "v1", "admin", "orgs", pID),
		sp(http.MethodGet, Scope{"users", "read"}, KindOrgGov, "api", "v1", "admin", "orgs", pID, "members"),
		sp(http.MethodGet, Scope{"org-settings", "read"}, KindOrgGov, "api", "v1", "admin", "orgs", pID, "settings"),
		sp(http.MethodPut, Scope{"org-settings", "write"}, KindOrgGov, "api", "v1", "admin", "orgs", pID, "settings"),
		sp(http.MethodDelete, Scope{"org-settings", "write"}, KindOrgGov, "api", "v1", "admin", "orgs", pID, "settings", "{key}"),
		sp(http.MethodGet, Scope{"org-settings", "read"}, KindOrgGov, "api", "v1", "admin", "orgs", pID, "tokens"),
		sp(http.MethodDelete, Scope{"org-settings", "write"}, KindOrgGov, "api", "v1", "admin", "orgs", pID, "tokens", "{key}"),

		sp(http.MethodGet, Scope{"projects", "read"}, KindProjectList, "api", "v1", "projects"),
		// Explicit project creation (openspec add-project-create): the
		// admin plane's no-project lane — projects:write is admin-bundled
		// (a viewer wildcard never unlocks it; a project-scoped wildcard
		// never opens it — the KindGlobal gate), so only the admin token,
		// global-admin users, unrestricted keys or a deliberate
		// projects:write grant reach it.
		sp(http.MethodPost, Scope{"projects", "write"}, KindGlobal, "api", "v1", "projects"),
		// Single-project read (analytics S4c — the milestones settings
		// card's header): the listing's one-row sibling on the content
		// plane — testruns:read unlocks it for viewers exactly like the
		// milestone reads, with the project boundary enforced by Kind.
		sp(http.MethodGet, Scope{"testruns", "read"}, KindProject, "api", "v1", "projects", pProject),
		sp(http.MethodGet, Scope{"uploads", "read"}, KindUploadStatus, "api", "v1", "uploads", pID),
		sp(http.MethodGet, Scope{"exports", "read"}, KindCapability, "api", "v1", "exports", pID),
		sp(http.MethodGet, Scope{"exports", "read"}, KindCapability, "api", "v1", "exports", pID, "download"),
		sp(http.MethodGet, Scope{"query", "read"}, KindSuggest, "api", "v1", "query", "suggest"),
		sp(http.MethodGet, Scope{"events", "read"}, KindEvents, "api", "v1", "events"),

		// admin surface (spec 08/09)
		sp(http.MethodPost, Scope{"keys", "write"}, KindGlobal, "api", "v1", "admin", "keys"),
		sp(http.MethodGet, Scope{"keys", "read"}, KindGlobal, "api", "v1", "admin", "keys"),
		sp(http.MethodGet, Scope{"keys", "read"}, KindGlobal, "api", "v1", "admin", "keys", pID),
		sp(http.MethodDelete, Scope{"keys", "write"}, KindGlobal, "api", "v1", "admin", "keys", pID),
		sp(http.MethodGet, Scope{"settings", "read"}, KindGlobal, "api", "v1", "settings"),
		sp(http.MethodPut, Scope{"settings", "write"}, KindGlobal, "api", "v1", "settings"),
		sp(http.MethodDelete, Scope{"settings", "write"}, KindGlobal, "api", "v1", "settings", "{name}"),
		sp(http.MethodGet, Scope{"audit", "read"}, KindGlobal, "api", "v1", "admin", "audit"),
		sp(http.MethodGet, Scope{"config", "read"}, KindGlobal, "api", "v1", "admin", "config", "export"),
		sp(http.MethodGet, Scope{"config", "read"}, KindGlobal, "api", "v1", "admin", "config", "status"),
		sp(http.MethodPost, Scope{"config", "write"}, KindGlobal, "api", "v1", "admin", "config", "reload"),

		// template vars + run link templates (add-link-templates) — the
		// config surface: deployment-locked entries refuse writes (409),
		// secrets never template. Preview renders read-only → config:read.
		sp(http.MethodGet, Scope{"config", "read"}, KindGlobal, "api", "v1", "config", "vars"),
		sp(http.MethodPut, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "vars"),
		sp(http.MethodDelete, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "vars", "{name}"),
		sp(http.MethodGet, Scope{"config", "read"}, KindGlobal, "api", "v1", "config", "links"),
		sp(http.MethodPut, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "links"),
		sp(http.MethodDelete, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "links", "{name}"),
		sp(http.MethodPost, Scope{"config", "read"}, KindGlobal, "api", "v1", "config", "links", "preview"),

		// global-plane requirement sources (add-settings-ux G2): the base
		// list projects inherit — the config family's admin surface (same
		// scopes as config/links, config/trackers; read:* never unlocks it).
		sp(http.MethodGet, Scope{"config", "read"}, KindGlobal, "api", "v1", "config", "requirements-sources"),
		sp(http.MethodPost, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "requirements-sources"),
		sp(http.MethodPatch, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "requirements-sources", pID),
		sp(http.MethodDelete, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "requirements-sources", pID),
		// global-plane milestone source rules (analytics S4c): the base
		// list every project inherits — the admin config surface, same
		// scopes as the requirements-sources global family beside it.
		sp(http.MethodGet, Scope{"config", "read"}, KindGlobal, "api", "v1", "config", "milestone-sources"),
		sp(http.MethodPost, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "milestone-sources"),
		sp(http.MethodPatch, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "milestone-sources", pID),
		sp(http.MethodDelete, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "milestone-sources", pID),

		// tracker integrations (add-tracker-integrations) — the config
		// plane mirrors the link-template surface (locked names refuse with
		// 409, secrets never accepted); the project plane is the triager
		// surface (tracker:read rides read:* for viewers); the webhook mount
		// is PUBLIC to the key middleware — a tracker cannot carry an API
		// key, so the HMAC signature IS the auth (handler-verified, 401 on
		// bad/missing signature, replay-deduped).
		sp(http.MethodGet, Scope{"config", "read"}, KindGlobal, "api", "v1", "config", "trackers"),
		sp(http.MethodPut, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "trackers"),
		sp(http.MethodDelete, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "trackers", "{name}"),
		sp(http.MethodPost, Scope{"config", "read"}, KindGlobal, "api", "v1", "config", "trackers", "preview"),
		spSegs(http.MethodGet, Scope{"tracker", "read"}, KindProject, proj("trackers")),
		// Defect issues (openspec add-defect-issues): viewing/linking/
		// creating issues is DEFECT-plane work (the chips + composer live
		// on the defect view) — defects:read for the list + draft,
		// defects:write for link/create/remove. tracker:* keeps the defs
		// + jobs surfaces (above/below).
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", pID, "issues")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("defects", pID, "issues")),
		spSegs(http.MethodDelete, Scope{"defects", "write"}, KindProject, proj("defects", pID, "issues", "{name}")),
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", pID, "issue-draft")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("defects", pID, "issues", "create")),
		// Typed external links (openspec add-defect-typed-links): the
		// GENERIC extlink surface rides the same defect plane as the
		// issue projection above (reads defects:read — viewer via read:*;
		// adds/removes/state flips defects:write, developer+).
		spSegs(http.MethodGet, Scope{"defects", "read"}, KindProject, proj("defects", pID, "extlinks")),
		spSegs(http.MethodPost, Scope{"defects", "write"}, KindProject, proj("defects", pID, "extlinks")),
		spSegs(http.MethodDelete, Scope{"defects", "write"}, KindProject, proj("defects", pID, "extlinks", "{name}")),
		spSegs(http.MethodPatch, Scope{"defects", "write"}, KindProject, proj("defects", pID, "extlinks", "{name}")),
		// The testcase-owner twin: case links are collaborative triage
		// content — reads ride the case read bundle (testcases:read,
		// viewer via read:*), writes ride the case-collaboration write
		// bundle (comments:write, developer+ — the same audience that
		// comments a case links it to its requirement).
		spSegs(http.MethodGet, Scope{"testcases", "read"}, KindProject, proj("testcases", "{case}", "extlinks")),
		spSegs(http.MethodPost, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "extlinks")),
		spSegs(http.MethodDelete, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "extlinks", "{name}")),
		spSegs(http.MethodPatch, Scope{"comments", "write"}, KindProject, proj("testcases", "{case}", "extlinks", "{name}")),
		// The org-wide link-type registry rides the config family (the
		// link_templates house pattern: config:read/write, instance-plane
		// gated in the handler for org-stamped callers).
		sp(http.MethodGet, Scope{"config", "read"}, KindGlobal, "api", "v1", "config", "link-types"),
		sp(http.MethodPut, Scope{"config", "write"}, KindGlobal, "api", "v1", "config", "link-types"),
		spSegs(http.MethodGet, Scope{"tracker", "read"}, KindProject, proj("trackers", "{name}", "jobs")),
		sp(http.MethodPost, Scope{}, KindPublic, "api", "v1", "trackers", "{name}", "webhook"),

		// plugin registration/admin surface (add-plugin-system slice 2b):
		// plugins is an ADMIN resource in the role table — read:* never
		// unlocks it (registration MINTS credentials; the viewer wildcard
		// must not reach token lifecycle any more than it reaches keys).
		// Writes carry plugins:write, reads an explicit plugins:read key.
		sp(http.MethodPost, Scope{"plugins", "write"}, KindGlobal, "api", "v1", "plugins"),
		sp(http.MethodGet, Scope{"plugins", "read"}, KindGlobal, "api", "v1", "plugins"),
		sp(http.MethodPost, Scope{"plugins", "write"}, KindGlobal, "api", "v1", "plugins", "verify"),
		sp(http.MethodGet, Scope{"plugins", "read"}, KindGlobal, "api", "v1", "plugins", pID),
		sp(http.MethodGet, Scope{"plugins", "read"}, KindGlobal, "api", "v1", "plugins", pID, "health"),
		sp(http.MethodPost, Scope{"plugins", "write"}, KindGlobal, "api", "v1", "plugins", pID, "disable"),
		sp(http.MethodPost, Scope{"plugins", "write"}, KindGlobal, "api", "v1", "plugins", pID, "enable"),
		sp(http.MethodPost, Scope{"plugins", "write"}, KindGlobal, "api", "v1", "plugins", pID, "token"),
		sp(http.MethodDelete, Scope{"plugins", "write"}, KindGlobal, "api", "v1", "plugins", pID, "token"),
		sp(http.MethodDelete, Scope{"plugins", "write"}, KindGlobal, "api", "v1", "plugins", pID),

		// observability surface (spec 11) — admin detail; /metrics and the
		// health probes live OUTSIDE /api/v1 and auth there is scrape-token
		// or admin-token only (never a project-scoped key).
		sp(http.MethodGet, Scope{"status", "read"}, KindGlobal, "api", "v1", "status"),

		// Analytics proxy lane (openspec add-pluggable-analytics): the
		// TUI's forwarding surface — GET active is the once-on-connect
		// check (false ⇒ the TUI never sends another analytics call), POST
		// event forwards fire-and-forget. Both ride results:read — a
		// read-level operation on the SAME session/PAT the TUI already
		// holds (the proposal's explicit ruling: no new scope exists).
		// KindGlobal, non-admin resource: read:* covers it, and the
		// project-scoped-wildcard admin gate applies as usual.
		sp(http.MethodGet, Scope{"results", "read"}, KindGlobal, "api", "v1", "analytics", "active"),
		sp(http.MethodPost, Scope{"results", "read"}, KindGlobal, "api", "v1", "analytics", "event"),

		// Storage analytics (add-storage-analytics-retention A8): the
		// admin-plane usage read — org/project scope param, audited; usage
		// is an admin resource (scope.go), so read:* never unlocks it.
		sp(http.MethodGet, Scope{"usage", "read"}, KindGlobal, "api", "v1", "admin", "usage"),
		// The freshness verb (add-usage-precompute): recomputes the usage
		// rollup (derived data — usage_snapshots) on demand and answers the
		// same envelope. No user content is written, so it rides the SAME
		// usage:read plane as the read — a read-level trigger, audited like
		// every usage read; no new scope exists.
		sp(http.MethodPost, Scope{"usage", "read"}, KindGlobal, "api", "v1", "admin", "usage", "refresh"),
	}
}

// ResolveRoute matches (method, path) against the table. Returns the route,
// the captured {project} segment when the shape carries one, and whether a
// rule matched. Runs BEFORE the mux (the middleware wraps inside
// versioning), so matching is done on split path segments, not PathValue.
func ResolveRoute(method, path string) (Route, string, bool) {
	if path == "/api/v1" || strings.HasPrefix(path, "/api/v1/") {
		segs := splitPath(path)
		for _, spec := range specs {
			if spec.method != method || len(spec.segs) != len(segs) {
				continue
			}
			project := ""
			match := true
			for i, want := range spec.segs {
				switch want {
				case pProject:
					project = segs[i]
				case "{testRun}", "{case}", "{fid}", "{sid}", "{result}", "{kind}", "{key}", "{member}", "{user}", "{hash}", "{space}", "{fingerprint}", "{defect}", pID, "{name}":
					// opaque ids — matched, not captured here
				default:
					if want != segs[i] {
						match = false
					}
				}
				if !match {
					break
				}
			}
			if match {
				return spec.route, project, true
			}
		}
	}
	return Route{}, "", false
}

// FilesRoute resolves the /files/{ref…} read path: refs scoped as
// p/{project}/… are project-isolated; other refs (content-addressed,
// shared blobs) behave as capability URLs.
func FilesRoute(ref string) (Route, string) {
	segs := splitPath("/" + ref)
	if len(segs) >= 2 && segs[0] == "p" {
		return Route{Method: http.MethodGet, Scope: Scope{"files", "read"}, Kind: KindProject}, segs[1]
	}
	return Route{Method: http.MethodGet, Scope: Scope{"files", "read"}, Kind: KindCapability}, ""
}

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

// IsAPIPath reports whether p is inside the versioned /api/v1 tree.
func IsAPIPath(p string) bool { return p == "/api/v1" || strings.HasPrefix(p, "/api/v1/") }

// APIRouteSpecs renders the middleware's route table as normalized
// "METHOD /api/v1/…" patterns with every {param} wildcard collapsed to a
// bare "{}" marker — the comparable shape for the drift test that pins
// this table against the mounted ServeMux patterns (routes_mux_drift_test
// pins mux → OpenAPI; the specs parity test pins mux ↔ this table). Every
// /api/v1 route the mux mounts MUST appear here — the middleware 404s
// unknown paths BEFORE the mux answers — and every entry here must be
// mounted, or it is a dead enforcement rule.
func APIRouteSpecs() []string {
	out := make([]string, 0, len(specs))
	for _, sp := range specs {
		segs := make([]string, len(sp.segs))
		for i, s := range sp.segs {
			if len(s) > 1 && s[0] == '{' && s[len(s)-1] == '}' {
				s = "{}"
			}
			segs[i] = s
		}
		out = append(out, sp.method+" /"+strings.Join(segs, "/"))
	}
	sort.Strings(out)
	return out
}
