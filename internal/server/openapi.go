// OpenAPI 3 emitter (spec 10 + add-api-versioning): the OpenAPI document
// for the current v1 surface is generated from the apiRoutes table below —
// one hand-structured table in code is the single source for the artifact.
// The drift test in openapi_test.go proves every documented route is really
// mounted (a doc entry that stops matching the mux reds CI); the golden
// test pins the artifact byte-for-byte (api/openapi-v1.json, `just openapi`).
// Per-version artifacts (spec 13) generate from shapers once dated versions
// exist.
package server

import (
	"encoding/json"
	"regexp"
	"strings"
)

// apiParam is one query-string or header parameter of a route.
type apiParam struct {
	Name string
	Desc string
}

// apiRoute is one documented v1 endpoint. Path is the mounted ServeMux
// pattern (sans method); {braced} segments become OpenAPI path parameters.
type apiRoute struct {
	Method     string
	Path       string
	Summary    string // SHORT imperative verb phrase (the Scalar sidebar + tag-page headings); keep <= ~40 chars
	Desc       string // the full behavioral sentence (renders as the operation's description)
	Tags       []string
	Query      []apiParam
	Headers    []apiParam
	BodyRef    string // request body component schema ("" = none)
	Binary     bool   // multipart/zip/octet-stream upload body
	RespRef    string // 2xx body component schema ("" = none)
	Status     int    // 2xx status (default 200)
	NoBody     bool   // response has no body (204)
	CSV        bool   // text/csv streaming alternate (format=csv)
	SSE        bool   // text/event-stream stream
	Accepted   bool   // 202 async export job alternate
	Attachment bool   // response streams one attachment blob (typed by the serving allowlist), not JSON
	Example    string // request-body example (raw JSON, guides' endpoints first; "" = schema-derived placeholder in the docs generator)
	Deprecated bool   // marks the operation deprecated in the OpenAPI artifact (removed the release after)
}

// apiRoutes is the route table — the single source the OpenAPI artifact is
// generated from. Keep it in sync with Server.routes / routesQuery /
// routesLive (the drift test enforces table → mux direction).
func apiRoutes() []apiRoute {
	ingest := []string{"ingest"}
	query := []string{"query"}
	live := []string{"live"}
	admin := []string{"admin"}
	triage := []string{"triage"}
	reqtags := []string{"requirements"}
	settags := []string{"settings"}
	return []apiRoute{
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns", Summary: "Create a testRun",
			Desc: "Create a testRun (external_ref required; idempotent re-create answers 200). Often a push's FIRST call — on a first-sight project the space field (or the pushing identity's single space) decides where the minted project lands",
			Tags: ingest, BodyRef: "TestRunCreate", RespRef: "TestRun", Status: 201,
			Example: `{"external_ref": "ci-42", "title": "main #42", "space": "payments"}`},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/uploads", Summary: "Upload to a live testRun",
			Desc: "Upload results/attachments to an explicit live testRun (zip | multipart | JSON). A slow or saturated object storage answers 429 storage-slow + Retry-After (never a 500): at the admission before anything is written (re-send the same batch after the header), or mid-batch at the gate or past the budget (the message says whether the results were indexed); an accepted batch outlives this request (the client's timeout or cancellation cancels nothing: re-send converges, every file answers noop A server shutdown gives an in-flight batch ten seconds to finish, then cancels it and answers 503 shutting-down + Retry-After (safe to re-send the same batch once the server answers).)",
			Tags: ingest, Binary: true, RespRef: "BatchResult",
			Headers: []apiParam{{"X-Testrun-Executor", "wrapper executor context (JSON executor object) stored on the testRun at arrival"},
				{"X-Testrun-Lease", "1 = open-or-refresh the run's upload lease in this batch's transaction (the lease handshake's per-batch refresh)"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/uploads/landed", Summary: "Probe landed content hashes",
			Desc: "The chunked-upload resume seam (add-chunked-uploads): POST a set of sha256 content hashes, get back the subset that already landed in this testRun (the per-run content-dedup identity). A resuming uploader skips those files client-side — already-committed chunks are never re-POSTed",
			Tags: ingest, BodyRef: "LandedHashProbe", RespRef: "LandedHashResult",
			Example: `{"hashes": ["<sha256>", "<sha256>"]}`},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/results", Summary: "Post results to a testRun",
			Desc: "Post one or many result JSONs to a live testRun (per-result lane). A slow or saturated object storage answers 429 storage-slow + Retry-After (never a 500): at the admission before anything is written (re-send the same batch after the header), or mid-batch at the gate or past the budget (the message says whether the results were indexed); an accepted batch outlives this request (the client's timeout or cancellation cancels nothing: re-send converges, every file answers noop A server shutdown gives an in-flight batch ten seconds to finish, then cancels it and answers 503 shutting-down + Retry-After (safe to re-send the same batch once the server answers).)",
			Tags: ingest, BodyRef: "ResultPost", RespRef: "BatchResult",
			Example: `{"name": "login rejects a bad password", "status": "failed", "stage": "finished", "start": 1762900000000, "stop": 1762900000250}`},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/finish", Summary: "Finish a testRun",
			Desc: "Explicitly finish a testRun (body {executor?, status?, finish_reason?})",
			Tags: ingest, BodyRef: "FinishBody", RespRef: "TestRun",
			Example: `{"status": 1, "finish_reason": "explicit"}`},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/close", Summary: "Close a testRun",
			Desc: "Close a finished testRun (further uploads quarantine with 409)",
			Tags: ingest, RespRef: "TestRun"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/testruns/{testRun}/storage", Summary: "Delete a testRun's storage",
			Desc: "Manually delete the testRun's stored objects (disk hygiene; content-addressed blobs are shared and kept)",
			Tags: ingest, RespRef: "StorageDeleted"},
		// Deletion & hiding (openspec add-deletion-hiding): hide is the
		// reversible flag (the entity vanishes from lists, statistics, report
		// synthesis, SSE and exports; maintainers see it under ?show=hidden);
		// DELETE = hide + purge intent — the retention GC removes raw and rows
		// after the grace window anchored at hidden_at (irreversible).
		// Hiding a RESULT re-derives the parent run's stored counters (the
		// audited Option A exception); hiding a RUN touches nothing else.
		// Scopes: testruns:hide = maintainer+admin roles; testcases:hide =
		// editor+ (a case is a triage object).
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/hide", Summary: "Hide a testRun",
			Desc: "Hide a testRun (body {reason?, purge?}; it exits every list/statistic/dashboard/report — the ?show=hidden maintainer view still lists it)",
			Tags: ingest, BodyRef: "HideBody", RespRef: "HideOutcome"},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/unhide", Summary: "Unhide a testRun",
			Desc: "Unhide a testRun (purge intent clears with it)",
			Tags: ingest, BodyRef: "HideBody", RespRef: "HideOutcome"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/testruns/{testRun}", Summary: "Delete a testRun",
			Desc: "Delete a testRun = hide with purge intent (202; the retention GC completes it after the grace window)",
			Tags: ingest, RespRef: "HideOutcome", Status: 202},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/results/{result}/hide", Summary: "Hide a result",
			Desc: "Hide one result (body {reason?, purge?}); the parent run's stored counters re-derive — the audited human-action exception to the snapshot law",
			Tags: ingest, BodyRef: "HideBody", RespRef: "HideOutcome"},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/results/{result}/unhide", Summary: "Unhide a result",
			Desc: "Unhide a result (counters re-derive back)",
			Tags: ingest, BodyRef: "HideBody", RespRef: "HideOutcome"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/testruns/{testRun}/results/{result}", Summary: "Delete a result",
			Desc: "Delete one result = hide with purge intent (202; the retention GC completes it)",
			Tags: ingest, RespRef: "HideOutcome", Status: 202},
		{Method: "POST", Path: "/api/v1/projects/{project}/testcases/{case}/hide", Summary: "Hide a test case",
			Desc: "Hide a case (editor+; a case is a triage object). A hidden case seen again in a NEW ingest auto-unhides (resurrection, actor=system)",
			Tags: query, BodyRef: "HideBody", RespRef: "HideOutcome"},
		{Method: "POST", Path: "/api/v1/projects/{project}/testcases/{case}/unhide", Summary: "Unhide a test case",
			Desc: "Unhide a case (editor+)",
			Tags: query, BodyRef: "HideBody", RespRef: "HideOutcome"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/testcases/{case}", Summary: "Delete a test case",
			Desc: "Delete a case = hide with purge intent (202; the row hard-deletes on the GC pass once its results died first)",
			Tags: query, RespRef: "HideOutcome", Status: 202},
		// Retention pin rung (openspec add-storage-analytics-retention):
		// pin exempts a run from the TTL sweep and the quota tiers — never
		// its visibility (a hidden pinned run stays hidden; pin ≠ un-hide)
		// and never a tombstone. Scope: testruns:write (the close lane),
		// audited; pinned bytes keep counting toward quota.
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/pin", Summary: "Pin a testRun",
			Desc: "Pin a testRun: exempt from the retention sweep + quota tiers (pinned bytes still count toward quota; pin NEVER un-hides or resurrects — a tombstoned run stays gone)",
			Tags: ingest, BodyRef: "PinBody", RespRef: "PinOutcome"},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/unpin", Summary: "Unpin a testRun",
			Desc: "Unpin a testRun (the retention ladder resumes at the next sweep)",
			Tags: ingest, BodyRef: "PinBody", RespRef: "PinOutcome"},
		{Method: "POST", Path: "/api/v1/projects/{project}/uploads", Summary: "Batch upload results",
			Desc: "Batch upload: auto-resolve the testRun by ref, auto-finish unless ?live=1 (a warm upload lease suppresses the auto-finish — the uploader finishes explicitly). On a first-sight project the space resolves: explicit (X-Space / ?space= / form field) > the pushing identity's single space > ungrouped; an identity with multiple spaces and no choice gets a 400 naming them. A slow or saturated object storage answers 429 storage-slow + Retry-After (never a 500): at the admission before anything is written (re-send the same batch after the header), or mid-batch at the gate or past the budget (the message says whether the results were indexed); an accepted batch outlives this request (the client's timeout or cancellation cancels nothing: re-send converges, every file answers noop A server shutdown gives an in-flight batch ten seconds to finish, then cancels it and answers 503 shutting-down + Retry-After (safe to re-send the same batch once the server answers).)",
			Tags: ingest, Binary: true, RespRef: "BatchResult",
			Query: []apiParam{{"live", "1 = keep the testRun live for streaming agents"}, {"title", "testRun title when the testRun is auto-created"},
				{"space", "explicit space (slug, id, or the reserved \"general\") a NEW project mints into"}},
			Headers: []apiParam{{"X-Testrun-Ref", "external_ref of the testRun to resolve (also multipart form field or ?testrun_ref=)"},
				{"X-Testrun-Executor", "wrapper executor context (JSON executor object) stored on the testRun at arrival — the first batch may create the run"},
				{"X-Testrun-Lease", "1 = open-or-refresh the resolved run's upload lease in this batch's transaction (the lease handshake's per-batch refresh)"},
				{"X-Space", "explicit space (slug, id, or the reserved \"general\") a NEW project mints into (also ?space= or the space multipart form field)"}}},
		{Method: "GET", Path: "/api/v1/uploads/{id}", Summary: "Get upload batch status",
			Desc: "Upload batch status with per-file outcomes (agent acks)",
			Tags: ingest, RespRef: "BatchView"},

		// remote-import plane (add-remote-import): the server-side URL pull
		// as a jobs-registry job (SSRF-guarded fetch, idempotent ingest,
		// SSE import.progress), its status route, and the client-side
		// report-snapshot upload lane.
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/remote-import", Summary: "Enqueue a remote import",
			Desc: "Enqueue a server-side import of a published URL (archive / directory listing / Allure 2 report; {testRun} = external_ref). 202 + job id; progress on import.progress SSE events for project.<id> / testRun.<id>; private destinations refused by default (netguard); credentials referenced by NAME only",
			Tags: []string{"imports"}, BodyRef: "RemoteImportBody", RespRef: "RemoteImportAccepted", Status: 202},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/remote-import/{id}", Summary: "Get remote-import job status",
			Desc: "Remote-import job status: live state (queued/running/done/error with the import report), or the durable jobs-table/audit fallback after a restart (running/interrupted/done)",
			Tags: []string{"imports"}, RespRef: "RemoteImportStatus"},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/remote-import/snapshot", Summary: "Upload a report snapshot",
			Desc: "Client-side --include-report lane: upload the zipped location as the testRun's report-snapshot artifact (staging write → content-addressed blob → ownership registry row → report_snapshot property link)",
			Tags: []string{"imports"}, Binary: true, RespRef: "SnapshotAccepted", Status: 201},
		// Project-scoped identity lane (add-remote-import-identity): no run
		// named — the ref resolves by tier during the import (explicit body
		// ref > executor-derived > server-assigned UP-<8hex>); the status
		// route is project-bound, the run binds on the first batch.
		{Method: "POST", Path: "/api/v1/projects/{project}/remote-import", Summary: "Enqueue an unbound import",
			Desc: "Enqueue a server-side import with NO run named: the ref resolves by tier (explicit body ref, resolve-or-create > executor-derived job#buildOrder > server-assigned UP-<8hex> = sha256(normalized-url)[:8]); late run binding — the first batch resolves-or-creates it; the job status and the done frame carry the resolved ref",
			Tags: []string{"imports"}, BodyRef: "RemoteImportBody", RespRef: "RemoteImportAccepted", Status: 202},
		{Method: "GET", Path: "/api/v1/projects/{project}/remote-import/{id}", Summary: "Get project import job status",
			Desc: "Project-scoped remote-import job status (project-bound ownership): live state with the resolved-or-assigned ref, or the durable jobs-table/audit fallback after a restart",
			Tags: []string{"imports"}, RespRef: "RemoteImportStatus"},
		{Method: "GET", Path: "/api/v1/health", Summary: "Health check",
			Desc: "Liveness: DB reachability + disk alarm state", Tags: []string{"ops"}, RespRef: "Health"},

		{Method: "GET", Path: "/api/v1/projects", Summary: "List projects", Tags: query, RespRef: "ProjectList",
			Query: []apiParam{{"q", "name substring filter"}}},
		// Single-project read (analytics S4c — the milestones settings
		// card's project header): the listing's one-row sibling.
		{Method: "GET", Path: "/api/v1/projects/{project}", Summary: "Get a project",
			Desc: "One project row (listing shape; virtual projects ride the listing only — a virtual id answers the honest 404)",
			Tags: query, RespRef: "ProjectView"},
		// Explicit create (openspec add-project-create): the admin-scoped
		// door when auto-create is off (projects:write — admin-bundled).
		{Method: "POST", Path: "/api/v1/projects", Summary: "Create a project",
			Desc: "Create a project explicitly (name derives the id slug; 409 when the name/id is taken)",
			Tags: []string{"projects"}, BodyRef: "ProjectCreate", RespRef: "ProjectCreated", Status: 201},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns", Summary: "List testRuns",
			Desc: "List testRuns (RSQL filter, keyset cursor, group_by, CSV export)",
			Tags: query, RespRef: "TestRunList", CSV: true,
			Query: []apiParam{{"filter", "RSQL filter expression"}, {"limit", "page size (default 50)"}, {"offset", "offset page (keyset via after preferred)"},
				{"after", "keyset cursor from links.next"}, {"order", "sort keys, e.g. created:desc"}, {"group_by", "facet key to group over"},
				{"top", "each group's newest N runs in the counters"}, {"format", "json (default) or csv"}, {"start_from", "start_ms range lower bound (epoch ms or ISO-8601)"},
				{"start_to", "start_ms range upper bound"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}", Summary: "Get a testRun",
			Desc: "TestRun detail with public properties and report ref (ETag / If-None-Match conditional GET)",
			Tags: query, RespRef: "TestRunDetail",
			Query: []apiParam{{"since", "ETag marker; matching answers 304"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/report", Summary: "Get report status",
			Desc: "Report status: embedded viewer vs external link, synthesis health, history policy (the UI routes on this)",
			Tags: []string{"reports"}, RespRef: "ReportStatus"},
		// report view settings (report-integration slice 2): the default
		// group_by for the test-selection hierarchy — reads ride testruns:read
		// (viewer), writes testruns:write. [drift repair: routes shipped with
		// 67b133b without their OpenAPI entries — added by add-user-management's
		// golden regeneration]
		{Method: "GET", Path: "/api/v1/projects/{project}/report/settings", Summary: "Get report settings",
			Desc: "Per-project report view settings (the default group_by driving the test-selection hierarchy)",
			Tags: []string{"reports"}, RespRef: "ReportSettings"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/report/settings", Summary: "Set report settings",
			Desc: "Set the project's report view settings (default group_by)",
			Tags: []string{"reports"}, BodyRef: "ReportSettings", RespRef: "ReportSettings"},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/results", Summary: "List results",
			Desc: "List the testRun's results (filter, cursor, CSV export)",
			Tags: query, RespRef: "ResultList", CSV: true,
			Query: []apiParam{{"filter", "RSQL filter expression"}, {"limit", "page size"}, {"offset", "offset page"}, {"after", "keyset cursor"},
				{"order", "sort keys"}, {"format", "json (default) or csv"},
				{"fields", "opt-in extra item fields (comma list): parameters adds each result's parameter pairs to the item (fix-compare-unified, the matrix compare rail)"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/results/tree", Summary: "Get the results tree",
			Desc: "Grouped results tree: one lazy level per request (?node= expands a prior path), per-node counts + verdict mix; the V3-E defect mode (?group=defect or group_by=defect) groups results under their confirmed defect (title + wire state ride the node's meta; defectless results stay root leaves — never a synthetic bucket), defaulting from the report_tree_group effective setting (OFF by default). The root always answers 200: where nothing matches it is the empty level (no children, results 0). A named node that matches nothing answers 404 tree-node-not-found",
			Tags: query, RespRef: "ResultsTree",
			Query: []apiParam{{"group_by", "suite | behaviors | package | file | defect | any label key (e.g. severity, owner)"},
				{"group", "tree group mode: defect | none — overrides the report_tree_group setting default (user > project > space > org > none)"},
				{"node", "path of the node to expand (echo a prior response's path; default root)"},
				{"filter", "RSQL filter applied before grouping"}, {"limit", "max children per node (default 200, max 1000)"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/results/{result}/attachments", Summary: "List result attachments",
			Desc: "One result's attachments: name/mime/size/hash + missed (pruned blob) + the viewer URL the bytes stream from",
			Tags: []string{"reports"}, RespRef: "AttachmentList"},
		// Result-document API (openspec add-offline-report, task 1): the
		// canonical per-result surfaces — byte-identical to the report
		// mount's data files, served through the API plane for programmatic
		// clients (the mount stays for the vendored viewer).
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/results/{result}/document", Summary: "Get a result document",
			Desc: "The synthesized per-result document (byte-identical to the report mount's data/test-results/{rid}.json — steps tree, stages, parameters, history, retries); ETag from the snapshot, If-None-Match answers 304",
			Tags: []string{"reports"}, RespRef: "ResultDocument"},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/results/{result}/attachments/{hash}", Summary: "Stream an attachment",
			Desc: "Stream one result attachment's bytes (content-addressed, scoped to the named result; ETag = blob hash, immutable cache; strict inline allowlist — active types download, never execute). The read answers by cause: the bytes; an object the storage does not have (a frame its decoder rejects at the open, an unknown hash alike): the placeholder 404 report-attachment-unavailable; a storage that did not answer: 503 storage-slow with Retry-After (never a 500 for a slow storage); a file the cold storage would have to answer for while it is away (unset, unmounted or refusing): 503 storage-cold-unavailable, without Retry-After (mount the disk or restore the setting; nothing is flagged or lost)",
			Tags: []string{"reports"}, Attachment: true},
		// Run-level artifacts (openspec add-run-artifacts): the Allure-3
		// globals plane — global errors + global attachments at the RUN
		// level (the globalErrors/globalAttachments tabs' backing store).
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/artifacts", Summary: "Register a run artifact",
			Desc: "Register one run-level global (writer lane): JSON {kind: error|stdout|stderr, message?, trace?, content?, environment?} or multipart file parts (kind=attachment, one row per part); inline bodies capped at 1 MiB, attachments land on the blob plane; a closed run refuses 409",
			Tags: []string{"ingest"}, Binary: true, Status: 201},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/artifacts", Summary: "List run artifacts",
			Desc: "The run's globals section (the same block the run detail envelope carries): per-kind counts + every row's capped 4 KiB preview — global errors, global attachments, stdout/stderr captures",
			Tags: []string{"reports"}, RespRef: "RunGlobals"},
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/artifacts/{id}", Summary: "Serve a run artifact",
			Desc: "Serve one run artifact's full body: the stored capped text verbatim for stdout/stderr/error; the blob stream for attachments under the attachment serving policy (ETag = blob hash; strict inline allowlist). An attachment's read answers by cause: the bytes; bytes that never landed, or an object the storage does not have (a frame its decoder rejects at the open alike): 404 run-artifact-unavailable; a storage that did not answer: 503 storage-slow with Retry-After (never a 500 for a slow storage); a file the cold storage would have to answer for while it is away (unset, unmounted or refusing): 503 storage-cold-unavailable, without Retry-After (mount the disk or restore the setting; nothing is flagged or lost)",
			Tags: []string{"reports"}, Attachment: true},
		// Run-pairing compare (openspec add-report-v3, specs/compare): the
		// C3 API. This is the versioned query-plane surface — unrelated to
		// the report viewer mount's own 'compare' data-file segment.
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/compare", Summary: "Compare against a base run",
			Desc: "Pair this testRun against a base: rows are cases paired 1:1 on the FINAL attempt (caseId, stableKey fallback; retries/matrix dedupe), each with transition newly-failing|fixed|still-failing|content-changed|unchanged|added|removed + changed; page.total counts PAIRS under the current view (never raw rows), delta counts cover the whole pairing, and links.next pins a default-resolved base via ?base= so a mid-walk landing run cannot drift the pairing; a base purged by retention answers 404 code run-purged (the pinned state: purged — never reads as never-existed)",
			Tags: query, RespRef: "CompareResult",
			Query: []apiParam{{"base", "base testRun id (default: the previous finished run under the run's history policy — branch|baseline|all, same policy as the report trend)"},
				{"cursor", "keyset cursor from links.next"},
				{"limit", "page size (default 50, max 1000)"},
				{"show", "hidden — the maintainer view pairs hidden runs/results too"}}},
		// Failure-reason census (analytics §2/§4b — the Failures tab): the
		// message_key projection read. Groups never recompute keys — the
		// stamp is frozen at match time (§2).
		{Method: "GET", Path: "/api/v1/projects/{project}/testruns/{testRun}/failure-groups", Summary: "List failure groups",
			Desc: "The run's failure-reason census: latest-attempt failed/broken results grouped by the ingest-stamped message_key (status + first normalized message line), count-desc; message is the group's representative first line (raw, this run's newest occurrence); since/sinceRun are the first occurrence PROJECT-WIDE (hidden runs never contribute); defectId is the representative row's match-time snapshot; resultIds (≤20, newest first) are the drill-down set while count stays the honest total",
			Tags: query, RespRef: "FailureGroupList",
			Query: []apiParam{{"limit", "group count (default 50, max 1000)"}, {"show", "hidden — the maintainer view walks hidden runs' occurrences too"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases", Summary: "List test cases",
			Desc: "List case summaries (stable identity across testRuns)",
			Tags: query, RespRef: "CaseList", CSV: true,
			Query: []apiParam{{"filter", "RSQL filter expression"}, {"limit", "page size"}, {"offset", "offset page"}, {"after", "keyset cursor"},
				{"order", "sort keys"}, {"group_by", "facet key to group over"}, {"format", "json (default) or csv"}}},
		// TRUE STATUS TOTALS (openspec add-web-scale): the cases view's
		// counts row reads this server-side histogram over the whole match
		// set — the run view's counters law, never the loaded window's sums.
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases/counters", Summary: "Get case status counters",
			Desc: "Per-current-status counts (failed/broken/passed/skipped/unknown + total) over the WHOLE match set — the same filter/visibility the case list walks, one GROUP BY. Pass the base+pills filter WITHOUT the status quick-pick so the counts stay meaningful while a status is selected",
			Tags: query, RespRef: "CaseCounters",
			Query: []apiParam{{"filter", "RSQL filter expression (the match set; omit the status term)"}, {"show", "hidden — the maintainer view counts hidden cases too"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/resolve", Summary: "Resolve short-id refs",
			Desc:  "Batch-resolve RUN|DFC|SUG|CASE short-id tokens (prefix + the id's last 7 chars) to full entity ids for the comment autolink chips: unique ids answer with count=1, shared suffixes with id='' and their count (ambiguous — the chip never links a guess); backed by the suffix-expression index",
			Tags:  query,
			Query: []apiParam{{"refs", "comma-separated tokens (max 50): RUN-XXXXXXX,DFC-XXXXXXX,SUG-XXXXXXX,CASE-XXXXXXX"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases/{case}/results", Summary: "Get a case's result history",
			Desc: "A case's result history (retry chains, flakiness): each attempt carries its labels, the owning run's public properties, and its attached defects {id, state} (the History tab's DFC badge seam, fix-defect-surfaces-2) — the report-v3 history-mode payload (dates, the union picker over labels+properties, quick filter chips)",
			Tags: query, RespRef: "HistoryList",
			Query: []apiParam{{"filter", "RSQL filter expression"}, {"limit", "page size"}, {"offset", "offset page"}, {"after", "keyset cursor"},
				{"order", "sort keys as field:dir, repeatable; default created:desc (created is the testRun's creation time): the newest testRun first and, within it, the newest attempt first. Unless seq is named, the attempt's start and seq, whichever is not named, follow in the last named key's direction; the id decides only a tie that remains. A cursor holds for the order it was built for"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/properties", Summary: "List run properties",
			Desc: "Distinct testRun-property keys with value samples and run counts",
			Tags: query, RespRef: "PropertyList"},
		{Method: "GET", Path: "/api/v1/projects/{project}/facets", Summary: "Get a property histogram",
			Desc: "Value histogram of one property/facet key over the filtered testRun set",
			Tags: query, RespRef: "FacetResult",
			Query: []apiParam{{"facet", "the key to histogram (required)"}, {"filter", "RSQL filter expression"}, {"top", "values to return"}}},
		{Method: "GET", Path: "/api/v1/query/suggest", Summary: "Suggest filter completions",
			Desc: "Autocomplete for RSQL filter authoring",
			Tags: query, RespRef: "Suggest",
			Query: []apiParam{{"project", "scope the suggestion vocabulary"}, {"q", "partial filter text"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/filters", Summary: "List saved filters", Tags: query, RespRef: "FilterList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/filters", Summary: "Create a saved filter",
			Desc: "Create a saved filter (an omitted scope saves personal). A body naming groupId without the group scope is refused 400 bad-filter-body before any role is asked: never stored; a filter group is assigned through group, the group's name", Tags: query, BodyRef: "FilterBody", RespRef: "SavedFilter", Status: 201},
		{Method: "GET", Path: "/api/v1/projects/{project}/filters/{id}", Summary: "Get a saved filter",
			Desc: "Get one saved filter", Tags: query, RespRef: "SavedFilter"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/filters/{id}", Summary: "Update a saved filter",
			Desc: "Update a saved filter (partial merge). A body naming groupId while the filter's scope is not group (after the body's own scope change) is refused 400 bad-filter-body before any role is asked: never stored, never discarded; a filter group is assigned through group, the group's name", Tags: query, BodyRef: "FilterBody", RespRef: "SavedFilter"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/filters/{id}", Summary: "Delete a saved filter", Tags: query, NoBody: true, Status: 204},

		// grouping presets (fix-dashboards-grouping): the saved-filter
		// pattern applied to the grouping dimension picker — favorites
		// (personal) + templates (project, maintainer-published).
		{Method: "GET", Path: "/api/v1/projects/{project}/grouping-presets", Summary: "List grouping presets",
			Desc: "The grouping favorites/templates a viewer sees (personal = own, project = published); ?context=testruns|dashboard filters the surface",
			Tags: query, RespRef: "GroupingPresetList",
			Query: []apiParam{{"context", "testruns | dashboard (omit = both)"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/grouping-presets", Summary: "Create a grouping preset",
			Desc: "Save a named grouping (comma-joined group keys, ≤3) — scope personal = a favorite, project = a published template (maintainer-gated)",
			Tags: query, BodyRef: "GroupingPresetBody", RespRef: "GroupingPreset", Status: 201},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/grouping-presets/{id}", Summary: "Update a grouping preset",
			Desc: "Partial merge (name, groupBy, scope, favorite, position); re-scoping needs the maintainer role",
			Tags: query, BodyRef: "GroupingPresetPatch", RespRef: "GroupingPreset"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/grouping-presets/{id}", Summary: "Delete a grouping preset", Tags: query, NoBody: true, Status: 204},

		// JS detector authoring (openspec add-js-detector-runtime task 9,
		// Zone D): the authoring lifecycle over the vantage project — the
		// tier-scoped listing, create (meta + first draft), the generations
		// trail, meta update, soft delete, a new draft, the two-pass
		// preview (200 | 422 nondeterministic | 429 rate-limited) and the
		// activation (authorship re-check, audit, the org-admin event).
		// Every row carries displayId DET-<last7>; {id} takes the full det_
		// id or the DET- badge. Writes answer 409 js_detectors_off while the
		// kill switch (triage.js_detectors) is off; reads stay answerable.
		{Method: "GET", Path: "/api/v1/projects/{project}/detectors", Summary: "List JS detectors",
			Desc: "The JS detectors the caller could author from this project's vantage — the org tier (js:g.), the project's current space tier (js:s.) and the project tier (js:p.) — scoped by the caller's authorship per tier; capabilities names which tiers the caller may author here (the GUI's tier picker) and carries the kill switch as the listing saw it (capabilities.runtime: false = create, draft, preview and activate answer 409 js_detectors_off until an operator flips triage.js_detectors — authorship itself is never touched by the switch). Each row carries the ACTIVE generation's identity — activeCodeHash and engineVersion — off one batched read (absent when none is active). An unauthorable tier simply lists nothing",
			Tags: []string{"detectors"}, RespRef: "JSDetectorList",
			Query: []apiParam{{"tier", "org | space | project — narrow to one tier"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/detectors", Summary: "Create a JS detector",
			Desc: "Create a detector (meta) with its first DRAFT generation: the tier picks the plane and the owner (org tier → this project's org; space tier → the project's current space; project tier → the project — ownerId overrides inside the org); slug is the type name's last segment (js:<g|s|p>.<slug>, one kebab segment, no dots). Authorship per tier: org = the org owner only; space = an unfiltered space admin; project = a maintainer/admin — the 403 names who and the tier's requirement, never the slug. 409 detector-taken on a duplicate key; 409 js_detectors_off while the runtime is off",
			Tags: []string{"detectors"}, BodyRef: "JSDetectorCreate", RespRef: "JSDetectorDetail", Status: 201,
			Example: `{"tier": "project", "slug": "flaky-retry", "name": "Flaky retry", "description": "keys retry storms by message shape", "configSchema": "{}", "code": "function key(result) { return result.status + '|' + result.name; }"}`},
		{Method: "GET", Path: "/api/v1/projects/{project}/detectors/{id}", Summary: "Get a JS detector",
			Desc: "One detector with its immutable generations trail (draft → active → retired, oldest first; the stored code rides each generation as UNTRUSTED TEXT — never evaluated outside the sandbox). An id outside the caller's authorship answers the same 404 as an unknown one",
			Tags: []string{"detectors"}, RespRef: "JSDetectorDetail"},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/detectors/{id}", Summary: "Update JS detector meta",
			Desc: "Partial meta update (name, description, configSchema — stored text); the slug and the tier/owner are the identity and never edit",
			Tags: []string{"detectors"}, BodyRef: "JSDetectorMeta", RespRef: "JSDetectorDetail",
			Example: `{"description": "keys retry storms by message shape"}`},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/detectors/{id}", Summary: "Delete a JS detector",
			Desc: "Soft delete: the four-part key frees at once (a same-slug re-create mints a NEW row id) and the generations survive whole as the audit trail; the active generation retires with it",
			Tags: []string{"detectors"}, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/detectors/{id}/drafts", Summary: "Create a JS detector draft",
			Desc: "Mint a new DRAFT generation (code ≤ 64 KiB, immutable — a changed script is a NEW generation row, never an edit); the previous draft abandons (retired-from-draft)",
			Tags: []string{"detectors"}, BodyRef: "JSDetectorDraft", RespRef: "JSDetectorGeneration", Status: 201,
			Example: `{"code": "function key(result) { return result.status + '|' + result.name; }"}`},
		{Method: "POST", Path: "/api/v1/projects/{project}/detectors/{id}/preview", Summary: "Preview a JS detector draft",
			Desc: "Run the draft (generationId, or the current draft) over the last 200 failing results of this project the author can read: the ordered pass, then the SHUFFLED second pass. 200 carries n, the merge/split counts against the current active generation (baseline: active | none), sample groups of both passes and the verdict; a disagreeing second pass answers 422 detector_preview_nondeterministic with the report (the two differing keys) — the script never activates; one preview per org runs at a time — the overflow answers 429 detector_preview_rate_limited + Retry-After. The 200's tally tells the three ZERO causes apart: compileError (message + line/column: the draft does not compile — nothing ran, errorCount = n; never a bare 200 with zero counts), errorCount (results whose script threw or breached its budget), declinedCount (results key() lawfully declined; n = keyed + errorCount + declinedCount) and firstError (the first error's text). Sample items and the mismatch carry resultId + testrunId + caseId, so a chip links to the result. The preview executes in the sandbox and is audited",
			Tags: []string{"detectors"}, BodyRef: "JSDetectorPreviewBody", RespRef: "JSDetectorPreview",
			Example: `{"generationId": "dgn_01JDGZ3KQ7W8X9Y0ABCDEFGHJK"}`},
		{Method: "POST", Path: "/api/v1/projects/{project}/detectors/{id}/activate", Summary: "Activate a JS detector draft",
			Desc: "Activate a draft generation (generationId, or the current draft): the authorship ACL is RE-CHECKED and recorded (memberships may have drifted since the draft — a stale author answers the same 403 and the draft stays a draft), the previous active retires, the audit row lands and the org's admins are notified (detector.generation.activated carries the detector, tier, generation and the re-seed obligation — N projects under this org re-seed). The row's updatedAt moves with the activation (the listing's last update)",
			Tags: []string{"detectors"}, BodyRef: "JSDetectorPreviewBody", RespRef: "JSDetectorActivated",
			Example: `{"generationId": "dgn_01JDGZ3KQ7W8X9Y0ABCDEFGHJK"}`},

		// custom dashboards (openspec add-dashboards, slice 1): scoped
		// JSON-doc CRUD (project = maintainer-curated, personal = owner),
		// read-only default templates, and the ONE batched widget-data
		// surface (verdict-trend / counts-bar / verdict-pie / metric-line /
		// quality-stack / kpi — every query composed with the caller's
		// standing filter).
		{Method: "GET", Path: "/api/v1/projects/{project}/dashboards", Summary: "List dashboards",
			Desc: "List dashboards (project dashboards + the caller's personal ones)", Tags: query, RespRef: "DashboardList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/dashboards", Summary: "Create a dashboard",
			Desc: "Create a dashboard (scope project needs maintainer; personal is the caller's own)", Tags: query, BodyRef: "DashboardBody", RespRef: "Dashboard", Status: 201},
		{Method: "GET", Path: "/api/v1/projects/{project}/dashboards/templates", Summary: "List dashboard templates",
			Desc: "The default templates (Last test runs / Trends / Quality) — read-only code constants, save-as creates a personal copy", Tags: query, RespRef: "DashboardTemplates"},
		{Method: "GET", Path: "/api/v1/projects/{project}/dashboards/{id}", Summary: "Get a dashboard",
			Desc: "Read one dashboard (a personal dashboard of another user is a 404)", Tags: query, RespRef: "Dashboard"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/dashboards/{id}", Summary: "Update a dashboard",
			Desc: "Update a dashboard (full doc replace; re-scoping needs maintainer; personal = owner edits)", Tags: query, BodyRef: "DashboardUpdate", RespRef: "Dashboard"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/dashboards/{id}", Summary: "Delete a dashboard",
			Desc: "Delete a dashboard (owner / maintainer per scope)", Tags: query, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/dashboards/data", Summary: "Query widget data",
			Desc: "Batched widget-data queries (≤16): every widget type's chart data through one surface — verdict-trend, counts-bar (registry key or label kind), verdict-pie (latest run), metric-line (metric series), quality-stack, kpi; widget RSQL ANDs with the caller's standing filter; visibility failures fail the whole request closed", Tags: query, BodyRef: "WidgetDataBody", RespRef: "WidgetData"},

		// project schedules (openspec add-scheduling): cron or every-N+anchor
		// cadences whose fire enqueues the existing remote-import job — CRUD
		// plus enable/disable; writes carry schedules:write (the maintainer
		// bundle — schedules fire server-side fetches with server-held
		// credentials).
		{Method: "GET", Path: "/api/v1/projects/{project}/schedules", Summary: "List schedules",
			Desc: "List the project's schedules with next-run (schedules:read via read:*)", Tags: query, RespRef: "ScheduleList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/schedules", Summary: "Create a schedule",
			Desc: "Create a schedule (exactly one of cron or every; action import {url, format?, ref?, credential?}; next run computed at create)", Tags: query, BodyRef: "ScheduleBody", RespRef: "Schedule", Status: 201},
		{Method: "GET", Path: "/api/v1/projects/{project}/schedules/{id}", Summary: "Get a schedule",
			Desc: "Read one schedule (last/next run, failure streak, pending import job + its status URL)", Tags: query, RespRef: "Schedule"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/schedules/{id}", Summary: "Update a schedule",
			Desc: "Update a schedule (full replace; next run recomputed, failure streak reset)", Tags: query, BodyRef: "ScheduleBody", RespRef: "Schedule"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/schedules/{id}", Summary: "Delete a schedule", Tags: query, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/schedules/{id}/enable", Summary: "Enable a schedule",
			Desc: "Enable a schedule (next run recomputed from now — no catch-up for the disabled span; streak reset)", Tags: query, NoBody: true, Status: 200, RespRef: "Schedule"},
		{Method: "POST", Path: "/api/v1/projects/{project}/schedules/{id}/disable", Summary: "Disable a schedule",
			Desc: "Disable a schedule (an in-flight fire still settles)", Tags: query, NoBody: true, Status: 200, RespRef: "Schedule"},
		{Method: "GET", Path: "/api/v1/exports/{id}", Summary: "Get export job status",
			Desc: "Async export job status", Tags: query, RespRef: "ExportJob"},
		{Method: "GET", Path: "/api/v1/exports/{id}/download", Summary: "Download an export",
			Desc: "Download a finished export (CSV)", Tags: query, CSV: true, RespRef: "ExportJob"},

		// triage/defects/mutes (spec 12, tracker-free tier)
		{Method: "GET", Path: "/api/v1/projects/{project}/triage/queue", Summary: "List triage suggestions",
			Desc: "Triage queue: failure-signature and scope-link suggestions (fingerprint misses aggregate per signature)",
			Tags: triage, RespRef: "SuggestionList",
			Query: []apiParam{{"state", "open (default) | confirmed | dismissed | all"}, {"kind", "fingerprint | scope | verify | category"}, {"category", "product | test | env | known"}, {"testrun", "scope the feed to one test run's failures (the run page's pending-suggestions lane; each row answers runOccurrences, its count within that run)"}, {"limit", "page size"}, {"offset", "page offset"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/triage/queue/bulk", Summary: "Bulk-confirm suggestions",
			Desc: "Bulk confirm/dismiss suggestions",
			Tags: triage, BodyRef: "QueueBulk", RespRef: "BulkCounts"},
		{Method: "GET", Path: "/api/v1/projects/{project}/triage/queue/{id}", Summary: "Get a suggestion",
			Desc: "Suggestion detail (the v2 view's suggestion subject): the row plus its root-cause sibling defects (each a Merge-into-this-defect target, V2-B1) and the effective signature anchor (V2 minor). Lifecycle fields ride the row (fix-suggestion-lifecycle): resolution (how a terminal row ended), absorbedInto (a recompute-fold tombstone's redirect), title/note/pinned/draftPattern (the editable surface), dismissedUntil/dismissedSeen (the sticky dismiss), splitFromDefect (a narrowing mint's lineage)",
			Tags: triage, RespRef: "SuggestionDetail"},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/triage/queue/{id}", Summary: "Edit a suggestion",
			Desc: "The row's own edit (fix-suggestion-lifecycle S4): title (never a bare hash: the row derives from the message head while empty), the persisted draft pattern (retiring the client-only draft that lived in one browser tab: any confirm that creates a defect picks it up as the born override), a note, a pin (pinned rows sort first). An absent field keeps its value; the empty draft pair clears the draft; only live (open or dismissed) rows edit, terminal rows refuse 409",
			Tags: triage, BodyRef: "QueuePatch", RespRef: "SuggestionDetail"},
		{Method: "POST", Path: "/api/v1/projects/{project}/triage/queue/{id}/confirm", Summary: "Confirm a suggestion",
			Desc: "Confirm a suggestion: fingerprint → create the defect (known) + link + attach + policy mute; scope → link the case to the suggested defect; verify → the human verifies the defect (the withinDays bound passed without N green runs); targetDefectId (fingerprint kind only) → merge INTO that arbitrary defect (attach + link + mute, never a new defect, never a fingerprint rewrite) — the Signature tab's Merge into this defect; pattern → the draft editor's edit rides the confirm: the created defect is born match_source override with the edited pair, defect AND pattern in ONE transaction (an invalid regex rejects 400 with nothing created; rides only the create — a merge refuses it, targetDefectId and pattern are mutually exclusive)",
			Tags: triage, BodyRef: "QueueConfirm", RespRef: "ConfirmOutcome",
			Example: `{"note": "same 500 as DEF-12", "targetDefectId": "DEF-12"}`},
		{Method: "POST", Path: "/api/v1/projects/{project}/triage/queue/{id}/dismiss", Summary: "Dismiss a suggestion",
			Desc: "The dismiss ASK's answer (fix-suggestion-lifecycle S3): mode future (default) ignores the shape going forward: the row stays live, later failures bump it silently (dismissedSeen counts the quiet failures), an optional until date resurfaces it on the failure that arrives past it, no until means until a human reopens it; mode run hides the row from exactly one run's scoped feed (runId names the run) while the row itself stays open and keeps counting. The zero body is the classic future-dismiss",
			Tags: triage, BodyRef: "QueueDismiss", NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/triage/queue/{id}/reopen", Summary: "Reopen a suggestion",
			Desc: "Flip a dismissed row back open (the answer to a quiet counter that kept growing; the dismissedSeen history stays on the row). A this-run hide clears with the same verb. Terminal rows (confirmed, absorbed) never reopen: they are history",
			Tags: triage, BodyRef: "QueueDismiss", NoBody: true, RespRef: "SuggestionDetail"},
		{Method: "GET", Path: "/api/v1/projects/{project}/triage/queue/{id}/occurrences", Summary: "List suggestion occurrences",
			Desc: "The suggestion's own occurrence feed (V2-B2, Q7): the results it aggregates as flat occurrence rows (group by test run client-side). Fingerprint kind = exact-fingerprint matches across test cases when case_scoped is off (indexed message_key prefilter, per-row fingerprint recompute under the effective config); scope kind = the case's failed/broken results; verify kind = honest empty. bodyDiffers is always false (a suggestion has no first-occurrence anchor); total is the aggregator's counter for fingerprint kind (hidden/retention rows hide from the list, not the counter) and exact for scope",
			Tags: triage, RespRef: "OccurrenceList",
			Query: []apiParam{{"cursor", "keyset cursor from links.next"}, {"order", "asc (oldest first) | desc (default, newest first)"}, {"limit", "page size (default 50, cap 200)"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/triage/queue/{id}/activity", Summary: "List suggestion activity",
			Desc: "The suggestion's activity feed (V2-B3, Q8 always-on): suggestion-keyed triage-log rows (confirm/dismiss with actor + note) plus the synthesized mint event (and the resolution, only when it predates the keyed log) — the /defects/{id}/activity shape, newest first",
			Tags: triage, RespRef: "ActivityList",
			Query: []apiParam{{"limit", "page size"}, {"offset", "page offset"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects", Summary: "List defects",
			Desc: "Defect list/queue views by state, category, title substring, case, or result (the report's known-defect chip); ?filter= speaks the defect field registry (status, category, testcase, testrun — RSQL, the occurrences → testrun join answers 'only defects from one test run')",
			Tags: triage, RespRef: "DefectList",
			Query: []apiParam{{"state", "new | known | fixed | verified | invalid | open | closed | all"}, {"category", "product | test | env | known"}, {"q", "title substring"}, {"case", "defects linked to this case id"}, {"result", "defects with this result as an occurrence (the known-defect chip; unknown ids answer the honest empty list)"}, {"filter", "RSQL over the defect registry: status (new|known|fixed|verified|invalid), category (product|test|env|known), testcase (case id or stable key), testrun (run id)"}, {"limit", "page size"}, {"offset", "page offset"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects", Summary: "Create a defect",
			Desc: "Create a defect manually (state new; optional case links and scopes)",
			Tags: triage, BodyRef: "DefectCreate", RespRef: "DefectView", Status: 201,
			Example: `{"title": "login rejects a bad password — 500", "category": "product", "note": "seen on main #42"}`},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects/bulk", Summary: "Bulk-update defects",
			Desc: "Bulk transition or re-categorize defects", Tags: triage, BodyRef: "DefectBulk", RespRef: "BulkCounts"},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/resolution-policy", Summary: "Get the resolution policy",
			Desc: "The project's effective resolution policy with per-field provenance (global > space (future) > project > per-defect override; ?defect= resolves one defect's chain)",
			Tags: triage, RespRef: "EffectiveResolution"},
		// S0 defect-view surfaces (add-defect-view-refactoring): the paged
		// occurrence list, the run timelines (single + batched sparkline
		// source), the activity feed, the inline PATCH, the atomic merge and
		// the defect-compare star pairing.
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/timeline", Summary: "Get defect timelines",
			Desc: "Batched run timelines for the registry sparkline (up to 50 defect ids; unknown/invisible ids are absent, never an oracle)",
			Tags: triage, RespRef: "TimelineBatch",
			Query: []apiParam{{"ids", "comma-separated defect ids (cap 50)"}, {"runs", "last N runs per defect (default 30, cap 100)"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}", Summary: "Get a defect",
			Desc: "Defect detail with links, scopes, occurrences, mutes, and the effective resolution policy", Tags: triage, RespRef: "DefectDetail"},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/defects/{id}", Summary: "Edit a defect",
			Desc: "Inline edit: title and/or category (the header's rename; ownership 404s before body shape)",
			Tags: triage, BodyRef: "DefectPatch", RespRef: "DefectView"},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}/occurrences", Summary: "List defect occurrences",
			Desc: "Paged occurrences (keyset): run title/branch, case name, duration, message first line, and the differs mark vs the first occurrence; scope=runs answers the runs tab's universe with matchState, full names, the attempt set and the run's public properties",
			Tags: triage, RespRef: "OccurrenceList",
			Query: []apiParam{{"cursor", "keyset cursor from links.next"}, {"order", "asc (oldest first) | desc (default, newest first); the occurrence walk only"}, {"limit", "page size (default 50, cap 200)"}, {"scope", "occurrences (default, the defect's own rows) | runs (the exercise universe: linked ∪ affected cases × latest attempt per run, matchState + attempts + runProperties)"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}/timeline", Summary: "Get the defect timeline",
			Desc: "The defect's run timeline (ticks: occurrence counts + linked-case green evidence, newest first)",
			Tags: triage, RespRef: "TimelineList",
			Query: []apiParam{{"runs", "last N runs (default 30, cap 100)"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}/activity", Summary: "List defect activity",
			Desc: "The defect's triage action log (who, what, when), newest first",
			Tags: triage, RespRef: "ActivityList",
			Query: []apiParam{{"limit", "page size"}, {"offset", "page offset"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}/compare", Summary: "Compare defect occurrences",
			Desc: "Defect compare (star pairing): one base occurrence vs every other occurrence of the defect, body-difference class per row (message/trace/other digests), envelope delta over the whole set",
			Tags: triage, RespRef: "DefectCompare",
			Query: []apiParam{{"base", "explicit base result id (default: the oldest occurrence; a rid outside the defect is a 400)"}, {"order", "asc | desc (default desc)"}, {"scope", "all (default) | case (same case as base) | branch (same branch property as base)"}, {"cursor", "keyset cursor from links.next"}, {"limit", "page size (default 50, cap 200)"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}/case-runs", Summary: "List defect case-runs",
			Desc: "The grouped case×run rail: linked ∪ affected cases × their results in the last N runs that executed each case (latest attempt per run), the match flag, body-difference class vs the base occurrence for matches, envelope delta over the whole set, keyset paging by case",
			Tags: triage, RespRef: "CaseRuns",
			Query: []apiParam{{"runs", "last N runs that executed each case, per-case window (default 30; values over 100 clamp to 100, never silently the default)"}, {"base", "explicit base result id (default: the defect's oldest occurrence; a rid outside the defect is a 400; an earlier RETRIED attempt of a (case, run) resolves to the pair's latest attempt)"}, {"cursor", "keyset cursor from links.next (fingerprinted to runs+base — a base swap mid-walk is a 400)"}, {"limit", "cases per page (default 50, cap 200)"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects/{id}/merge", Summary: "Merge defects",
			Desc: "Atomic two-defect merge (the client's 3-call composition in ONE transaction: broaden target pattern → void source (no resurrection) → optional retire; opposite-wildcard unions void the source without broadening, reason rides the result). Non-broadened reasons: opposite-wildcards | target-patternless (a signature-less computed target has no pattern to broaden) | already-covered | pattern-conflict (the merged pair is another defect's active custom: the broaden skips, the merge holds — on every engine). An INVALID target refuses 409 — nothing can ever attach to a voided defect; re-open it first. The save is bounded: past 60 s on the database its transaction rolls back and the verb answers 503 pattern-save-timeout (nothing changed; retry)",
			Tags: triage, BodyRef: "DefectMerge", RespRef: "DefectMergeResult"},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects/{id}/transition", Summary: "Transition a defect",
			Desc: "State machine transition (new→known→fixed→verified +invalid; manual verify/void always allowed; fixed lifts defect-driven mutes; a HUMAN fixed/verified→known reopen pins the auto-verify exemption)",
			Tags: triage, BodyRef: "Transition", RespRef: "DefectView"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/defects/{id}/resolution-policy", Summary: "Set the defect policy override",
			Desc: "Set this defect's resolution-policy override (partial fields; the rest of the chain still applies)",
			Tags: triage, BodyRef: "ResolutionPolicyBody", RespRef: "DefectView"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/defects/{id}/resolution-policy", Summary: "Clear the policy override",
			Desc: "Clear the defect's override (the project/global chain resumes)", Tags: triage, BodyRef: "ResolutionClear", RespRef: "DefectView"},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects/{id}/links", Summary: "Link cases to a defect",
			Desc: "Link cases (N:M)", Tags: triage, BodyRef: "LinkBody", RespRef: "DefectView"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/defects/{id}/links/{case}", Summary: "Unlink a case", Tags: triage, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects/{id}/scopes", Summary: "Add a defect scope",
			Desc: "Add a scope (label | rsql over testRun props | project; scopes only ever suggest links)",
			Tags: triage, BodyRef: "ScopeBody", NoBody: true, Status: 204},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/defects/{id}/scopes/{sid}", Summary: "Remove a defect scope",
			Desc: "Remove a scope", Tags: triage, NoBody: true, Status: 204},
		{Method: "PUT", Path: "/api/v1/projects/{project}/defects/{id}/pattern", Summary: "Save a pattern override",
			Desc: "DEPRECATED (add-custom-patterns): delegates to a custom-pattern upsert with this defect as the reference (replace mode, auto-merge on) — the two stores are identical since the migration. Removed the release after; author patterns at /custom-patterns. The save is bounded: past 60 s on the database its transaction rolls back and the verb answers 503 pattern-save-timeout (nothing changed; retry)",
			Tags: triage, BodyRef: "PatternOverrideBody", RespRef: "PatternOverrideResult", Deprecated: true},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects/{id}/pattern/preview", Summary: "Preview a pattern override",
			Desc: "Read-only pattern preview: compiles the candidate pair with the save's own engine and reports what a save would do — own occurrences that would detach, open suggestions the broadened pair would absorb, and failed/broken results of the last 20 runs owned by OTHER defects that would also match (with the distinct owning-defect count, the merge nudge) — without writing a row",
			Tags: triage, BodyRef: "PatternPreviewBody", RespRef: "PatternPreview"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/defects/{id}/pattern", Summary: "Clear the pattern override",
			Desc: "DEPRECATED (add-custom-patterns): delegates to the custom-pattern clear (every active pattern targeting this defect releases — occurrences re-resolve, claims release, the no-resurrection gate clears). Removed the release after. The save is bounded: past 60 s on the database its transaction rolls back and the verb answers 503 pattern-save-timeout (nothing changed; retry)",
			Tags: triage, BodyRef: "PatternClear", RespRef: "DefectView", Deprecated: true},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}/fingerprints", Summary: "List fingerprint claims",
			Desc: "The Signature tab's shape surface (fix-suggestion-lifecycle S5): the defect's OWN stored fingerprint (tier 2's key, first) plus every registry claim (tier 1b) a confirm-into, a message-tier merge or a defect merge wrote: source, author, time and the seed result the recompute re-derives from. One owner per fingerprint by PK; the latest human assertion wins",
			Tags: triage, RespRef: "FingerprintClaimList"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/defects/{id}/fingerprints/{fingerprint}", Summary: "Remove a fingerprint claim",
			Desc: "The SPLIT: the claim dies, the shape's occurrences on this defect re-enter triage (they attach elsewhere or re-mint the suggestion with split-from lineage), and a future failure of the shape re-mints the question. The defect's OWN stored fingerprint refuses 409 (edit the signature, not the registry); an override that still covers the shape keeps its occurrences (the ownership rule)",
			Tags: triage, BodyRef: "PatternClear", RespRef: "FingerprintClaimRemoved"},
		// custom patterns (add-custom-patterns): the tier-0 authoring surface
		{Method: "GET", Path: "/api/v1/projects/{project}/custom-patterns", Summary: "List custom patterns",
			Desc: "The project's tier-0 routing rules (newest first) with the target defect's title/state, the match_count/last_matched_at observability pair and the active flag",
			Tags: triage, RespRef: "CustomPatternList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/custom-patterns", Summary: "Create a custom pattern",
			Desc: "Author one tier-0 rule (the 2×2: ref + autoMerge on = attach directly; ref + off = suggestions on the target, the confirm gate; standalone = autoMerge is a 400 and matches attach to the pattern-born defect minted in the same transaction). Dedup: an identical active regex pair refuses 409 naming the existing pattern — on every engine, a lost race included. The mandatory preview guard: a pattern matching >10% of the project's failures refuses 409 with the preview payload until confirmBreadth arrives. The save is bounded: past 60 s on the database its transaction rolls back and the verb answers 503 pattern-save-timeout (nothing changed; retry)",
			Tags: triage, BodyRef: "CustomPatternInput", RespRef: "CustomPatternView", Status: 201},
		{Method: "POST", Path: "/api/v1/projects/{project}/custom-patterns/preview", Summary: "Preview a pattern pair",
			Desc: "The authoring surface's check-on-server (the defect-scoped /defects/{id}/pattern/preview stays as a delegating alias): walk the project's visible failures read-only — matched/unowned/owned counts, the 10% breadth line, sample rids; a named pattern also reports its stored historical match count",
			Tags: triage, BodyRef: "CustomPatternPreviewBody", RespRef: "CustomPatternPreview"},
		{Method: "GET", Path: "/api/v1/projects/{project}/custom-patterns/{id}", Summary: "Get a custom pattern",
			Desc: "One tier-0 rule with its target's title/state", Tags: triage, RespRef: "CustomPatternView"},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/custom-patterns/{id}", Summary: "Edit a custom pattern",
			Desc: "Edit a rule: a regex change re-matches the pattern's OWN world synchronously (non-matching occurrences detach and re-resolve, covered suggestions absorb — never a project-wide scan, the no-backfill default); a standalone's regex edit rehashes its pattern-born defect in the same transaction; mode/target/autoMerge changes maintain the no-resurrection gate; active=false releases what the pattern routed. The dedup and the breadth guard run on the new shape. The save is bounded: past 60 s on the database its transaction rolls back and the verb answers 503 pattern-save-timeout (nothing changed; retry)",
			Tags: triage, BodyRef: "CustomPatternInput", RespRef: "CustomPatternView"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/custom-patterns/{id}", Summary: "Delete a custom pattern",
			Desc: "Remove the rule AND release what it routed: the target's routed occurrences detach and re-resolve through the ladder (computed first, then suggestions), their shape claims release, the gate clears when no other active replace custom targets the defect. A standalone's occurrences keep their links (the pattern-born defect lives on). The save is bounded: past 60 s on the database its transaction rolls back and the verb answers 503 pattern-save-timeout (nothing changed; retry)",
			Tags: triage, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/custom-patterns/{id}/backfill", Summary: "Start a pattern backfill",
			Desc: "The OPTIONAL long-running job (no default backfill — a new pattern attaches only new incoming results): replays the project's historical failures through the updated matcher in keyset chunks (one transaction per chunk, resumable, below consumer priority, cancelable; misses mint nothing — live ingest owns the queue)",
			Tags: triage, NoBody: true, RespRef: "PatternBackfillStatus", Status: 202},
		{Method: "GET", Path: "/api/v1/projects/{project}/custom-patterns/{id}/backfill", Summary: "Pattern backfill status",
			Desc: "The job's live progress (state/total/scanned/attached/customLinks)", Tags: triage, RespRef: "PatternBackfillStatus"},
		{Method: "POST", Path: "/api/v1/projects/{project}/custom-patterns/{id}/backfill/cancel", Summary: "Cancel a pattern backfill",
			Desc: "Stop the job after the current chunk (re-runs resume for free)", Tags: triage, NoBody: true, RespRef: "PatternBackfillStatus"},
		// the plugin rules' verbs (add-plugin-supplied-rules): the two human
		// verbs under defects:write; the switch is read under defects:read and
		// written under plugins:write at the project plane
		{Method: "POST", Path: "/api/v1/projects/{project}/custom-patterns/{id}/accept", Summary: "Accept a plugin proposal",
			Desc: "Accept a plugin's proposed rule as its author (lifecycle accepted: created_by and accepted_by are the actor, proposed_by keeps the plugin). The body is the authoring body with every field optional: absent accepts the proposal exactly as proposed (standalone, auto-merge on); a present one carries the human's edits and runs the create path's whole law (the 2×2, the pair dedup 409 naming the holder on every engine, the exact breadth preview and its 409 with the preview payload). The key's other contents are revoked as superseded. 404 on an unknown or foreign id; 409 pattern-not-a-proposal on an authored or a revoked row. The save is bounded: past 60 s on the database its transaction rolls back and the verb answers 503 pattern-save-timeout (nothing changed; retry)",
			Tags: triage, BodyRef: "CustomPatternInput", RespRef: "CustomPatternView"},
		{Method: "POST", Path: "/api/v1/projects/{project}/custom-patterns/{id}/revoke", Summary: "Revoke a plugin rule",
			Desc: "End a plugin-origin rule (proposed, accepted or auto_merged) as a tombstone: lifecycle revoked, revoked_kind human, revoked_by the actor. A live rule releases what it routed and its open suggestions first (they stay open with their candidate cleared, never dismissed). The plugin's next spawn re-proposes the content and the booking changes nothing. 400 on an authored (human) rule, pattern-not-plugin-authored: delete it instead; a second revoke is a 200 no-op answering the row. The save is bounded: past 60 s on the database its transaction rolls back and the verb answers 503 pattern-save-timeout (nothing changed; retry)",
			Tags: triage, BodyRef: "PluginRuleRevokeBody", RespRef: "CustomPatternView"},
		{Method: "GET", Path: "/api/v1/projects/{project}/custom-patterns/plugin-opt-ins", Summary: "List the plugin rule opt-ins",
			Desc: "The section's switch block: one entry per plugin that holds an opt-in row or plugin-origin rules in the project, plugin id first, with the flag, who set it and when, how many proposals wait and how many rules it merged. A plugin without an opt-in row reads off: the absence is the default",
			Tags: triage, RespRef: "PluginRuleOptInList"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/custom-patterns/plugin-opt-ins/{id}", Summary: "Set a plugin rule opt-in",
			Desc: "Flip the project admin's auto-merge switch for one plugin ({id} is the plugin id; a malformed id refuses 400). On: per key the newest waiting proposal merges fenced (standalone, supplement, the routing flag off: its matches arrive as confirm-gate suggestions on its own pattern-born defect, never as attaches) behind two gates that skip and count (a pair an active rule holds; a voided pattern-born defect), the key's other contents superseded. Off: every auto-merged rule of the plugin is revoked at once (revoked_kind optin_off) and their open suggestions released. The answer and the pattern.opt_in audit row carry the same counts: merged, superseded, skipped, revoked. The body says which way (autoMerge: boolean, required: the switch never moves by omission)",
			Tags: triage, BodyRef: "PluginRuleOptInBody", RespRef: "PluginRuleOptInOut"},
		// the manual secondary defect links (add-custom-patterns §7)
		{Method: "GET", Path: "/api/v1/projects/{project}/results/{result}/defects", Summary: "List a result's defect links",
			Desc: "The result's defect links (the primary match row first, then the manual/custom evidence rows) — the result detail's defect section read",
			Tags: triage, RespRef: "ResultDefectLinkList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/results/{result}/defects", Summary: "Attach a second defect by hand",
			Desc: "The manual secondary: link a defect to a result by hand (kind 'manual', evidence — occurrence recounts and verify evidence count match rows only; the frozen first-match stamp never rewrites; the manual link survives re-triage). Idempotent on the pair; a pair already holding its match link is a no-op. Audited",
			Tags: triage, BodyRef: "ResultDefectAttachBody", RespRef: "ResultDefectLink", Status: 201},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/results/{result}/defects/{defect}", Summary: "Detach a manual defect link",
			Desc: "Remove the result's manual (or custom-evidence) link; the MATCH row is automation's and refuses 409 (move it with re-triage or the pattern clear). Audited",
			Tags: triage, BodyRef: "PatternClear", NoBody: false, Status: 204},

		{Method: "GET", Path: "/api/v1/projects/{project}/mutes", Summary: "List mutes",
			Desc: "Mutes with reason/expiry (triage-owned view the UI joins case views on; paginated)",
			Tags: triage, RespRef: "MuteList",
			Query: []apiParam{{"case", "filter to one case id"}, {"all", "1 = include expired"}, {"limit", "page size"}, {"offset", "page offset"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/mutes", Summary: "Mute cases",
			Desc: "Mute one or many cases (reason required; optional expiry; defectId ties the mute to the defect-driven lift path — Until fixed composes with dated expiries, whichever comes first lifts). defectId against an already fixed/verified/invalid defect refuses 409 (the lift rides the transition, so such a mute would never lift — use an explicit until); a defectId re-POST is idempotent per (case, defect): the existing row answers 201 unchanged, the new call's reason/until are NOT applied (lift and re-create to change them)", Tags: triage, BodyRef: "MuteBody", RespRef: "MuteCreated", Status: 201},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/mutes/{id}", Summary: "Lift a mute",
			Desc: "Lift a mute (defect-driven mutes also lift automatically on defect fixed/invalid)", Tags: triage, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/mutes/{id}/activity", Summary: "Get mute activity",
			Desc: "The mute's activity feed (V2-B3, Q8 always-on): while a mute lives its row IS the record, so the feed serves the created event (by · when · reason · driver) on the /defects/{id}/activity shape. A lifted or expired mute deleted its row — 404 like every deleted subject; the lift itself lands on the driving defect's feed",
			Tags: triage, RespRef: "ActivityList",
			Query: []apiParam{{"limit", "page size"}, {"offset", "page offset"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/links", Summary: "List prefill-link templates",
			Desc: "Prefill-link templates from links.yaml (test/defect scopes)", Tags: triage, RespRef: "LinkList"},

		// requirements & traceability (add-requirements-traceability, slice 1;
		// the named-sources model is add-settings-ux G1-G4)
		{Method: "GET", Path: "/api/v1/projects/{project}/requirements/sources", Summary: "List requirement sources",
			Desc: "Effective traceability sources: the project's own adds plus every global source with provenance (origin global, hidden flags) — the same order the extraction engine walks (globals first, then project adds)",
			Tags: reqtags, RespRef: "RequirementSourceList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/requirements/sources", Summary: "Add a requirement source",
			Desc: "Add a project-plane source (appends at the tail; positions order the list)",
			Tags: reqtags, BodyRef: "RequirementSourceBody", RespRef: "RequirementSourceView", Status: 201},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/requirements/sources/{id}", Summary: "Update a project source",
			Desc: "Patch a PROJECT source — full replace of name + extraction fields, enabled/position optional (nil = keep; position is the drag-and-drop order). A global id is refused 409: a project hides or adds, never modifies a global",
			Tags: reqtags, BodyRef: "RequirementSourceBody", RespRef: "RequirementSourceView"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/requirements/sources/{id}", Summary: "Delete a project source",
			Desc: "Delete a PROJECT source (a global id is refused 409 with hide guidance)", Tags: reqtags, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/requirements/sources/{id}/hide", Summary: "Hide a global source",
			Desc: "Hide a GLOBAL source for this project (idempotent; only global ids — project sources disable/delete instead)",
			Tags: reqtags, NoBody: true, RespRef: "RequirementSourceView"},
		{Method: "POST", Path: "/api/v1/projects/{project}/requirements/sources/{id}/unhide", Summary: "Unhide a global source",
			Desc: "Unhide a global source (a missing hide is the honest 404)", Tags: reqtags, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/config/requirements-sources", Summary: "List global requirement sources",
			Desc: "Global-plane traceability sources — the base list every project inherits (admin config surface)",
			Tags: []string{"config"}, RespRef: "RequirementSourceList"},
		{Method: "POST", Path: "/api/v1/config/requirements-sources", Summary: "Create a global source",
			Desc: "Create a global source (the base list projects inherit unless hidden)",
			Tags: []string{"config"}, BodyRef: "RequirementSourceBody", RespRef: "RequirementSourceView", Status: 201},
		{Method: "PATCH", Path: "/api/v1/config/requirements-sources/{id}", Summary: "Update a global source",
			Desc: "Patch a global source (full replace of name + extraction fields; enabled/position optional, nil = keep)",
			Tags: []string{"config"}, BodyRef: "RequirementSourceBody", RespRef: "RequirementSourceView"},
		{Method: "DELETE", Path: "/api/v1/config/requirements-sources/{id}", Summary: "Delete a global source",
			Desc: "Delete a global source — every inheriting project loses it from its effective list (extraction changes immediately); per-project hides cascade away with it", Tags: []string{"config"}, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/requirements", Summary: "List requirements",
			Desc: "Requirement list with coverage rollup (RSQL: status==active;untested==true, coverage=lt=50, …; URL-encode the ; as %3B)",
			Tags: reqtags, RespRef: "RequirementList",
			Query: []apiParam{{"filter", "RSQL filter"}, {"order", "field:dir (key, status, coverage, cases, …)"}, {"limit", "page size"}, {"offset", "page offset"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/requirements", Summary: "Create a requirement",
			Desc: "Create a requirement manually (source=manual; code stubs are auto-provisioned at ingest)",
			Tags: reqtags, BodyRef: "RequirementCreate", RespRef: "RequirementView", Status: 201},
		{Method: "GET", Path: "/api/v1/projects/{project}/requirements/config", Summary: "Get the compat config",
			Desc: "Compat single-config view (the named-sources surface supersedes it): the first EFFECTIVE source's fields — zero config when the effective list is empty (default-empty: nothing extracts until a source exists)",
			Tags: reqtags, RespRef: "RequirementConfig"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/requirements/config", Summary: "Set the compat config",
			Desc: "Compat single-config set (superseded): upserts the project's 'requirement' source and hides the seeded global default — the old 'an explicit row IS the extraction' contract preserved",
			Tags: reqtags, BodyRef: "RequirementConfig", RespRef: "RequirementConfig"},
		{Method: "GET", Path: "/api/v1/projects/{project}/requirements/matrix", Summary: "Get the traceability matrix",
			Desc: "Traceability matrix: requirement × testRun grid (in-run latest verdicts)",
			Tags: reqtags, RespRef: "RequirementMatrix", CSV: true,
			Query: []apiParam{{"filter", "RSQL filter over requirement fields"}, {"format", "csv streams the matrix"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/requirements/scan-notes", Summary: "List scan notes",
			Desc: "Extraction values ignored by the key pattern (recorded, never fatal)",
			Tags: reqtags, RespRef: "ScanNoteList", Query: []apiParam{{"limit", "page size"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/requirements/{id}", Summary: "Get a requirement",
			Desc: "Requirement detail (id or key) with linked cases, claim sources and verdicts",
			Tags: reqtags, RespRef: "RequirementDetail"},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/requirements/{id}", Summary: "Update a requirement",
			Desc: "Patch title/description/status/external_url (manual edits to code stubs survive re-provisioning)",
			Tags: reqtags, BodyRef: "RequirementUpdate", RespRef: "RequirementView"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/requirements/{id}", Summary: "Delete a requirement",
			Desc: "Delete a requirement (links cascade)", Tags: reqtags, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/requirements/{id}/links", Summary: "Link cases to a requirement",
			Desc: "Link cases (source manual or import; code links are ingest-owned)",
			Tags: reqtags, BodyRef: "RequirementLinkBody", RespRef: "RequirementLinkResult"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/requirements/{id}/links/{case}", Summary: "Unlink a requirement case",
			Desc: "Remove a manual/import link (source='code' is refused — remove the label from the test code)",
			Tags: reqtags, NoBody: true, Status: 204, Query: []apiParam{{"source", "manual | import (default manual)"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases/{case}/prefill", Summary: "Render a prefill link",
			Desc: "Render a prefill link (title/body/url with test/defect/testrun/props namespaces; marker injected for defects)",
			Tags: triage, RespRef: "Prefill",
			Query: []apiParam{{"template", "links.yaml entry name (required)"}, {"defect", "defect id when the template has defect scope"}, {"testrun", "test run id (default: the case's latest)"}}},

		// case collaboration (openspec add-case-collaboration): comments,
		// membership/responsibility, the changelog view over audit rows.
		// Reads ride read:* (viewer); writes need comments:write (editor
		// bundle). The UI slice rides the web wave — these are the typed
		// API shapes.
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases/{case}/comments", Summary: "List case comments",
			Desc: "Comment thread on one test case (chronological, oldest first; deleted rows render as honest placeholders)",
			Tags: query, RespRef: "CommentList",
			Query: []apiParam{{"order", "asc (default, oldest first) | desc (newest first)"}, {"limit", "page size"}, {"offset", "page offset"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/testcases/{case}/comments", Summary: "Comment on a test case",
			Desc: "Comment on a test case (markdown body, optional base64 attachments riding the blob plane)",
			Tags: query, BodyRef: "CommentCreate", RespRef: "CommentView", Status: 201},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/testcases/{case}/comments/{id}", Summary: "Edit a comment",
			Desc: "Edit a comment's body (author only)",
			Tags: query, BodyRef: "CommentEdit", RespRef: "CommentView"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/testcases/{case}/comments/{id}", Summary: "Delete a comment",
			Desc: "Soft-delete a comment (author or maintainer+; stays visible as 'deleted', attachments dropped)",
			Tags: query, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases/{case}/comments/{id}/attachments/{hash}", Summary: "Stream a comment attachment",
			Desc: "Stream one comment attachment's bytes from the blob store (content-addressed, immutable). The read answers by cause: the bytes; an object the storage does not have (a frame its decoder rejects at the open alike): 404 comment-attachment-unavailable; a storage that did not answer: 503 storage-slow with Retry-After (never a 500 for a slow storage); a file the cold storage would have to answer for while it is away (unset, unmounted or refusing): 503 storage-cold-unavailable, without Retry-After (mount the disk or restore the setting; nothing is flagged or lost)",
			Tags: query},
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases/{case}/members", Summary: "List case members",
			Desc: "Case membership: the owner/reviewer/watcher rows with captured display names",
			Tags: query, RespRef: "CaseMemberList"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/testcases/{case}/members/{user}", Summary: "Set a case member",
			Desc: "Upsert one membership row (owner is exactly-one-per-case — a second owner 409s)",
			Tags: query, BodyRef: "CaseMemberPut", RespRef: "CaseMemberView", Status: 201},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/testcases/{case}/members/{user}", Summary: "Remove a case member",
			Desc: "Remove one membership row (a case may go owner-less — the empty state stays empty)",
			Tags: query, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases/{case}/changelog", Summary: "Get the case changelog",
			Desc: "Per-case change log: the audit rows (comments, membership, defect/requirement link changes), newest-first — a view, never editable",
			Tags: query, RespRef: "ChangelogList",
			Query: []apiParam{{"limit", "page size"}, {"offset", "page offset"}}},
		// Case descriptions (fix-case-description-routes): the description
		// card's wire contract over the Go seam (add-case-descriptions-
		// versions) — reads ride the case read bundle, writes the
		// case-collaboration editor bundle (comments:write).
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases/{case}/description", Summary: "Get the case description",
			Desc: "The case's description block: markdown synced from the newest result until a manual edit pins it, with the pin state, the promoted case-level labels and the manual-revision count",
			Tags: query, RespRef: "CaseDescription"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/testcases/{case}/description", Summary: "Edit the case description",
			Desc: "Manual edit: writes the description, PINS the case (later results stop overwriting; reset re-syncs), appends one tagged revision and the changelog audit row — answers the appended revision",
			Tags: query, BodyRef: "CaseDescriptionPut", RespRef: "CaseRevision"},
		{Method: "POST", Path: "/api/v1/projects/{project}/testcases/{case}/description/reset", Summary: "Reset the description to the latest",
			Desc: "Un-pin and re-sync from the case's newest result (empty when that result carries none); appends the pin revision — answers the refreshed block",
			Tags: query, NoBody: true, RespRef: "CaseDescription"},

		// settings planes & project properties (add-project-properties, backend slice)
		{Method: "GET", Path: "/api/v1/projects/{project}/settings", Summary: "List project settings",
			Desc: "Project-plane settings KV (properties: default_group_by, theme/density defaults, …)", Tags: settags, RespRef: "SettingEntryList"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/settings", Summary: "Merge project settings",
			Desc: "Merge project settings keys (validated shapes for the overlapping keys; deletion is the DELETE route)", Tags: settags, BodyRef: "SettingsSet", RespRef: "SettingEntryList"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/settings/{key}", Summary: "Delete a project setting",
			Desc: "Remove one project settings key", Tags: settags, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/settings/label-kinds", Summary: "List label kinds",
			Desc: "Label-kind registry: preseeded defaults merged with stored rows (drafts from ingest discovery included)", Tags: settags, RespRef: "LabelKindList"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/settings/label-kinds/{kind}", Summary: "Upsert a label kind",
			Desc: "Upsert one registry entry (display name, order, usage toggles; confirm a draft with status=confirmed)", Tags: settags, BodyRef: "LabelKindBody", RespRef: "LabelKind"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/settings/label-kinds/{kind}", Summary: "Delete a label kind",
			Desc: "Remove one registry entry (default kinds fall back to their built-in values)", Tags: settags, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/settings/filter-groups", Summary: "List filter groups",
			Desc: "Saved-filter groups (ordered)", Tags: settags, RespRef: "FilterGroupList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/settings/filter-groups", Summary: "Create a filter group", Tags: settags, BodyRef: "FilterGroupBody", RespRef: "FilterGroup", Status: 201},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/settings/filter-groups/{id}", Summary: "Update a filter group",
			Desc: "Rename / reorder a group (rename follows the saved filters carrying it)", Tags: settags, BodyRef: "FilterGroupBody", RespRef: "FilterGroup"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/settings/filter-groups/{id}", Summary: "Delete a filter group",
			Desc: "Delete a group (its filters keep existing, ungrouped)", Tags: settags, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/settings/effective", Summary: "Get effective settings",
			Desc: "Effective settings for the caller: the overlapping keys resolve user > project > space > org > built-in default (the instance's rows stand outside the list), every value stating its source. Beside the list, caseVersionLabel states the case version label in force for the project with its source: project, global (the instance's row, inherited) or default (off)", Tags: settags, RespRef: "EffectiveSettings"},
		// The detection policy's two reads (openspec add-policy-picker, design
		// §3): the policy merges FIELD BY FIELD with lists REPLACING over five
		// planes, so the whole-value effective-settings read above does not
		// carry it (fingerprint_policy is not an overlapping key) — this is
		// the read the policy editor renders from.
		{Method: "GET", Path: "/api/v1/projects/{project}/detection-policy", Summary: "Get the effective detection policy",
			Desc: "The project's effective detection policy (fingerprint_policy) with per-field provenance: for each of the seven knobs (case_scoped, signature_anchor, primary, fallback, suggest, enabled, detectors) the effective value and the innermost plane that answered it (project | space | org | instance | boot | default), and the value and plane that would answer with the project's own layer REMOVED (inherited — the Inherit preview; the resolver's own walk, never a client's: the role-law skips, the detectors sanitize and the boot mapping included). enabled carries its two halves apart (windows, async) — the legacy plugin_types spelling moves the async half alone, so one blended source would lie; enabled.source names the innermost plane that answered either half. Also: the stored project layer with its dialect (detection | legacy | invalid + the parse's error), the planes the resolver applied (outermost first, raw), every corrupt plane it ignored with the reason (never rendered as not set), the registry's type vocabulary (the assertion_strict warning verbatim; the js family's declared role and confidence), the bounds the form mirrors (16 entries, the detector cap, the 4096-byte value cap) and — for a legacy layer with a mappable field — a rewrite recipe — the MINIMAL rewrite (design §3.3 item 1): a detection layer that PUTs as-is and preserves today's behavior AND the project's inheritance (enabled omitted unless it must be spelled — a non-empty legacy plugin_types, or a dropped case_scoped that changes which windows store facts; each spelled list named in pins), with the formula knobs it drops; or blocked with the save path's reason. Values are the matching resolver's own answer",
			Tags: settags, RespRef: "DetectionPolicy"},
		{Method: "GET", Path: "/api/v1/projects/{project}/detection-policy/candidates", Summary: "Get detection policy candidates",
			Desc: "The live JS detector rows the PLANE may name from this project's vantage — the org tier (js:g.), the project's CURRENT space tier (js:s.) and the project's own tier (js:p.), in the listing's order — REGARDLESS of the caller's authorship (the one detector read outside the authorship filter: a project maintainer who is not a space admin sees the space's and the org's detector names, because the project plane may name them). Metadata only: id, displayId, type, slug, name, description, tier, ownerId, the active and draft generation handles, nameable + the grammar's reason — never the code or the config schema text. A draft-only row carries an empty activeGenerationId (it passes the save-time hook but keys nothing until activated). runtime is the kill switch as this read saw it (triage.js_detectors). plane accepts project only (an absent plane reads as project); any other plane is the honest 400 bad-plane",
			Tags: settags, RespRef: "DetectionPolicyCandidates",
			Query: []apiParam{{"plane", "the plane whose candidates to read: project (the only plane served — the space and org planes get their editors in a later change); absent = project"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/settings/export", Summary: "Export project settings",
			Desc: "Project-plane export: one schema-versioned JSON document (settings, label kinds, filter groups, vars, requirements + metrics config, gate policy)", Tags: settags, RespRef: "SettingsDoc"},
		{Method: "POST", Path: "/api/v1/projects/{project}/settings/import", Summary: "Import project settings",
			Desc: "Import a project-plane document: apply=false previews the diff, apply=true applies (upsert-by-key, never deletes; unknown shapes refused)", Tags: settags, BodyRef: "ImportBody", RespRef: "ImportDiff"},

		// The project repository pair (openspec add-project-git-link, design §4):
		// THE PAIR on the project row, set and cleared as a whole; the body
		// judged by internal/repo (R0 to R13), each refusal a 400 bad-repo with
		// that message; the stored value answers 200 and writes nothing.
		{Method: "PUT", Path: "/api/v1/projects/{project}/repo", Summary: "Set the project repository",
			Desc: "Store THE PAIR — the normalized web address and its provider — on the project row (normalized: scheme and host folded, one trailing / and one trailing .git dropped); an unknown or virtual project answers the project read's 404 project-not-found; the value already stored answers 200 and writes nothing", Tags: settags, BodyRef: "RepoSetBody", RespRef: "RepoPair"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/repo", Summary: "Clear the project repository",
			Desc: "Remove the pair (204; with no repository still 204 and no audit row); an unknown or virtual project answers the project read's 404", Tags: settags, NoBody: true, Status: 204},

		// gate policy (openspec add-quality-gates): one ordered rule list per
		// project, evaluated at every run finish inside the verdict-snapshot
		// transaction (report-only by default; downgrade is the opt-in).
		{Method: "GET", Path: "/api/v1/projects/{project}/gates", Summary: "Get the gate policy",
			Desc: "The project's gate policy (404 when none — no policy ≠ empty policy)", Tags: settags, RespRef: "GatePolicy"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/gates", Summary: "Replace the gate policy",
			Desc: "Replace the gate policy (whole ordered rule list + downgrade opt-in; 1..max_rules rules, whole-list replace)", Tags: settags, BodyRef: "GatePolicyBody", RespRef: "GatePolicy"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/gates", Summary: "Remove the gate policy",
			Desc: "Remove the gate policy (runs finish ungated from now on; history keeps its outcomes)", Tags: settags, NoBody: true, Status: 204},

		// Milestones + typed-dimension registry (openspec add-analytics-
		// foundations §1/§4): entity CRUD with rename/merge alias memory,
		// manual run assignment (manual always wins; '' clears +
		// re-derives), the audited Re-derive job (dry-run preview + bounded
		// apply), the per-milestone case census, and the property_keys
		// registry (scan, confirmed-type override, label-side override).
		// Writes are the project-settings:write plane (maintainer bundle);
		// the preview is a read (project-settings:read — read:* viewers).
		{Method: "GET", Path: "/api/v1/projects/{project}/milestones", Summary: "List milestones",
			Desc: "List milestones (run counts, alias counts, the frozen verdict + case-census readiness counters; archived excluded unless includeArchived=1)",
			Tags: settags, RespRef: "MilestoneList",
			Query: []apiParam{{"status", "open | released | archived filter"}, {"kind", "milestone | iteration filter"}, {"includeArchived", "1 = include archived entities"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/milestones", Summary: "Create a milestone",
			Desc: "Create a manual-origin milestone (name unique per project; a name that already resolves as an alias refuses with 409)",
			Tags: settags, BodyRef: "MilestoneBody", RespRef: "Milestone", Status: 201},
		{Method: "POST", Path: "/api/v1/projects/{project}/milestones/re-derive/preview", Summary: "Preview a re-derive",
			Desc: "Re-derive DRY RUN: what the current source rules would assign/unassign over SOURCE-derived runs (manual rows never walked; zero writes; hard examine cap — truncated=true says the walk stopped)",
			Tags: settags, RespRef: "ReDeriveReport"},
		{Method: "POST", Path: "/api/v1/projects/{project}/milestones/re-derive", Summary: "Apply a milestone re-derive",
			Desc: "Re-derive APPLY: the bounded audited job — keyset-chunked to completion, change budget limit (default 2000, max 10000), manual rows never touched, affected milestones re-fill their case census + verdict; one event_outbox row records the outcome",
			Tags: settags, BodyRef: "ReDeriveBody", RespRef: "ReDeriveReport"},
		{Method: "GET", Path: "/api/v1/projects/{project}/milestones/{id}", Summary: "Get a milestone",
			Desc: "One milestone (entity + census counters) with its alias list (names that still resolve to it after renames/merges)",
			Tags: settags, RespRef: "MilestoneView"},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/milestones/{id}", Summary: "Update a milestone",
			Desc: "Patch a milestone (rename keeps the old name resolving as an alias; releasing stamps released_at + freezes the verdict; entering released/archived force-stamps the final case census)",
			Tags: settags, BodyRef: "MilestonePatch", RespRef: "Milestone"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/milestones/{id}", Summary: "Delete a milestone",
			Desc: "Delete a milestone (409 while runs are assigned — merge it into its successor or unassign first; the old name keeps resolving after a merge)",
			Tags: settags, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/milestones/{id}/merge", Summary: "Merge milestones",
			Desc: "Merge this milestone into {into} (self-merge refuses; archived target refuses): every run repoints (source AND manual), aliases and defect stamps move, the merged name keeps resolving as an alias of the target",
			Tags: settags, BodyRef: "MilestoneMergeBody", RespRef: "Milestone"},
		{Method: "GET", Path: "/api/v1/projects/{project}/milestones/{id}/cases", Summary: "Get the milestone case census",
			Desc: "The per-milestone case census (the post-retention \"what was in X\" answer — rows survive run purge; testrunId may no longer resolve)",
			Tags: settags, RespRef: "MilestoneCaseList",
			Query: []apiParam{{"status", "passed | failed | broken | skipped | unknown filter"}, {"limit", "page size (default 50)"}, {"offset", "offset page"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/milestone", Summary: "Assign a run's milestone",
			Desc: "Assign (or clear) a run's milestone: manual always wins over derivation; milestoneId='' clears AND re-derives from the current source rules; iterations are not assignable; archived milestones take no new assignments; cross-project ids refuse",
			Tags: settags, BodyRef: "RunMilestoneBody", NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/property-keys", Summary: "List property keys",
			Desc: "The typed-dimension registry (base keys then their derived named-group fields; inferred rows carry the scan confidence, confirmed rows are operator truth)",
			Tags: settags, RespRef: "PropertyKeyList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/property-keys/scan", Summary: "Scan property value types",
			Desc: "The type-inference scan: windowed samples over run-property, label and derived-group values upsert INFERRED registry rows (confirmed rows never re-inferred over); answers the base-key confidence samples",
			Tags: settags, RespRef: "PropertyKeyScan"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/property-keys/{key}/type", Summary: "Confirm a property key type",
			Desc: "Confirm one base key's value type (operator truth — the scan never overwrites it): text|int|float|semver|date|enum|commit; a named-group regex registers the derived <key>.<group> fields (semver implies the preset); answers the refreshed registry",
			Tags: settags, BodyRef: "PropertyKeyTypeBody", RespRef: "PropertyKeyList"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/property-keys/{key}/visibility", Summary: "Hide or show a property key",
			Desc: "Picker visibility only: a hidden key vanishes from the filter/grouping pickers and the suggest key feed while the data stays and queries referencing it still answer (saved URLs degrade gracefully); answers the refreshed registry",
			Tags: settags, BodyRef: "PropertyKeyVisibilityBody", RespRef: "PropertyKeyList"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/settings/label-kinds/{kind}/type", Summary: "Confirm a label kind type",
			Desc: "Confirm one label kind's value type (the label-side override of the shared type system; materializes the registry row when absent)",
			Tags: settags, BodyRef: "LabelKindTypeBody", NoBody: true, Status: 204},
		// Milestone source rules (analytics S4c — the Settings→Milestones
		// topic): the two-plane rule list the derivation walks (globals
		// first, then project adds), same shape as the requirements-
		// sources family. Reads viewer-accessible; writes maintainer/
		// admin per plane.
		{Method: "GET", Path: "/api/v1/projects/{project}/milestones/sources", Summary: "List milestone sources",
			Desc: "Effective milestone sources: the project's own adds plus every global with provenance (origin global) and hidden flags — the order the derivation engine walks (globals first, then project adds by position)",
			Tags: settags, RespRef: "MilestoneSourceList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/milestones/sources", Summary: "Add a milestone source",
			Desc: "Add a project-plane source rule (appends at the tail; position orders the walk)",
			Tags: settags, BodyRef: "MilestoneSourceBody", RespRef: "MilestoneSourceView", Status: 201},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/milestones/sources/{id}", Summary: "Update a milestone source",
			Desc: "Patch a PROJECT source rule — nil fields keep; a global id is refused (a project hides or adds, never modifies a global)",
			Tags: settags, BodyRef: "MilestoneSourceBody", RespRef: "MilestoneSourceView"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/milestones/sources/{id}", Summary: "Delete a milestone source",
			Desc: "Delete a PROJECT source rule (a global id is refused with hide guidance)", Tags: settags, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/milestones/sources/{id}/hide", Summary: "Hide a milestone source",
			Desc: "Hide a GLOBAL source for this project (idempotent; only global ids — project rules disable/delete instead)",
			Tags: settags, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/projects/{project}/milestones/sources/{id}/unhide", Summary: "Unhide a milestone source",
			Desc: "Unhide a global source (a missing hide is the honest 404)", Tags: settags, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/config/milestone-sources", Summary: "List global milestone sources",
			Desc: "Global-plane milestone sources — the base list every project inherits unless hidden (admin config surface)",
			Tags: []string{"config"}, RespRef: "MilestoneSourceList"},
		{Method: "POST", Path: "/api/v1/config/milestone-sources", Summary: "Create a global milestone source",
			Desc: "Create a global source rule (the base list projects inherit unless hidden)",
			Tags: []string{"config"}, BodyRef: "MilestoneSourceBody", RespRef: "MilestoneSourceView", Status: 201},
		{Method: "PATCH", Path: "/api/v1/config/milestone-sources/{id}", Summary: "Update a global milestone source",
			Desc: "Patch a global source rule (nil fields keep; a project-plane id is refused)",
			Tags: []string{"config"}, BodyRef: "MilestoneSourceBody", RespRef: "MilestoneSourceView"},
		{Method: "DELETE", Path: "/api/v1/config/milestone-sources/{id}", Summary: "Delete a global milestone source",
			Desc: "Delete a global source — every inheriting project loses it from its effective list (derivation changes immediately); per-project hides cascade away with it", Tags: []string{"config"}, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/results/group-by", Summary: "List group-by options",
			Desc: "Results-tree group_by options: builtin composites plus registry kinds (use_tree, not hidden, not draft)", Tags: query, RespRef: "GroupByOptions"},
		{Method: "GET", Path: "/api/v1/projects/{project}/results/groupings", Summary: "List report groupings",
			Desc: "The report/tree grouping tabs, settings-derived (grouping_options project setting, ordered subset; default Suites only — the web's single source for the tab list)", Tags: query, RespRef: "GroupingTabs"},
		{Method: "GET", Path: "/api/v1/projects/{project}/config/vars", Summary: "List project variables",
			Desc: "Project template variables: project rows, global fallback rows, and the merged effective set", Tags: settags, RespRef: "ProjectVars"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/config/vars", Summary: "Upsert project variables",
			Desc: "Upsert project template variables (global fallback applies at render; locked names refuse with 409)", Tags: settags, BodyRef: "VarsSet", RespRef: "ProjectVars"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/config/vars/{name}", Summary: "Delete a project variable",
			Desc: "Delete a project template variable (renders fall back to the global scope)", Tags: settags, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/settings/export", Summary: "Export global settings",
			Desc: "Global-plane export (admin): non-secret runtime settings + global template vars, one schema-versioned document", Tags: admin, RespRef: "SettingsDoc"},
		{Method: "POST", Path: "/api/v1/settings/import", Summary: "Import global settings",
			Desc: "Import a global-plane document (admin): preview diff or apply; secret-shaped and locked names are skipped with warnings", Tags: admin, BodyRef: "ImportBody", RespRef: "ImportDiff"},
		{Method: "GET", Path: "/api/v1/me/prefs", Summary: "Get my preferences",
			Desc: "Own preferences (settings:self — the principal is the resource)", Tags: settags, RespRef: "SettingEntryList"},
		{Method: "PUT", Path: "/api/v1/me/prefs", Summary: "Merge my preferences",
			Desc: "Merge own preferences (default project, theme, density, table columns — server-side, per principal)", Tags: settags, BodyRef: "SettingsSet", RespRef: "SettingEntryList"},
		{Method: "DELETE", Path: "/api/v1/me/prefs/{key}", Summary: "Remove a preference",
			Desc: "Remove one own preference", Tags: settags, NoBody: true, Status: 204},
		{Method: "DELETE", Path: "/api/v1/me/prefs", Summary: "Reset my preferences",
			Desc: "Reset EVERY own preference (add-settings-redesign: the total reset — keys unknown to this registry included). The shared anonymous principal (auth=none) is refused: prefs sync needs a signed-in user", Tags: settags, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/me/prefs/export", Summary: "Export my preferences",
			Desc: "Own-preferences export document", Tags: settags, RespRef: "SettingsDoc"},
		{Method: "POST", Path: "/api/v1/me/prefs/import", Summary: "Import my preferences",
			Desc: "Import own preferences (preview or apply — same document shape)", Tags: settags, BodyRef: "ImportBody", RespRef: "ImportDiff"},
		{Method: "GET", Path: "/api/v1/me/nav-badges", Summary: "Get nav badge counts",
			Desc: "Nav badge counts for one project (add-ux-overhaul G6): new testruns/testcases since client visit stamps, open defects, storage usage vs cap (usage:read holders only)", Tags: settags, RespRef: "NavBadges",
			Query: []apiParam{{"project", "project scope (required)"}, {"since_runs", "unix ms — count testruns created after (absent = 0)"}, {"since_cases", "unix ms — count testcases first seen after (absent = 0)"}}},

		// notification subscriptions (add-notifications): the self plane is
		// notify:self semantics (KindSelf — the principal is the resource);
		// the admin manage plane needs explicit notify:read / notify:write
		// keys (read:* never unlocks it — subscriptions carry other
		// people's addresses).
		{Method: "GET", Path: "/api/v1/me/notifications", Summary: "List my subscriptions",
			Desc: "Own subscriptions (notify:self — the principal is the resource)", Tags: []string{"notifications"}, RespRef: "NotificationSubscriptionList"},
		{Method: "POST", Path: "/api/v1/me/notifications", Summary: "Create a subscription",
			Desc: "Create a subscription for yourself (audience is forced to user:<me>; eventType, channel required)", Tags: []string{"notifications"}, BodyRef: "NotificationSubscriptionBody", RespRef: "NotificationSubscription", Status: 201},
		{Method: "GET", Path: "/api/v1/me/notifications/channels", Summary: "List notification channels",
			Desc: "Available channel plugins (running events-capable plugins and the event types each subscribes to)", Tags: []string{"notifications"}, RespRef: "NotificationChannelList"},
		{Method: "GET", Path: "/api/v1/me/notifications/{id}", Summary: "Get a subscription",
			Desc: "One own subscription (foreign rows 404)", Tags: []string{"notifications"}, RespRef: "NotificationSubscription"},
		{Method: "PUT", Path: "/api/v1/me/notifications/{id}", Summary: "Update a subscription",
			Desc: "Update an own subscription (partial body; the audience stays user:<me>)", Tags: []string{"notifications"}, BodyRef: "NotificationSubscriptionBody", RespRef: "NotificationSubscription"},
		{Method: "DELETE", Path: "/api/v1/me/notifications/{id}", Summary: "Delete a subscription",
			Desc: "Delete an own subscription", Tags: []string{"notifications"}, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/notifications", Summary: "List all subscriptions",
			Desc: "Admin: every subscription (optional ?audience= filter; notify:read — read:* never unlocks this)", Tags: []string{"notifications"}, RespRef: "NotificationSubscriptionList",
			Query: []apiParam{{"audience", "exact audience filter (user:<id> | group:<name> | project:<id>)"}}},
		{Method: "POST", Path: "/api/v1/notifications", Summary: "Create any subscription",
			Desc: "Admin: create a subscription for any audience (notify:write)", Tags: []string{"notifications"}, BodyRef: "NotificationSubscriptionBody", RespRef: "NotificationSubscription", Status: 201},
		{Method: "GET", Path: "/api/v1/notifications/{id}", Summary: "Get any subscription",
			Desc: "Admin: one subscription (notify:read)", Tags: []string{"notifications"}, RespRef: "NotificationSubscription"},
		{Method: "PUT", Path: "/api/v1/notifications/{id}", Summary: "Update any subscription",
			Desc: "Admin: update a subscription — mute, redirect, re-scope (notify:write)", Tags: []string{"notifications"}, BodyRef: "NotificationSubscriptionBody", RespRef: "NotificationSubscription"},
		{Method: "DELETE", Path: "/api/v1/notifications/{id}", Summary: "Delete any subscription",
			Desc: "Admin: delete a subscription (notify:write)", Tags: []string{"notifications"}, NoBody: true, Status: 204},

		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/attachments/upload", Summary: "Start a tus upload",
			Desc: "tus creation (+creation-with-upload): Upload-Length/Tus-Resumable/Upload-Metadata (filename, mime, sha256, resultfile); Location answers the mount-relative upload URL — the whole tus 1.0.0 protocol (creation, HEAD/PATCH/DELETE resume, OPTIONS discovery) lives under this mount",
			Tags: []string{"uploads"}, Binary: true, NoBody: true, Status: 201,
			Headers: []apiParam{{"Tus-Resumable", "1.0.0 (required)"}, {"Upload-Length", "total bytes (or Upload-Defer-Length)"},
				{"Upload-Metadata", "tus pairs: filename (required), mime, sha256 (base64 end-to-end checksum), resultfile (declaring result's source file)"}}},
		{Method: "HEAD", Path: "/api/v1/projects/{project}/testruns/{testRun}/attachments/upload/{id}", Summary: "Query tus upload offset",
			Desc: "tus offset query: Upload-Offset for byte-exact resume",
			Tags: []string{"uploads"}, NoBody: true, Status: 200,
			Headers: []apiParam{{"Tus-Resumable", "1.0.0"}}},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/testruns/{testRun}/attachments/upload/{id}", Summary: "Append upload bytes",
			Desc: "tus chunk append: Content-Range-free, Content-Type application/offset+octet-stream, Upload-Offset continuation",
			Tags: []string{"uploads"}, Binary: true, NoBody: true, Status: 204,
			Headers: []apiParam{{"Tus-Resumable", "1.0.0 (required)"}, {"Upload-Offset", "must equal the server's current offset (HEAD first on resume)"},
				{"Content-Type", "application/offset+octet-stream"}}},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/testruns/{testRun}/attachments/upload/{id}", Summary: "Abort a tus upload",
			Desc: "tus termination: drop the staged upload (nothing lands in the blob store)",
			Tags: []string{"uploads"}, NoBody: true, Status: 204,
			Headers: []apiParam{{"Tus-Resumable", "1.0.0 (required)"}}},
		{Method: "OPTIONS", Path: "/api/v1/projects/{project}/testruns/{testRun}/attachments/upload", Summary: "Tus protocol discovery",
			Desc: "tus protocol discovery: Tus-Version, Tus-Extension, Tus-Max-Size (authenticated like the rest of the plane)",
			Tags: []string{"uploads"}, NoBody: true, Status: 200},
		{Method: "OPTIONS", Path: "/api/v1/projects/{project}/testruns/{testRun}/attachments/upload/{id}", Summary: "Tus discovery (resource path)",
			Desc: "tus protocol discovery on the resource path",
			Tags: []string{"uploads"}, NoBody: true, Status: 200},

		{Method: "GET", Path: "/api/v1/events", Summary: "Stream events (SSE)",
			Desc: "Multiplexed SSE stream (topics, Last-Event-ID resume, proxy-hostile headers); a Last-Event-ID outside the retained window (older than the oldest retained event, newer than the newest, or nothing retained) gets one `resume:reset` event (data {\"action\":\"reset\",\"reason\":…}, no id): refetch state and keep streaming; version resolves at connection time",
			Tags: live, SSE: true,
			Query:   []apiParam{{"topics", "comma list: project.<id>, testrun.<id>, * (all)"}},
			Headers: []apiParam{{"Last-Event-ID", "resume marker from a prior stream"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/heartbeat", Summary: "Record a testRun heartbeat",
			Desc: "Record testRun activity for the timeout finisher (crashed-agent detection)",
			Tags: live, RespRef: "Heartbeat"},
		{Method: "POST", Path: "/api/v1/projects/{project}/testruns/{testRun}/upload-lease", Summary: "Begin or refresh the upload lease",
			Desc: "Uploader handshake (idempotent): the first POST opens a live testRun's upload lease, every POST refreshes it; while warm the run presents uploading and the implicit/timeout finishes hold off. The response carries the grace window — refresh at ~grace/3",
			Tags: live, RespRef: "UploadLease"},

		// admin surface (specs 08/09) — admin-surface scopes (keys:read/write,
		// settings:read/write, audit:read, config:read/write); the middleware
		// resolves (principal, project, action) for these like every route.
		{Method: "POST", Path: "/api/v1/admin/keys", Summary: "Create an API key",
			Desc: "Create an API key (scopes, projects, pinned API version; the plaintext token returns exactly once, as data.token — the top-level token is the same value, deprecated)",
			Tags: admin, BodyRef: "KeyCreate", RespRef: "KeyCreated", Status: 201},
		{Method: "GET", Path: "/api/v1/admin/keys", Summary: "List API keys",
			Desc: "List API keys (no hashes, no tokens)", Tags: admin, RespRef: "KeyList"},
		{Method: "GET", Path: "/api/v1/admin/keys/{id}", Summary: "Get an API key",
			Desc: "Get one API key", Tags: admin, RespRef: "KeyView"},
		{Method: "DELETE", Path: "/api/v1/admin/keys/{id}", Summary: "Revoke an API key",
			Desc: "Revoke an API key with immediate effect (rotation: create-new → switch → revoke)", Tags: admin, RespRef: "KeyRevoked"},
		{Method: "GET", Path: "/api/v1/settings", Summary: "List runtime settings",
			Desc: "List runtime settings (secret-typed values are write-only: never rendered)", Tags: admin, RespRef: "SettingList"},
		{Method: "PUT", Path: "/api/v1/settings", Summary: "Upsert a runtime setting",
			Desc: "Upsert a runtime setting (locked env vars win; secret-typed values are stored write-only)", Tags: admin, BodyRef: "SettingSet", RespRef: "SettingView"},
		{Method: "DELETE", Path: "/api/v1/settings/{name}", Summary: "Delete a runtime setting", Tags: admin, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/admin/triage/resolution-policy", Summary: "Get the global triage policy",
			Desc: "The global-plane resolution policy (stored row + the built-in default; the validated editor for settings name triage.resolution)", Tags: admin, RespRef: "GlobalResolution"},
		{Method: "PUT", Path: "/api/v1/admin/triage/resolution-policy", Summary: "Set the global triage policy",
			Desc: "Validate and upsert the global-plane resolution policy (the effective answer for every project without a tighter layer)", Tags: admin, BodyRef: "ResolutionPolicyBody", RespRef: "ResolutionPolicy"},
		// Storage usage analytics (openspec add-storage-analytics-retention
		// A7/A8): the admin-plane read — every figure comes from the blobs
		// ledger, the usage_snapshots series or a DB probe (zero
		// storage-backend calls); reads carry usage:read and are audited.
		{Method: "GET", Path: "/api/v1/admin/usage", Summary: "Get storage usage analytics",
			Desc: "Storage usage analytics (openspec add-usage-precompute: served from the precomputed usage rollup — the latest usage_snapshots bucket — never live ledger aggregation; as_of stamps the data): blob bytes (dedupe-aware — per-project figures are NOT additive; the org total is the UNION of distinct hashes), pinned bytes, DB bytes (org = measured whole-DB, project = labeled row-proportional estimate), row/attachment counts, quota state incl. unreachable, the effective retention ladder + rules, next-sweep estimate, and the daily snapshot trend. as_of=0 means no rollup exists yet and the figures answered live",
			Tags: admin, RespRef: "UsageView"},
		{Method: "POST", Path: "/api/v1/admin/usage/refresh", Summary: "Recompute the usage rollup now",
			Desc: "The freshness verb (add-usage-precompute): recomputes the usage rollup from the live ledger on demand (the maintenance cost — seconds at ref-heavy shapes) and answers the SAME envelope as the GET with the advanced as_of stamp. Derived data only (usage_snapshots) — rides the usage:read plane and is audited like every usage read",
			Tags: admin, RespRef: "UsageView",
			Query: []apiParam{{"scope", "org (default) | project"}, {"project", "project id (scope=project)"}, {"days", "trend length in days (default 14, max 366)"}}},
		{Method: "GET", Path: "/api/v1/admin/audit", Summary: "Query the audit log",
			Desc: "Query the audit log (key admin, config reloads, settings changes)", Tags: admin, RespRef: "AuditList",
			Query: []apiParam{{"limit", "page size (default 100, max 1000)"}, {"offset", "page offset"}}},
		{Method: "GET", Path: "/api/v1/admin/config/export", Summary: "Export the effective config",
			Desc: "Export the effective config as testorama.yaml (secrets never exported; ?effective=1 marks DB overrides)", Tags: admin,
			Query: []apiParam{{"effective", "1 = include DB runtime overrides (marked)"}}},
		{Method: "GET", Path: "/api/v1/admin/config/status", Summary: "Get config load status",
			Desc: "Config load status (drift alarm, pending-restart boot keys, layer sources)", Tags: admin, RespRef: "ConfigStatus"},
		{Method: "POST", Path: "/api/v1/admin/config/reload", Summary: "Reload the config dir",
			Desc: "Trigger a config-dir reload (invalid files keep the last good config + raise the alarm)", Tags: admin, RespRef: "ConfigStatus"},

		// template vars + run link templates (add-link-templates)
		{Method: "GET", Path: "/api/v1/config/vars", Summary: "List template variables",
			Desc: "Template variables: {var.*} with locked/editable origins + the readable {env.*} allowlist", Tags: admin, RespRef: "VarsPayload"},
		{Method: "PUT", Path: "/api/v1/config/vars", Summary: "Upsert template variables",
			Desc: "Upsert editable template variables (deployment-locked names refuse with 409; locked wins at render time)", Tags: admin, BodyRef: "VarsSet", RespRef: "VarsPayload"},
		{Method: "DELETE", Path: "/api/v1/config/vars/{name}", Summary: "Delete a template variable",
			Desc: "Delete an editable template variable (locked names refuse with 409)", Tags: admin, BodyRef: "VarsSet", RespRef: "VarsPayload"},
		{Method: "GET", Path: "/api/v1/config/links", Summary: "List link templates",
			Desc: "Run link templates (links.yaml entries locked, API rows editable) + the namespaces/filters they may use", Tags: admin, RespRef: "RunLinkConfig"},
		{Method: "PUT", Path: "/api/v1/config/links", Summary: "Replace link templates",
			Desc: "Replace the API-managed link templates (links.yaml entries win and refuse overwrites; unknown placeholders reported at save, not at render)", Tags: admin, BodyRef: "RunLinksSet", RespRef: "RunLinkList"},
		{Method: "DELETE", Path: "/api/v1/config/links/{name}", Summary: "Delete a link template",
			Desc: "Delete one API-managed link template (links.yaml-owned names refuse with 409)", Tags: admin, RespRef: "RunLinkList"},
		{Method: "POST", Path: "/api/v1/config/links/preview", Summary: "Preview a link template",
			Desc: "Render a template against one test run (most recent by default); unresolved placeholders are reported, not failed", Tags: admin, BodyRef: "RunLinkPreview", RespRef: "RunLinkPreviewResult"},

		// tracker integrations (add-tracker-integrations)
		{Method: "GET", Path: "/api/v1/config/trackers", Summary: "List tracker definitions",
			Desc: "Tracker definitions: trackers.yaml entries locked, API rows editable, secrets collapsed to has-value flags", Tags: admin, RespRef: "TrackerConfig"},
		{Method: "PUT", Path: "/api/v1/config/trackers", Summary: "Replace tracker definitions",
			Desc: "Replace the API-managed tracker definitions (trackers.yaml entries win and refuse overwrites; secret fields refuse with 400)", Tags: admin, BodyRef: "TrackersSet", RespRef: "TrackerList"},
		{Method: "DELETE", Path: "/api/v1/config/trackers/{name}", Summary: "Delete a tracker definition",
			Desc: "Delete one API-managed tracker definition (trackers.yaml-owned names refuse with 409)", Tags: admin, RespRef: "TrackerList"},
		{Method: "POST", Path: "/api/v1/config/trackers/preview", Summary: "Preview tracker templates",
			Desc: "Render a tracker's issue title/body templates against one defect (latest occurrence's test run fills {testrun.*})", Tags: admin, BodyRef: "TrackerPreview", RespRef: "TrackerPreviewResult"},
		{Method: "GET", Path: "/api/v1/projects/{project}/trackers", Summary: "List effective trackers",
			Desc: "Effective, enabled trackers serving this project (redacted views)", Tags: triage, RespRef: "TrackerList"},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}/issues", Summary: "List defect issues",
			Desc: "Every issue linked to the defect: manual paste-a-URL links + tracker-filed issues, URL-deduped, newest first (chips: manual | tracker source)", Tags: triage, RespRef: "DefectIssueList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects/{id}/issues", Summary: "Link an issue by URL",
			Desc: "Link an existing issue by URL (github.com/gitlab.com issue URLs parse to tracker+issueRef; anything else http(s) is a custom link; re-pasting the same URL refreshes its row)", Tags: triage, BodyRef: "DefectIssueLinkAdd", RespRef: "DefectIssueRow", Status: 201},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/defects/{id}/issues/{name}", Summary: "Remove an issue link",
			Desc: "Remove one manual issue link (tracker-filed mappings are the plane's rows and answer the same 404)", Tags: triage, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}/issue-draft", Summary: "Render an issue draft",
			Desc: "The copy-issue-text composer render — the SAME server-side fn the create endpoint files (title/message/traceback/environment/frequency/cases/runs/history/patterns)", Tags: triage, RespRef: "DefectIssueDraft",
			Query: []apiParam{{"sections", "comma list (default: everything but patterns)"}, {"format", "markdown | text (default markdown)"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects/{id}/issues/create", Summary: "File an issue on a tracker",
			Desc: "Create the issue on a configured tracker NOW and store the link (title/body render server-side from the composer when not provided; 409 no-tracker / issue-exists / create-queued; 502 on a tracker outage)", Tags: triage, BodyRef: "DefectIssueCreate", RespRef: "DefectIssueCreated", Status: 201},
		// Typed external links (add-defect-typed-links): the GENERIC
		// surface — every type, the registry, the open/closed lifecycle —
		// for both v1 owners.
		{Method: "GET", Path: "/api/v1/projects/{project}/defects/{id}/extlinks", Summary: "List a defect's typed links",
			Desc: "The defect's typed external links grouped by the org registry (links newest first + the registry in render order; manual rows unioned with the tracker plane's read-only mappings as type issue, URL-deduped)", Tags: triage, RespRef: "ExtLinkList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/defects/{id}/extlinks", Summary: "Add a typed link",
			Desc: "Link any http(s) URL with a registry type (unknown or absent type falls back to other; re-pasting the same URL refreshes its row without touching the state; lnk_ ids)", Tags: triage, BodyRef: "ExtLinkAdd", RespRef: "ExtLinkRow", Status: 201},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/defects/{id}/extlinks/{name}", Summary: "Remove a typed link",
			Desc: "Remove one manual link (tracker mappings are the plane's rows and answer the same 404)", Tags: triage, NoBody: true, Status: 204},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/defects/{id}/extlinks/{name}", Summary: "Open or close a typed link",
			Desc: "Flip a manual link's open/closed lifecycle (gated by the type's has_state — a stateless type answers 409; the closed-button ask)", Tags: triage, BodyRef: "ExtLinkState", RespRef: "ExtLinkRow"},
		{Method: "GET", Path: "/api/v1/projects/{project}/testcases/{case}/extlinks", Summary: "List a case's typed links",
			Desc: "The case's typed external links (manual rows only in v1 — the tracker sync mapping is defect-owned) + the registry in render order", Tags: query, RespRef: "ExtLinkList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/testcases/{case}/extlinks", Summary: "Add a typed case link",
			Desc: "Link any http(s) URL with a registry type to the case (requirement references are the v1 shape; unknown type falls back to other)", Tags: query, BodyRef: "ExtLinkAdd", RespRef: "ExtLinkRow", Status: 201},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/testcases/{case}/extlinks/{name}", Summary: "Remove a typed case link",
			Desc: "Remove one manual case link", Tags: query, NoBody: true, Status: 204},
		{Method: "PATCH", Path: "/api/v1/projects/{project}/testcases/{case}/extlinks/{name}", Summary: "Open or close a typed case link",
			Desc: "Flip a manual case link's lifecycle (gated by the type's has_state)", Tags: query, BodyRef: "ExtLinkState", RespRef: "ExtLinkRow"},
		{Method: "GET", Path: "/api/v1/config/link-types", Summary: "List link types",
			Desc: "The org-wide link-type registry in render order (key, label, icon name, has_state, builtin; seeded issue/requirement/other)", Tags: admin, RespRef: "LinkTypeList"},
		{Method: "PUT", Path: "/api/v1/config/link-types", Summary: "Replace link types",
			Desc: "Replace the registry (list order = position): relabel/re-icon/re-order freely; the builtin issue type cannot be dropped or de-stated (the tracker plane depends on it); a type links still reference refuses the drop with its count (409)", Tags: admin, BodyRef: "LinkTypesSet", RespRef: "LinkTypeList"},
		{Method: "GET", Path: "/api/v1/projects/{project}/trackers/{name}/jobs", Summary: "List tracker jobs",
			Desc: "Tracker job queue for one tracker (visible status incl. failures and retries)", Tags: triage, RespRef: "TrackerJobList",
			Query: []apiParam{{"state", "pending | running | done | failed | all (default all)"}, {"limit", "page size (default 50)"}}},
		{Method: "POST", Path: "/api/v1/trackers/{name}/webhook", Summary: "Receive a tracker webhook",
			Desc: "Tracker webhook IN (GitHub/Jira): HMAC-SHA256 signature-verified, replay-deduped; comment → defect note, issue state → defect state via the tracker's state map", Tags: []string{"ingest"}, BodyRef: "TrackerWebhook", RespRef: "TrackerWebhookResult",
			Headers: []apiParam{{"X-Hub-Signature-256", "sha256=<hex HMAC of the raw body> (required; refused 401 without/invalid)"}, {"X-GitHub-Delivery", "GitHub delivery id (replay dedupe key; Jira events dedupe on a body hash)"}}},

		// user management (add-user-management): login + sessions + the me
		// plane are the auth surface (login self-guards with a per-IP
		// limiter; the me plane is settings:self semantics); the management
		// surface is admin-scoped (users/groups are admin resources — read:*
		// never unlocks them).
		{Method: "POST", Path: "/api/v1/auth/login", Summary: "Log in",
			Desc: "Login (bcrypt + per-IP rate cap): mint a long-lived bearer session; the token returns exactly once and never travels in cookies",
			Tags: []string{"users"}, BodyRef: "LoginBody", RespRef: "LoginResult"},
		// OIDC single sign-on (add-mcp-oidc): the browser-facing flow on
		// the login plane — public to the scope middleware like
		// auth/login, self-guarded (per-IP login limiter), inert 503
		// unless an issuer is configured.
		{Method: "GET", Path: "/api/v1/auth/oidc/status", Summary: "Get SSO status",
			Desc: "Is single sign-on configured (the login door's probe; issuer + scopes when on, configured=false otherwise — OIDC is opt-in)",
			Tags: []string{"users"}, RespRef: "OIDCStatus"},
		{Method: "GET", Path: "/api/v1/auth/oidc/login", Summary: "Start SSO login",
			Desc: "Start SSO: mint state + PKCE verifier, set the tor_oidc_state cookie, 302 to the issuer's authorize endpoint (?next= is a same-origin resume path; discovery failures answer 502 — never a redirect)",
			Tags: []string{"users"}, Query: []apiParam{{"next", "relative path to resume at after the round-trip (default the dashboard)"}}},
		{Method: "GET", Path: "/api/v1/auth/oidc/callback", Summary: "SSO callback",
			Desc: "SSO callback: state parameter must match the tor_oidc_state cookie and a live single-use flow; the code is redeemed with the server-stored PKCE verifier, identity maps onto an EXISTING user by verified email, a session is minted as the httpOnly tor_session cookie, and the browser 302s back to /login?sso=ok (errors land as ?sso=err&reason=…)",
			Tags: []string{"users"}, Query: []apiParam{{"code", "the issuer's authorization code"}, {"state", "the flow state from the login start"}, {"error", "issuer-side error (redirects back with reason=idp)"}}},
		{Method: "POST", Path: "/api/v1/auth/oidc/session", Summary: "Claim the SSO session",
			Desc: "Claim the SSO session for the SPA: same-origin only; exchange the tor_session cookie for the login endpoint's own {token, expires_at, user} shape (the same credential, now in the Bearer slot)",
			Tags: []string{"users"}, NoBody: true, RespRef: "LoginResult"},
		{Method: "POST", Path: "/api/v1/auth/logout", Summary: "Log out",
			Desc: "Revoke the presenting session (self plane; non-session principals 204 silently)",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/auth/sessions", Summary: "List my sessions",
			Desc: "Own login sessions (self plane: id, name, created/expires/last-used)",
			Tags: []string{"users"}, RespRef: "SessionList"},
		{Method: "DELETE", Path: "/api/v1/auth/sessions/{id}", Summary: "Revoke a session",
			Desc: "Revoke one own session (foreign rows 404)",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/me", Summary: "Get my profile",
			Desc: "Who am I: the user profile with groups and effective per-project access (roles, scopes, standing-filter boundary); flat principal summary for keys/admin",
			Tags: []string{"users"}, RespRef: "MeProfile"},
		{Method: "PUT", Path: "/api/v1/me/password", Summary: "Change my password",
			Desc: "Change own password (current password required; every OTHER session is revoked)",
			Tags: []string{"users"}, BodyRef: "PasswordChange", NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/me/tokens", Summary: "Create a personal token",
			Desc: "Mint a personal access token (an API key capped at YOUR effective scopes at mint — excess scopes refuse 400 naming the scope; omitted scopes = exactly-as-capable-as-me across the token's projects; the token returns exactly once, as data.token — the top-level token is the same value, deprecated)",
			Tags: []string{"users"}, BodyRef: "PATCreate", RespRef: "KeyCreated", Status: 201},
		{Method: "GET", Path: "/api/v1/me/tokens", Summary: "List my personal tokens",
			Desc: "Own personal tokens (name, scopes, created, last-used — never the key material)",
			Tags: []string{"users"}, RespRef: "KeyList"},
		{Method: "DELETE", Path: "/api/v1/me/tokens/{id}", Summary: "Revoke a personal token",
			Desc: "Revoke one own personal token (immediate effect; foreign tokens 404)",
			Tags: []string{"users"}, RespRef: "KeyRevoked"},
		{Method: "POST", Path: "/api/v1/admin/users", Summary: "Create a user",
			Desc: "Create a user (bcrypt password optional — without one the user cannot log in; service accounts)",
			Tags: []string{"users"}, BodyRef: "UserCreate", RespRef: "UserRecord", Status: 201},
		{Method: "GET", Path: "/api/v1/admin/users", Summary: "List users",
			Desc: "List users (no password hashes anywhere on the surface)",
			Tags: []string{"users"}, RespRef: "UserList"},
		{Method: "GET", Path: "/api/v1/admin/users/{id}", Summary: "Get a user",
			Desc: "One user with their groups, direct per-project roles and direct space grants",
			Tags: []string{"users"}, RespRef: "UserDetail"},
		{Method: "PUT", Path: "/api/v1/admin/users/{id}", Summary: "Update a user",
			Desc: "Update a user (partial; password = admin reset that revokes every session of the user; disabling revokes too)",
			Tags: []string{"users"}, BodyRef: "UserUpdate", RespRef: "UserRecord"},
		{Method: "DELETE", Path: "/api/v1/admin/users/{id}", Summary: "Delete a user",
			Desc: "Delete a user (memberships, roles and sessions cascade; own account refuses)",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "PUT", Path: "/api/v1/admin/users/{id}/roles/{project}", Summary: "Set a user project role",
			Desc: "Set the user's DIRECT role in a project (viewer|developer|maintainer|admin|service; standing_filter is the user-level visibility predicate, validated as RSQL)",
			Tags: []string{"users"}, BodyRef: "RoleAssign", RespRef: "RoleAssigned"},
		{Method: "PUT", Path: "/api/v1/admin/users/{id}/org-role", Summary: "Set a user org role",
			Desc: "Set (or suspend) the target's home-org membership — the plane-1 escalation ladder: only owners assign admins/owners, org admins assign up to maintainer, the instance plane assigns anything (every write audited)",
			Tags: []string{"users"}, BodyRef: "OrgRoleSet", RespRef: "UserRecord"},
		{Method: "DELETE", Path: "/api/v1/admin/users/{id}/roles/{project}", Summary: "Clear a user project role",
			Desc: "Clear the user's direct role in a project (group roles keep applying)",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/admin/groups", Summary: "Create a group",
			Tags: []string{"users"}, BodyRef: "GroupCreate", RespRef: "GroupRecord", Status: 201},
		{Method: "GET", Path: "/api/v1/admin/groups", Summary: "List groups",
			Desc: "List groups with member counts",
			Tags: []string{"users"}, RespRef: "GroupList"},
		{Method: "GET", Path: "/api/v1/admin/groups/{id}", Summary: "Get a group",
			Desc: "One group with members and per-project role assignments",
			Tags: []string{"users"}, RespRef: "GroupDetail"},
		{Method: "PUT", Path: "/api/v1/admin/groups/{id}", Summary: "Rename a group",
			Desc: "Rename / redescription a group",
			Tags: []string{"users"}, BodyRef: "GroupUpdate", RespRef: "GroupRecord"},
		{Method: "DELETE", Path: "/api/v1/admin/groups/{id}", Summary: "Delete a group",
			Desc: "Delete a group (memberships, role assignments, and group-scoped saved filters cascade)",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "POST", Path: "/api/v1/admin/groups/{id}/members/{member}", Summary: "Add a group member",
			Desc: "Add a user to a group (idempotent)",
			Tags: []string{"users"}, RespRef: "MemberResult"},
		{Method: "DELETE", Path: "/api/v1/admin/groups/{id}/members/{member}", Summary: "Remove a group member",
			Desc: "Remove a user from a group (idempotent)",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "PUT", Path: "/api/v1/admin/groups/{id}/roles/{project}", Summary: "Set a group project role",
			Desc: "Set the group's role in a project (effective roles = union of group roles + the user's direct role; standing_filter defines what members SEE here)",
			Tags: []string{"users"}, BodyRef: "RoleAssign", RespRef: "RoleAssigned"},
		{Method: "DELETE", Path: "/api/v1/admin/groups/{id}/roles/{project}", Summary: "Clear a group project role",
			Desc: "Clear the group's role in a project",
			Tags: []string{"users"}, NoBody: true, Status: 204},

		// virtual projects (add-virtual-projects): admin-plane CRUD + the
		// partial-visibility audit
		{Method: "POST", Path: "/api/v1/admin/virtual-projects", Summary: "Create a virtual project",
			Desc: "Create a virtual project (read-only view: member projects + optional testRun-RSQL predicate; members must be real projects, virtual-of-virtual refuses, and every member must share ONE space — cross-space mixes refuse naming the offenders)",
			Tags: []string{"projects"}, RespRef: "VirtualProjectView", Status: 201},
		{Method: "GET", Path: "/api/v1/admin/virtual-projects", Summary: "List virtual projects",
			Desc: "List virtual projects (members in order, predicate, position)",
			Tags: []string{"projects"}, RespRef: "VirtualProjectList"},
		{Method: "GET", Path: "/api/v1/admin/virtual-projects/{id}", Summary: "Get a virtual project",
			Desc: "One virtual project",
			Tags: []string{"projects"}, RespRef: "VirtualProjectView"},
		{Method: "GET", Path: "/api/v1/admin/virtual-projects/{id}/visibility", Summary: "Audit virtual visibility",
			Desc: "Partial-visibility audit: effective member coverage per user and per group + per-member gap lists (the exclamation-marker data)",
			Tags: []string{"projects"}, RespRef: "VirtualCoverage"},
		{Method: "PUT", Path: "/api/v1/admin/virtual-projects/{id}", Summary: "Update a virtual project",
			Desc: "Update a virtual project (partial; replacing members revalidates every id — and EVERY write revalidates the one-space law on the effective member set, so a grandfathered cross-space row refuses edits until repaired)",
			Tags: []string{"projects"}, RespRef: "VirtualProjectView"},
		{Method: "DELETE", Path: "/api/v1/admin/virtual-projects/{id}", Summary: "Delete a virtual project",
			Desc: "Delete a virtual project (member rows cascade; the real projects are untouched)",
			Tags: []string{"projects"}, NoBody: true, Status: 204},

		// spaces (add-spaces): single-level project containers — admin-plane
		// CRUD + membership + the space-grant role lanes + the space KV plane
		{Method: "POST", Path: "/api/v1/admin/spaces", Summary: "Create a space",
			Desc: "Create a space (single-level container: navigation grouping, one-grant-covers-many roles, a middle settings plane)",
			Tags: []string{"users"}, BodyRef: "SpaceCreate", RespRef: "SpaceRecord", Status: 201},
		{Method: "GET", Path: "/api/v1/admin/spaces", Summary: "List spaces",
			Desc: "List spaces (member-project counts; position, name order)",
			Tags: []string{"users"}, RespRef: "SpaceList"},
		{Method: "GET", Path: "/api/v1/admin/spaces/{id}", Summary: "Get a space",
			Desc: "One space with member projects and every space-grant assignment",
			Tags: []string{"users"}, RespRef: "SpaceDetail"},
		{Method: "PUT", Path: "/api/v1/admin/spaces/{id}", Summary: "Update a space",
			Desc: "Update a space (partial: name, description, position)",
			Tags: []string{"users"}, BodyRef: "SpaceUpdate", RespRef: "SpaceRecord"},
		{Method: "DELETE", Path: "/api/v1/admin/spaces/{id}", Summary: "Delete a space",
			Desc: "Delete a space (member projects become ungrouped — FK SET NULL; grants cascade; nothing else changes)",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "PUT", Path: "/api/v1/admin/spaces/{id}/icon", Summary: "Set the space icon",
			Desc: "Upload the space icon (raw svg or png body — the client crops and downscales to a 128px square first; the server re-caps at 512px/128 KiB and sanitizes svg). Stored on the blob plane; served at GET /api/v1/spaces/{id}/icon",
			Tags: []string{"users"}, RespRef: "SpaceIconSet", Status: 200},
		{Method: "DELETE", Path: "/api/v1/admin/spaces/{id}/icon", Summary: "Clear the space icon",
			Desc: "Remove the space icon (the letter fallback answers in its place)",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/spaces/{id}/icon", Summary: "The space icon bytes",
			Desc: "Serve the space icon (png or sanitized svg — CSP-pinned; ETag is the content hash; members of the space only)",
			Tags: []string{"projects"}, NoBody: true, Status: 200},
		{Method: "POST", Path: "/api/v1/admin/spaces/{id}/projects/{project}", Summary: "Assign a project to a space",
			Desc: "Assign a project to a space (one hop: replaces any previous membership; audited)",
			Tags: []string{"users"}, Status: 200},
		{Method: "DELETE", Path: "/api/v1/admin/spaces/{id}/projects/{project}", Summary: "Unassign a project",
			Desc: "Unassign a project from this space (the project becomes ungrouped; audited)",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/admin/spaces/{id}/settings", Summary: "List space settings",
			Desc: "Space-plane settings KV (the middle plane: user > project > space > global)",
			Tags: settags, RespRef: "SettingEntryList"},
		{Method: "PUT", Path: "/api/v1/admin/spaces/{id}/settings", Summary: "Merge space settings",
			Desc: "Merge space settings keys (fills the gap for member projects without their own value)",
			Tags: settags, BodyRef: "SettingsSet", RespRef: "SettingEntryList"},
		{Method: "DELETE", Path: "/api/v1/admin/spaces/{id}/settings/{key}", Summary: "Delete a space setting",
			Desc: "Delete one space settings key",
			Tags: settags, NoBody: true, Status: 204},
		{Method: "PUT", Path: "/api/v1/admin/users/{id}/space-roles/{space}", Summary: "Set a user space role",
			Desc: "Set the user's DIRECT role on a space (fills every member project without an explicit grant; explicit project roles always win)",
			Tags: []string{"users"}, BodyRef: "RoleAssign", Status: 200},
		{Method: "DELETE", Path: "/api/v1/admin/users/{id}/space-roles/{space}", Summary: "Clear a user space role",
			Desc: "Clear the user's direct grant on a space",
			Tags: []string{"users"}, NoBody: true, Status: 204},
		{Method: "PUT", Path: "/api/v1/admin/groups/{id}/space-roles/{space}", Summary: "Set a group space role",
			Desc: "Set the group's role on a space (one grant covers every member project without explicit grants)",
			Tags: []string{"users"}, BodyRef: "RoleAssign", Status: 200},
		{Method: "DELETE", Path: "/api/v1/admin/groups/{id}/space-roles/{space}", Summary: "Clear a group space role",
			Desc: "Clear the group's grant on a space",
			Tags: []string{"users"}, NoBody: true, Status: 204},

		// orgs (add-orgs-tenancy slice 3): the ROOT plane (instance-scope org
		// CRUD, orgs:read|write — the saas-root lane riding the operations
		// plane) + the ORG ADMIN surface (members, the org settings tier,
		// the org's PATs — org-governance, org-bound to the caller's own org)
		{Method: "POST", Path: "/api/v1/admin/orgs", Summary: "Create an org",
			Desc: "Create an org (the tenancy root; slug is the URL identity: 1-20 chars, lowercase DNS-label grammar, reserved infra labels refused)",
			Tags: []string{"admin"}, Status: 201},
		{Method: "GET", Path: "/api/v1/admin/orgs", Summary: "List orgs",
			Desc: "List orgs with census counts (members, projects, spaces) — instance plane",
			Tags: []string{"admin"}},
		{Method: "PUT", Path: "/api/v1/admin/orgs/{id}", Summary: "Rename an org",
			Desc: "Rename an org (partial: name, slug; a slug rename changes the HOST — the old slug lands in the root-plane 301 redirect table, current owner always wins)",
			Tags: []string{"admin"}},
		{Method: "DELETE", Path: "/api/v1/admin/orgs/{id}", Summary: "Delete an org",
			Desc: "Delete an org (refuses while members/projects/spaces/keys exist; the instance's last org is untouchable)",
			Tags: []string{"admin"}, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/admin/orgs/{id}", Summary: "Get an org",
			Desc: "One org with census counts (org governance: org-bound admins see their own org; a foreign id 404s like an unknown one)",
			Tags: []string{"users"}},
		{Method: "GET", Path: "/api/v1/admin/orgs/{id}/members", Summary: "List org members",
			Desc: "The org's membership roster with org roles and door state (the org admin surface)",
			Tags: []string{"users"}},
		{Method: "GET", Path: "/api/v1/admin/orgs/{id}/settings", Summary: "List org settings",
			Desc: "The org settings tier (KV org scope: ui.* keys feed the effective resolution user > project > space > org > default; secret-class keys are write-only, never rendered)",
			Tags: settags},
		{Method: "PUT", Path: "/api/v1/admin/orgs/{id}/settings", Summary: "Merge org settings",
			Desc: "Merge org settings keys (typed validation: oidc.*, smtp.*, retention.default_days, storage.url, ui.*; the enumerated per-org DB-backed list)",
			Tags: settags},
		{Method: "DELETE", Path: "/api/v1/admin/orgs/{id}/settings/{key}", Summary: "Delete an org setting",
			Desc: "Delete one org settings key",
			Tags: settags, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/admin/orgs/{id}/tokens", Summary: "List org personal tokens",
			Desc: "The org's personal access tokens (names, scopes, revocation state — never secrets; every PAT is org-bound by construction)",
			Tags: []string{"users"}},
		{Method: "DELETE", Path: "/api/v1/admin/orgs/{id}/tokens/{key}", Summary: "Revoke an org personal token",
			Desc: "Revoke one of the org's PATs (the admin's emergency lane; audited)",
			Tags: []string{"users"}, NoBody: true, Status: 204},

		// metric history (add-metric-history): registry, series, settings,
		// chart preferences
		{Method: "GET", Path: "/api/v1/projects/{project}/metrics", Summary: "List metrics",
			Desc: "Metric registry: extracted metric names with types, units, quarantine flags",
			Tags: []string{"metrics"}, RespRef: "MetricRegistryList"},
		{Method: "GET", Path: "/api/v1/projects/{project}/metrics/settings", Summary: "Get metric settings",
			Desc: "Project metric settings: extraction toggle (off|auto|strict) + dim allowlist",
			Tags: []string{"metrics"}, RespRef: "MetricSettingsView"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/metrics/settings", Summary: "Update metric settings",
			Desc: "Update the extraction toggle and dim allowlist (identity vs breakdown classes)",
			Tags: []string{"metrics"}, BodyRef: "MetricSettingsBody", RespRef: "MetricSettingsView"},
		{Method: "GET", Path: "/api/v1/projects/{project}/metrics/series", Summary: "Query metric series",
			Desc: "Filtered series query: window, dims, case; group_by over point context (env.*, label.*, param.*, dim.*), with per-run summaries",
			Tags: []string{"metrics"}, RespRef: "MetricSeries",
			Query: []apiParam{{"name", "metric name (required)"}, {"case", "restrict to one case id"},
				{"from", "window lower bound (epoch ms or ISO-8601)"}, {"to", "window upper bound"},
				{"dims", "key=value point-dim filter (repeatable)"}, {"group_by", "dim.<k> | env.<k> | label.<name> | param.<name> | tag"},
				{"limit", "max points (default 2000, max 10000)"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/metrics/{name}/chart", Summary: "Get a chart preference",
			Desc: "Chart preference: stored override when valid, else the auto-proposed default by value type",
			Tags: []string{"metrics"}, RespRef: "ChartView"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/metrics/{name}/chart", Summary: "Store a chart preference",
			Desc: "Store a chart preference ({query, option} — JSON-safe ECharts option subset; functions/eval-like strings rejected)",
			Tags: []string{"metrics"}, BodyRef: "ChartPrefBody", RespRef: "ChartView"},

		// state snapshots (add-state-snapshots): DR export/import of the
		// human-entered half of the DB.
		{Method: "GET", Path: "/api/v1/projects/{project}/snapshot", Summary: "Export the project snapshot",
			Desc: "Export the project state snapshot: fresh from the DB by default (?store=1 also persists it as the next meta version), or a stored object (?stored=1 = latest pointer, ?version=N = one state-v{N}.json)",
			Tags: admin, RespRef: "StateSnapshot",
			Query: []apiParam{{"store", "1 = also write the snapshot as the next meta/{project}/state-v{n}.json (X-Testorama-Snapshot-Version names it)"},
				{"stored", "1 = return the latest stored snapshot (pointer object)"},
				{"version", "read one stored state-v{N}.json (explicit file)"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/snapshot/import", Summary: "Import a project snapshot",
			Desc: "Import a state snapshot: schema_version check (future version = 409), v1→vN transformer chain, idempotent upserts by stable ids; secrets are never snapshotted and never restored",
			Tags: admin, BodyRef: "StateSnapshot", RespRef: "SnapshotImport"},

		// plugin registration/admin surface (add-plugin-system slice 2b): one
		// live token per plugin id (re-register rotates), peppered digests at
		// rest, raw tokens shown exactly once. The status list merges host
		// lifecycle (state, dispatch dead-letter counters, last heartbeat)
		// with the registration binding. Admin resource: plugins:read/write.
		{Method: "POST", Path: "/api/v1/plugins", Summary: "Register a plugin",
			Desc: "Register a plugin and mint its token (shown ONCE; re-registering rotates — the previous token stops verifying immediately); optional dir is validated against the operator-owned plugin root but never starts a process",
			Tags: []string{"plugins"}, BodyRef: "PluginRegister", RespRef: "PluginRegistered", Status: 201},
		{Method: "GET", Path: "/api/v1/plugins", Summary: "List plugins",
			Desc: "Plugin list/status: host lifecycle state, health (last heartbeat), transform-dispatch pending/dropped counters, digest pin, and the registration token binding (never the token)",
			Tags: []string{"plugins"}, RespRef: "PluginList"},
		{Method: "POST", Path: "/api/v1/plugins/verify", Summary: "Verify a plugin token",
			Desc: "Resolve a presented plugin token (torp_…) to its identity: id, scopes, issued-at — the same verification path plugin callbacks will ride",
			Tags: []string{"plugins"}, BodyRef: "PluginTokenVerify", RespRef: "PluginVerified"},
		{Method: "GET", Path: "/api/v1/plugins/{id}", Summary: "Get a plugin",
			Desc: "One plugin's status (host state + registration binding)",
			Tags: []string{"plugins"}, RespRef: "PluginStatus"},
		{Method: "GET", Path: "/api/v1/plugins/{id}/health", Summary: "Probe plugin health",
			Desc: "Live health.check probe (same wire path the heartbeat fan-out uses); 409 when the plugin is not running",
			Tags: []string{"plugins"}, RespRef: "PluginHealth"},
		{Method: "POST", Path: "/api/v1/plugins/{id}/disable", Summary: "Disable a plugin",
			Desc: "Stop a plugin's process (operator disable; in-flight transform calls settle per the plugin's fail policy, new batches carry a shorter chain)",
			Tags: []string{"plugins"}, RespRef: "PluginMutated"},
		{Method: "POST", Path: "/api/v1/plugins/{id}/enable", Summary: "Enable a plugin",
			Desc: "Re-arm a disabled plugin (streaks reset, fresh supervision); refused for plugins disabled by config",
			Tags: []string{"plugins"}, RespRef: "PluginMutated"},
		{Method: "POST", Path: "/api/v1/plugins/{id}/token", Summary: "Rotate a plugin token",
			Desc: "Rotate the plugin's token (new token shown ONCE, old stops verifying; omitted scopes keep the current grant)",
			Tags: []string{"plugins"}, BodyRef: "PluginTokenRotate", RespRef: "PluginRotated"},
		{Method: "DELETE", Path: "/api/v1/plugins/{id}/token", Summary: "Revoke a plugin token",
			Desc: "Revoke the plugin's live token (verification fails from now on; the registration row is removed)",
			Tags: []string{"plugins"}, RespRef: "PluginMutated"},
		{Method: "DELETE", Path: "/api/v1/plugins/{id}", Summary: "Unregister a plugin",
			Desc: "Unregister: revoke the token and disable a loaded plugin (the manifest stays discovered; re-register or enable brings it back)",
			Tags: []string{"plugins"}, RespRef: "PluginUnregistered"},

		// observability (spec 11): admin status detail; /metrics, /healthz and
		// /readyz live outside /api/v1 (Prometheus/kube conventions) and are
		// therefore not part of this versioned table.
		{Method: "GET", Path: "/api/v1/status", Summary: "Get server status",
			Desc: "Server status: version, supported API versions, plugin registry health, config snapshot age + drift", Tags: admin, RespRef: "Status"},

		// analytics proxy lane (openspec add-pluggable-analytics) — the TUI's
		// forwarding surface (results:read, the same session/PAT the TUI
		// already holds). Zero telemetry when unconfigured: active answers
		// false and the event POST drops everything (204).
		{Method: "GET", Path: "/api/v1/analytics/active", Summary: "Check analytics status",
			Desc: "Analytics active check — the TUI calls this ONCE on connect; {active:false} means it never sends another analytics call (provider: none|umami|plausible; errors: error-tracking on)",
			Tags: []string{"analytics"}, RespRef: "AnalyticsActive"},
		{Method: "POST", Path: "/api/v1/analytics/event", Summary: "Send an analytics event",
			Desc: "Forward one TUI analytics event (closed grammar: tui_view, tui_connected, compare_mode, filter_applied, export_used, grouping_used — feature variants only, no data content); 204 always (fire-and-forget: the server forwards to the configured provider or drops when unset)",
			Tags: []string{"analytics"}, BodyRef: "AnalyticsEvent", NoBody: true, Status: 204},
	}
}

// OpenAPIRoute is the public view of one documented route (method +
// pattern), for drift checks against the mounted mux.
type OpenAPIRoute struct {
	Method string
	Path   string
}

// OpenAPIRoutes lists the documented v1 routes (method + mounted pattern).
func OpenAPIRoutes() []OpenAPIRoute {
	rts := apiRoutes()
	out := make([]OpenAPIRoute, 0, len(rts))
	for _, rt := range rts {
		out = append(out, OpenAPIRoute{Method: rt.Method, Path: rt.Path})
	}
	return out
}

// OpenAPIv1 renders the OpenAPI 3.0 document for the v1 surface,
// deterministically (maps marshal with sorted keys).
func OpenAPIv1() ([]byte, error) {
	doc := map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       "Testorama API",
			"version":     "v1",
			"description": "Self-hosted Allure-native test-results platform.\n\nAPI versioning is Stripe-style (spec 10): send Testorama-Version with any supported dated version to preview it; responses always echo the effective version. Clients must ignore unknown fields: additive changes ship without a version bump; while the product is in alpha (no customer yet) a breaking change lands in every version at once, with no field gated by version and no dated version cut; from the first customer on, a dated version is frozen and a breaking change cuts a new dated version.",
		},
		"servers": []any{map[string]any{"url": "/"}},
		"tags": []any{
			map[string]any{"name": "ingest", "description": "TestRun lifecycle and result uploads"},
			map[string]any{"name": "query", "description": "Read API: filtering, paging, facets, saved filters, exports"},
			map[string]any{"name": "live", "description": "SSE event stream and heartbeats"},
			map[string]any{"name": "ops", "description": "Health and operations"},
			map[string]any{"name": "triage", "description": "Defects, triage queue, mutes, prefill links (spec 12)"},
			map[string]any{"name": "metrics", "description": "Metric history: registry, series, chart preferences (add-metric-history)"},
			map[string]any{"name": "uploads", "description": "Resumable large-artifact uploads (tus 1.0.0 protocol mount, add-tus-uploads)"},
			map[string]any{"name": "imports", "description": "Remote imports: server-side URL pull + report snapshots (add-remote-import)"},
			map[string]any{"name": "detectors", "description": "JS detector authoring (add-js-detector-runtime): the tier-scoped registry, immutable drafts, the two-pass preview and the activation — js:<g|s|p>.<slug> types"},
		},
		"paths": buildPaths(),
		"components": map[string]any{
			"schemas": buildSchemas(),
		},
	}
	return json.MarshalIndent(doc, "", "  ")
}

var pathParamRe = regexp.MustCompile(`\{([^}]+)\}`)

func buildPaths() map[string]any {
	paths := map[string]any{}
	for _, rt := range apiRoutes() {
		item, _ := paths[rt.Path].(map[string]any)
		if item == nil {
			item = map[string]any{}
			paths[rt.Path] = item
		}
		op := map[string]any{
			"summary": rt.Summary,
			"tags":    rt.Tags,
		}
		if rt.Desc != "" {
			op["description"] = rt.Desc
		}
		if rt.Deprecated {
			op["deprecated"] = true
		}
		var params []any
		for _, m := range pathParamRe.FindAllStringSubmatch(rt.Path, -1) {
			params = append(params, map[string]any{
				"name": m[1], "in": "path", "required": true,
				"schema": map[string]any{"type": "string"},
			})
		}
		for _, p := range rt.Query {
			params = append(params, map[string]any{
				"name": p.Name, "in": "query", "description": p.Desc,
				"schema": map[string]any{"type": "string"},
			})
		}
		for _, p := range rt.Headers {
			params = append(params, map[string]any{
				"name": p.Name, "in": "header", "description": p.Desc,
				"schema": map[string]any{"type": "string"},
			})
		}
		if len(params) > 0 {
			op["parameters"] = params
		}
		if rt.BodyRef != "" {
			content := map[string]any{"schema": ref(rt.BodyRef)}
			if rt.Example != "" {
				// The example must be valid JSON — the generator asserts it.
				content["example"] = json.RawMessage(rt.Example)
			}
			op["requestBody"] = map[string]any{
				"required": true,
				"content":  map[string]any{"application/json": content},
			}
		} else if rt.Binary {
			op["requestBody"] = map[string]any{
				"required": true,
				"content": map[string]any{
					"multipart/form-data": map[string]any{"schema": map[string]any{
						"type": "object", "properties": map[string]any{
							"file": map[string]any{"type": "array", "items": map[string]any{"type": "string", "format": "binary"}}}}},
					"application/zip":          map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}},
					"application/json":         map[string]any{"schema": ref("ResultPost")},
					"application/octet-stream": map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}},
				},
			}
		}
		resps := map[string]any{}
		status := rt.Status
		if status == 0 {
			status = 200
		}
		switch {
		case rt.SSE:
			resps["200"] = map[string]any{
				"description": "Event stream (text/event-stream)",
				"content":     map[string]any{"text/event-stream": map[string]any{"schema": map[string]any{"type": "string"}}},
			}
		case rt.NoBody:
			resps[strStatus(status)] = map[string]any{"description": "No content"}
		case rt.CSV:
			resps[strStatus(status)] = map[string]any{
				"description": "CSV body (text/csv; async jobs answer 202 with a status object when over the streaming cap)",
				"content": map[string]any{
					"text/csv":         map[string]any{"schema": map[string]any{"type": "string"}},
					"application/json": map[string]any{"schema": ref(rt.RespRef)},
				},
			}
		case rt.Attachment:
			// One attachment's bytes: the serving layer derives the exact
			// Content-Type from the strict inline allowlist (images/video
			// inline with their natural type, everything else downloads as
			// an inert type) — the entry set is the superset.
			resps[strStatus(status)] = map[string]any{
				"description": "The attachment bytes (content-addressed; ETag = blob hash, immutable; active content types download, never execute)",
				"content": map[string]any{
					"application/octet-stream": map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}},
					"image/png":                map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}},
					"image/jpeg":               map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}},
					"application/zip":          map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}},
				},
			}
		case rt.RespRef != "":
			resps[strStatus(status)] = map[string]any{
				"description": "OK",
				"content":     map[string]any{"application/json": map[string]any{"schema": ref(rt.RespRef)}},
			}
		default:
			resps[strStatus(status)] = map[string]any{"description": "OK"}
		}
		if rt.Accepted { // async export alternate
			resps["202"] = map[string]any{
				"description": "Result set over the streaming cap: async export job",
				"content":     map[string]any{"application/json": map[string]any{"schema": ref("ExportAccepted")}},
			}
		}
		if rt.Method == "POST" && rt.Path == "/api/v1/projects/{project}/testruns" {
			resps["200"] = map[string]any{
				"description": "Idempotent re-create: the existing testRun",
				"content":     map[string]any{"application/json": map[string]any{"schema": ref("TestRun")}},
			}
		}
		resps["400"] = map[string]any{
			"description": "Bad request (or unsupported Testorama-Version — Supported-Versions lists the options)",
			"content":     map[string]any{"application/json": map[string]any{"schema": ref("APIError")}},
		}
		if strings.Contains(rt.Path, "{id}") || strings.Contains(rt.Path, "{testRun}") ||
			strings.Contains(rt.Path, "{case}") {
			resps["404"] = map[string]any{
				"description": "Not found",
				"content":     map[string]any{"application/json": map[string]any{"schema": ref("APIError")}},
			}
		}
		op["responses"] = resps
		item[strings.ToLower(rt.Method)] = op
	}
	return paths
}

func strStatus(code int) string {
	switch code {
	case 200:
		return "200"
	case 201:
		return "201"
	case 202:
		return "202"
	case 204:
		return "204"
	}
	return "200"
}

func ref(name string) map[string]any {
	return map[string]any{"$ref": "#/components/schemas/" + name}
}

// pluginCandidateFields is the exact field set of one plugins[] entry of
// the candidates read (the client's PluginPolicyCandidate, design
// section 6); every field is required on a 200.
var pluginCandidateFields = []string{
	"type", "pluginId", "detectorId", "name", "description", "role", "confidence", "strictness",
	"warning", "generation", "state", "configKey", "nameable", "reason",
}

// --- hand-structured schemas ------------------------------------------------------

func obj(desc string, props map[string]any, required ...string) map[string]any {
	m := map[string]any{"type": "object", "description": desc}
	if props != nil {
		m["properties"] = props
	}
	if len(required) > 0 {
		req := make([]any, 0, len(required))
		for _, r := range required {
			req = append(req, r)
		}
		m["required"] = req
	}
	return m
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

// deprecatedStr is str() with the Schema Object's own `deprecated` flag.
// The emitter already writes that flag at the OPERATION level (apiRoute's
// Deprecated); a response FIELD carries it the same way — the mint
// answer's top-level `token` (fix-alpha3-key-and-error-contract), kept
// for older clients until its dated removal and marked so a reader's
// tooling sees it.
func deprecatedStr(desc string) map[string]any {
	m := str(desc)
	m["deprecated"] = true
	return m
}

func boolean(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

// mapof is the free-form map obj() cannot express: EVERY key holds the
// same item schema (key → items), not a set of named properties. Passing
// a {"type":"object", …} schema map as obj()'s props argument produced
// invalid JSON Schema (a bare string under properties) — this is the
// correct spelling for key→value planes.
func mapof(desc string, items map[string]any) map[string]any {
	m := map[string]any{"type": "object", "description": desc}
	if items != nil {
		m["additionalProperties"] = items
	}
	return m
}

// detectionPolicyField types one policy knob's provenance with its value
// kind — the wire's effective/inherited are bool, string, a string list
// or the detectors map per knob (a typed property, never a polymorphic
// one: the docs plugin renders every property by its type).
func detectionPolicyField(kind, desc string) map[string]any {
	v := map[string]any{"description": desc}
	switch kind {
	case "bool":
		v["type"] = "boolean"
	case "string":
		v["type"] = "string"
	case "[]string":
		v["type"] = "array"
		v["items"] = map[string]any{"type": "string"}
	case "object":
		v["type"] = "object"
		v["additionalProperties"] = map[string]any{"description": "raw config JSON"}
	}
	return obj("One knob's provenance: the effective value and the innermost plane that answered it; the value and the plane that would answer with the project's own layer REMOVED (inherited — the resolver's own walk). Every field carries inheritedSource, attributed over the inherited run by the same law as source (design §10 item 7)", map[string]any{
		"effective": v, "source": str("the innermost plane that answered: project | space | org | instance | boot | default"),
		"inherited": v, "inheritedSource": str("the plane that would answer with this project's layer removed — the same attribution law over the inherited run: project never appears; boot only when the deployment's config spells the knob"),
	})
}

func num(desc string) map[string]any {
	return map[string]any{"type": "integer", "format": "int64", "description": desc}
}
func boo(desc string) map[string]any          { return map[string]any{"type": "boolean", "description": desc} }
func arr(items map[string]any) map[string]any { return map[string]any{"type": "array", "items": items} }

func counts() map[string]any {
	return obj("TestRun counters", map[string]any{
		"passed": num("passed results"), "failed": num("failed results"),
		"broken": num("broken results"), "skipped": num("skipped results"),
		"unknown": num("unknown results"), "total": num("total results"),
		"flaky":      num("cases whose retries disagreed within the testRun"),
		"knownFails": num("fails linked to OPEN defects at the finish snapshot (defect-aware verdict)"),
		"newFails":   num("fails with no open-defect link at the finish snapshot"),
	})
}

func buildSchemas() map[string]any {
	testRunProps := map[string]any{
		"id": str("testRun id"), "projectId": str("owning project"),
		"externalRef": str("CI-provided testRun identity"), "title": str("testRun title"),
		"lifecycle": str("live | finished | closed"), "verdict": str("failed | unstable | passed | no-results — derived: fails with no open-defect link = failed; fails all linked to open defects = unstable; zero fails with results = passed; zero results = no-results (never a green read for an empty run)"),
		"finishReason": str("explicit | implicit-batch | heartbeat | timeout"),
		"counters":     counts(), "createdAt": num("epoch ms"),
		"startedAt": num("epoch ms, first result start"), "endedAt": num("epoch ms, last result stop"),
		"finishedAt": num("epoch ms"),
		"gate": obj("finish-time quality-gate outcome (absent when the run finished with no policy): outcome + the evaluated rule snapshot + violated rules with reasons + skipped rules", map[string]any{
			"outcome":   str("passed | violated"),
			"downgrade": boo("whether the policy opted into verdict downgrade"),
			"rules":     arr(ref("GateRule")),
			"violated":  arr(ref("GateViolation")),
			"skipped":   arr(ref("GateViolation")),
		}),
	}
	return map[string]any{
		"APIError": obj("Error envelope", map[string]any{
			"status": num("HTTP status"), "error": str("machine-readable code"),
			"message": str("human-readable message"), "guidance": str("how to fix it (when known)"),
			"batchId": str("quarantine batch on 409 testrun-closed"),
		}, "status", "error", "message"),
		"PluginRegister": obj("Register/rotate a plugin (the token binds id + scopes; at most one live token per id)", map[string]any{
			"id":     str("plugin id (manifest grammar, e.g. testorama.hello)"),
			"scopes": arr(str("granted scope: resource:action, read:* or * (god-scope wildcards rejected at mint)")),
			"dir":    str("optional manifest dir — absolute, INSIDE the configured plugin root; validated, never started by this call"),
		}, "id", "scopes"),
		"PluginRegistered": obj("Registration result — the raw token exists exactly once, in THIS response", map[string]any{
			"id": str("plugin id"), "scopes": arr(str("granted scopes")),
			"rotated":   boo("true when a previous token existed and was invalidated"),
			"issued_at": str("RFC3339"), "token": str("torp_… — store it now; it is never shown or stored again"),
		}, "id", "token"),
		"PluginList": obj("Plugin list/status (host lifecycle merged with registrations)", map[string]any{
			"data": arr(ref("PluginStatus")),
		}),
		"PluginStatus": obj("One plugin's admin status (raw tokens and digests never appear)", map[string]any{
			"id": str("plugin id"), "name": str("manifest name"), "version": str("plugin semver"),
			"api": str("manifest api range"), "state": str("loaded | starting | running | restarting | disabled | stopped | unloaded (registered, no process)"),
			"enabled": boo("enabled by plugins.yaml"), "capabilities": arr(str("declared capability")),
			"restarts": num("crash recoveries since host start"), "last_error": str("most recent failure detail"),
			"digest_pin": str("plugins.yaml entrypoint pin (sha256:<hex>; absent = unpinned)"),
			"dispatch": obj("transform-dispatcher dead-letter accounting", map[string]any{
				"pending": num("admitted, not yet completed jobs"), "dropped": num("jobs dead-lettered at admission"),
			}),
			"health": obj("last health.check view (heartbeat fan-out or explicit probe)", map[string]any{
				"status": str("ok | degraded | unreachable"), "detail": str("plugin-provided detail"), "at": str("RFC3339"),
			}),
			"token": obj("registration binding", map[string]any{
				"scopes": arr(str("granted scopes")), "issued_at": str("RFC3339"),
				"issued_by": str("admin principal that minted"), "last_used_at": str("RFC3339; absent = never verified"),
			}),
		}),
		"PluginHealth": obj("Live health.check result", map[string]any{
			"status": str("plugin-reported status, e.g. ok"), "detail": str("plugin-reported detail"),
		}),
		"PluginMutated": obj("Admin mutation result", map[string]any{
			"id": str("plugin id"), "state": str("resulting state (disabled | starting)"),
			"revoked": boo("token revoked (token routes)"),
		}),
		"PluginRotated": obj("Rotation result — the raw token exists exactly once, in THIS response", map[string]any{
			"id": str("plugin id"), "scopes": arr(str("granted scopes")), "token": str("torp_… — store it now; it is never shown or stored again"),
		}, "id", "token"),
		"PluginUnregistered": obj("Unregister result", map[string]any{
			"id": str("plugin id"), "revoked": boo("token revoked"), "disabled": boo("process stopped"),
		}),
		"PluginTokenRotate": obj("Rotate body (omitted scopes keep the current grant)", map[string]any{
			"scopes": arr(str("new scope set; omit to keep the current grant")),
		}),
		"PluginTokenVerify": obj("Verify body", map[string]any{
			"token": str("torp_… to resolve"),
		}, "token"),
		"NotificationSubscription": obj("One notification routing rule (add-notifications): who wants which events, to which channel plugin, filtered + batched", map[string]any{
			"id":         str("subscription id"),
			"audience":   str("user:<id> | group:<name> | project:<id>"),
			"projectId":  str("project scope ('' = all projects)"),
			"eventType":  str("testrun.finished | defect.created | defect.updated | defect.state_changed | schedule.failed | gate.outcome | * (all)"),
			"channel":    str("channel plugin id (e.g. testorama.email)"),
			"recipient":  str("channel address the plugin interprets (e.g. an email address); control characters and whitespace are refused (injection gate)"),
			"predicate":  str("one comparison 'field op value' over the event payload (field resolves into the counters sub-map); '' = match all — e.g. 'verdict != passed', 'newFails > 0'"),
			"digest":     str("immediate | per-run (flush when the run finishes; run-less events flush next pass) | daily (one notification per subscription per day)"),
			"quietStart": num("quiet-hours start, minutes since local midnight (-1 = none)"),
			"quietEnd":   num("quiet-hours end (exclusive); a window may wrap midnight"),
			"muted":      boo("muted subscriptions match nothing (skipped + audited)"),
			"createdBy":  str("creator principal"),
			"createdAt":  num("epoch ms"), "updatedAt": num("epoch ms"),
		}),
		"NotificationSubscriptionList": obj("", map[string]any{
			"data": arr(ref("NotificationSubscription")),
		}),
		"NotificationSubscriptionBody": obj("Create/update body (all fields optional on update; create needs eventType + channel, and audience on the admin plane)", map[string]any{
			"audience":   str("user:<id> | group:<name> | project:<id> (admin plane; forced to user:<me> on the self plane)"),
			"projectId":  str("project scope; '' = all projects"),
			"eventType":  str("subscribable event type or *"),
			"channel":    str("channel plugin id"),
			"recipient":  str("channel address"),
			"predicate":  str("field op value ('' = match all)"),
			"digest":     str("immediate | per-run | daily (default immediate)"),
			"quietStart": num("minutes since local midnight; -1 = none"),
			"quietEnd":   num("minutes since local midnight; -1 = none"),
			"muted":      boo("mute without deleting"),
		}),
		"NotificationChannelList": obj("Available channels: running events-capable plugins", map[string]any{
			"data": arr(obj("", map[string]any{
				"id":            str("channel plugin id"),
				"subscriptions": arr(str("subscribable event type")),
			})),
		}),
		"PluginVerified": obj("Verification result", map[string]any{
			"id": str("bound plugin id"), "scopes": arr(str("granted scopes")), "issued_at": str("RFC3339"),
		}),
		"TestRun": obj("TestRun view", testRunProps),
		"TestRunDetail": obj("TestRun + public properties + report ref", map[string]any{
			"properties": mapof("public run properties (key→value)", map[string]any{"type": "string"}),
			"reportRef":  obj("stored report link from executor.json", map[string]any{"name": str(""), "url": str("")}),
		}),
		"TestRunCreate": obj("Create-testRun body", map[string]any{
			"external_ref": str("required testRun identity (project, external_ref)"),
			"title":        str("optional title"),
			"executor":     map[string]any{"type": "object", "description": "wrapper executor context stored on the testRun at creation (build.*, report.url) — every finish path inherits it"},
			"space":        str("optional explicit space (slug, id, or the reserved \"general\") for a first-sight project mint — else the pushing identity's single space, else ungrouped"),
		}, "external_ref"),
		"FinishBody": obj("Finish body", map[string]any{
			"executor":      map[string]any{"type": "object", "description": "executor.json context stored on the testRun"},
			"status":        str("informational agent hint; not finish_reason"),
			"finish_reason": str("explicit | implicit-batch | heartbeat | timeout"),
		}),
		"ResultPost": obj("One result JSON, or an array of them (per-result lane)", map[string]any{
			"uuid": str("result uuid"), "name": str("test name"), "status": str("passed | failed | broken | skipped | unknown"),
			"stage": str("finished | interrupted | …"), "start": num("epoch ms"), "stop": num("epoch ms"),
		}),
		"HideBody": obj("Hide/delete body (optional)", map[string]any{
			"reason": str("why (audited; max 2000 chars)"),
			"purge":  boo("mark purge intent — DELETE aliases set it implicitly; the retention GC removes raw and rows after the grace window"),
		}),
		"HideOutcome": obj("Hide/unhide result", map[string]any{
			"target":         str("testrun | result | testcase"),
			"id":             str("entity id"),
			"projectId":      str("owning project"),
			"testRunId":      str("parent run (result actions)"),
			"after":          obj("hidden state after the action", map[string]any{"hidden": boo(""), "hiddenBy": str(""), "hiddenAt": num("unix ms"), "hiddenReason": str(""), "purge": boo("")}),
			"countersBefore": counts(), "countersAfter": counts(),
		}),
		"PinBody": obj("Pin/unpin body (optional)", map[string]any{
			"reason": str("why (audited; max 2000 chars)"),
		}),
		"PinOutcome": obj("Pin/unpin result", map[string]any{
			"id":        str("testrun id"),
			"projectId": str("owning project"),
			"pinned":    boo("pin state after the action; visibility is never part of it"),
		}),
		"Counts": counts(),
		"ReportStatus": obj("Report routing/status (spec 06)", map[string]any{
			"mode":                    str("link | embedded | artifact"),
			"available":               boo("anything to view?"),
			"synthesis_ok":            str("ok | partial | n/a"),
			"vendored_version":        str("the vendored Allure Report release — the one that ships the app's web-components version"),
			"history_policy":          str("branch | baseline | all"),
			"verdict":                 str("failed | unstable | passed | no-results — same derivation as run rows"),
			"knownFails":              num("fails linked to open defects at the finish snapshot"),
			"newFails":                num("fails with no open-defect link at the finish snapshot"),
			"knownFailsResolvedSince": num("live badge: fails whose defects closed after the finish snapshot"),
			"url":                     str("link mode: the external report URL; artifact mode: the snapshot download mount"),
			"links":                   arr(obj("named testRun link", map[string]any{"label": str(""), "url": str(""), "value": str("the run's own value the URL was built from (the repository links alone)")})),
			"viewer":                  str("embedded mode: the vendored viewer mount path"),
		}),
		"FileOutcome": obj("One file's ingest outcome", map[string]any{
			"filename": str(""), "status": str("stored | noop | quarantined | …"),
			"version": num("raw version allocated"), "hash": str("content hash"), "detail": str("failure detail"),
		}),
		"BatchResult": obj("Batch acceptance summary", map[string]any{
			"batchId": str("batch id"), "projectId": str(""), "testrunId": str(""),
			"testrunTitle": str(""), "externalRef": str(""), "lifecycle": str(""), "verdict": str(""),
			"counters": counts(), "created": boo("testRun newly created by this batch"),
			"files": arr(obj("", map[string]any{"filename": str(""), "status": str(""), "version": num("")})),
		}),
		"BatchView": obj("Batch status with per-file outcomes", map[string]any{
			"id": str("batch id"), "projectId": str(""), "testrunId": str(""), "createdAt": num(""),
			"files": arr(obj("", map[string]any{"filename": str(""), "status": str(""), "version": num(""), "hash": str(""), "detail": str("")})),
		}),
		"LandedHashProbe": obj("The resume seam's probe body (add-chunked-uploads): which content hashes already landed in this testRun", map[string]any{
			"hashes": arr(str("sha256 hex digests of the files a resuming uploader is about to send")),
		}, "hashes"),
		"LandedHashResult": obj("The landed subset — skip those files client-side; already-committed chunks are never re-POSTed", map[string]any{
			"landed": arr(str("the content hashes whose bytes already landed in this testRun (stored registry rows; noop shadows never landed)")),
		}),
		"RemoteImportBody": obj("Remote-import enqueue body (credentials are referenced by NAME — raw secret values are refused)", map[string]any{
			"url":                  str("required: the published location — a zip/tar.gz archive, an HTTP directory listing, or an Allure 2 report root"),
			"format":               str("force a format (bypasses sniffing): allure-results | allure2-report"),
			"ref":                  str("explicit testRun identity override (resolve-or-create, like --testrun-ref); omitted on the project-scoped route the job derives it from the report's executor or assigns UP-<8hex> from the URL"),
			"include_report":       boo("also snapshot the location as the testRun's report-snapshot artifact (zip → blob storage)"),
			"max_attachment_bytes": num("attachment gate: oversized attachments skip + record, never fatal; may lower the deployment cap, never raise it (0/absent = deployment default)"),
			"credential":           str("name of a server-held credential (imports.yaml in the config dir) — never a raw value"),
			"space":                str("optional explicit space (slug, id, or the reserved \"general\") a first-sight project mint lands in — the late-binding lane's first batch can mint the project"),
		}, "url"),
		"RemoteImportAccepted": obj("Import job accepted (202)", map[string]any{
			"jobId": str("job id for the status route"), "status": str("queued"), "url": str("the imported URL"),
			"testrunId": str("target testRun"), "ref": str("the explicit ref when one was given (project-scoped route)"),
			"statusUrl": str("GET path for job status"),
			"events":    str("SSE: import.progress frames on topics project.<id> / testRun.<id>"),
		}),
		"RemoteImportStatus": obj("Import job status (live in-memory state, or the durable jobs-table/audit fallback after a restart)", map[string]any{
			"id": str("job id"), "url": str(""), "project": str(""), "format": str(""),
			"ref":    str("resolved-or-assigned external_ref — explicit, executor-derived job#buildOrder, or server-assigned UP-<8hex> (the returned-ref contract)"),
			"status": str("queued | running | done | error | interrupted"), "phase": str("fetch | classify | import | ingest | snapshot | done | failed"),
			"testrunId": str(""), "batchId": str(""), "snapshot": str("report-snapshot storage key when include_report landed"),
			"createdAt": num("epoch ms"), "startedAt": num("epoch ms"), "endedAt": num("epoch ms"),
			"report": obj("the final import report (phase done)", map[string]any{
				"format": str(""), "files": num(""), "results": num(""), "attachments": num(""),
				"skipped_attachments": arr(obj("gate skip", map[string]any{"name": str(""), "size": num(""), "limit": num("")})),
				"warnings":            arr(str("")),
			}),
			"counts": obj("ingest outcomes", map[string]any{
				"imported": num("stored files"), "deduped": num("identical re-uploads (idempotent upserts)"),
				"quarantined": num("unparsable files quarantined server-side"),
			}),
			"error": obj("terminal error envelope", map[string]any{
				"status": num(""), "code": str(""), "message": str(""),
			}),
		}),
		"SnapshotAccepted": obj("Report snapshot stored (201)", map[string]any{
			"testrunId": str(""), "snapshot": str("content-addressed storage key"), "hash": str("sha256 hex"),
			"size": num("stored bytes"), "reportUrl": str("the run's report URL now serves this artifact"),
		}),
		"StorageDeleted": obj("Manual storage delete result", map[string]any{
			"prefix": str("deleted key prefix"), "deleted": num("objects deleted"),
			"retained": num("packs kept: a live attachment or run-artifact row names one of their members"),
		}),
		"Health": obj("Health report", map[string]any{
			"status": str("ok | degraded"), "db": str("ok | unreachable"),
			"disk": map[string]any{"type": "object", "description": "disk alarm state (when a checker is configured)"},
		}),
		"ProjectList": obj("", map[string]any{
			"data": arr(obj("", map[string]any{
				"id": str(""), "name": str(""), "description": str(""),
				"spaceId":   str("the project's space (absent = ungrouped); rides it:"),
				"spaceName": str("the space's display name"),
				"spaceSlug": str("the space's server-derived URL slug (orgs.Slugify) — resolve healed slug segments against THIS, never a client-side re-derivation (fix-ledger-go, the İ edge)"),
				"spaceIcon": str("the space's icon URL, when one is set"),
			})),
		}),
		"ProjectCreate": obj("Explicit project-creation body (the name derives the id: lowercase letters, digits, dashes)", map[string]any{
			"name":        str("human label, 1-128 chars; also the id source"),
			"description": str("optional, at most 1024 chars"),
		}, "name"),
		"ProjectCreated": obj("The created project (the list shape, zero runs)", map[string]any{
			"data": obj("", map[string]any{"id": str(""), "name": str(""), "description": str(""), "createdAt": num("unix ms")}),
		}),
		"ProjectView": obj("One project row (the listing's one-row sibling; virtual ids answer 404)", map[string]any{
			"data": obj("", map[string]any{"id": str(""), "name": str(""), "description": str(""), "createdAt": num("unix ms"),
				// The repository pair (add-project-git-link): ABSENT when the
				// project has none (the omitempty grammar — optional, never null).
				"repo": ref("RepoRef")}),
		}),
		"RepoSetBody": obj("The repository pair to store", map[string]any{
			"url":      str("the repository's web address (http/https, normalized at the seam)"),
			"provider": str("gitlab | github"),
		}, "url", "provider"),
		"RepoRef": obj("The project's repository pair (absent on the JSON surface when the project has none)", map[string]any{
			"url":      str("the normalized web address"),
			"provider": str("gitlab | github"),
		}, "url", "provider"),
		"RepoPair": obj("", map[string]any{"data": ref("RepoRef")}),
		"PageInfo": obj("", map[string]any{
			"limit": num(""), "offset": num(""), "total": num(""),
		}),
		"Links": obj("", map[string]any{"next": str("keyset cursor URL; empty on last page")}),
		"TestRunList": obj("Paged testRuns or grouped rows", map[string]any{
			"data": arr(ref("TestRun")),
			"page": ref("PageInfo"), "links": ref("Links"),
			"groupBy": arr(map[string]any{"type": "string"}),
		}),
		"ResultItem": obj("One test result row", map[string]any{
			"id": str(""), "caseId": str(""), "stableKey": str("case identity"),
			"status": str(""), "name": str(""), "fullName": str(""), "stage": str(""), "message": str(""),
			"duration": num("ms"), "startMs": num(""), "stopMs": num(""), "retryOf": str(""),
			"isLatest": boo(""), "flaky": boo(""), "flakyHint": boo(""), "seq": num(""),
			"filename": str(""), "createdAt": num(""),
			"parameters": arr(obj("the result's parameter pair (only under ?fields=parameters — fix-compare-unified, the matrix compare rail)", map[string]any{"name": str(""), "value": str("")})),
		}),
		"ResultList": obj("Paged results", map[string]any{
			"data": arr(ref("ResultItem")), "page": ref("PageInfo"), "links": ref("Links"),
		}),
		"HistoryItem": obj("One attempt of a case's cross-testrun history: the result row plus its owning testRun context, the attempt's labels, the run's public properties (report-v3 history mode — the picker's union vocabulary) and the attempt's attached defects (fix-defect-surfaces-2: the badge's {id, state} pairs, the defect's CURRENT state)", map[string]any{
			"testrun": obj("", map[string]any{
				"id": str(""), "externalRef": str(""), "title": str(""),
				"lifecycle": str(""), "verdict": str("presented verdict"), "createdAt": num(""),
				"properties": mapof("public run properties (key→value, last source wins, _-prefixed internal keys stripped)", map[string]any{"type": "string"}),
			}),
			"labels":  arr(obj("", map[string]any{"name": str("label kind"), "value": str("")})),
			"defects": arr(obj("the defect attached to this attempt's result (empty array, never null)", map[string]any{"id": str("defect id (dfc_…; display reads DFC- + last 7)"), "state": str("the defect's current state: new | known | fixed | verified | invalid")})),
		}),
		"HistoryList": obj("Paged case history (attempts newest first); page.state=\"purged\" marks an empty history whose every attempt was removed by retention (add-storage-analytics-retention: the pinned run-purged state — never a silent zero)", map[string]any{
			"data": arr(map[string]any{"allOf": []any{ref("ResultItem"), ref("HistoryItem")}}),
			"page": obj("", map[string]any{"state": str("purged — present only when every attempt was retention-purged; absent = the ordinary listing")}), "links": ref("Links"),
		}),
		"TreeNodeMeta": obj("What a group node groups BY when the key is an entity, not a label value (the defect mode): the row renders its glyph and tone from the tree response alone — no per-node fetches", map[string]any{
			"kind":  str("defect (suggestions never group — the V3-E advisor cut)"),
			"state": str("the defect's triage wire state: new | known | fixed | verified | invalid"),
		}),
		"TreeNode": obj("One tree child: a group (aggregated counters, children via ?node=<path>) or a result leaf", map[string]any{
			"type":       str("group | result"),
			"key":        str("raw group value (\"\" = Unknown; the defect mode: the defect id)"),
			"name":       str("display name (Unknown suite/story/… for absent values; the defect mode: the defect title)"),
			"path":       str("expansion token for ?node= (opaque; echo verbatim)"),
			"counters":   counts(),
			"expandable": boo("group: children fetchable by expanding this node"),
			"result":     ref("ResultItem"),
			"meta":       ref("TreeNodeMeta"),
		}),
		"ResultsTree": obj("One level of the grouped results tree", map[string]any{
			"groupBy": str("echoed grouping key"), "levels": arr(str("group key per depth (label names, or file)")),
			"node": str("echoed expansion path (\"\" = root)"), "nodeName": str("last group value of the expanded node"),
			"children": arr(ref("TreeNode")), "truncated": boo("children capped at limit — more exist"),
			"totalChildren": num("children at this node, pre-cap"), "results": num("results under this node (post-filter)"),
		}),
		// Run-pairing compare (openspec add-report-v3, specs/compare).
		"CompareSide": obj("One side of a pair: the case's FINAL attempt in that run (rid = that result's id; retries/matrix siblings dedupe onto it)", map[string]any{
			"rid": str("result id"), "status": str("passed | failed | broken | skipped | unknown"), "duration": num("ms"),
		}),
		"ComparePair": obj("One paired case across base and current", map[string]any{
			"caseId": str("case id"), "stableKey": str("case stable key (identity across testRuns)"),
			"base": ref("CompareSide"), "current": ref("CompareSide"),
			"transition": str("newly-failing | fixed | still-failing | content-changed | unchanged | added | removed"),
			"changed":    boo("false only for unchanged pairs"),
		}),
		"CompareDelta": obj("Transition counts over the WHOLE pairing (not just the page)", map[string]any{
			"newlyFailing": num("not failing → failing"), "fixed": num("failing → not failing"),
			"stillFailing": num("failing → failing"), "contentChanged": num("status-stable or non-fail status swap with a body change"),
			"unchanged": num("same status, same body"), "added": num("case only in current"), "removed": num("case only in base"),
		}),
		"CompareResult": obj("The run-pairing compare envelope. page.total counts PAIRS under the current view (hidden seam applied; retries/matrix siblings are ONE pair — never raw result rows); delta counts every class over the WHOLE pairing, never just the page; links.next pins the base actually paired (?base= rides along whenever the default resolution was used)", map[string]any{
			"data": arr(ref("ComparePair")), "page": ref("PageInfo"), "links": ref("Links"),
			"delta": ref("CompareDelta"),
			"base": obj("the base run that was paired", map[string]any{
				"id":       str("base testRun id"),
				"resolved": str("explicit (?base=) | default (history policy)"),
				"policy":   str("branch | baseline | all — the history policy that picked the default base. Present ONLY when resolved=default; the key is ABSENT for an explicit ?base= (consumers must treat absence as explicit)"),
			}),
			"current": obj("", map[string]any{"id": str("current testRun id")}),
		}),
		"AttachmentItem": obj("One result attachment", map[string]any{
			"name": str("original file name"), "mime": str("declared content type"), "size": num("bytes"),
			"hash": str("content-addressed blob hash"), "missed": boo("blob pruned/absent — the URL answers the explicit placeholder, never fabricated bytes"),
			"url": str("viewer attachment URL (strict inline allowlist; active types download, never execute)"),
		}),
		"AttachmentList": obj("A result's attachments", map[string]any{
			"data": arr(ref("AttachmentItem")), "page": ref("PageInfo"),
		}),
		// Run-level artifacts (openspec add-run-artifacts): the globals
		// plane — global errors + global attachments at the RUN level.
		"RunArtifactItem": obj("One run-level global (error, attachment, stdout/stderr capture)", map[string]any{
			"id":          str("run artifact id (the full-body endpoint key)"),
			"kind":        str("stdout | stderr | error | attachment"),
			"name":        str("display name (error headline, attachment name, 'stdout'…)"),
			"mime":        str("content type (attachments)"),
			"size":        num("bytes (inline text = stored capped body; attachment = blob size)"),
			"hash":        str("blob sha256 (attachment rows)"),
			"pending":     boo("attachment whose bytes have not landed yet"),
			"body":        str("capped preview (text kinds; empty for attachments)"),
			"truncated":   boo("preview shorter than the stored body"),
			"environment": str("the allure3 globals environment tag"),
			"source":      str("ingested | api | cli"),
			"createdAt":   num("epoch ms"),
		}),
		"RunGlobals": obj("The run's globals section (the run detail envelope's same block): per-kind counts + capped previews of every row", map[string]any{
			"counts": obj("", map[string]any{
				"errors": num(""), "attachments": num(""), "stdout": num(""), "stderr": num(""), "total": num(""),
			}),
			"artifacts": arr(ref("RunArtifactItem")),
		}),
		"ResultDocument": obj("The synthesized per-result document (byte-identical to the report mount's data/test-results/{rid}.json — the awesome contract; ids are Testorama row ids, opaque keys the client echoes into fetch paths)", map[string]any{
			"id":                  str("result row id"),
			"name":                str("test name"),
			"fullName":            str(""),
			"status":              str("passed | failed | broken | skipped | unknown"),
			"start":               num("epoch ms"),
			"stop":                num("epoch ms"),
			"duration":            num("ms"),
			"historyId":           str("the adapter's raw value passed through"),
			"testCaseHash":        str("Testorama's case id under the release's key name — NOT Allure's md5 of the adapter's testCaseId: it equals testCase.id, an opaque key the viewer echoes into fetch paths (data/test-env-groups/<testCaseHash.parametersHash>.json)"),
			"parametersHash":      str("the release's own derivation: the md5 of the canonical parameter string (the named, non-excluded parameters ordered by name and value, name:value joined by commas)"),
			"retryHash":           str("testCaseHash.parametersHash — the address of the result's env-group file, data/test-env-groups/<retryHash>.json"),
			"environmentHash":     map[string]any{"type": "string", "nullable": true, "description": "always null: a Testorama report names one environment (default, the release's DEFAULT_ENVIRONMENT), whose hash the release's calculateEnvironmentHash leaves unset"},
			"retriesStatusChange": boo("true when the current status and an earlier attempt's status are both among failed, broken and passed, and differ (the release's hasRetriesStatusChange)"),
			"flaky":               boo(""),
			"muted":               boo(""),
			"known":               boo(""),
			"isRetry":             boo("true for a non-latest attempt"),
			"retry":               boo(""),
			"retriesCount":        num("prior attempts of the same case"),
			"order":               num("ingest seq (stable execution order)"),
			"labels":              arr(obj("", map[string]any{"name": str(""), "value": str("")})),
			"groupedLabels":       mapof("label name → values", arr(map[string]any{"type": "string"})),
			"parameters":          arr(obj("", map[string]any{"name": str(""), "value": str(""), "excluded": boo("")})),
			"links":               arr(map[string]any{"type": "string"}),
			"steps": arr(obj("step node or attachment link ({type:'attachment', link:{…}}); result-level attachments fold in after the last top-level step (CLI parity)", map[string]any{
				"name": str(""), "status": str(""), "start": num(""), "stop": num(""), "duration": num(""),
				"steps": arr(map[string]any{"type": "object"}), "attachments": arr(map[string]any{"type": "object"}),
			})),
			"error":       obj("statusDetails — every status that carries them (CLI parity)", map[string]any{"message": str(""), "trace": str("")}),
			"testCase":    obj("id, name and fullName always; allureId only when the result carries an ALLURE_ID label — an empty one is omitted, as the CLI omits the key", map[string]any{"id": str("the case id — the same value as testCaseHash"), "allureId": str("the ALLURE_ID label's value; the key is omitted when the result carries none"), "name": str(""), "fullName": str("")}),
			"environment": str("default"),
			"setup":       arr(map[string]any{"type": "object"}),
			"teardown":    arr(map[string]any{"type": "object"}),
			"history":     arr(obj("prior runs of this case (bounded, history policy)", map[string]any{"id": str("prior testRun id"), "status": str(""), "timestamp": num(""), "duration": num(""), "start": num(""), "stop": num("")})),
			"retries":     arr(obj("non-latest attempts of this case", map[string]any{"id": str(""), "name": str(""), "status": str(""), "duration": num(""), "start": num(""), "stop": num(""), "retry": boo(""), "timestamp": num("")})),
			"breadcrumbs": arr(arr(map[string]any{"type": "string"})),
			"titlePath":   arr(map[string]any{"type": "string"}),
			"attachments": arr(ref("AttachmentItem")),
			"categories":  arr(map[string]any{"type": "object"}),
			"testorama": obj("NOT viewer data — Testorama extras (project/caseId/metric refs) for the composed UI; viewers ignore unknown keys", map[string]any{
				"project": str(""), "caseId": str(""), "metrics": arr(map[string]any{"type": "object"}),
			}),
		}),
		"CaseSummary": obj("Case summary (stable identity across testRuns)", map[string]any{
			"id": str(""), "stableKey": str(""), "keyKind": str(""), "name": str(""), "fullName": str(""),
			"firstSeenTestRunId": str(""), "firstSeen": num(""), "currentStatus": str(""), "lastSeen": num(""),
			"runs": num(""), "flaky": boo(""), "flakyPct": num("trailing-window flaky share 0..1 (maintained case aggregate)"), "muted": boo(""),
		}),
		"CaseList": obj("Paged cases or grouped rows", map[string]any{
			"data": arr(ref("CaseSummary")), "page": ref("PageInfo"), "links": ref("Links"),
			"groupBy": arr(map[string]any{"type": "string"}),
		}),
		"CaseCounters": obj("True status totals for the whole case match set (openspec add-web-scale)", map[string]any{
			"total": num(""), "failed": num(""), "broken": num(""), "passed": num(""),
			"skipped": num(""), "unknown": num(""),
		}),
		"FacetValue": obj("", map[string]any{"value": str(""), "count": num("")}),
		"PropertyList": obj("", map[string]any{
			"data": arr(obj("", map[string]any{
				"key": str(""), "distinct": num(""), "testruns": num(""),
				"topValues": arr(ref("FacetValue")),
			})),
		}),
		"FacetResult": obj("", map[string]any{
			"facet": str(""), "values": arr(ref("FacetValue")), "missing": num(""), "total": num(""),
		}),
		"Suggest": obj("", map[string]any{
			"data": obj("", map[string]any{"q": str(""), "suggestions": arr(map[string]any{"type": "string"})}),
		}),
		"FilterBody": obj("", map[string]any{
			"name": str("filter name"), "filter": str("RSQL expression"),
			"description": str(""), "favorite": boo(""),
			"group":      str("filter group name (optional; groups managed on the settings surface)"),
			"groupOrder": num("order within the group"),
			"scope":      str("personal | group | project (default personal; group and project need the maintainer role)"),
			"groupId":    str("the scope group (a user-management group) whose members see a filter with scope group; read with scope=group only. A body naming it outside the group scope is refused 400: a filter group is assigned through group, the group's name"),
		}, "name"),
		"SavedFilter": obj("", map[string]any{
			"id": str(""), "projectId": str(""), "name": str(""), "filter": str(""),
			"description": str(""), "favorite": boo(""),
			"group":      str("the filter group's NAME (the display grouping; empty = ungrouped), never the scope group"),
			"groupOrder": num(""),
			"createdAt":  num(""), "updatedAt": num(""),
			"scope":   str("personal | group | project"),
			"owner":   str("a personal filter's owner actor (user:<id> | key:<id>); empty on a shared scope"),
			"groupId": str("present on a filter with scope group: the scope group (a user-management group) whose members see it"),
		}),
		"FilterList": obj("", map[string]any{"data": arr(ref("SavedFilter"))}),
		"GroupingPresetBody": obj("Create a grouping preset", map[string]any{
			"name":     str("preset name (1-128 chars)"),
			"context":  str("testruns | dashboard (default testruns)"),
			"groupBy":  str("comma-joined group keys (≤3; the runGroupsCore grammar)"),
			"scope":    str("personal | project (default personal; project needs the maintainer role)"),
			"favorite": boo("star it into the picker's Favorites section"),
			"position": num("order within its section"),
		}, "name", "groupBy"),
		"GroupingPresetPatch": obj("Update a grouping preset (present fields replace)", map[string]any{
			"name": str(""), "groupBy": str(""), "scope": str("personal | project"),
			"favorite": boo(""), "position": num(""),
		}),
		"GroupingPreset": obj("", map[string]any{
			"id": str(""), "projectId": str(""), "name": str(""), "context": str("testruns | dashboard"),
			"groupBy": str(""), "scope": str("personal | project"), "owner": str(""),
			"favorite": boo(""), "position": num(""), "createdAt": num(""), "updatedAt": num(""),
		}),
		"GroupingPresetList": obj("", map[string]any{"data": arr(ref("GroupingPreset"))}),
		// JS detector authoring (openspec add-js-detector-runtime task 9, Zone
		// D): the wire shapes mirror internal/jsdetector's port types — the
		// contract package; these entries are its OpenAPI face.
		"JSDetectorCreate": obj("Create a JS detector (meta + the first draft generation)", map[string]any{
			"tier":         str("org | space | project — the lookup plane (js:g. | js:s. | js:p.); the owner derives from the vantage project unless ownerId names one"),
			"ownerId":      str("optional owner inside the org: the org id (org tier), a space id (space tier), a project id (project tier)"),
			"slug":         str("the type name's last segment: lowercase kebab, alphanumeric head, no dots, ≤64 chars"),
			"name":         str("display name (defaults to the slug; ≤200 bytes)"),
			"description":  str("free text"),
			"configSchema": str("the config JSON Schema as STORED TEXT (empty or valid JSON)"),
			"code":         str("the script (the first generation's code; non-empty, ≤64 KiB, UTF-8) — key(result) per result, pure: no clock, randomness or batch state"),
		}, "tier", "slug", "code"),
		"JSDetectorMeta": obj("Partial meta update (present fields replace; the slug and tier never edit)", map[string]any{
			"name": str(""), "description": str(""), "configSchema": str("the config JSON Schema as stored text"),
		}),
		"JSDetectorDraft": obj("A new draft generation", map[string]any{
			"code": str("the script (non-empty, ≤64 KiB, UTF-8) — a changed script is a NEW generation row"),
		}, "code"),
		"JSDetectorPreviewBody": obj("A generation handle (empty = the current draft)", map[string]any{
			"generationId": str("dgn_ id of the DRAFT generation to preview or activate (omit = the current draft)"),
		}),
		"JSDetector": obj("A JS detector registry row", map[string]any{
			"id":        str("det_ + ULID (the full id — the title's)"),
			"displayId": str("DET-<last7> — the ULID display law's reader form (never a front cut)"),
			"tier":      str("org | space | project"),
			"ownerId":   str("the org itself | a space id | a project id"),
			"type":      str("js:<g|s|p>.<slug> — the type one detector declares (exactly one)"),
			"slug":      str(""), "name": str(""), "description": str(""), "configSchema": str("the config JSON Schema as stored text"),
			"activeGenerationId": str("the ACTIVE generation's dgn_ id (absent when none — codeGen comes from it)"),
			"draftGenerationId":  str("the pending DRAFT's dgn_ id (absent when none)"),
			"activeCodeHash":     str("the ACTIVE generation's sha256 code hash — codeGen, the composite fp_gen's c<codeGen> segment (absent when none is active); on list rows and the detail alike"),
			"engineVersion":      str("the engine the active generation keys under — the composite fp_gen's e<engineVer> segment (absent when none is active)"),
			"createdBy":          str("audit actor"), "updatedBy": str("reserved: the registry row stores no updated_by column — absent until a migration adds it"),
			"createdAt": num("epoch ms"), "updatedAt": num("epoch ms (moves on every lifecycle write of the row: meta, draft, activation, delete)"),
		}),
		"JSDetectorGeneration": obj("One immutable code generation of the trail", map[string]any{
			"id":             str("dgn_ + ULID (internal; DET- names detectors only)"),
			"codeHash":       str("sha256 hex of the code — codeGen, the composite fp_gen's first segment when active"),
			"codeHashPrefix": str("the codeGen's short form (c<prefix>)"),
			"state":          str("draft | active | retired"),
			"code":           str("the stored script as UNTRUSTED TEXT (the editor's read; render, never evaluate)"),
			"codeBytes":      num("the code's byte length"),
			"createdBy":      str("audit actor"), "createdAt": num("epoch ms"),
			"activatedAt": num("epoch ms (active/retired-from-active rows)"), "activatedBy": str("audit actor"),
			"retiredAt": num("epoch ms (retired rows)"), "retiredBy": str("audit actor"),
			"aclRecheck": mapof("the activation's authorship re-check record (raw JSON)", nil),
		}),
		"JSDetectorList": obj("The caller's authorable detectors from this project's vantage", map[string]any{
			"data": arr(ref("JSDetector")),
			"capabilities": obj("which tiers the caller may author here (the GUI's tier picker)", map[string]any{
				"org":     boo("the org tier (js:g.) — the org owner"),
				"space":   boo("the project's current space tier (js:s.) — an unfiltered space admin"),
				"project": boo("the project tier (js:p.) — a maintainer/admin"),
				"runtime": boo("the kill switch as the listing saw it (triage.js_detectors): false = create, draft, preview and activate answer 409 js_detectors_off until an operator flips the switch — the tiers above are never touched by it"),
			}),
		}),
		"JSDetectorDetail": obj("One detector with its generations trail", map[string]any{"data": ref("JSDetector")}),
		"JSDetectorSampleGroup": obj("One preview sample group", map[string]any{
			"key":   str("the host key (readable Keys in; hashes never leave the host)"),
			"count": num("group size in the window"), "pass": str("ordered | shuffled — the pass the sample shows"),
			"merge": boo("the group JOINED groups the baseline kept apart"),
			"split": boo("the group PARTED from one the baseline kept together"),
			"items": arr(ref("JSDetectorSampleItem")),
		}),
		"JSDetectorSampleItem": obj("One member of a sample group — the result and the ids a reader links on (every result route hangs off its testrun; a result id alone is only citable)", map[string]any{
			"resultId": str("the window result's id"), "testrunId": str("its testrun — the result routes' parent"), "caseId": str("its testcase (focuses it in the tree)"),
		}),
		"JSDetectorPreview": obj("The two-pass preview's answer (200 when the passes agree; the 422 carries the same object under preview)", map[string]any{
			"data": obj("the report", map[string]any{
				"detectorId": str("det_ id"), "displayId": str("DET-<last7>"), "generationId": str("the previewed dgn_ id"),
				"projectId": str("the window's project (the vantage)"),
				"n":         num("the results it ran over (≤200)"), "window": str("the window it sampled (last-200-failing)"),
				"baseline":   str("active | none — what the counts compare against"),
				"mergeCount": num("results whose key joined a group the baseline kept apart"),
				"splitCount": num("results whose key parted from a group the baseline kept together"),
				"compileError": obj("the draft does not compile (absent when it does): nothing ran and every result errored (errorCount = n) — never a bare 200 with zero counts", map[string]any{
					"message": str("the engine's own verdict text"), "line": num("1-based line (never 0)"), "column": num("1-based column (never 0)"),
				}),
				"errorCount":    num("window results whose ordered-pass answer was an error: the script threw, or breached its budget"),
				"declinedCount": num("window results key() lawfully declined (no key, no error) — n = keyed + errorCount + declinedCount"),
				"firstError":    str("the ordered pass's first error text (absent when none errored) — the author's pointer"),
				"samples":       arr(ref("JSDetectorSampleGroup")),
				"mismatch": obj("the shuffled second pass's differing pair (absent when the passes agree)", map[string]any{
					"resultId": str(""), "testrunId": str("the result's testrun — the chip links"), "caseId": str("the result's testcase"),
					"orderedKey": str("the first pass's key"), "shuffledKey": str("the second pass's key"), "detail": str(""),
				}),
				"mismatched": boo("the verdict — true answers 422"),
			}),
		}),
		"JSDetectorActivated": obj("The activation's answer", map[string]any{
			"data":           ref("JSDetector"),
			"reseedProjects": num("the seed obligation: N projects under this org re-seed under the new generation"),
			"message":        str("the audit row's text: JS detector DET-<last7> activated — N projects under this org re-seed"),
		}),
		"PropertyKeyVisibilityBody": obj("", map[string]any{
			"hidden": boo("true = leave the pickers and the suggest feed; the data stays"),
		}, "hidden"),
		"DashboardBody": obj("Create a dashboard", map[string]any{
			"name":     str("dashboard name (1-128 chars; mirrored into the doc)"),
			"scope":    str("project | personal (default personal; project needs the maintainer role)"),
			"position": num("menu order within the scope"),
			"doc":      ref("DashboardDoc"),
		}, "name", "doc"),
		"DashboardUpdate": obj("Update a dashboard (present fields replace; re-scoping needs maintainer)", map[string]any{
			"name": str(""), "scope": str("project | personal"), "position": num(""), "doc": ref("DashboardDoc"),
		}),
		"DashboardDoc": obj("The stored JSON document — a grid of registered widgets (Grafana-model; gridPos on a 12-column grid)", map[string]any{
			"version": num("document version (currently 1)"),
			"name":    str("mirrored from the dashboard row at save time"),
			"groupBy": str("the board's own default grouping: the ?group_by= grammar, one to three comma-joined levels, validated as a widget's groupBy (≤ 128 chars, no leading underscore); a non-empty ?group_by= in the URL wins and Reset returns to it"),
			"widgets": arr(obj("", map[string]any{
				"id":      str("widget id (unique within the doc)"),
				"type":    str("verdict-trend | counts-bar | verdict-pie | metric-line | quality-stack | kpi"),
				"title":   str("display title"),
				"gridPos": obj("12-column grid cell", map[string]any{"x": num("0-11"), "y": num(">= 0"), "w": num("1-12"), "h": num("1-24")}, "x", "y", "w", "h"),
				"query": obj("the guided config", map[string]any{
					"source":  str("runs | results | metric (defaults per type)"),
					"filters": str("RSQL over the testRun grammar — validated at save; ANDs with the caller's standing filter at read"),
					"groupBy": str("counts-bar: a registry key (runs) or label kind (results); metric-line: series group key"),
					"metric":  str("metric-line: the metric name; kpi: pass_rate|new_fails|known_fails|flaky|total|passed|failed"),
					"dims":    mapof("metric-line dimension filters", map[string]any{"type": "string"}),
					"window":  obj("", map[string]any{"from": num("epoch ms, run start lower bound"), "to": num("epoch ms, upper bound"), "limit": num("runs (trends, default 30), buckets (counts-bar, default 20) or points (metric-line)")}),
				}),
				"display": obj("the display preferences the chart builders read (doc v2; absent = Auto everywhere)", map[string]any{
					"xLabels":  str("auto | horizontal | angled | vertical"),
					"runLabel": str("auto | name | short-name | short-id | sequence | date (legacy title | title+date still load)"),
					"legend":   str("auto | show | hide"),
					"form":     str("the AUTHOR's default chart form: bars | horizontal-bars | lines | area | steps | percent | donut | table — which forms a widget offers depends on its family and axis (a stored form the family does not offer falls to the default); the VIEWER's switch is the chart_forms preference"),
				}),
				"option": obj("raw ECharts option override — merged client-side over the generated chart (advanced lane; opaque JSON, ≤16 KB)", nil),
			}, "id", "type", "gridPos", "query")),
		}, "version", "name", "widgets"),
		"Dashboard": obj("", map[string]any{
			"id": str(""), "projectId": str(""), "name": str(""),
			"scope": str("project | personal"), "owner": str("the creating actor (user:<id> | key:<id>)"),
			"position": num(""), "doc": ref("DashboardDoc"),
			"createdAt": num("epoch ms"), "updatedAt": num("epoch ms"),
		}),
		"DashboardList": obj("", map[string]any{"data": arr(ref("Dashboard"))}),
		"ScheduleBody": obj("Create/update a schedule (exactly one of cron or every; anchor only with every)", map[string]any{
			"name":    str("schedule name (unique within the project)"),
			"cron":    str(`5-field cron "m h dom mon dow" (local time), e.g. "*/30 9-17 * * 1-5" — omit when every is set`),
			"every":   str(`Go duration, e.g. "6h" / "30m" (floor 1m) — omit when cron is set`),
			"anchor":  str(`optional "HH:MM" (24h, local) with every — the first run lands on that wall-clock time, later runs every interval after (maintenance-window semantics)`),
			"action":  ref("ScheduleAction"),
			"enabled": boo("default true"),
		}, "name", "action"),
		"ScheduleAction": obj("What the schedule fires — today exactly the URL import (the same job POST /remote-import enqueues; test-plan execution arrives with manual testing)", map[string]any{
			"type":       str(`"import" (the only action type today)`),
			"url":        str("absolute http(s) URL of the report source (no user info — credentials ride the named imports.yaml entry)"),
			"format":     str("optional explicit importfmt format id (default: classify at fire time)"),
			"ref":        str("optional testRun external_ref — resolve-or-create identity (tier 1); default: executor-derived or UP-<8hex> from the URL"),
			"credential": str("optional named credential from imports.yaml — referenced BY NAME; raw secret values in the body are refused"),
			"finish":     boo("finish the target testRun after the import (default true — a URL import is a complete snapshot)"),
		}, "type", "url"),
		"Schedule": obj("", map[string]any{
			"id": str(""), "name": str(""),
			"cron":                str("set when the cadence is cron"),
			"every":               str(`Go duration, set when the cadence is every-N`),
			"anchor":              str("set when every-N is anchored to a wall-clock time"),
			"action":              ref("ScheduleAction"),
			"enabled":             boo(""),
			"lastRunAt":           num("unix ms of the last FIRE (enqueue)"),
			"nextRunAt":           num("unix ms of the next due slot"),
			"lastOutcome":         str(`"" | ok | error — the last SETTLED fire`),
			"consecutiveFailures": num("settle-time streak; at the deployment threshold (default 3) a schedule.failed event goes to the notify router"),
			"pendingJob":          str("the in-flight import job id, when a fire awaits settle"),
			"pendingStatusUrl":    str("status route of the in-flight import job"),
			"createdAt":           num(""), "updatedAt": num(""),
		}),
		"ScheduleList": obj("", map[string]any{"data": arr(ref("Schedule"))}),
		"DashboardTemplates": obj("", map[string]any{"data": arr(obj("", map[string]any{
			"key": str("last-test-runs | trends | quality"), "name": str(""), "description": str(""), "doc": ref("DashboardDoc"),
		}))}),
		"WidgetDataBody": obj("Batched widget queries (≤16)", map[string]any{
			"queries": arr(obj("", map[string]any{
				"ref":   str("alignment key echoed in the results"),
				"type":  str("verdict-trend | counts-bar | verdict-pie | metric-line | quality-stack | kpi"),
				"query": ref("WidgetQuery"),
			}, "type", "query")),
		}, "queries"),
		"WidgetQuery": obj("", map[string]any{
			"source": str("runs | results | metric"), "filters": str("RSQL over the testRun grammar"),
			"groupBy": str(""), "metric": str(""),
			"dims":   mapof("", map[string]any{"type": "string"}),
			"window": obj("", map[string]any{"from": num(""), "to": num(""), "limit": num("")}),
		}),
		"WidgetData": obj("Per-query outcomes aligned on ref — a bad query answers its own error, never fails the batch; visibility failures fail the whole request", map[string]any{
			"data": obj("", map[string]any{"results": arr(obj("", map[string]any{
				"ref": str(""), "type": str(""),
				"data":  obj("type- and source-specific chart payload (points / buckets / latest-run / kpi / metric series). A counts-bar answer is {source, groupBy, buckets: CountBucket[]}; CountBucket is {key, parts?, testRuns?, results?, counts} — parts carries one value per group_by level under two or more levels (the level-1 band first), key stays the joined whole, and under levels the window limit counts level-1 bands carried whole", nil),
				"error": obj("", map[string]any{"code": str("400-class machine code"), "message": str("")}),
			}))}),
		}),
		"SettingEntryList": obj("", map[string]any{"data": arr(obj("", map[string]any{
			"key": str(""), "value": map[string]any{"type": "object", "description": "JSON value"},
			"updatedAt": num(""), "updatedBy": str(""),
		}))}),
		"NavBadges": obj("The nav rail's aggregate counts; visit stamps are client-owned (localStorage per user), the levels over storage.pct are UI thresholds", map[string]any{
			"new_testruns":      num("testruns created after since_runs (0 when the param is absent)"),
			"new_testcases":     num("test cases first seen after since_cases (0 when the param is absent)"),
			"open_defects":      num("open defects (state new|known) — sticky, clears only when the defects change"),
			"suggested_defects": num("pending suggestions (state open), sticky"),
			"storage": obj("quota pressure for usage:read holders; null = no badge (no cap set, config unreadable, or the caller lacks usage:read)", map[string]any{
				"used_bytes": num("global blob usage (ledger SUM, dedupe-aware)"),
				"cap_bytes":  num("configured global quota (0 = off)"),
				"pct":        map[string]any{"type": "number", "description": "used/cap; null when cap_bytes <= 0"},
			}),
		}, "new_testruns", "new_testcases", "open_defects", "suggested_defects"),
		"SettingsSet": obj("", map[string]any{
			"values": mapof("keys to upsert (JSON values); overlapping keys (theme, density, default_group_by, table_columns, default_project) are shape-validated, as are known domain keys (stale_after_days, resolution_policy, fingerprint_policy, cases.version_label); fingerprint_policy's window vocabulary: top | bottom | case_top | case_bottom | assertion_strict | plugin:<id> | js:<g|s|p>.<slug> (fallback: the four concrete windows only — assertion_strict has holes, trace-less failures mint no fact); assertion_strict warns: line numbers and literal values split groups — identical messages at different lines or with different values are different defects", nil),
		}, "values"),
		"LabelKind": obj("", map[string]any{
			"kind": str("label kind (e.g. suite, epic, owner)"), "displayName": str("display name (empty = the kind)"),
			"position": num("sort order"), "useTree": boo("offered as a tree group_by"), "useMetadata": boo("shown in metadata"),
			"useFacet": boo("offered as a filter facet"), "useCase": boo("promoted to case-level labels (the case view's label chips; severity/epic/feature/story/owner default on)"),
			"hidden": boo("kill switch — hides every surface"),
			"status": str("default | draft | confirmed"), "firstSeenAt": num("drafts: discovery time"),
		}),
		"LabelKindBody": obj("", map[string]any{
			"displayName": str(""), "position": num(""), "useTree": boo(""), "useMetadata": boo(""),
			"useFacet": boo(""), "useCase": boo(""), "hidden": boo(""),
			"status": str("draft | confirmed — confirm an ingest-discovered kind with confirmed"),
		}),
		"LabelKindList": obj("", map[string]any{"data": arr(ref("LabelKind"))}),
		// Case descriptions + tagged revisions (openspec add-case-
		// descriptions-versions, Go seam): the web lane's routes reference
		// these; the shapes mirror internal/query/casedesc.go's structs.
		"CaseDescription": obj("The case's description block: markdown synced from the last result until manually edited (then pinned, resettable)", map[string]any{
			"caseId": str(""), "description": str("markdown"), "pinned": boo("true = a manual edit owns the description; later results do not overwrite"),
			"sourceAt":      num("result time the synced value came from (0 = manual/never)"),
			"labels":        arr(obj("", map[string]any{"name": str("kind"), "value": str("")})),
			"revisionCount": num("manual revisions (synced changes append none — ruling pending)"),
		}),
		"CaseRevision": obj("One manual revision of a case (description edit, label edit, pin reset)", map[string]any{
			"id": str("crev_-prefixed id (display: prefix + last 7)"), "number": num("per-case increment, 1-based"),
			"kind": str("description | labels | pin"), "tag": str("the version label's value at edit time (cases.version_label; '' = untagged)"),
			"author": str(""), "value": str("the new value (bounded)"), "createdAt": num("epoch ms"),
		}),
		"CaseRevisionList": obj("", map[string]any{"data": arr(ref("CaseRevision")), "page": ref("PageInfo")}),
		"CaseDescriptionPut": obj("Edit-description body (markdown, ≤ 64 KiB)", map[string]any{
			"description": str("the new description markdown; empty is legal — the case carries none"),
		}),
		// Milestones + typed-dimension registry (openspec add-analytics-
		// foundations §1/§4) — shapes mirror the service JSON structs in
		// internal/query/milestones.go byte-for-byte (the §4a contract).
		"Milestone": obj("One milestone entity with the list census (run/alias/open-defect counts, the frozen verdict, the case-census readiness counters)", map[string]any{
			"id": str("mst_-prefixed id"), "projectId": str("owning project"), "name": str("unique per project; renames keep the old name as an alias"),
			"kind": str("milestone | iteration (iterations are date-window entities, not assignable)"), "status": str("open | released | archived"),
			"origin": str("manual | ingest | tracker"), "trackerRef": str("tracker-side identity for origin=tracker"),
			"startsAt": num("epoch ms window start (0 = none)"), "endsAt": num("epoch ms window end"), "releasedAt": num("stamped at the release transition"),
			"description": str(""), "createdAt": num("epoch ms"), "updatedAt": num("epoch ms"), "updatedBy": str("last writer principal"),
			"runCount": num("assigned runs"), "aliasCount": num("names that still resolve here"), "openDefects": num("defects introduced here, not yet fixed"),
			"verdict": str("the frozen-at-release verdict ('' = no case stamps yet): failed > broken > known > unknown/not-run > passed"), "verdictAt": num("last (re)compute stamp"),
			"caseTotal": num("census rows"), "caseFailed": num("new fails (not defect-linked)"), "caseBroken": num(""), "caseKnown": num("known fails (defect-linked at stamp)"),
			"caseUnknown": num("unknown + skipped (the not-run bucket)"), "casePassed": num(""),
		}),
		"MilestoneList": obj("", map[string]any{"data": arr(ref("Milestone"))}),
		"MilestoneView": obj("", map[string]any{"data": ref("Milestone"), "aliases": arr(str("names that resolve to this milestone (renames + merges)"))}),
		"MilestoneBody": obj("", map[string]any{
			"name": str("1..MilestoneNameMax chars, no control characters"), "kind": str("default milestone"),
			"startsAt": num("epoch ms"), "endsAt": num("epoch ms"), "description": str(""),
		}, "name"),
		"MilestonePatch": obj("", map[string]any{
			"name":   str("rename keeps the old name resolving as an alias (409 when it shadows another entity's alias)"),
			"status": str("open | released | archived; entering the frozen set force-stamps the final verdict"),
			"kind":   str("milestone | iteration"), "description": str(""), "startsAt": num("epoch ms"), "endsAt": num("epoch ms"),
		}),
		"MilestoneMergeBody": obj("", map[string]any{"into": str("the surviving milestone's id")}, "into"),
		"MilestoneCaseList":  obj("", map[string]any{"data": arr(ref("MilestoneCase"))}),
		"MilestoneCase": obj("One milestone_cases row — the post-retention census", map[string]any{
			"caseId": str(""), "fullName": str("best-effort — the case row may be gone"), "status": str("the case's final status in this milestone"),
			"known": boo("failing + an open defect linked at stamp time"), "testrunId": str("the stamping run (may be purged — no FK by design)"), "updatedAt": num("epoch ms"),
		}),
		"ReDeriveReport": obj("The re-derive dry-run / apply report", map[string]any{
			"examined": num("source-derived runs walked"), "wouldMove": num("would be assigned/moved (apply: DID move)"), "wouldUnassign": num("would lose their assignment"),
			"capped": num("auto-create cap hits (runs left unassigned)"), "skipped": num("re-examined, no change"),
			"truncated":        boo("the walk stopped at a bound with rows remaining — re-run; every run makes progress"),
			"milestonesFilled": num("apply only: affected milestones re-filled"),
		}),
		"ReDeriveBody":        obj("", map[string]any{"limit": num("change budget (default 2000, max 10000)")}),
		"MilestoneSourceList": obj("", map[string]any{"data": arr(ref("MilestoneSource"))}),
		"MilestoneSourceView": obj("", map[string]any{"data": ref("MilestoneSource")}),
		"MilestoneSource": obj("One milestone source rule (analytics S4c)", map[string]any{
			"id": str(""), "name": str("unique per plane"), "propertyKey": str("the run property the pattern matches (default milestone)"),
			"keyPattern": str("the value pattern; {g1..} feed the name template"), "nameTemplate": str("the derived milestone name (default {g0} = the whole match)"),
			"kind": str("milestone | iteration"), "enabled": boo(""), "position": num("walk order within the plane"),
			"origin": str("global | project"), "hidden": boo("project plane only: this project hid the global rule"),
			"updatedAt": num("epoch ms"), "updatedBy": str("last writer principal"),
		}),
		"MilestoneSourceBody": obj("", map[string]any{
			"name": str("1..128 chars, unique per plane"), "propertyKey": str("default milestone"), "keyPattern": str("required on create"),
			"nameTemplate": str("default {g0}"), "kind": str("default milestone"), "enabled": boo("default true"), "position": num(">= 0"),
		}),
		"FailureGroupList": obj("", map[string]any{"data": arr(ref("FailureGroup"))}),
		"FailureGroup": obj("One failure-reason census row (analytics §4b)", map[string]any{
			"messageKey": str("the projection identity: sha256(status + first normalized message line)"),
			"status":     str("failed | broken (carried by the identity)"), "message": str("representative first line, raw, this run's newest occurrence"),
			"count": num("failing results in THIS run sharing the key"),
			"since": num("epoch ms: first occurrence PROJECT-WIDE"), "sinceRun": str("the run of that first occurrence"),
			"defectId":  str("the match-time defect snapshot when known"),
			"resultIds": arr(str("this run's results in the group (≤20, newest first)")),
		}),
		"RunMilestoneBody": obj("", map[string]any{
			"milestoneId": str("'' = clear AND re-derive from the current source rules"),
		}, "milestoneId"),
		"PropertyKeyList": obj("", map[string]any{"data": arr(ref("PropertyKey"))}),
		"PropertyKey": obj("One typed-dimension registry row", map[string]any{
			"key": str("base key, or <key>.<group> for derived fields"), "parentKey": str("set on derived named-group fields"),
			"type": str("text | int | float | semver | date | enum | commit"), "regex": str("the named-group derivation (confirmed base keys)"),
			"status":     str("inferred (scan-owned, refreshes) | confirmed (operator truth, never re-inferred over)"),
			"valuesSeen": num("scan window size"), "valuesMatching": num("values matching the inferred type"), "distinctValues": num(""),
			"enumSuggested": boo("<=20 distinct values — a suggestion, never auto-committed"),
			"firstSeenAt":   num("epoch ms"), "updatedAt": num("epoch ms"), "updatedBy": str(""),
		}),
		"PropertyKeyScan": obj("The inference scan's base-key samples (the confidence surface)", map[string]any{"data": arr(obj("", map[string]any{
			"key": str(""), "valuesSeen": num(""), "valuesMatching": num(""), "distinctValues": num(""),
			"inferred": str("the type the heuristic inferred from the window"),
		}))}),
		"PropertyKeyTypeBody": obj("", map[string]any{
			"type": str("text | int | float | semver | date | enum | commit"), "regex": str("optional named-group derivation (semver implies the preset)"),
		}, "type"),
		"LabelKindTypeBody": obj("", map[string]any{"type": str("text | int | float | semver | date | enum | commit")}, "type"),
		"FilterGroup": obj("", map[string]any{
			"id": str(""), "projectId": str(""), "name": str(""), "position": num(""),
			"createdAt": num(""), "updatedAt": num(""),
		}),
		"FilterGroupBody": obj("", map[string]any{"name": str("group name"), "position": num("order")}),
		"FilterGroupList": obj("", map[string]any{"data": arr(ref("FilterGroup"))}),
		"EffectiveSettings": obj("", map[string]any{
			"data": arr(obj("", map[string]any{
				"key": str(""), "value": map[string]any{"type": "object", "description": "JSON value (null when unset)"},
				"source": str("user | project | space | org | default"),
			})),
			"caseVersionLabel": obj("The case version label in force for the project (cases.version_label): the project's own row, else the instance's row, else off — the resolver that tags manual revisions, so a user, space or org row of that name never answers. Always present, with exactly these two members; the one instance setting this read states", map[string]any{
				"value":  map[string]any{"type": "string", "nullable": true, "description": "the parsed key in force (label:<kind> or property:<key>); \"\" for off — no row on either plane, an empty row, or a stored text that is no valid key; null where the instance's row that applies is flagged secret (it still tags revisions; its text is stated to no reader)"},
				"source": str("the plane that answered: project (the project's own row) | global (the instance's row, inherited — the plane the detection policy's read names instance and the web's Settings page calls global) | default (no row on either plane: off)"),
			}, "value", "source"),
		}, "data", "caseVersionLabel"),
		// The detection policy's two reads (openspec add-policy-picker, design
		// §3 — Zone S): the wire shapes mirror internal/triage's
		// EffectiveFingerprintPolicy and internal/jsdetector's PolicyCandidate.
		// Each knob's provenance is typed with its own value schema; source and
		// inheritedSource name the innermost plane that answered.
		"DetectionPolicy": obj("The project's effective detection policy with per-field provenance — every value is the matching resolver's own answer", map[string]any{
			"data": obj("", map[string]any{
				"plane": str("project — the plane the editor edits"),
				"stored": obj("The project's own stored layer (absent when the project stores no row)", map[string]any{
					"dialect": str("detection | legacy | invalid (an empty layer reads as detection — the spelling an edit continues in)"),
					"layer":   map[string]any{"type": "object", "description": "the raw stored JSON, verbatim"},
					"error":   str("for an invalid row: the parse's own text"),
				}),
				"fields": obj("The seven stored knobs' provenance. primary is ONE knob for both spellings (primary and the legacy match_type), enabled for enabled and the legacy plugin_types; primary's and fallback's effective value is \"\" when the derivation answers (the legacy rule); suggest is [message] and detectors {} when no plane spells them", map[string]any{
					"case_scoped":      detectionPolicyField("bool", "case-keyed hashing on"),
					"signature_anchor": detectionPolicyField("string", "top | bottom | auto (\"\" reads as top)"),
					"primary":          detectionPolicyField("string", "auto | a type name | \"\" (the derivation)"),
					"fallback":         detectionPolicyField("string", "top | bottom | case_top | case_bottom | \"\" (the derivation)"),
					"suggest":          detectionPolicyField("[]string", "the ordered suggest list ([] = the opt-out)"),
					"enabled": obj("The active set — ONE list the resolver splits in two; each half states its own source (enabled.source names the innermost plane that answered either half; read windows/async when they differ). inheritedSource follows the same law over the inherited run: the innermost plane that would answer either half with this project's layer removed", map[string]any{
						"effective": arr(str("")), "source": str("the innermost plane that answered either half"), "inherited": arr(str("")),
						"inheritedSource": str("the innermost plane that would answer either half with the project's layer removed"),
						"windows": obj("the builtin windows half (cfg.ActiveTypes; the default [top, bottom])", map[string]any{
							"effective": arr(str("")), "source": str("the innermost plane that answered the windows half"), "inherited": arr(str("")),
							"inheritedSource": str("the plane that would answer the windows half with the project's layer removed")}),
						"async": obj("the async names half (cfg.PluginTypes — plugin: and js: types whose facts store)", map[string]any{
							"effective": arr(str("")), "source": str("the innermost plane that answered the async half"), "inherited": arr(str("")),
							"inheritedSource": str("the plane that would answer the async half with the project's layer removed")}),
					}),
					"detectors": detectionPolicyField("object", "detector id -> raw config JSON"),
				}),
				"layers": arr(obj("One applied plane's raw contribution, outermost first — only the planes the resolver applied (design §10 item 8 widens §3.1: a boot entry may lead the chain)", map[string]any{
					"plane":   str("boot | instance | org | space | project"),
					"dialect": str("detection | legacy"),
					"layer":   map[string]any{"type": "object", "description": "a stored plane: the raw stored JSON, verbatim. The boot entry (present if and only if the deployment's own config — triage.yaml / env — spells a policy knob; the client renders it as the base layer 'Deployment defaults (triage.yaml)', and without it the base reads 'the built-in default') spells exactly what the config spells: the explicit formula knobs case_scoped / signature_anchor (the legacy spelling the boot mapping writes), the active set as ONE enabled list when the config spells windows (its async names ride the list, the config's own order), or plugin_types when the config spells async names only (the spelling that moves the async half alone — an enabled list would claim the windows too). Its dialect follows the stored layers' classifier: legacy when a formula knob or plugin_types is spelled, else detection; a deployment spelling formula knobs AND a window list reads legacy — read each key by its name, never the dialect"},
				})),
				"ignored": arr(obj("One plane the resolver ignored — a whole corrupt row, or one corrupt field the role law skipped (field set) — with the reason; a bad row never reads as not set", map[string]any{
					"plane": str(""), "field": str("primary | match_type (a corrupt field; absent for a whole corrupt row)"), "reason": str("the parse's own text / the resolver's reason"),
				})),
				"vocabulary": obj("The registry's own metadata", map[string]any{
					"types": arr(obj("One registered type", map[string]any{
						"name": str(""), "role": str("primary | suggest"), "confidence": str("high | medium"),
						"strictness": str("message | window | case+window | assertion (a display label only — correctness is the refinement edges)"),
						"refines":    arr(str("the builtin types whose groups this type's groups are subsets of")),
						"warning":    str("the type's pinned enable-time warning (assertion_strict carries one, verbatim)"),
					})),
					"fallbacks": arr(str("top | bottom | case_top | case_bottom — the concrete windows a fallback may name")),
					"jsFamily": obj("the js family's declared role and confidence (its adapter's answer — a script detector is an attach tier)", map[string]any{
						"role": str("primary"), "confidence": str("high"),
					}),
				}),
				"limits": obj("The bounds the form mirrors before the save", map[string]any{
					"enabledMax":    num("16 — the active set's entry bound"),
					"asyncMax":      num("triage.detector_max_types — the async entries stored per failure beyond the builtins"),
					"valueBytesMax": num("4096 — the settings value's byte cap"),
				}),
				"rewrite": map[string]any{"description": "null unless the stored layer is legacy with a mappable field (a match_type or a non-empty plugin_types); then a recipe the project plane's save path accepts — THE MINIMAL REWRITE: layer is the detection layer that PUTs as-is through PUT /settings and preserves today's behavior and the project's inheritance (primary is the legacy match_type; enabled is omitted unless it must be spelled — a non-empty legacy plugin_types, or a dropped case_scoped that changes which windows store facts today — and then it is ONE list replacing both halves: the resolved windows plus the async names); drops names each formula knob the legacy layer spelled (its value today, the value and plane answering after); pins names each pin a spelled list forces (the dialog says: this project stops inheriting its active types). drops and pins are always arrays. Or blocked with the save path's reason when it would not save — never offered as a layer",
					"oneOf": []any{
						map[string]any{"type": "null"},
						obj("", map[string]any{
							"layer": map[string]any{"type": "object", "description": "the detection-dialect layer (primary and/or enabled; no null-valued key)"},
							"drops": arr(obj("", map[string]any{
								"field": str("case_scoped | signature_anchor"), "before": map[string]any{"description": "the value today (bool or string)"},
								"after": map[string]any{"description": "the value after the rewrite (bool or string)"}, "afterSource": str(""),
							})),
							"pins": arr(obj("One pin the rewrite forces — exactly one entry when enabled is spelled, none when it is omitted", map[string]any{
								"field":        str("enabled"),
								"before":       arr(str("the list the project inherits today — the inherited windows in the canonical order, then the inherited async names")),
								"after":        arr(str("the list the layer writes — the same list as layer.enabled, the canonical order the validator accepts")),
								"beforeSource": str("the plane that answers the inherited list: space | org | instance | boot | default"),
							})),
						}),
						obj("", map[string]any{"blocked": str("the save path's own reason"), "drops": arr(str("")), "pins": arr(str(""))}),
					}},
			}),
		}),
		"DetectionPolicyCandidates": obj("The live detector rows a plane may name, the kill switch, the served plane, the registered plugin types and the tier-0 note (the last two additive, openspec add-detector-plugin-protocol)", map[string]any{
			"data":    arr(ref("PolicyCandidate")),
			"plane":   str("project — the plane served (the only one this change answers)"),
			"runtime": boo("the kill switch as this read saw it (triage.js_detectors): false = JS detectors are off on this server; ticked types still save, nothing runs until an operator turns them on"),
			// add-detector-plugin-protocol design section 6: every REGISTERED
			// plugin type whatever its state (empty when the plugin plane is
			// off); a type no loaded plugin declares is ABSENT and the client
			// renders it unregistered itself. Metadata only.
			"plugins": arr(ref("PluginPolicyCandidate")),
			// design section 7: the customs kind, the tier-0 pass as a read-only view.
			"tier0": ref("Tier0Descriptor"),
		}, "data", "plane", "runtime", "plugins", "tier0"),
		"PluginPolicyCandidate": obj("One registered plugin type as the candidates read lists it (openspec add-detector-plugin-protocol, design section 6). METADATA ONLY: never the plugin's directory, digest, environment, stderr or config schema text. `name`, `description` and `warning` are the plugin's own single-line text, rendered as text and never as markup", map[string]any{
			"type":        str("plugin:<slug>, the name a policy spells"),
			"pluginId":    str("the declaring plugin's id (dotted lowercase; a conflict loser's row carries the loser's own id)"),
			"detectorId":  str("the detector's id inside the plugin; <pluginId>/<detectorId> is the producer id (the stored detector_id, the event's detectorId and displayId)"),
			"name":        str("the plugin's display name for the detector (\"\" until the plugin has answered)"),
			"description": str("the plugin's own single-line description"),
			"role":        str("primary | suggest, declared when the plugin's manifest loads"),
			"confidence":  str("high | medium; unknown until the plugin has answered"),
			"strictness":  str("message | window | case+window | assertion (a display label only)"),
			"warning":     str("untrusted text, at most 400 bytes, often empty: rendered wherever the type is enabled"),
			"generation":  str("the described formula generation (\"\" until described)"),
			"state":       str("running | starting | down | disabled | conflict | unavailable (design section 2.1's table): starting, down and unavailable are transient; disabled and conflict stay until someone acts"),
			"configKey":   str("the derived policy key (p- plus 16 lowercase hex characters of sha256(\"<pluginId>/<detectorId>\")) the detector's config is stored under in detectors{}; the client never recomputes the hash"),
			"nameable":    boo("always true at the project plane (the flag is the generic row law)"),
			"reason":      str("\"\" while running; the state's honest note otherwise"),
		}, pluginCandidateFields...),
		"Tier0Descriptor": obj("The customs kind as the candidates read describes it (design section 7): the tier-0 custom-pattern pass as a READ-ONLY view in the plugin descriptor's shape. Never a policy type; it states that customs run before the policy and outrank it", map[string]any{
			"id":              str("custom-patterns"),
			"kind":            str("custom"),
			"evaluation":      str("host: the server evaluates the kind itself, no process is called"),
			"types":           arr(str("always empty: a custom pattern is never a policy type")),
			"active":          num("the project's active custom patterns (from the existing custom patterns read)"),
			"highestPriority": num("the highest priority among the active patterns (0 when none is active)"),
		}, "id", "kind", "evaluation", "types", "active", "highestPriority"),
		"PolicyCandidate": obj("One live JS detector row the plane may name — METADATA ONLY (never the code or the config schema text); the List wire shape minus configSchema and generations", map[string]any{
			"id":        str("det_ + ULID (the full id — the title's)"),
			"displayId": str("DET-<last7> — the ULID display law's reader form"),
			"type":      str("js:<g|s|p>.<slug> — the type the policy names"),
			"slug":      str(""), "name": str(""), "description": str(""),
			"tier":               str("org | space | project"),
			"ownerId":            str("the org itself | a space id | a project id"),
			"activeGenerationId": str("the ACTIVE generation's dgn_ id (\"\" when none — a draft-only row keys nothing until a version is activated)"),
			"draftGenerationId":  str("the pending DRAFT's dgn_ id (\"\" when none)"),
			"nameable":           boo("the plane grammar's answer AND vantage membership — at the project plane every listed row is nameable (the flag is the generic row law for the planes that follow)"),
			"reason":             str("the grammar's sentence when nameable is false (\"\" otherwise)"),
		}, "id", "displayId", "type", "slug", "name", "description", "tier", "ownerId", "activeGenerationId", "draftGenerationId", "nameable", "reason"),
		"GroupByOptions": obj("", map[string]any{"data": arr(obj("", map[string]any{
			"key": str("group_by value"), "label": str("display label"), "source": str("builtin | label-kind"),
		}))}),
		"GroupingTabs": obj("Settings-derived grouping tabs (grouping_options; default Suites only)", map[string]any{"data": arr(obj("", map[string]any{
			"key": str("tree API group_by token"), "label": str("tab label the web renders"),
		}))}),
		"ProjectVars": obj("", map[string]any{"data": obj("", map[string]any{
			"project":   arr(map[string]any{"type": "object", "description": "project-scope vars"}),
			"global":    arr(map[string]any{"type": "object", "description": "global fallback vars"}),
			"effective": arr(map[string]any{"type": "object", "description": "merged set (project over global, locked wins)"}),
		})}),
		"SettingsDoc": obj("Schema-versioned export document (plane: project | global | user)", map[string]any{
			"schema_version": num("the one version this build understands; imports refuse others"),
			"plane":          str("project | global | user"), "project": str("project-plane docs carry the project id"),
			"settings":    mapof("KV plane contents", nil),
			"label_kinds": arr(ref("LabelKind")), "filter_groups": arr(ref("FilterGroup")),
			"vars": arr(obj("", map[string]any{"name": str(""), "value": str(""), "description": str("")})),
			"requirement_sources": arr(obj("project-plane traceability sources (add-settings-ux); portable by name", map[string]any{
				"name": str(""), "labelName": str(""), "linkType": str(""), "keyPattern": str(""),
				"urlTemplate": str(""), "enabled": boo(""), "position": num(""),
			})),
			"requirement_hidden":  arr(str("GLOBAL source names this project hides (resolved by name at import)")),
			"requirements_config": ref("RequirementConfig"), "metrics_settings": map[string]any{"type": "object"},
			"gates": ref("GatePolicy"),
		}),
		"ImportBody": obj("", map[string]any{
			"apply": boo("false (default) = preview the diff; true = apply"),
			"doc":   mapof("the export document (strictly validated; unknown shapes refused)", nil),
		}, "doc"),
		"GatePolicy": obj("The project's gate policy: one ordered rule list + the downgrade opt-in (openspec add-quality-gates)", map[string]any{
			"projectId": str("owning project"),
			"rules":     arr(ref("GateRule")),
			"downgrade": boo("opt-in: a violated gate downgrades a passed verdict to failed at finish (default false = report-only)"),
			"updatedAt": num("epoch ms"), "updatedBy": str("last writer principal"),
		}, "rules"),
		"GatePolicyBody": obj("Replace-policy body (whole list; order IS the policy)", map[string]any{
			"rules":     arr(ref("GateRule")),
			"downgrade": boo("default false — report-only; true lets a violated gate downgrade passed→failed"),
		}, "rules"),
		"GateRule": obj("One gate rule: a named quantity compared against a threshold", map[string]any{
			"kind":   str("newFails | knownFails | failed | broken (finish-snapshot counters) | duration (run wall ms) | metricMax | metricMaxDeltaPercent (the run's per-key metric mean)"),
			"metric": str("metric key — required for metricMax / metricMaxDeltaPercent"),
			"op":     str("gt (default) | gte"),
			"value":  num("threshold: count, milliseconds, max value, or worse-direction percent"),
		}, "kind", "value"),
		"GateViolation": obj("One violated or skipped rule with its reason", map[string]any{
			"index":  num("rule position in the policy (0-based)"),
			"rule":   ref("GateRule"),
			"actual": num("observed value (absent when the input was missing)"),
			"reason": str("human-readable why"),
		}),
		"ImportDiff": obj("Preview (and, after apply, receipt) of an import", map[string]any{
			"plane": str(""), "apply": boo(""),
			"changes": arr(obj("", map[string]any{
				"section": str("settings | label_kinds | filter_groups | vars | requirement_sources | requirement_hidden | requirements_config | metrics_settings | gates"),
				"key":     str(""), "op": str("add | update"), "before": map[string]any{"type": "object"}, "after": map[string]any{"type": "object"},
			})),
			"counts":   mapof("per-section add/update/keep counts", map[string]any{"type": "integer"}),
			"warnings": arr(str("entries the import refused (locked, secret-shaped)")),
		}),
		"ExportJob": obj("Async export job status", map[string]any{
			"id": str("job id"), "status": str("running | done | failed"), "rows": num(""),
			"error": str(""), "downloadUrl": str(""),
		}),
		"ExportAccepted": obj("202 async export handshake", map[string]any{
			"job": str("job id"), "status": str(""), "statusUrl": str(""), "downloadUrl": str(""), "guidance": str(""),
		}),
		"Heartbeat": obj("", map[string]any{
			"data": obj("", map[string]any{"testrunId": str(""), "heartbeatAt": num("epoch ms")}),
		}),
		"UploadLease": obj("", map[string]any{
			"data": obj("", map[string]any{"testrunId": str(""), "uploading": boo("true while the lease is warm"),
				"leaseRefreshedAt": num("epoch ms — the stamp this call wrote"), "graceMs": num("warmth window; refresh at ~grace/3 to keep a session alive through quiet phases")}),
		}),
		"KeyCreate": obj("Create-key body (scopes XOR role; both empty = the spec-08 default results:write read:*)", map[string]any{
			"name":               str("key name (audit rows, last-used reports)"),
			"projects":           arr(str("project ids; empty = all projects (admin-issued)")),
			"scopes":             arr(str("resource:action grants, e.g. results:write read:* *")),
			"role":               str("viewer | triager | editor | admin — expands to the normative scope set"),
			"pinned_api_version": str("pin this key to an API version (resolution: header > key pin > default > latest)"),
			"expires_at":         str("RFC3339 expiry; empty = no expiry"),
		}, "name"),
		"KeyCreated": obj("Created key — the token exists exactly once, in this response: under data as data.token (read it), and at the top level for older clients (deprecated, the same value)", map[string]any{
			// `data` is the KeyView record with the one-time token beside it
			// (allOf: the precedent is HistoryList's ResultItem + HistoryItem):
			// the wire answers the record's fields and `token` in one object.
			"data": map[string]any{"allOf": []any{
				ref("KeyView"),
				obj("The created key plus its one-time token", map[string]any{
					"token": str("tor_… plaintext, shown once; store it now — the same value as the top-level token; read data.token"),
				}, "token"),
			}},
			"token": deprecatedStr("DEPRECATED since v0.1.0-alpha.3 — the same value as data.token, kept for older clients and removed in the first release cut on or after 2027-02-15; read data.token"),
		}),
		"KeyView": obj("API key (never the hash, never the token)", map[string]any{
			"id": str(""), "name": str(""), "prefix": str("display hint tor_xxxx"),
			"projects": arr(str("")), "scopes": arr(str("")),
			"pinned_api_version": str(""), "expires_at": num("epoch ms; absent = no expiry"),
			"revoked": boo(""), "created_by": str(""), "created_at": num(""),
			"last_used_at": num("epoch ms, best effort"), "key_version": num("cache invalidation version"),
		}),
		"KeyList":    obj("", map[string]any{"data": arr(ref("KeyView"))}),
		"KeyRevoked": obj("", map[string]any{"data": obj("", map[string]any{"id": str(""), "revoked": boo("")})}),
		"SettingSet": obj("Upsert-setting body", map[string]any{
			"name": str("setting name, [a-zA-Z0-9._-]"), "value": str("value; secrets land write-only"),
			"secret": boo("store write-only (forced for token/secret/password-shaped names)"),
		}, "name", "value"),
		"SettingView": obj("Setting view — secret-typed settings never render their value", map[string]any{
			"name": str(""), "secret": boo(""), "has_value": boo(""), "value": str("only for non-secrets"),
			"updated_at": num(""), "updated_by": str(""),
		}),
		"SettingList": obj("", map[string]any{"data": arr(ref("SettingView"))}),

		// template vars + run link templates (add-link-templates)
		"VarView": obj("One {var.*} entry with its origin", map[string]any{
			"name": str(""), "value": str(""), "locked": boo("true = pinned by TESTORAMA_VARS_FILE / TESTORAMA_VAR_*; API writes refuse"),
			"description": str("optional note"),
		}),
		"VarsPayload": obj("Template variables + readable env names", map[string]any{"data": obj("", map[string]any{
			"vars":            arr(ref("VarView")),
			"env":             arr(str("readable {env.*} names (TESTORAMA_TEMPLATE_ENV minus secret-shaped)")),
			"vars_file_error": str("present when TESTORAMA_VARS_FILE could not be read (visible, not fatal)"),
		})}),
		"VarsSet": obj("Upsert-variables body (each entry validated; locked names refuse the whole PUT with 409)", map[string]any{
			"vars": arr(obj("", map[string]any{
				"name": str("[A-Za-z_][A-Za-z0-9_]*"), "value": str(""), "description": str("optional"),
			}, "name")),
		}, "vars"),
		"RunLinkTemplate": obj("One run link template (PoC shape) with its origin", map[string]any{
			"name": str(""), "scope": str("run"), "label": str("display label (defaults to name)"), "icon": str("icon name"),
			"url_template": str("{testrun.*}/{props.*}/{var.*}/{env.*} placeholders + |filters (percent-encoded by default, |raw opts out)"),
			"condition":    str("optional RSQL filter over testRun fields — link applies only to matching runs"),
			"description":  str(""), "sort_order": num(""), "enabled": boo("disabled templates never render"),
			"locked": boo("true = links.yaml-owned (deployment); API writes refuse"), "origin": str("file | api"),
		}, "name", "url_template"),
		"RunLinkList": obj("", map[string]any{"data": obj("", map[string]any{"links": arr(ref("RunLinkTemplate"))})}),
		"RunLinkConfig": obj("", map[string]any{"data": obj("", map[string]any{
			"links": arr(ref("RunLinkTemplate")), "namespaces": arr(str("testrun | props | var | env")),
			"filters": arr(str("raw, first_line, first, lower, upper, strip, truncate:N, join:S, default:S")),
		})}),
		"RunLinksSet": obj("Replace-the-API-layer body (full replace, all-or-nothing; links.yaml entries stay and win)", map[string]any{
			"links": arr(ref("RunLinkTemplate")),
		}, "links"),
		"RunLinkPreview": obj("Preview body", map[string]any{
			"url_template": str("the template to render"), "testrun_id": str("run to render against (most recent by default)"),
		}, "url_template"),
		"RunLinkPreviewResult": obj("Preview render: unresolved placeholders reported, not failed", map[string]any{"data": obj("", map[string]any{
			"testrun_id": str(""), "url": str("rendered URL"), "missing": arr(str("namespace.key placeholders that stayed empty")),
		})}),
		// tracker integrations (add-tracker-integrations)
		"TrackerView": obj("One tracker definition (secrets collapsed to has-value flags)", map[string]any{
			"name": str(""), "type": str("github | jira"), "enabled": boo("disabled trackers never file or sync"),
			"base_url": str("API base (github default https://api.github.com; GHES: https://gh.example.com/api/v3)"),
			"repo":     str("github owner/repo"), "project": str("jira project key"),
			"projects":         arr(str("project allowlist; empty = every project")),
			"issue_title":      str("{defect.*}/{testrun.*}/{var.*} template (shared engine)"),
			"issue_body":       str("text-mode template; the defect marker is appended when absent"),
			"comment_template": str("transition-comment template"), "labels": arr(str("labels applied on create")),
			"create_on":  str("defect state that triggers issue creation (default known)"),
			"close_map":  map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "defect state → issue state on transition (default fixed/verified/invalid → closed)"},
			"state_map":  map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "issue state → defect state on webhook (default closed→fixed, reopened→known)"},
			"timeout_ms": num("per-call timeout (default 10000, cap 120000)"), "rate_per_min": num("per-tracker call pacing (default 60, cap 600)"),
			"has_token":          boo("API token configured (file/env only — value never returned)"),
			"has_webhook_secret": boo("webhook secret configured (file/env only)"),
			"locked":             boo("true = trackers.yaml-owned (deployment); API writes refuse"), "origin": str("file | api"),
		}, "name", "type"),
		"TrackerList": obj("", map[string]any{"data": obj("", map[string]any{"trackers": arr(ref("TrackerView"))})}),
		"TrackerConfig": obj("", map[string]any{"data": obj("", map[string]any{
			"trackers": arr(ref("TrackerView")), "namespaces": arr(str("defect | testrun | var")),
			"filters":    arr(str("raw, first_line, first, lower, upper, strip, truncate:N, join:S, default:S")),
			"file_error": str("present when trackers.yaml could not be parsed (visible, not fatal)"),
		})}),
		"TrackersSet": obj("Replace-the-API-layer body (full replace, all-or-nothing; trackers.yaml entries stay and win; secret fields refuse with 400)", map[string]any{
			"trackers": arr(ref("TrackerView")),
		}, "trackers"),
		"TrackerPreview": obj("Preview body: a named tracker or an inline candidate def + the defect to render against", map[string]any{
			"name": str("existing tracker definition"), "def": obj("candidate definition fields", nil),
			"defect_id": str("defect whose context fills {defect.*}; its latest occurrence's run fills {testrun.*}"),
		}, "defect_id"),
		"TrackerPreviewResult": obj("", map[string]any{"data": obj("", map[string]any{
			"defect_id": str(""), "title": str("rendered title (falls back to the defect title)"),
			"body": str("rendered body with the defect marker"), "missing": arr(str("namespace.key placeholders that stayed empty")),
		})}),
		"DefectIssueView": obj("One linked issue chip (manual link or tracker-filed)", map[string]any{
			"id": str(""), "url": str("browsable URL"), "tracker": str("github | gitlab | custom (manual) or the tracker definition name (auto)"),
			"issueRef": str("owner/repo#N (parsed); tracker rows: the issue key"), "title": str("chip label (manual rows)"),
			"addedBy": str("actor who linked (manual rows)"), "addedAt": num("epoch ms"),
			"source": str("manual | tracker"), "state": str("last-known issue state (tracker rows)"),
		}),
		"DefectIssueList": obj("", map[string]any{"data": obj("", map[string]any{"issues": arr(ref("DefectIssueView"))})}),
		"DefectIssueLinkAdd": obj("Paste-a-URL link body", map[string]any{
			"url": str("absolute http(s) issue URL"), "title": str("optional chip label"),
		}, "url"),
		"DefectIssueRow": obj("", map[string]any{"data": obj("", map[string]any{"issue": ref("DefectIssueView")})}),
		"DefectIssueCreate": obj("Sync create body (tracker omitted → the only one serving the project)", map[string]any{
			"tracker": str("tracker definition name"), "title": str("issue title (default: composer render)"),
			"body":     str("issue body (default: composer render, defect marker appended)"),
			"sections": arr(str("composer sections (default set)")), "format": str("markdown | text"),
		}),
		"DefectIssueCreated": obj("", map[string]any{"data": obj("", map[string]any{
			"issue": ref("DefectIssueView"), "tracker": str("definition used"), "key": str("issue key on the tracker"),
		})}),
		"DefectIssueDraft": obj("", map[string]any{"data": obj("", map[string]any{
			"title": str(""), "body": str(""), "sections": arr(str("sections actually rendered")),
			"format": str("markdown | text"), "available": arr(str("every valid section")), "defaults": arr(str("the default-on set")),
		})}),
		"ExtLinkView": obj("One typed external link (manual row or the tracker plane's read-only mapping)", map[string]any{
			"id": str("lnk_ ULID (LNK-XXXXXXX display)"), "typeKey": str("registry key (tracker rows: issue)"),
			"url": str("absolute http(s) URL"), "tracker": str("github | gitlab (issue-URL parse) | empty"),
			"ref": str("owner/repo#N (parsed)"), "title": str("optional row label"),
			"state":   str("open | closed (gated by the type's has_state) or the tracker's raw state"),
			"stateAt": num("epoch ms of the last flip"), "stateBy": str("actor of the last flip"),
			"source": str("manual | tracker"), "readOnly": boo("tracker rows: the state is the plane's, not ours"),
			"addedBy": str("actor who linked (manual rows)"), "addedAt": num("epoch ms"),
		}),
		"LinkTypeView": obj("One registry row", map[string]any{
			"key": str("slug key"), "label": str("display label"), "icon": str("icon name (the TorIcon LINK_ICONS palette; unknown falls back to link)"),
			"hasState": boo("the type carries the open/closed lifecycle"), "builtin": boo("server-owned (the seeded issue)"),
			"position": num("render order (the editor drags it)"),
		}),
		"ExtLinkList": obj("", map[string]any{"data": obj("", map[string]any{
			"links": arr(ref("ExtLinkView")), "types": arr(ref("LinkTypeView")),
		})}),
		"ExtLinkAdd": obj("Add body", map[string]any{
			"url": str("absolute http(s) URL"), "type": str("registry key (unknown or absent => other)"),
			"title": str("optional row label"),
		}, "url"),
		"ExtLinkState": obj("Lifecycle flip body", map[string]any{"state": str("open | closed")}, "state"),
		"ExtLinkRow":   obj("", map[string]any{"data": obj("", map[string]any{"link": ref("ExtLinkView")})}),
		"LinkTypesSet": obj("Registry replace body (list order = position)", map[string]any{
			"types": arr(obj("", map[string]any{
				"key": str("slug key"), "label": str("display label"), "icon": str("icon name"), "hasState": boo("carries the open/closed lifecycle (locked true on the builtin issue)"),
			})),
		}, "types"),
		"LinkTypeList": obj("", map[string]any{"data": obj("", map[string]any{"types": arr(ref("LinkTypeView"))})}),
		"TrackerJob": obj("One queued tracker operation (visible status)", map[string]any{
			"id": str(""), "projectId": str(""), "tracker": str(""), "defectId": str(""),
			"op": str("create_issue | comment | close"), "payload": map[string]any{"type": "object", "description": "op payload (from/to defect states, target issue state)"},
			"state": str("pending | running | done | failed"), "attempts": num(""), "lastError": str("last failure (bounded)"),
			"createdAt": num("epoch ms"), "updatedAt": num("epoch ms"), "doneAt": num("epoch ms when done"),
		}),
		"TrackerJobList": obj("", map[string]any{"data": obj("", map[string]any{"jobs": arr(ref("TrackerJob"))})}),
		"TrackerWebhook": obj("Tracker webhook payload (GitHub issues/issue_comment or Jira issue_updated shape)", nil),
		"TrackerWebhookResult": obj("", map[string]any{"data": obj("", map[string]any{
			"applied": boo("an event applied to a defect"), "duplicate": boo("replay: acknowledged, nothing applied"),
		})}),
		"AuditList": obj("", map[string]any{"data": arr(obj("one audit row", map[string]any{
			"id": str(""), "actor": str("admin | key:<id> | system"), "action": str("key.create, key.revoke, config.reload, settings.set, …"),
			"target": str(""), "before": str("bounded JSON snapshot"), "after": str("bounded JSON snapshot"),
			"source_ip": str(""), "created_at": num("epoch ms"),
		}))}),
		"ConfigStatus": obj("", map[string]any{"data": obj("", map[string]any{
			"status": str("ok | drift"), "last_error": str("rejection reason when drift"),
			"loaded_at": str("RFC3339"), "pending_boot": arr(str("boot-critical changes awaiting restart")),
			"sources":        map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "key path → default|dir|env|db"},
			"projects_error": str("the standing projects.yaml application refusal's message; absent when the last application succeeded (add-projects-as-config)"),
		})}),
		"Status": obj("Server status (spec 11)", map[string]any{"data": obj("", map[string]any{
			"version":                str("server version"),
			"supported_api_versions": arr(str("supported dated versions + latest")),
			"plugin_registry_health": map[string]any{"type": "object", "additionalProperties": true, "description": "per-plugin health; empty until the plugin registry lands (spec 07)"},
			"last_snapshot_age":      num("seconds since the last good config snapshot loaded (null without a config manager)"),
			"config_drift_flag":      map[string]any{"type": "boolean", "description": "true when the last config reload was rejected (last-good kept)"},
			"storage_usage": obj("dedup-aware usage from the blob ledger (add-storage-quotas; zero storage-backend calls)", map[string]any{
				"error":        map[string]any{"type": []any{"string", "null"}, "description": "present only when the quota config or the usage snapshot could not be resolved — replaces the whole snapshot so a malformed quota env never takes the status endpoint down"},
				"global_bytes": num("fleet-wide used bytes (SUM over live-ref blobs, dedup-aware)"),
				"quota_bytes":  num("global ceiling; 0 = off (default)"),
				"pct":          map[string]any{"type": []any{"number", "null"}, "description": "global usage / quota; null when the quota is off"},
				"projects": arr(obj("", map[string]any{
					"id":                str("project id"),
					"used":              num("distinct-hash sum of the project's live attachment blobs"),
					"quota":             map[string]any{"type": []any{"integer", "null"}, "description": "explicit per-project ceiling; null = none (bounded only by the global quota)"},
					"pct":               map[string]any{"type": []any{"number", "null"}, "description": "usage / quota; null when no per-project quota"},
					"over_soft":         map[string]any{"type": "boolean", "description": "≥ 80% of the per-project quota"},
					"quota_unreachable": map[string]any{"type": "boolean", "description": "true when the last quota run could not reach the limit without violating keep rules"},
				})),
			}),
		})}),

		// analytics proxy lane (openspec add-pluggable-analytics)
		"AnalyticsActive": obj("Analytics active check — the TUI's once-on-connect probe (spec shape: {active}); provider/errors extend it as the read-only global surface", map[string]any{
			"active":   boo("true when [analytics] is configured; false ⇒ the TUI never sends another analytics call"),
			"provider": str("none | umami | plausible (native; others are plugin builds)"),
			"errors":   boo("true when [errors] dsn is set (Sentry-compatible error tracking)"),
		}),
		"AnalyticsEvent": obj("One TUI analytics event — closed grammar, feature VARIANTS only (no user identifiers, no test data, no resolved paths)", map[string]any{
			"name":  str("tui_view | tui_connected | compare_mode | filter_applied | export_used | grouping_used"),
			"props": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "the event's allowed keys only: view | mode | type | format | grouping (short strings)"},
		}, "name"),

		// storage usage analytics (openspec add-storage-analytics-retention)
		"UsageView": obj("Storage usage analytics (A7/A8) — org or project scope; every figure from the blobs ledger, usage_snapshots or a DB probe (zero storage-backend calls)", map[string]any{
			"data": obj("", map[string]any{
				"scope":               str("org | project"),
				"org_id":              map[string]any{"type": []any{"string", "null"}, "description": "null until add-orgs-tenancy backfills"},
				"generated_at":        num("epoch ms — the response build time"),
				"as_of":               num("epoch ms — the usage rollup's last-write stamp (the data's freshness); 0 = no rollup exists yet and every figure answered live (add-usage-precompute)"),
				"blob_bytes":          num("dedupe-aware SUM over DISTINCT hashes the scope's live refs point at"),
				"blob_bytes_additive": boo("false — the label law: per-project figures are NOT additive; the org total is the UNION of distinct hashes"),
				"pinned_blob_bytes":   num("bytes held by pinned runs (still counted toward quota)"),
				"db_bytes":            num("org scope: measured whole-DB bytes; project scope: row-proportional estimate"),
				"db_bytes_method":     str("page_count*page_size | pg_total_relation_size | estimate — always labeled"),
				"result_rows":         num("test_results rows"),
				"attachment_count":    num("live attachment refs"),
				"quota": obj("quota state (bytes 0 = off)", map[string]any{
					"bytes":             num("ceiling; 0 = off"),
					"used":              num("used bytes"),
					"pct":               map[string]any{"type": []any{"number", "null"}, "description": "used / bytes; null when no explicit ceiling applies"},
					"soft_pct":          num("soft-alarm fraction (0.8)"),
					"over_soft":         boo("≥ soft_pct"),
					"quota_unreachable": boo("true when the last quota run was over quota with only pinned/kept data remaining"),
				}),
				"retention": obj("effective ladder (always ≤ the org default: overrides shorten only)", map[string]any{
					"AttachmentsLargeDays": num("blobs over LargeSizeBytes"), "AttachmentsDays": num("all attachment blobs"),
					"RawPassedDays": num("raw of passed/skipped results"), "RawFailedDays": num("raw of failed/broken/unknown results"),
					"ResultGraceDays": num("result rows live their raw TTL + grace"), "TestRunDays": num("testRun metadata rows"),
					"LargeSizeBytes": num("large-blob threshold"),
					// The access grace's rung (add-access-aware-retention): the
					// NEW key is snake_case per the wire law (the Ladder's JSON
					// tags); the standing Go-named entries above are a known
					// staleness whose repair is its own micro-change, never this
					// lane's.
					"access_grace_days": num("the delete grace (a hold, not a tier): a layer is deleted only when its age is past the tier's TTL AND its effective last access is older than the grace; 0 = off"),
					"override":          boo("true when this project's ladder differs from the org default"),
					"rules":             num("count of retention rules applying to the scope"),
				}),
				"projects": arr(obj("one project's card (org scope only); db bytes here are estimates, blob figures are per-project NON-additive", map[string]any{
					"id":                str("project id"),
					"blob_bytes":        num("distinct-hash sum of the project's live attachment blobs"),
					"pinned_blob_bytes": num("pinned-run bytes"),
					"db_bytes":          num("row-proportional estimate"),
					"db_bytes_estimate": boo("always true at project level (A7 label law)"),
					"db_bytes_method":   str("estimate method label"),
					"result_rows":       num("test_results rows"), "attachment_count": num("live attachment refs"),
					"quota":     map[string]any{"type": []any{"object", "null"}, "description": "null when no per-project ceiling applies"},
					"retention": obj("", map[string]any{"override": boo(""), "rules": num("")}),
					"trend":     arr(ref("UsageTrendPoint")),
				})),
				"trend": arr(ref("UsageTrendPoint")),
				"next_sweep": obj("the labeled next-sweep ESTIMATE (drift possible: interval env knobs, CLI-only deployments)", map[string]any{
					"estimate": boo("always true"), "at": str("RFC3339"), "interval": str("the sweep cadence"), "anchor": str("the gc window anchor"),
					"last_run_at": num("epoch ms; 0 = never on this DB"), "last_outcome": str("last recorded gc outcome"),
				}),
			}),
		}),
		"UsageTrendPoint": obj("One day of the usage time series (sparse — days without a written bucket do not appear)", map[string]any{
			"day": str("YYYY-MM-DD"), "blob_bytes": num(""), "db_bytes": num(""), "result_rows": num(""),
			"attachment_count": num(""), "pinned_blob_bytes": num(""),
		}),

		// triage surface (spec 12)
		"Suggestion": obj("One triage-queue entry", map[string]any{
			"id": str(""), "projectId": str(""), "kind": str("fingerprint | scope | verify | category (an imported Allure category: the name as title, the regexes as the draft pattern pair; confirm creates the defect with the pattern applied)"),
			"fingerprint": str("normalized signature hash (fingerprint kind)"),
			"defectId":    str("suggested defect (scope kind; message-tier merge candidate)"), "caseId": str(""), "resultId": str("sample result"),
			"category": str("proposed category"), "state": str("open | confirmed | dismissed"),
			"sampleStatus": str(""), "sampleMessage": str(""), "sampleTrace": str("bounded sample"),
			"confidence":  str("match tier: medium = message-only (same normalized message, different trace — merge candidate, never auto-attached); absent = plain miss/scope"),
			"signature":   ref("SignatureInfo"),
			"occurrences": num("aggregated while open"), "firstSeenAt": num("epoch ms"), "lastSeenAt": num("epoch ms"),
		}),
		"SuggestionList": obj("Paged triage queue", map[string]any{
			"data": arr(ref("Suggestion")), "page": ref("PageInfo"),
		}),
		"SuggestionDetail": obj("Suggestion detail (the v2 view's suggestion subject)", map[string]any{
			"data":            ref("Suggestion"),
			"rootCauseGroup":  ref("SuggestionRootCause"),
			"signatureAnchor": ref("SignatureAnchor"),
		}),
		"QueueConfirm": obj("Confirm body", map[string]any{
			"category": str("override the proposed category"), "title": str("override the generated title"),
			"note":           str("triage-log note"),
			"targetDefectId": str("confirm INTO this defect instead of creating one (fingerprint kind only; the explicit merge variant — attach + link + mute, never a fingerprint rewrite). An invalid target refuses 409"),
			"pattern":        ref("ConfirmPattern"),
		}),
		"QueueDismiss": obj("Dismiss body", map[string]any{
			"note":  str("triage-log note"),
			"mode":  str("future (default) | run: the dismiss ask's answer. future ignores the shape going forward (sticky); run hides the row from one run's feed only"),
			"runId": str("mode=run: the run whose feed hides the row"),
			"until": num("mode=future: optional resurface date (unix millis). Absent = until a human reopens it"),
		}),
		"QueuePatch": obj("Suggestion patch body (fix-suggestion-lifecycle)", map[string]any{
			"title":        str("the editable title (empty = derive from the message head)"),
			"draftPattern": obj("the persisted draft signature pair", map[string]any{"message": str(""), "trace": str("")}),
			"note":         str("the row's own annotation"),
			"pinned":       boo("pinned rows sort first in the queue"),
		}),
		"QueueBulk": obj("Bulk queue action", map[string]any{
			"ids": arr(str("suggestion ids")), "action": str("confirm | dismiss"),
			"category": str("applies to confirm"), "note": str(""),
			"mode": str("applies to dismiss: future (default) | run"), "runId": str("mode=run: the run whose feed hides the rows"),
			"until": num("mode=future: optional resurface date (unix millis)"),
		}, "ids", "action"),
		"BulkCounts": obj("Bulk outcome counts", map[string]any{
			"confirmed": num(""), "dismissed": num(""), "applied": num(""), "failed": num(""),
		}),
		"ConfirmOutcome": obj("Confirm result", map[string]any{
			"data": obj("", map[string]any{
				"suggestionId": str(""), "defectId": str(""),
				"attached": boo("true = attached to an existing active defect instead of creating one"),
				"defect":   ref("DefectView"),
			}),
		}),
		"DefectView": obj("Defect", map[string]any{
			"id": str(""), "projectId": str(""), "title": str(""),
			"state": str("new | known | fixed | verified | invalid"), "category": str("product | test | env | known"),
			"fingerprint": str("normalized failure signature (fingerprint-matched defects)"),
			"message":     str("first sample message"), "createdBy": str(""),
			"signature":        ref("SignatureInfo"),
			"generatedPattern": ref("SignaturePattern"),
			"matchSource":      str("computed | override — whether the computed fingerprint or a stored human pattern owns matching"),
			"patternOverride":  ref("PatternOverride"),
			"createdAt":        num("epoch ms"), "updatedAt": num("epoch ms"),
			"fixedAt": num("epoch ms; absent = never fixed"), "verifiedAt": num("epoch ms; absent = not verified"),
			"occurrences": num("attached failed/broken results"), "lastOccurrenceAt": num("epoch ms"),
			"caseCount": num("N:M case links"), "scopeCount": num("scope rules"),
		}),
		"SignatureInfo": obj("The transparent normalized signature stored alongside the hash", map[string]any{
			"status":  str("lowercased result status"),
			"message": arr(str("first M normalized message lines (message_lines knob, default 1)")),
			"trace":   arr(str("first N distinct surviving normalized trace frames (trace_lines knob, default 3; vendor frames excluded)")),
		}),
		"SignaturePattern": obj("Concrete regex pair round-tripped from the signature (tokens expand: <n> numbers, <uuid>, <ts> epoch|ISO, <hex>, <dur> durations)", map[string]any{
			"message": str("regex over the message; empty = no constraint"),
			"trace":   str("regex over the ordered trace frames (vendor frames may interleave); empty = no constraint"),
		}),
		"PatternOverride": obj("The recorded human pattern edit (owns matching while present)", map[string]any{
			"message": str("message regex (empty = wildcard)"), "trace": str("trace regex (empty = wildcard)"),
			"updatedBy": str("actor"), "updatedAt": num("epoch ms"),
		}),
		"PatternOverrideBody": obj("Save-override body (either regex may be empty = wildcard, not both; saving re-matches the defect's occurrences)", map[string]any{
			"message": str("message regex"), "trace": str("trace regex"), "note": str("triage-log note"),
		}),
		"ConfirmPattern": obj("The draft editor's edit riding a confirm (openspec add-confirm-with-pattern): the created defect is born with this pair as its pattern override — one transaction, so an invalid regex rejects 400 with NOTHING created. At least one side non-empty; rides only a confirm that creates a defect (a merge refuses it)", map[string]any{
			"message": str("message regex (empty = wildcard side)"), "trace": str("trace regex (empty = wildcard side)"),
		}),
		"CustomPatternList": obj("Tier-0 custom patterns (newest first)", map[string]any{
			"data": arr(obj("", map[string]any{
				"id": str("cpt_ id (renders CPT-XXXXXXX)"), "messageRe": str("empty side = wildcard"), "traceRe": str(""),
				"targetDefectId": str("the optional signature ref; '' = standalone (the pattern-born defect answers by its pattern-hash fingerprint)"),
				"targetTitle":    str("the target's title"), "targetState": str("the target's state"),
				"priority":      num("tier-0 order: higher first, then created_at"),
				"mode":          str("replace | supplement (only meaningful with a ref)"),
				"autoMerge":     boolean("on = attach directly; off = suggestions on the target (the confirm gate)"),
				"standalone":    boolean("targetDefectId == ''"),
				"matchCount":    num("results this pattern routed (a freshly written link counts once)"),
				"lastMatchedAt": num("unix ms, nullable"),
				"active":        boolean("inactive patterns never route"),
				"createdBy":     str("the author: the human who created or accepted it, or plugin:<id> for an auto-merged rule"), "createdAt": num(""), "updatedAt": num(""),
				"proposedBy":  str("plugin:<id> for a plugin-origin rule, '' for a human's"),
				"ruleKey":     str("the plugin's stable key for the rule (plugin-origin rows)"),
				"contentHash": str("SHA-256 of the proposed regex pair: the identity among the plugin's rows"),
				"lifecycle":   str("authored | proposed | accepted | auto_merged | revoked (a human's rule reads authored)"),
				"acceptedBy":  str("who accepted it (the human, or the admin whose opt-in merged it)"), "acceptedAt": num("unix ms, nullable"),
				"revokedBy": str("who or what ended it: the human, or system for the switch"), "revokedAt": num("unix ms, nullable"),
				"revokedKind": str("optin_off | superseded | human ('' while not revoked)"),
			})),
		}),
		"CustomPatternView": obj("One tier-0 rule", map[string]any{
			"data": obj("", map[string]any{
				"id": str(""), "messageRe": str(""), "traceRe": str(""), "targetDefectId": str(""),
				"priority": num(""), "mode": str(""), "autoMerge": boolean(""), "standalone": boolean(""),
				"matchCount": num(""), "lastMatchedAt": num("nullable"), "active": boolean(""),
				"createdBy":  str("the author: the human, or plugin:<id> for an auto-merged rule"),
				"proposedBy": str("plugin:<id> for a plugin-origin rule, '' for a human's"), "ruleKey": str(""), "contentHash": str(""),
				"lifecycle":  str("authored | proposed | accepted | auto_merged | revoked"),
				"acceptedBy": str(""), "acceptedAt": num("nullable"),
				"revokedBy": str(""), "revokedAt": num("nullable"), "revokedKind": str("optin_off | superseded | human"),
			}),
		}),
		"PluginRuleRevokeBody": obj("Revoke body", map[string]any{
			"note": str("triage-log note"),
		}),
		"PluginRuleOptInList": obj("The project's plugin rule opt-ins (plugin id first)", map[string]any{
			"data": arr(obj("", map[string]any{
				"pluginId":  str("the plugin's manifest id"),
				"autoMerge": boolean("the switch; off by default (no opt-in row)"),
				"setBy":     str("who flipped it last; '' when it was never flipped"), "setAt": num("unix ms; 0 when it was never flipped"),
				"waiting": num("the plugin's proposals waiting (lifecycle proposed)"), "merged": num("the plugin's auto-merged rules"),
			})),
		}),
		"PluginRuleOptInBody": obj("The switch's body; the field is required", map[string]any{
			"autoMerge": boolean("true merges the waiting proposals fenced; false revokes every auto-merged rule of the plugin at once"),
		}, "autoMerge"),
		"PluginRuleOptInOut": obj("The flip's answer: the flag and the counts of what it did (the pattern.opt_in audit row names the same)", map[string]any{
			"data": obj("", map[string]any{
				"autoMerge": boolean("the flag after the flip"),
				"merged":    num("proposals merged on the way on"), "superseded": num("the keys' other contents revoked as superseded"),
				"skipped": num("proposals left waiting: a held pair or a voided pattern-born defect"),
				"revoked": num("auto-merged rules revoked on the way off"),
			}),
		}),
		"CustomPatternInput": obj("Create/edit body (an absent field keeps its value on edit)", map[string]any{
			"messageRe": str("the message-side regex"), "traceRe": str("the trace-side regex"),
			"targetDefectId": str("the optional signature ref ('' retargets to standalone on edit)"),
			"priority":       num("tier-0 order"), "mode": str("replace | supplement"),
			"autoMerge":      boolean("needs a ref — a standalone create with autoMerge=true refuses 400"),
			"active":         boolean("false releases what the pattern routed"),
			"confirmBreadth": boolean("answers the >10% preview guard affirmatively"),
			"note":           str("the triage-log note"),
		}),
		"CustomPatternPreviewBody": obj("The authoring preview body", map[string]any{
			"patternId": str("preview a stored pattern's pair (or its edits)"),
			"messageRe": str("an explicit pair (create) or the edits (edit)"),
			"traceRe":   str(""),
		}),
		"CustomPatternPreview": obj("The breadth answer (fix 7 + fix 11)", map[string]any{
			"data": obj("", map[string]any{
				"messageRe": str("echoed"), "traceRe": str("echoed"),
				"total":   num("the project's visible failed/broken results (the 10% denominator)"),
				"matched": num("how many the pair matches"),
				"unowned": num("matched with no primary yet (what replace attaches going forward)"),
				"owned":   num("matched whose primary is another defect (rerouted only by the optional backfill)"),
				"percent": num("matched/total*100"), "needsConfirm": boolean("percent above the 10% line"),
				"sampleRids":           arr(str("capped navigation samples")),
				"historicalMatchCount": num("the stored row's counter (edit previews)"),
				"lastMatchedAt":        num("nullable"),
			}),
		}),
		"PatternBackfillStatus": obj("The optional job's live progress", map[string]any{
			"data": obj("", map[string]any{
				"state": str("idle | running | done | failed | canceled"),
				"total": num("the project's failure results in scope"), "scanned": num(""),
				"attached": num("match links written"), "customLinks": num("supplement evidence links written"),
				"startedAt": num(""), "finishedAt": num("0 while running"), "error": str(""),
			}),
		}),
		"ResultDefectLinkList": obj("A result's defect links (the primary first)", map[string]any{
			"data": arr(obj("", map[string]any{
				"defectId": str(""), "title": str(""), "state": str(""),
				"kind": str("match | manual | custom"), "createdAt": num(""),
			})),
		}),
		"ResultDefectLink": obj("One manual link write", map[string]any{
			"data": obj("", map[string]any{
				"defectId": str(""), "title": str(""), "state": str(""), "kind": str("manual"), "createdAt": num(""),
			}),
		}),
		"ResultDefectAttachBody": obj("The manual secondary verb's body", map[string]any{
			"defectId": str("the defect to attach by hand"), "note": str("the triage-log note"),
		}),
		"PatternOverrideResult": obj("Save-override result", map[string]any{
			"data": obj("", map[string]any{
				"defect":   ref("DefectView"),
				"detached": num("occurrences split off by the narrowed pattern (re-entered triage)"),
				"absorbed": num("open suggestions the broadened pattern resolved confirmed (would-be merges that already happened)"),
			}),
		}),
		"PatternClear": obj("Clear-override body", map[string]any{"note": str("triage-log note")}),
		"PatternPreviewBody": obj("Preview body (either regex may be empty = wildcard, not both; validation mirrors the save exactly)", map[string]any{
			"message": str("message regex"), "trace": str("trace regex"),
		}),
		"PatternPreview": obj("The preview answer — server-exact, read-only (no row ever moves)", map[string]any{
			"data": obj("", map[string]any{
				"message": str("echoed candidate"), "trace": str("echoed candidate"),
				"wouldDetach": obj("own occurrences the narrowed pair would split off", map[string]any{
					"count": num("exact"), "sampleRids": arr(str("newest-first sample, capped")),
				}),
				"wouldAbsorb": obj("open suggestions the broadened pair would resolve confirmed", map[string]any{
					"count": num("exact"), "sampleRids": arr(str("the suggestions' result ids, capped")),
				}),
				"wouldAlsoMatch": obj("failed/broken results of the last 20 runs owned by OTHER defects the pair also claims (they never move on save — the merge nudge)", map[string]any{
					"count": num("exact, distinct results"), "sampleRids": arr(str("newest-first sample, capped")),
					"defects": num("distinct owning defects over the matches"),
				}),
			}),
		}),
		"DefectList": obj("Paged defects", map[string]any{
			"data": arr(ref("DefectView")), "page": ref("PageInfo"),
		}),
		"DefectDetail": obj("Defect + links + scopes + occurrences + mutes + the effective resolution policy", map[string]any{
			"data": obj("", map[string]any{
				"defect":           ref("DefectView"),
				"links":            arr(obj("case link", map[string]any{"caseId": str(""), "fullName": str("the dotted full name; the case's own name when the case carries none"), "name": str("the case's own name (additive, fix-defect-list-ux)"), "createdAt": num("")})),
				"scopes":           arr(obj("scope rule", map[string]any{"id": str(""), "type": str("label | rsql | project"), "value": str("")})),
				"occurrences":      arr(obj("attached result", map[string]any{"resultId": str(""), "caseId": str(""), "testrunId": str(""), "status": str(""), "createdAt": num("")})),
				"mutes":            arr(ref("Mute")),
				"resolutionPolicy": ref("EffectiveResolution"),
				"rootCauseGroup":   ref("RootCauseGroup"),
				"signatureAnchor":  ref("SignatureAnchor"),
			}),
		}),
		"RootCauseMember": obj("One defect sharing the subject's root-cause signature (mergeable states only: new | known | fixed)", map[string]any{
			"id": str(""), "title": str(""), "state": str(""),
			"occurrences": num(""), "caseCount": num("N:M case links"),
		}),
		"RootCauseSuggestion": obj("One open fingerprint suggestion riding the same raise chain — an Attach-here row (confirm INTO the defect via targetDefectId)", map[string]any{
			"id": str(""), "title": str("the sample message's first line"),
			"occurrences": num("aggregated while open"), "confidence": str("medium = message-tier merge candidate"),
			"firstSeenAt": num("epoch ms"), "lastSeenAt": num("epoch ms"),
		}),
		"RootCauseGroup": obj("The defect's shared-by-root-cause group: mergeable sibling defects (Merge here rows) and open suggestions on the same raise chain (Attach here rows)", map[string]any{
			"key":     str("'' = no raise chain to share (trace-less failures group nothing)"),
			"defects": arr(ref("RootCauseMember")), "defectTotal": num("siblings before the 25-row cap"),
			"suggestions":               arr(ref("RootCauseSuggestion")),
			"openSuggestions":           num("open fingerprint suggestions on the chain (authoritative count; the rows are capped at 10)"),
			"openSuggestionOccurrences": num("their summed occurrence counts"),
		}),
		"SuggestionRootCause": obj("The suggestion's root-cause twin: mergeable defects sharing its raise chain — each row a Merge-into-this-defect target (confirm with targetDefectId)", map[string]any{
			"key":     str("'' = no raise chain"),
			"defects": arr(ref("RootCauseMember")), "defectTotal": num(""),
		}),
		"SignatureAnchor": obj("The effective signature anchor for one subject: which trace window is the matching key", map[string]any{
			"anchor":          str("the configured knob word: top | bottom | auto"),
			"effectiveAnchor": str("resolved for the subject's status (auto: broken → bottom, failed → top) — the window carrying [matching key]"),
			"plane":           str("project | global | default — which plane set the anchor"),
		}),
		"DefectCreate": obj("Create-defect body", map[string]any{
			"title": str(""), "category": str("default product"), "fingerprint": str("optional precomputed signature"),
			"cases": arr(str("case ids to link")), "scopes": arr(str("type:value — label:severity=blocker | rsql:branch==main | project:acme")),
			"note": str(""),
		}, "title"),
		"DefectBulk": obj("Bulk defect action", map[string]any{
			"ids": arr(str("defect ids")), "action": str("transition | category"),
			"to": str("target state (transition)"), "category": str("target category (category)"), "note": str(""),
		}, "ids", "action"),
		"Transition": obj("Transition body", map[string]any{
			"to": str("new | known | fixed | verified | invalid"), "note": str("triage-log note"),
		}, "to"),
		"ResolutionPolicy": obj("One resolution-policy statement (stored layers are partial: absent fields inherit the next plane down)", map[string]any{
			"mode": str("manual | occurrence | quietWindow"), "n": num("consecutive green runs (occurrence; default 3)"),
			"withinDays": num("bound in days (0 = unbounded; quietWindow reads it as the quiet window)"),
		}),
		"ResolutionPolicyBody": obj("Resolution-policy write (partial fields allowed; unknown keys refuse)", map[string]any{
			"mode": str("manual | occurrence | quietWindow"), "n": num("1-50"), "withinDays": num("0-3650"), "note": str("triage-log note (defect override writes)"),
		}),
		"ResolutionClear": obj("Clear-override body", map[string]any{"note": str("triage-log note")}),
		"EffectiveResolution": obj("The resolved policy with provenance", map[string]any{
			"policy":   ref("ResolutionPolicy"),
			"source":   str("override | project | global | default — the highest plane that contributed any field"),
			"fields":   obj("per-field sources", map[string]any{"mode": str(""), "n": str(""), "withinDays": str("")}),
			"override": ref("ResolutionPolicy"), "exempt": num("1 = a human reopened: automation never auto-verifies this lifetime"),
			"layers": obj("the stored planes' raw partial policies", map[string]any{"global": ref("ResolutionPolicy"), "project": ref("ResolutionPolicy")}),
		}),
		"GlobalResolution": obj("The global plane's stored policy", map[string]any{
			"set":    num("1 = a row is stored; 0 = absent (the built-in default answers)"),
			"policy": ref("ResolutionPolicy"), "default": ref("ResolutionPolicy"),
		}),
		"LinkBody":  obj("Case-link body", map[string]any{"caseIds": arr(str(""))}, "caseIds"),
		"ScopeBody": obj("Scope body", map[string]any{"type": str("label | rsql | project"), "value": str("name[=value] | RSQL over testRun props | project id")}, "type", "value"),
		// S0 defect-view components (add-defect-view-refactoring)
		"DefectPatch": obj("Inline-edit body (title and/or category; absent fields keep their values)", map[string]any{
			"title": str("1-300 chars; non-empty when present"), "category": str("product | test | env | known"), "note": str("triage-log note"),
		}),
		"DefectMerge": obj("Atomic merge body: the path defect is the SOURCE, into is the survivor", map[string]any{
			"into": str("surviving defect id (same project)"), "invalidate": boo("retire the source to invalid after the merge (default false)"), "note": str("triage-log note"),
		}, "into"),
		"DefectMergeResult": obj("What one atomic merge did", map[string]any{
			"data": obj("", map[string]any{
				"defect":    ref("DefectView"),
				"source":    ref("DefectView"),
				"broadened": boo("the target's pattern changed to cover both shapes"),
				"detached":  num("source occurrences re-entered triage (attached to the target or re-queued)"),
				"absorbed":  num("open suggestions the broadened pattern resolved confirmed"),
				"reason":    str("opposite-wildcards | already-covered — why the target was not broadened"),
			}),
		}),
		"OccurrenceList": obj("Paged occurrences (keyset)", map[string]any{
			"data": arr(obj("one occurrence (scope=runs: one case x run pair, its latest attempt)", map[string]any{
				"resultId": str("the row result (scope=runs: the latest attempt)"), "caseId": str(""), "caseName": str(""),
				"caseFullName":   str("the case join full name, the primary label (owner item 2)"),
				"resultFullName": str("the attempt own full name (parameters ride it)"),
				"testrunId":      str(""), "runTitle": str(""), "branch": str("the run branch property, '' when none"),
				"status": str(""), "durationMs": num(""), "messageFirstLine": str("first line, bounded"),
				"bodyDiffers":   boo("failure-body digest differs from the defect first occurrence"),
				"createdAt":     num("epoch ms (scope=runs: the run created time)"),
				"matchState":    str("matched | ran | passed | skipped, the honest derivation (scope=runs; plain rows are always matched; ran = failed/broken without a match, the dot's ranNoMatch law; skipped/unknown are neutral: neither pass nor failure)"),
				"retries":       num("attempts behind this row minus one (scope=runs)"),
				"runProperties": mapof("the run's public properties (scope=runs): key→value, last source wins, _-prefixed internal keys stripped — the run group header's props line + popover (owner round 3, item 8)", map[string]any{"type": "string"}),
				"attempts": arr(obj("one attempt of the pair, ingest order (the retry law collapsible)", map[string]any{
					"resultId": str(""), "status": str(""), "matched": boo("this attempt is an occurrence of the defect"),
					"durationMs": num(""), "at": num("the attempt start, epoch ms"), "attemptNo": num("1-based, ingest order"),
				})),
			})),
			"page":  obj("", map[string]any{"limit": num(""), "total": num("rows before paging")}),
			"links": obj("", map[string]any{"next": str("same walk + cursor; '' = done")}),
		}),
		"TimelineTick": obj("One run that exercised the defect's cases", map[string]any{
			"testrunId": str(""), "runTitle": str(""), "branch": str(""), "at": num("run created, epoch ms"),
			"occurrences": num("defect occurrences in this run (hidden-aware)"), "evidence": boo("a linked case's final attempt passed in this run"),
			"latestOccurrences": num("occurrences riding a LATEST attempt, the hit dot count (the retry law: one dot per run, the newest attempt outcome)"),
			"ranNoMatch":        num("pairs whose latest attempt failed or broke without matching this defect (the honest failed-elsewhere fact)"),
			"retries":           num("superseded attempts of the defect's cases in this run"),
		}),
		"TimelineList": obj("The defect's run ticks, newest first", map[string]any{"data": arr(ref("TimelineTick"))}),
		"TimelineBatch": obj("Batched sparkline source (id → ticks)", map[string]any{
			"data": obj("one entry per VISIBLE requested id", map[string]any{"<defectId>": arr(ref("TimelineTick"))}),
		}),
		"ActivityList": obj("The defect's triage action log, newest first", map[string]any{
			"data": arr(obj("one action", map[string]any{
				"id": str(""), "actor": str("user:<id> | key:<id> | system | plugin:*"), "note": str("what happened"),
				"resultId": str("when the action names a result"), "createdAt": num("epoch ms"),
			})),
			"page": ref("PageInfo"),
		}),
		"DefectCompare": obj("Defect compare (star pairing) envelope", map[string]any{
			"data": arr(obj("one occurrence vs base", map[string]any{
				"rid": str("result id"), "testrunId": str(""), "runTitle": str(""), "branch": str(""),
				"caseId": str(""), "caseName": str(""), "at": num("epoch ms"), "status": str(""),
				"duration": num("ms"), "sameCase": boo("same case as base"),
				"body":          str("same | message | trace | other — which part differs from base"),
				"durationDelta": num("ms vs base, signed"),
			})),
			"delta": obj("over the WHOLE filtered set (base included)", map[string]any{
				"same": num(""), "messageDiffers": num(""), "traceDiffers": num(""), "otherDiffers": num(""),
				"cases": num("distinct cases"), "runs": num("distinct runs"), "firstAt": num(""), "lastAt": num(""),
			}),
			"base":  obj("", map[string]any{"rid": str(""), "resolved": str("explicit | oldest")}),
			"page":  obj("", map[string]any{"limit": num(""), "total": num("filtered rows before paging")}),
			"links": obj("", map[string]any{"next": str("same base/order/scope + cursor; '' = done")}),
		}),
		"CaseRuns": obj("The grouped case×run rail envelope", map[string]any{
			"data": arr(obj("one case group", map[string]any{
				"caseId": str(""), "caseName": str(""), "matches": num("runs of the window that carried this defect"),
				"runs": arr(obj("one run that executed the case (newest first)", map[string]any{
					"rid": str("result id"), "testrunId": str(""), "runTitle": str(""), "at": num("run created, epoch ms"),
					"status": str(""), "match": boo("this run carried the defect's failure"),
					"body": str("same | message | trace | other — body class vs the base (matches only; null otherwise)"),
				})),
			})),
			"delta": obj("over the WHOLE set (never just the page)", map[string]any{
				"matches": num(""), "failed": num(""), "broken": num(""), "passed": num(""),
				"skipped": num(""), "unknown": num(""), "cases": num(""), "runs": num(""),
			}),
			"base": obj("the RESOLVED base in full, on every page, whether or not a row of the walk is it; with no visible occurrence rid is empty, at is 0 and the five other texts after resolved are empty", map[string]any{
				"rid": str("the RESOLVED base"), "resolved": str("explicit | oldest"),
				"testrunId": str(""), "runTitle": str(""), "at": num("run created, epoch ms"),
				"status": str("status of the result rid names"), "caseId": str(""), "caseName": str(""),
			}),
			"page":  obj("", map[string]any{"limit": num(""), "total": num("cases before paging")}),
			"links": obj("", map[string]any{"next": str("same walk + cursor (base pinned to the resolved rid); '' = done")}),
		}),
		"Mute": obj("One mute", map[string]any{
			"id": str(""), "projectId": str(""), "caseId": str(""), "caseName": str(""),
			"scope": str(""), "reason": str("why"), "until": num("epoch ms; absent = no expiry"),
			"defectId": str("defect-driven mutes: owning defect"), "createdBy": str(""), "createdAt": num("epoch ms"),
		}),
		"MuteList": obj("Paged mutes", map[string]any{
			"data": arr(ref("Mute")), "page": ref("PageInfo"),
		}),
		"FingerprintClaim": obj("One registry claim (fix-suggestion-lifecycle)", map[string]any{
			"fingerprint": str("the claimed shape hash"),
			"defectId":    str("the owning defect"),
			"source":      str("confirm-into | merge-candidate | defect-merge | own (the defect's stored fingerprint, tier 2's key)"),
			"createdBy":   str("the human who asserted the claim"), "createdAt": num("epoch ms"),
			"seedResultId": str("the seed result the recompute re-derives the hash from"),
			"own":          boo("true when this is the defect's own stored fingerprint, not a claim row"),
		}),
		"FingerprintClaimList": obj("The Signature tab's shape surface", map[string]any{
			"data": arr(ref("FingerprintClaim")),
		}),
		"FingerprintClaimRemoved": obj("The split's outcome", map[string]any{
			"defect": ref("DefectView"), "fingerprint": str("the released shape hash"),
			"detached": num("occurrences released back into triage"),
		}),
		"MuteBody": obj("Mute body", map[string]any{
			"caseIds": arr(str("")), "caseId": str("single-case shorthand"),
			"reason": str("required"), "scope": str(""), "until": num("epoch ms; absent = no expiry"),
			"defectId": str("defect-driven mute: lifts with the defect (fixed/verified/invalid); composes with until (whichever comes first lifts); 409 when the defect is already closed — and idempotent per (case, defect): a re-POST answers the existing row and ignores the new call's reason/until"),
		}, "reason"),
		"MuteCreated": obj("", map[string]any{"data": arr(ref("Mute"))}),
		"LinkTemplateView": obj("One prefill-link template", map[string]any{
			"name": str(""), "scope": str("test | defect"), "title": str("title template"), "body": str("body template"), "url": str("url template"),
		}),
		"LinkList": obj("", map[string]any{"data": arr(ref("LinkTemplateView"))}),

		// case collaboration (openspec add-case-collaboration)
		"CommentView": obj("One comment on a test case", map[string]any{
			"id": str("comment id"), "caseId": str("owning case"),
			"author":     str("principal actor: user:<id> | key:<id> | admin | system"),
			"authorName": str("display name captured at write (renders when the user row is gone)"),
			"body":       str("markdown; withheld ('') on a deleted row"),
			"createdAt":  num("epoch ms"), "editedAt": num("epoch ms of the last edit"), "edited": boo("edited at least once"),
			"deleted":   boo("soft-deleted: the honest placeholder, body + attachments gone"),
			"deletedAt": num("epoch ms"), "deletedBy": str("actor of the deletion"),
			"attachments": arr(obj("one attachment ref (bytes in the blob plane)", map[string]any{
				"name": str(""), "mime": str("declared mime"), "size": num("bytes"),
				"hash":    str("sha256 hex — also the byte-stream URL segment"),
				"ref":     str("blobs/{hash}; '' when missing"),
				"missing": boo("the blob is pruned or missing — never fabricated bytes"),
			})),
		}),
		"CommentList": obj("Paged comment thread", map[string]any{
			"data": arr(ref("CommentView")),
			"page": obj("paging envelope", map[string]any{"limit": num(""), "offset": num(""), "total": num("live + deleted — the feed is honest about deletions")}),
		}),
		"CommentCreate": obj("Create-comment body", map[string]any{
			"body": str("markdown, ≤ 16 KiB"),
			"attachments": arr(obj("inline attachment (base64; ≤ 5 per comment, ≤ 4 MiB each pre-encoding)", map[string]any{
				"name": str("file name"), "mime": str("declared mime"), "data": str("base64 bytes"),
			})),
		}, "body"),
		"CommentEdit": obj("Edit body (author only; attachments are set at create)", map[string]any{
			"body": str("markdown, ≤ 16 KiB"),
		}, "body"),
		"CaseMemberView": obj("One membership row", map[string]any{
			"caseId": str(""), "userId": str("users table id"), "role": str("owner | reviewer | watcher"),
			"displayName": str("captured at write (auth=none deployments still render)"), "login": str("resolved at read when the user still exists"),
			"addedAt": num("epoch ms"), "addedBy": str(""), "updatedAt": num("epoch ms"), "updatedBy": str(""),
		}),
		"CaseMemberList": obj("Case membership", map[string]any{"data": arr(ref("CaseMemberView"))}),
		"CaseMemberPut": obj("Upsert-membership body", map[string]any{
			"role": str("owner | reviewer | watcher"),
		}, "role"),
		"ChangelogList": obj("Per-case change log (a view over the append-only audit plane)", map[string]any{
			"data": arr(obj("one change", map[string]any{
				"id": str("audit row id"), "actor": str("user:<id> | key:<id> | admin | system"),
				"action":   str("case.comment.* | case.member.* | requirement.link/unlink | defect.link/unlink | …"),
				"before":   mapof("bounded JSON snapshot (field-level before)", nil),
				"after":    mapof("bounded JSON snapshot (field-level after)", nil),
				"sourceIp": str(""), "createdAt": num("epoch ms"),
			})),
			"page": obj("paging envelope", map[string]any{"limit": num(""), "offset": num(""), "total": num("")}),
		}),

		// requirements & traceability (add-requirements-traceability, slice 1)
		"RequirementView": obj("One requirement with its coverage rollup", map[string]any{
			"id": str("requirement id"), "projectId": str("owning project"), "key": str("free-form key, e.g. REQ-42 / S001"),
			"title": str(""), "description": str("markdown"),
			"status": str("draft | active | deprecated"), "source": str("manual | code | import (who minted it)"),
			"externalUrl": str("optional; code stubs fill it via the url template"),
			"createdAt":   num("epoch ms"), "updatedAt": num("epoch ms"), "updatedBy": str(""),
			"cases": num("distinct linked cases (any source)"), "passed": num("linked cases whose latest verdict passed"),
			"coveragePct": map[string]any{"type": "number", "nullable": true, "description": "passed/cases*100; null when no cases (never-run)"},
		}),
		"RequirementList": obj("Paged requirements", map[string]any{
			"data": arr(ref("RequirementView")),
			"page": obj("paging envelope", map[string]any{"limit": num(""), "offset": num(""), "total": num("")}),
		}),
		"RequirementDetail": obj("Requirement detail: entity + linked cases", map[string]any{
			"cases": arr(obj("one linked case", map[string]any{
				"caseId": str(""), "stableKey": str(""), "name": str(""), "fullName": str(""),
				"currentStatus": str("case-plane latest verdict"),
				"sources":       arr(str("claim sources on this pair: code | manual | import")),
				"lastSeen":      num("epoch ms"),
			})),
		}),
		"RequirementCreate": obj("Create-requirement body", map[string]any{
			"key": str("free-form, unique per project"), "title": str(""), "description": str("markdown"),
			"status": str("draft (default) | active | deprecated"), "external_url": str("absolute http(s) URL, optional"),
		}, "key"),
		"RequirementUpdate": obj("Patch body (absent fields keep their value)", map[string]any{
			"title": str(""), "description": str(""), "status": str("draft | active | deprecated"), "external_url": str(""),
		}),
		"RequirementConfig": obj("Compat single-config view (superseded by the named-sources surface; zero values = nothing extracts)", map[string]any{
			"label_name":   str("which result label kind is a requirement ('' = off)"),
			"link_type":    str("which result link type is a requirement ('' = off)"),
			"key_pattern":  str("regex; group 1 when it has capture groups, else whole match; non-matching values are ignored + recorded"),
			"url_template": str("renders external_url for code stubs; {g0} = whole match, {g1..} = capture groups, {var.*} allowed"),
		}),
		"RequirementSourceView": obj("One named traceability source", map[string]any{
			"id": str("source id"), "name": str("unique within its plane"),
			"labelName":   str("which result label kind extracts ('' = that seam off)"),
			"linkType":    str("which result link type extracts ('' = that seam off)"),
			"keyPattern":  str("regex; g1 with capture groups, else whole match"),
			"urlTemplate": str("renders stub external_url; {g0}/{g1..} group vars, {var.*} allowed"),
			"enabled":     boo("false = the whole source is skipped by extraction"),
			"position":    num("ordering within the plane (drag-and-drop)"),
			"origin":      str("global | project — provenance in the project view"),
			"hidden":      boo("globals in a project view: this project hid it"),
			"updatedAt":   num("epoch ms (0 = migration-seeded)"), "updatedBy": str("last writer (system for migration seeds)"),
		}),
		"RequirementSourceBody": obj("Create/patch a source — name + the four extraction fields are a FULL replace on patch ('' is the meaningful off toggle); enabled/position optional (nil = keep)", map[string]any{
			"name":      str("e.g. requirements, PRs, change-requests"),
			"labelName": str("'' = label seam off"), "linkType": str("'' = link seam off"),
			"keyPattern":  str("'' = whole trimmed value is the key"),
			"urlTemplate": str("'' = no stub URL"),
			"enabled":     boo("default true"), "position": num("default: appended at the tail"),
		}, "name"),
		"RequirementSourceList": obj("Source list (global plane: the base list; project view: own adds + inherited globals with hidden flags)", map[string]any{
			"data": arr(ref("RequirementSourceView")),
		}),
		"RequirementMatrix": obj("Traceability matrix: requirement × testRun grid", map[string]any{
			"runs": arr(obj("one column: a testRun with results among linked cases", map[string]any{
				"id": str(""), "externalRef": str(""), "title": str(""), "createdAt": num("epoch ms"), "verdict": str(""),
			})),
			"requirements": arr(ref("RequirementView")),
			"cells": mapof("requirement id → run id → cell", mapof("", obj("linked cases that ran in this run; how many of their in-run latest results passed", map[string]any{
				"cases": map[string]any{"type": "integer"}, "passed": map[string]any{"type": "integer"},
			}))),
		}),
		"RequirementLinkBody": obj("Link cases to a requirement", map[string]any{
			"caseIds": arr(str("case ids")), "caseId": str("single-case sugar"),
			"source": str("manual (default) | import — code links are managed by result reconciliation"),
		}),
		"RequirementLinkResult": obj("Link outcome", map[string]any{
			"data": obj("", map[string]any{"linked": arr(str("newly linked case ids (existing pairs kept silently)"))}),
		}),
		"ScanNoteList": obj("Ignored extraction values", map[string]any{
			"data": arr(obj("one ignored value", map[string]any{
				"source": str("label | link"), "value": str("the raw value"), "occurrences": num(""),
				"firstSeenAt": num("epoch ms"), "lastSeenAt": num("epoch ms"), "caseId": str(""),
			})),
		}),
		"Prefill": obj("Rendered prefill link", map[string]any{"data": obj("", map[string]any{
			"name": str(""), "url": str("tracker new-issue URL with prefilled query"),
			"title": str("rendered title"), "body": str("rendered body incl. marker when a defect is in scope"),
		})}),

		// metric history surface (add-metric-history)
		"MetricRegistryItem": obj("One extracted metric", map[string]any{
			"name": str("metric name"), "type": str("number | state | categorical"),
			"units":        arr(str("distinct units used (empty for unit-less carriers)")),
			"quarantined":  num("rows flagged for unit drift"),
			"unitConflict": boo("true when any rows are quarantined"),
			"cases":        num("distinct cases reporting it"), "points": num("stored point rows"),
			"dense": boo("has dense series points"), "scalar": boo("has scalar (single-value) rows"),
			"earliestAt": num("epoch ms"), "latestAt": num("epoch ms"),
		}),
		"MetricRegistryList": obj("", map[string]any{"data": arr(ref("MetricRegistryItem"))}),
		"MetricDimRule": obj("One allowlist entry", map[string]any{
			"key":   str("dim key (envelope/CSV column name)"),
			"class": str("identity (partitions series) | breakdown (annotates points)"),
		}, "key", "class"),
		"MetricSettingsView": obj("Project metric settings", map[string]any{
			"mode": str("off | auto | strict (default off)"),
			"dims": arr(ref("MetricDimRule")),
		}),
		"MetricSettingsBody": obj("Update-settings body (full replace)", map[string]any{
			"mode": str("off | auto | strict"), "dims": arr(ref("MetricDimRule")),
		}),
		"MetricSeriesPoint": obj("One point", map[string]any{
			"capturedAt": num("epoch ms — result start + t offset"),
			"value":      num("numeric value (number/state)"), "valueStr": str("raw value (state/categorical)"),
			"unit": str(""), "quarantine": boo("unit-drift flag"),
			"caseId": str(""), "testrunId": str(""), "resultId": str(""), "dims": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}},
		}),
		"MetricSeriesGroup": obj("One group_by bucket", map[string]any{
			"group": str("bucket key ('' when ungrouped)"), "points": arr(ref("MetricSeriesPoint")),
		}),
		"MetricRunSummary": obj("Per-run summary (forever-lived; survives attachment pruning)", map[string]any{
			"testrunId": str(""), "caseId": str(""), "name": str(""), "unit": str(""),
			"count": num("points in the run"),
			"min":   map[string]any{"type": "number", "description": "number series only"},
			"max":   map[string]any{"type": "number"}, "mean": map[string]any{"type": "number"},
			"p95":     map[string]any{"type": "number", "description": "nearest-rank"},
			"firstAt": num("epoch ms"), "lastAt": num("epoch ms"),
		}),
		"MetricSeries": obj("Series query result", map[string]any{
			"metric": ref("MetricRegistryItem"), "groupBy": str("group key in use"),
			"series": arr(ref("MetricSeriesGroup")), "runs": arr(ref("MetricRunSummary")),
			"total": num("points matched (pre-limit)"),
		}),
		"ChartPrefBody": obj("Chart preference body: query drives the series call, option renders it (ECharts option JSON, JSON-safe subset)", map[string]any{
			"query": obj("", map[string]any{
				"group_by": str("dim.<k> | env.<k> | label.<name> | param.<name> | tag"),
				"filters":  map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}},
			}),
			"option": map[string]any{"type": "object", "description": "ECharts option JSON — functions/eval-like strings rejected"},
		}),
		"ChartView": obj("Chart preference view", map[string]any{
			"name": str(""), "type": str("number | state | categorical"), "scalar": boo("single value per run (gauge default)"),
			"stored": ref("ChartPrefBody"), "invalid": boo("stored pref failed validation — default in effect"),
			"effective": ref("ChartPrefBody"), "default": ref("ChartPrefBody"),
		}),
		"StateSnapshot": obj("Project state snapshot (meta/{project}/state-v{n}.json): the human-entered half of the DB — settings, patterns, windows, defects+links+scopes, mutes, filters, plugin_state. Secrets (api keys, users, sessions) are excluded by construction", map[string]any{
			"kind":           str("always testorama-state"),
			"schema_version": num("snapshot schema version; import upgrades older versions through the transformer chain"),
			"project":        str("owning project"),
			"created_at":     num("epoch ms"),
			"sections": obj("section inventory", map[string]any{
				"settings":     obj("non-secret settings rows", map[string]any{"rows": arr(ref("StateSetting"))}),
				"patterns":     obj("resolved attachment pattern rules (config-dir deployed; recorded for DR)", map[string]any{"rules": arr(obj("", map[string]any{"pattern": str("glob"), "keep": boo(""), "purge_after_days": num("")}))}),
				"windows":      obj("case-layer trailing window override", map[string]any{"set": boo(""), "window_testruns": num(""), "window_days": num("")}),
				"defects":      obj("defects + N:M case links + scopes", map[string]any{"defects": arr(obj("", map[string]any{"id": str(""), "title": str(""), "state": str(""), "category": str("")})), "links": arr(obj("", map[string]any{"defect_id": str(""), "case_id": str("")})), "scopes": arr(obj("", map[string]any{"scope_type": str("label | rsql | project"), "scope_value": str("")}))}),
				"mutes":        obj("manual + defect-driven mutes", map[string]any{"mutes": arr(obj("", map[string]any{"id": str(""), "case_id": str(""), "until": num("epoch ms, absent = no expiry")}))}),
				"filters":      obj("saved filters", map[string]any{"filters": arr(obj("", map[string]any{"id": str(""), "name": str(""), "filter": str("")}))}),
				"plugin_state": obj("plugin key/value plane", map[string]any{"entries": arr(obj("", map[string]any{"plugin": str(""), "key": str(""), "value": str("")}))}),
			}),
		}, "kind", "schema_version", "project"),
		"StateSetting": obj("One non-secret settings row", map[string]any{
			"name": str(""), "value": str(""), "updated_at": num("epoch ms"), "updated_by": str(""),
		}),
		"SnapshotImport": obj("Snapshot import report", map[string]any{
			"schema_version": num("after upgrade (== current)"),
			"transformed":    arr(num("version applied by the chain")),
			"counts":         obj("upsert/skip counters (links_skipped_no_case etc. heal on re-import after re-ingest)", map[string]any{}),
			"sections":       obj("rows read per section", map[string]any{}),
		}),

		// user management (add-user-management)
		"LoginBody": obj("Login credentials", map[string]any{
			"login":        str("login handle"),
			"password":     str("account password"),
			"session_name": str("optional device/label hint stored with the session (e.g. ci-laptop)"),
		}, "login", "password"),
		"LoginResult": obj("Login result — the bearer token exists exactly once, in THIS response (the SSO claim returns the cookie's own credential for the Bearer slot)", map[string]any{
			"token":      str("tor_… — send as Authorization: Bearer; never in query strings"),
			"expires_at": num("epoch ms (session TTL, default 30 days)"),
			"user":       ref("UserRecord"),
		}, "token"),
		"OIDCStatus": obj("Single sign-on state (the login door's probe)", map[string]any{
			"configured": boo("false unless an issuer + client id are configured (OIDC is opt-in; auth=none refuses the knobs at boot)"),
			"issuer":     str("the configured issuer URL (present when configured — public by nature, every authorize redirect carries it)"),
			"scopes":     arr(str("requested scopes (default openid profile email)")),
		}, "configured"),
		"SessionRecord": obj("One login session (never the token — hashed at rest like API keys)", map[string]any{
			"id":           str("session id (revoke by this)"),
			"user_id":      str("owning user"),
			"name":         str("device/label hint"),
			"created_at":   num("epoch ms"),
			"expires_at":   num("epoch ms"),
			"last_used_at": num("epoch ms, absent = never used"),
		}),
		"SessionList": obj("Own sessions", map[string]any{"data": arr(ref("SessionRecord"))}),
		"MeProfile": obj("Caller identity: user sessions get the full profile; keys/admin/anonymous a flat summary", map[string]any{
			"user":           ref("UserRecord"),
			"instance_admin": boo("the users.instance_admin flag — the operations plane (settings, config, keys, audit; never org content)"),
			"global_admin":   boo("DEPRECATED mirror of instance_admin (kept until the web lane migrates)"),
			"org_role":       str("the caller's org-membership role (owner|admin|maintainer|developer|viewer; '' = no active membership — the content door is closed)"),
			"org_scopes":     arr(str("the org role's content bundle — applies to every org project")),
			"gov_scopes":     arr(str("the org role's governance bundle (members/groups/org-settings; admin+owner only)")),
			"groups":         arr(ref("GroupRecord")),
			"projects": arr(obj("effective access in one project", map[string]any{
				"project":                   str("project id"),
				"roles":                     arr(str("effective role set (union of group roles + direct role)")),
				"scopes":                    arr(str("expanded scope bundle")),
				"bypasses_standing_filters": boo("maintainer/admin: sees everything to configure it"),
				"standing_filters": arr(obj("row-visibility boundary imposed on this viewer", map[string]any{
					"source": str("group:<id> | user"), "predicate": str("RSQL predicate"),
				})),
			})),
			"kind": str("user | key | admin | anonymous (flat-summary principals)"),
			"id":   str("principal id"), "name": str("principal name"),
		}),
		"PasswordChange": obj("Self password change", map[string]any{
			"current_password": str("required — an abandoned browser must not let the next sitter take over"),
			"new_password":     str("min 8 chars, max 72 (bcrypt's input bound)"),
		}, "current_password", "new_password"),
		"PATCreate": obj("Mint a personal access token (scope ceiling enforced at mint)", map[string]any{
			"name":     str("token name (audit rows, last-used reports)"),
			"scopes":   arr(str("resource:action grants — each must sit within your own effective scopes in every project the token reaches; omitted = your intersection (exactly as capable as you)")),
			"projects": arr(str("narrow to a subset of your assigned projects; omitted = all of them; foreign projects refuse 400")),
		}, "name"),
		"ReportSettings": obj("Per-project report view settings", map[string]any{
			"projectId":      str("owning project"),
			"defaultGroupBy": str("default group_by for the test-selection hierarchy"),
			"updatedAt":      num("epoch ms"),
			"updatedBy":      str("actor of the last write"),
		}),
		"UserCreate": obj("Create a user", map[string]any{
			"login":          str("lowercase-first handle, 3-64 chars of [a-z0-9_.-]"),
			"display_name":   str("human name"),
			"email":          str("optional contact address"),
			"password":       str("optional — without one the user cannot log in (service accounts)"),
			"instance_admin": boo("the operations-plane flag (settings, config, keys, audit — never org content); the FIRST user of an empty install is forced to instance_admin + org owner regardless"),
			"is_admin":       boo("DEPRECATED alias of instance_admin"),
			"org_role":       str("home-org membership role (owner|admin|maintainer|developer|viewer; default viewer — overrides only raise)"),
		}, "login"),
		"UserUpdate": obj("Partial user update (nil fields keep values)", map[string]any{
			"display_name": str(""), "email": str(""),
			"disabled":       boo("blocks login and kills live sessions"),
			"instance_admin": boo("the operations-plane flag"),
			"is_admin":       boo("DEPRECATED alias of instance_admin"),
			"password":       str("admin RESET — revokes every session of the user"),
		}),
		"OrgRoleSet": obj("Set (or suspend) the target's home-org membership — the membership seam of plane 1", map[string]any{
			"role":     str("owner|admin|maintainer|developer|viewer — only owners (or the audited instance plane) assign admin/owner; org admins assign up to maintainer"),
			"disabled": boo("suspend the membership — login fails byte-identically to no-such-user and org reach dies; the instance flag survives (operations only)"),
		}),
		"UserRecord": obj("A user (password hashes never appear on the surface)", map[string]any{
			"id": str("user id"), "login": str("login handle"), "display_name": str(""),
			"email": str(""), "disabled": boo(""),
			"org_id":         str("the user's one org (the default-org pointer)"),
			"org_role":       str("home-org membership role ('' = missing or suspended)"),
			"instance_admin": boo("the operations-plane flag"),
			"is_admin":       boo("DEPRECATED mirror of instance_admin"),
			"created_at":     num("epoch ms"),
		}),
		"UserList": obj("User list", map[string]any{"data": arr(ref("UserRecord"))}),
		"UserDetail": obj("One user with groups and direct assignments", map[string]any{
			"user": ref("UserRecord"), "groups": arr(ref("GroupRecord")), "roles": arr(ref("RoleEntry")),
			"space_roles": arr(obj("the user's direct space grant (kind=space: principal_id names the SPACE)", map[string]any{
				"kind":            str("space"),
				"principal_id":    str("the granted space id"),
				"role":            str("viewer | editor | maintainer | admin | service"),
				"standing_filter": str("optional RSQL visibility predicate for the space's member projects"),
			})),
		}),
		"GroupCreate": obj("Create a group", map[string]any{
			"name": str("1-128 chars, unique"), "description": str(""),
		}, "name"),
		"GroupUpdate": obj("Partial group update", map[string]any{"name": str(""), "description": str("")}),
		"GroupRecord": obj("A group (detail rows add members + role assignments)", map[string]any{
			"id": str("group id"), "name": str(""), "description": str(""),
			"created_at": num("epoch ms"), "member_count": num("members (list rows)"),
			"members": arr(ref("UserRecord")), "roles": arr(ref("RoleEntry")),
		}),
		"GroupList":   obj("Group list with member counts", map[string]any{"data": arr(ref("GroupRecord"))}),
		"GroupDetail": obj("One group with members and assignments", map[string]any{"data": ref("GroupRecord")}),
		"SpaceCreate": obj("Create a space", map[string]any{
			"name":        str("1-128 chars, unique"),
			"description": str(""),
			"position":    num("display order in pickers (0..100000, default 0)"),
		}, "name"),
		"SpaceUpdate": obj("Partial space update", map[string]any{
			"name": str(""), "description": str(""), "position": num(""),
		}),
		"SpaceRecord": obj("A space (detail rows add members + grants)", map[string]any{
			"id": str("space id"), "name": str(""), "description": str(""),
			"position": num("display order"), "created_at": num("epoch ms"),
			"iconUrl":       str("the icon's serve URL (absent = no icon; the letter fallback answers)"),
			"project_count": num("member projects (list rows)"),
			"members":       arr(obj("one member project", map[string]any{"project_id": str(""), "name": str("")})),
			"roles": arr(obj("one space-grant assignment", map[string]any{
				"kind":            str("group | user"),
				"principal_id":    str("the group or user id"),
				"role":            str("viewer | editor | maintainer | admin | service"),
				"standing_filter": str("optional RSQL visibility predicate for the granted projects"),
			})),
		}),
		"SpaceList":   obj("Space list with member counts", map[string]any{"data": arr(ref("SpaceRecord"))}),
		"SpaceDetail": obj("One space with members and grants", map[string]any{"data": ref("SpaceRecord")}),
		"SpaceIconSet": obj("Icon set confirmation", map[string]any{
			"iconUrl": str("the new icon's serve URL (rotates ?v= on every change)"),
		}),
		"RoleAssign": obj("Per-project role assignment", map[string]any{
			"role":            str("viewer | editor | maintainer | admin | service"),
			"standing_filter": str("optional RSQL predicate — what the assignee SEES in this project (group predicates OR, user predicate ANDs on top)"),
		}, "role"),
		"RoleAssigned": obj("Assignment confirmation", map[string]any{
			"project": str(""), "role": str(""), "standing_filter": str(""),
			"user_id": str("user lane"), "group_id": str("group lane"),
		}),
		"RoleEntry": obj("One stored assignment row", map[string]any{
			"project_id": str(""), "role": str(""), "standing_filter": str(""),
			"updated_at": num("epoch ms"), "updated_by": str("actor"),
		}),
		"MemberResult": obj("Membership change", map[string]any{
			"group_id": str(""), "user_id": str(""), "member": boo("true after add"),
		}),
		"VirtualProjectView": obj("A virtual project (read-only view over member projects; rows render with their real project)", map[string]any{
			"id":        str("vp_-prefixed id"),
			"name":      str("unique"),
			"predicate": str("optional testRun-RSQL predicate narrowing the view"),
			"position":  num("display order"),
			"members":   arr(str("real project ids, stored order — must all share ONE space (space bound; ungrouped+spaced mixes refuse)")),
			"spaceId":   str("the one space every member shares (absent = all members ungrouped, or a grandfathered mixed row — not writable)"),
			"spaceName": str("the bound space's display name (rides spaceId)"),
			"spaceIcon": str("the bound space's icon URL, when one is set (rides spaceId; the letter fallback answers otherwise)"),
			"createdAt": num("epoch ms"), "updatedAt": num("epoch ms"), "createdBy": str("audit actor"),
		}),
		"VirtualProjectList": obj("Virtual project list", map[string]any{"data": arr(ref("VirtualProjectView"))}),
		"VirtualCoverage": obj("Partial-visibility audit (the exclamation-marker data)", map[string]any{
			"virtualProject": ref("VirtualProjectView"),
			"users": arr(obj("one user's effective member coverage", map[string]any{
				"userId": str(""), "login": str(""), "name": str(""),
				"globalAdmin": boo("sees every member"),
				"sees":        arr(str("members this user reaches")),
				"missing":     arr(str("members this user CANNOT see")),
				"viaGroups":   arr(str("group names")),
			})),
			"groups": arr(obj("one group's effective member coverage", map[string]any{
				"groupId": str(""), "name": str(""),
				"sees": arr(str("")), "missing": arr(str("")),
			})),
			"memberGaps": arr(obj("who cannot see this member", map[string]any{
				"project": str(""), "blindUsers": arr(str("logins")), "blindGroups": arr(str("group names")),
			})),
		}),
	}
}
