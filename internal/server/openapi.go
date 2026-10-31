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
	Method   string
	Path     string
	Summary  string
	Tags     []string
	Query    []apiParam
	Headers  []apiParam
	BodyRef  string // request body component schema ("" = none)
	Binary   bool   // multipart/zip/octet-stream upload body
	RespRef  string // 2xx body component schema ("" = none)
	Status   int    // 2xx status (default 200)
	NoBody   bool   // response has no body (204)
	CSV      bool   // text/csv streaming alternate (format=csv)
	SSE      bool   // text/event-stream stream
	Accepted bool   // 202 async export job alternate
}

// apiRoutes is the route table — the single source the OpenAPI artifact is
// generated from. Keep it in sync with Server.routes / routesQuery /
// routesLive (the drift test enforces table → mux direction).
func apiRoutes() []apiRoute {
	ingest := []string{"ingest"}
	query := []string{"query"}
	live := []string{"live"}
	admin := []string{"admin"}
	return []apiRoute{
		{Method: "POST", Path: "/api/v1/projects/{project}/launches", Summary: "Create a launch (external_ref required; idempotent re-create answers 200)",
			Tags: ingest, BodyRef: "LaunchCreate", RespRef: "Launch", Status: 201},
		{Method: "POST", Path: "/api/v1/projects/{project}/launches/{launch}/uploads", Summary: "Upload results/attachments to an explicit live launch (zip | multipart | JSON)",
			Tags: ingest, Binary: true, RespRef: "BatchResult"},
		{Method: "POST", Path: "/api/v1/projects/{project}/launches/{launch}/results", Summary: "Post one or many result JSONs to a live launch (per-result lane)",
			Tags: ingest, BodyRef: "ResultPost", RespRef: "BatchResult"},
		{Method: "POST", Path: "/api/v1/projects/{project}/launches/{launch}/finish", Summary: "Explicitly finish a launch (body {executor?, status?, finish_reason?})",
			Tags: ingest, BodyRef: "FinishBody", RespRef: "Launch"},
		{Method: "POST", Path: "/api/v1/projects/{project}/launches/{launch}/close", Summary: "Close a finished launch (further uploads quarantine with 409)",
			Tags: ingest, RespRef: "Launch"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/launches/{launch}/storage", Summary: "Manually delete the launch's stored objects (disk hygiene; content-addressed blobs are shared and kept)",
			Tags: ingest, RespRef: "StorageDeleted"},
		{Method: "POST", Path: "/api/v1/projects/{project}/uploads", Summary: "Batch upload: auto-resolve the launch by ref, auto-finish unless ?live=1",
			Tags: ingest, Binary: true, RespRef: "BatchResult",
			Query:   []apiParam{{"live", "1 = keep the launch live for streaming agents"}, {"title", "launch title when the launch is auto-created"}},
			Headers: []apiParam{{"X-Launch-Ref", "external_ref of the launch to resolve (also multipart form field or ?launch_ref=)"}}},
		{Method: "GET", Path: "/api/v1/uploads/{id}", Summary: "Upload batch status with per-file outcomes (agent acks)",
			Tags: ingest, RespRef: "BatchView"},
		{Method: "GET", Path: "/api/v1/health", Summary: "Liveness: DB reachability + disk alarm state", Tags: []string{"ops"}, RespRef: "Health"},

		{Method: "GET", Path: "/api/v1/projects", Summary: "List projects", Tags: query, RespRef: "ProjectList",
			Query: []apiParam{{"q", "name substring filter"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/launches", Summary: "List launches (RSQL filter, keyset cursor, group_by, CSV export)",
			Tags: query, RespRef: "LaunchList", CSV: true,
			Query: []apiParam{{"filter", "RSQL filter expression"}, {"limit", "page size (default 50)"}, {"offset", "offset page (keyset via after preferred)"},
				{"after", "keyset cursor from links.next"}, {"order", "sort keys, e.g. created:desc"}, {"group_by", "facet key to group over"},
				{"top", "groups to return when group_by is set"}, {"format", "json (default) or csv"}, {"start_from", "start_ms range lower bound (epoch ms or ISO-8601)"},
				{"start_to", "start_ms range upper bound"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/launches/{launch}", Summary: "Launch detail with public properties and report ref (ETag / If-None-Match conditional GET)",
			Tags: query, RespRef: "LaunchDetail",
			Query: []apiParam{{"since", "ETag marker; matching answers 304"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/launches/{launch}/results", Summary: "List the launch's results (filter, cursor, CSV export)",
			Tags: query, RespRef: "ResultList", CSV: true,
			Query: []apiParam{{"filter", "RSQL filter expression"}, {"limit", "page size"}, {"offset", "offset page"}, {"after", "keyset cursor"},
				{"order", "sort keys"}, {"format", "json (default) or csv"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/cases", Summary: "List case summaries (stable identity across launches)",
			Tags: query, RespRef: "CaseList", CSV: true,
			Query: []apiParam{{"filter", "RSQL filter expression"}, {"limit", "page size"}, {"offset", "offset page"}, {"after", "keyset cursor"},
				{"order", "sort keys"}, {"group_by", "facet key to group over"}, {"format", "json (default) or csv"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/cases/{case}/results", Summary: "A case's result history (retry chains, flakiness)",
			Tags: query, RespRef: "ResultList",
			Query: []apiParam{{"filter", "RSQL filter expression"}, {"limit", "page size"}, {"offset", "offset page"}, {"after", "keyset cursor"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/properties", Summary: "Distinct launch-property keys with value samples and run counts",
			Tags: query, RespRef: "PropertyList"},
		{Method: "GET", Path: "/api/v1/projects/{project}/facets", Summary: "Value histogram of one property/facet key over the filtered launch set",
			Tags: query, RespRef: "FacetResult",
			Query: []apiParam{{"facet", "the key to histogram (required)"}, {"filter", "RSQL filter expression"}, {"top", "values to return"}}},
		{Method: "GET", Path: "/api/v1/query/suggest", Summary: "Autocomplete for RSQL filter authoring",
			Tags: query, RespRef: "Suggest",
			Query: []apiParam{{"project", "scope the suggestion vocabulary"}, {"q", "partial filter text"}}},
		{Method: "GET", Path: "/api/v1/projects/{project}/filters", Summary: "List saved filters", Tags: query, RespRef: "FilterList"},
		{Method: "POST", Path: "/api/v1/projects/{project}/filters", Summary: "Create a saved filter", Tags: query, BodyRef: "FilterBody", RespRef: "SavedFilter", Status: 201},
		{Method: "GET", Path: "/api/v1/projects/{project}/filters/{id}", Summary: "Get one saved filter", Tags: query, RespRef: "SavedFilter"},
		{Method: "PUT", Path: "/api/v1/projects/{project}/filters/{id}", Summary: "Update a saved filter (partial merge)", Tags: query, BodyRef: "FilterBody", RespRef: "SavedFilter"},
		{Method: "DELETE", Path: "/api/v1/projects/{project}/filters/{id}", Summary: "Delete a saved filter", Tags: query, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/exports/{id}", Summary: "Async export job status", Tags: query, RespRef: "ExportJob"},
		{Method: "GET", Path: "/api/v1/exports/{id}/download", Summary: "Download a finished export (CSV)", Tags: query, CSV: true},

		{Method: "GET", Path: "/api/v1/events", Summary: "Multiplexed SSE stream (topics, Last-Event-ID resume, proxy-hostile headers); version resolves at connection time",
			Tags: live, SSE: true,
			Query:   []apiParam{{"topics", "comma list: project.<id>, launch.<id>, * (all)"}},
			Headers: []apiParam{{"Last-Event-ID", "resume marker from a prior stream"}}},
		{Method: "POST", Path: "/api/v1/projects/{project}/launches/{launch}/heartbeat", Summary: "Record launch activity for the timeout finisher (crashed-agent detection)",
			Tags: live, RespRef: "Heartbeat"},

		// admin surface (specs 08/09) — admin-surface scopes (keys:read/write,
		// settings:read/write, audit:read, config:read/write); the middleware
		// resolves (principal, project, action) for these like every route.
		{Method: "POST", Path: "/api/v1/admin/keys", Summary: "Create an API key (scopes, projects, pinned API version; the plaintext token returns exactly once)",
			Tags: admin, BodyRef: "KeyCreate", RespRef: "KeyCreated", Status: 201},
		{Method: "GET", Path: "/api/v1/admin/keys", Summary: "List API keys (no hashes, no tokens)", Tags: admin, RespRef: "KeyList"},
		{Method: "GET", Path: "/api/v1/admin/keys/{id}", Summary: "Get one API key", Tags: admin, RespRef: "KeyView"},
		{Method: "DELETE", Path: "/api/v1/admin/keys/{id}", Summary: "Revoke an API key with immediate effect (rotation: create-new → switch → revoke)", Tags: admin, RespRef: "KeyRevoked"},
		{Method: "GET", Path: "/api/v1/settings", Summary: "List runtime settings (secret-typed values are write-only: never rendered)", Tags: admin, RespRef: "SettingList"},
		{Method: "PUT", Path: "/api/v1/settings", Summary: "Upsert a runtime setting (locked env vars win; secret-typed values are stored write-only)", Tags: admin, BodyRef: "SettingSet", RespRef: "SettingView"},
		{Method: "DELETE", Path: "/api/v1/settings/{name}", Summary: "Delete a runtime setting", Tags: admin, NoBody: true, Status: 204},
		{Method: "GET", Path: "/api/v1/admin/audit", Summary: "Query the audit log (key admin, config reloads, settings changes)", Tags: admin, RespRef: "AuditList",
			Query: []apiParam{{"limit", "page size (default 100, max 1000)"}, {"offset", "page offset"}}},
		{Method: "GET", Path: "/api/v1/admin/config/export", Summary: "Export the effective config as testorama.yaml (secrets never exported; ?effective=1 marks DB overrides)", Tags: admin,
			Query: []apiParam{{"effective", "1 = include DB runtime overrides (marked)"}}},
		{Method: "GET", Path: "/api/v1/admin/config/status", Summary: "Config load status (drift alarm, pending-restart boot keys, layer sources)", Tags: admin, RespRef: "ConfigStatus"},
		{Method: "POST", Path: "/api/v1/admin/config/reload", Summary: "Trigger a config-dir reload (invalid files keep the last good config + raise the alarm)", Tags: admin, RespRef: "ConfigStatus"},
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
			"description": "Self-hosted Allure-native test-results platform.\n\nAPI versioning is Stripe-style (spec 10): send Testorama-Version with any supported dated version to preview it; responses always echo the effective version. Clients must ignore unknown fields — additive changes ship without a version bump; shape changes cut a new dated version.",
		},
		"servers": []any{map[string]any{"url": "/"}},
		"tags": []any{
			map[string]any{"name": "ingest", "description": "Launch lifecycle and result uploads"},
			map[string]any{"name": "query", "description": "Read API: filtering, paging, facets, saved filters, exports"},
			map[string]any{"name": "live", "description": "SSE event stream and heartbeats"},
			map[string]any{"name": "ops", "description": "Health and operations"},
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
			op["requestBody"] = map[string]any{
				"required": true,
				"content":  map[string]any{"application/json": map[string]any{"schema": ref(rt.BodyRef)}},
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
		if rt.Method == "POST" && rt.Path == "/api/v1/projects/{project}/launches" {
			resps["200"] = map[string]any{
				"description": "Idempotent re-create: the existing launch",
				"content":     map[string]any{"application/json": map[string]any{"schema": ref("Launch")}},
			}
		}
		resps["400"] = map[string]any{
			"description": "Bad request (or unsupported Testorama-Version — Supported-Versions lists the options)",
			"content":     map[string]any{"application/json": map[string]any{"schema": ref("APIError")}},
		}
		if strings.Contains(rt.Path, "{id}") || strings.Contains(rt.Path, "{launch}") ||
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
func num(desc string) map[string]any {
	return map[string]any{"type": "integer", "format": "int64", "description": desc}
}
func boo(desc string) map[string]any          { return map[string]any{"type": "boolean", "description": desc} }
func arr(items map[string]any) map[string]any { return map[string]any{"type": "array", "items": items} }

func counts() map[string]any {
	return obj("Launch counters", map[string]any{
		"passed": num("passed results"), "failed": num("failed results"),
		"broken": num("broken results"), "skipped": num("skipped results"),
		"unknown": num("unknown results"), "total": num("total results"),
		"flaky": num("cases whose retries disagreed within the launch"),
	})
}

func buildSchemas() map[string]any {
	launchProps := map[string]any{
		"id": str("launch id"), "projectId": str("owning project"),
		"externalRef": str("CI-provided launch identity"), "title": str("launch title"),
		"lifecycle": str("live | finished | closed"), "verdict": str("failed | broken | unknown | passed | skipped"),
		"finishReason": str("explicit | implicit-batch | heartbeat | timeout"),
		"counters":     counts(), "createdAt": num("epoch ms"),
		"startedAt": num("epoch ms, first result start"), "endedAt": num("epoch ms, last result stop"),
		"finishedAt": num("epoch ms"),
	}
	return map[string]any{
		"APIError": obj("Error envelope", map[string]any{
			"status": num("HTTP status"), "error": str("machine-readable code"),
			"message": str("human-readable message"), "guidance": str("how to fix it (when known)"),
			"batchId": str("quarantine batch on 409 launch-closed"),
		}, "status", "error", "message"),
		"Launch": obj("Launch view", launchProps),
		"LaunchDetail": obj("Launch + public properties + report ref", map[string]any{
			"properties": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}},
			"reportRef":  obj("stored report link from executor.json", map[string]any{"name": str(""), "url": str("")}),
		}),
		"LaunchCreate": obj("Create-launch body", map[string]any{
			"external_ref": str("required launch identity (project, external_ref)"),
			"title":        str("optional title"),
		}, "external_ref"),
		"FinishBody": obj("Finish body", map[string]any{
			"executor":      map[string]any{"type": "object", "description": "executor.json context stored on the launch"},
			"status":        str("informational agent hint; not finish_reason"),
			"finish_reason": str("explicit | implicit-batch | heartbeat | timeout"),
		}),
		"ResultPost": obj("One result JSON, or an array of them (per-result lane)", map[string]any{
			"uuid": str("result uuid"), "name": str("test name"), "status": str("passed | failed | broken | skipped | unknown"),
			"stage": str("finished | interrupted | …"), "start": num("epoch ms"), "stop": num("epoch ms"),
		}),
		"Counts": counts(),
		"FileOutcome": obj("One file's ingest outcome", map[string]any{
			"filename": str(""), "status": str("stored | noop | quarantined | …"),
			"version": num("raw version allocated"), "hash": str("content hash"), "detail": str("failure detail"),
		}),
		"BatchResult": obj("Batch acceptance summary", map[string]any{
			"batchId": str("batch id"), "projectId": str(""), "launchId": str(""),
			"launchTitle": str(""), "externalRef": str(""), "lifecycle": str(""), "verdict": str(""),
			"counters": counts(), "created": boo("launch newly created by this batch"),
			"files": arr(obj("", map[string]any{"filename": str(""), "status": str(""), "version": num("")})),
		}),
		"BatchView": obj("Batch status with per-file outcomes", map[string]any{
			"id": str("batch id"), "projectId": str(""), "launchId": str(""), "createdAt": num(""),
			"files": arr(obj("", map[string]any{"filename": str(""), "status": str(""), "version": num(""), "hash": str(""), "detail": str("")})),
		}),
		"StorageDeleted": obj("Manual storage delete result", map[string]any{
			"prefix": str("deleted key prefix"), "deleted": num("objects deleted"),
		}),
		"Health": obj("Health report", map[string]any{
			"status": str("ok | degraded"), "db": str("ok | unreachable"),
			"disk": map[string]any{"type": "object", "description": "disk alarm state (when a checker is configured)"},
		}),
		"ProjectList": obj("", map[string]any{
			"data": arr(obj("", map[string]any{"id": str(""), "name": str(""), "description": str("")})),
		}),
		"PageInfo": obj("", map[string]any{
			"limit": num(""), "offset": num(""), "total": num(""),
		}),
		"Links": obj("", map[string]any{"next": str("keyset cursor URL; empty on last page")}),
		"LaunchList": obj("Paged launches or grouped rows", map[string]any{
			"data": arr(ref("Launch")),
			"page": ref("PageInfo"), "links": ref("Links"),
			"groupBy": arr(map[string]any{"type": "string"}),
		}),
		"ResultItem": obj("One test result row", map[string]any{
			"id": str(""), "caseId": str(""), "stableKey": str("case identity"),
			"status": str(""), "name": str(""), "fullName": str(""), "stage": str(""), "message": str(""),
			"duration": num("ms"), "startMs": num(""), "stopMs": num(""), "retryOf": str(""),
			"isLatest": boo(""), "flaky": boo(""), "flakyHint": boo(""), "seq": num(""),
			"filename": str(""), "createdAt": num(""),
		}),
		"ResultList": obj("Paged results", map[string]any{
			"data": arr(ref("ResultItem")), "page": ref("PageInfo"), "links": ref("Links"),
		}),
		"CaseSummary": obj("Case summary (stable identity across launches)", map[string]any{
			"id": str(""), "stableKey": str(""), "keyKind": str(""), "name": str(""), "fullName": str(""),
			"firstSeenLaunchId": str(""), "firstSeen": num(""), "currentStatus": str(""), "lastSeen": num(""),
			"runs": num(""), "flaky": boo(""), "muted": boo(""),
		}),
		"CaseList": obj("Paged cases or grouped rows", map[string]any{
			"data": arr(ref("CaseSummary")), "page": ref("PageInfo"), "links": ref("Links"),
			"groupBy": arr(map[string]any{"type": "string"}),
		}),
		"FacetValue": obj("", map[string]any{"value": str(""), "count": num("")}),
		"PropertyList": obj("", map[string]any{
			"data": arr(obj("", map[string]any{
				"key": str(""), "distinct": num(""), "launches": num(""),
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
		}, "name"),
		"SavedFilter": obj("", map[string]any{
			"id": str(""), "projectId": str(""), "name": str(""), "filter": str(""),
			"description": str(""), "favorite": boo(""), "createdAt": num(""), "updatedAt": num(""),
		}),
		"FilterList": obj("", map[string]any{"data": arr(ref("SavedFilter"))}),
		"ExportJob": obj("Async export job status", map[string]any{
			"id": str("job id"), "status": str("running | done | failed"), "rows": num(""),
			"error": str(""), "downloadUrl": str(""),
		}),
		"ExportAccepted": obj("202 async export handshake", map[string]any{
			"job": str("job id"), "status": str(""), "statusUrl": str(""), "downloadUrl": str(""), "guidance": str(""),
		}),
		"Heartbeat": obj("", map[string]any{
			"data": obj("", map[string]any{"launchId": str(""), "heartbeatAt": num("epoch ms")}),
		}),
		"KeyCreate": obj("Create-key body (scopes XOR role; both empty = the spec-08 default results:write read:*)", map[string]any{
			"name":               str("key name (audit rows, last-used reports)"),
			"projects":           arr(str("project ids; empty = all projects (admin-issued)")),
			"scopes":             arr(str("resource:action grants, e.g. results:write read:* *")),
			"role":               str("viewer | triager | editor | admin — expands to the normative scope set"),
			"pinned_api_version": str("pin this key to an API version (resolution: header > key pin > default > latest)"),
			"expires_at":         str("RFC3339 expiry; empty = no expiry"),
		}, "name"),
		"KeyCreated": obj("Created key — token exists exactly once, in this response", map[string]any{
			"data": ref("KeyView"), "token": str("tor_… plaintext, shown once; store it now"),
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
		"AuditList": obj("", map[string]any{"data": arr(obj("one audit row", map[string]any{
			"id": str(""), "actor": str("admin | key:<id> | system"), "action": str("key.create, key.revoke, config.reload, settings.set, …"),
			"target": str(""), "before": str("bounded JSON snapshot"), "after": str("bounded JSON snapshot"),
			"source_ip": str(""), "created_at": num("epoch ms"),
		}))}),
		"ConfigStatus": obj("", map[string]any{"data": obj("", map[string]any{
			"status": str("ok | drift"), "last_error": str("rejection reason when drift"),
			"loaded_at": str("RFC3339"), "pending_boot": arr(str("boot-critical changes awaiting restart")),
			"sources": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "key path → default|dir|env|db"},
		})}),
	}
}
