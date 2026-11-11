// Command gendocs-api renders the HTTP API reference pages from the
// committed OpenAPI artifact (api/openapi-v1.json): one markdown page per
// TAG (not per endpoint — 18 pages over 319 operations), plus a section
// index, into the gitignored docs/_docs-api/ staging dir. The docs build
// consumes them through thin include wrappers at docs/reference/api/
// (the same _docs-changelogs pattern: `just _docs-api` runs before
// `_docs-build`, the strict build sees the wrappers, git never sees the
// output).
//
// Every page is byte-stable across runs (no timestamps, sorted maps), so
// reruns are no-ops on disk. The generator ASSERTS its own output against
// the spec (the drift gate): every operation must be rendered exactly once
// under exactly one tag page, every documented endpoint must resolve an
// enforcement rule in the auth middleware table (internal/auth), and every
// $ref must resolve in components/schemas. A spec or route-table change
// without a matching page set fails the docs build — and
// cmd/gendocs-api/main_test.go replays the same assertions in CI.
//
// Examples policy (design.md §3): curl request bodies come from `example`
// values on the route table (internal/server/openapi.go) when present and
// fall back to SCHEMA-DERIVED placeholders — a placeholder is marked as
// such; response bodies are never faked, they stay schema references.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
)

func main() {
	root := flag.String("root", ".", "repo root (spec + docs resolved relative to it)")
	spec := flag.String("spec", "api/openapi-v1.json", "OpenAPI 3 document to read")
	flag.Parse()
	if err := run(*root, *spec); err != nil {
		fmt.Fprintln(os.Stderr, "gendocs-api:", err)
		os.Exit(1)
	}
}

func run(root, specPath string) error {
	if !filepath.IsAbs(specPath) {
		specPath = filepath.Join(root, specPath)
	}
	spec, err := loadSpec(specPath)
	if err != nil {
		return err
	}
	pages, err := renderPages(spec)
	if err != nil {
		return err
	}
	outDir := filepath.Join(root, "docs", "_docs-api")
	pageDir := filepath.Join(root, "docs", "reference", "api")
	if err := writePages(outDir, pageDir, pages); err != nil {
		return err
	}
	total := 0
	for _, p := range pages {
		if p.Tag != "" {
			total += len(p.Endpoints)
		}
	}
	fmt.Printf("gendocs-api: %d tag pages + index, %d/%d operations covered, %d paths in the spec\n",
		len(pages)-1, total, spec.OpCount(), len(spec.Doc.Paths))
	return nil
}

// --- the OpenAPI subset we consume -------------------------------------------

type doc struct {
	OpenAPI    string                               `json:"openapi"`
	Paths      map[string]pathItem                  `json:"paths"`
	Tags       []struct{ Name, Description string } `json:"tags"`
	Components struct {
		Schemas map[string]*schema `json:"schemas"`
	} `json:"components"`
}

type pathItem struct {
	Get    *op `json:"get"`
	Post   *op `json:"post"`
	Put    *op `json:"put"`
	Patch  *op `json:"patch"`
	Delete *op `json:"delete"`
}

type op struct {
	Summary     string          `json:"summary"`
	Tags        []string        `json:"tags"`
	Parameters  []param         `json:"parameters"`
	RequestBody *body           `json:"requestBody"`
	Responses   map[string]resp `json:"responses"`
}

type param struct {
	Name        string  `json:"name"`
	In          string  `json:"in"`
	Description string  `json:"description"`
	Required    bool    `json:"required"`
	Schema      *schema `json:"schema"`
}

type body struct {
	Required bool               `json:"required"`
	Content  map[string]content `json:"content"`
}

type content struct {
	Schema  *schema         `json:"schema"`
	Example json.RawMessage `json:"example"`
}

type resp struct {
	Description string             `json:"description"`
	Content     map[string]content `json:"content"`
}

type schema struct {
	Ref                  string             `json:"$ref"`
	Type                 string             `json:"type"`
	Format               string             `json:"format"`
	Description          string             `json:"description"`
	Items                *schema            `json:"items"`
	Properties           map[string]*schema `json:"properties"`
	AdditionalProperties json.RawMessage    `json:"additionalProperties"` // schema OR false
	Nullable             bool               `json:"nullable"`
	Required             []string           `json:"required"`
	Enum                 []string           `json:"enum"`
}

// MapItems returns the value schema of a free-form map field
// (additionalProperties as an object); false (closed map) and absent
// both return nil.
func (s *schema) MapItems() *schema {
	if len(s.AdditionalProperties) == 0 || s.AdditionalProperties[0] != '{' {
		return nil
	}
	var sub schema
	if err := json.Unmarshal(s.AdditionalProperties, &sub); err != nil {
		return nil
	}
	return &sub
}

// UnmarshalJSON tolerates type ARRAYS (the nullable shorthand
// ["string","null"] the route table emits for optional metric fields):
// they render as "string | null" in the type column.
func (s *schema) UnmarshalJSON(data []byte) error {
	type rest schema // same fields, method-free — the shadowed Type below wins
	var f struct {
		rest
		Type any `json:"type"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	*s = schema(f.rest)
	switch t := f.Type.(type) {
	case nil:
	case string:
		s.Type = t
	case []any:
		parts := make([]string, 0, len(t))
		for _, v := range t {
			if str, ok := v.(string); ok {
				parts = append(parts, str)
			}
		}
		s.Type = strings.Join(parts, " | ")
	default:
		return fmt.Errorf("unsupported type value %T", t)
	}
	return nil
}

// --- loading + flattening ----------------------------------------------------

var httpMethods = []string{"get", "post", "put", "patch", "delete"}

func loadSpec(path string) (*spec, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read spec: %w", err)
	}
	var d doc
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if d.OpenAPI == "" || len(d.Paths) == 0 {
		return nil, fmt.Errorf("%s does not look like an OpenAPI document", path)
	}
	s := &spec{Doc: d, opsByMethod: map[string][]string{"get": nil, "post": nil, "put": nil, "patch": nil, "delete": nil}}
	for path, item := range d.Paths {
		for _, m := range httpMethods {
			var o *op
			switch m {
			case "get":
				o = item.Get
			case "post":
				o = item.Post
			case "put":
				o = item.Put
			case "patch":
				o = item.Patch
			case "delete":
				o = item.Delete
			}
			if o == nil {
				continue
			}
			e := endpoint{Method: strings.ToUpper(m), Path: path, Op: o}
			s.ops = append(s.ops, e)
			s.opsByMethod[m] = append(s.opsByMethod[m], path)
		}
	}
	sort.Slice(s.ops, func(i, j int) bool {
		if s.ops[i].Path != s.ops[j].Path {
			return s.ops[i].Path < s.ops[j].Path
		}
		return s.ops[i].Method < s.ops[j].Method
	})
	return s, nil
}

type endpoint struct {
	Method string
	Path   string
	Op     *op
}

type spec struct {
	Doc         doc
	ops         []endpoint
	opsByMethod map[string][]string
}

func (s *spec) OpCount() int { return len(s.ops) }

func (s *spec) tagDesc(tag string) string {
	for _, t := range s.Doc.Tags {
		if t.Name == tag {
			return t.Description
		}
	}
	return ""
}

// --- rendering ----------------------------------------------------------------

type page struct {
	Tag       string // "" = the section index
	Desc      string
	Endpoints []endpoint
	Schemas   []string // appendix component names, sorted
	TagRows   []tagRow // index only
	Count     int      // index only: total ops
	Paths     int      // index only: total paths
	MD        string   // rendered markdown (renderPages fills it)
}

type tagRow struct {
	Tag   string
	Desc  string
	Count int
}

func renderPages(s *spec) ([]page, error) {
	byTag := map[string][]endpoint{}
	for _, e := range s.ops {
		if len(e.Op.Tags) == 0 {
			return nil, fmt.Errorf("%s %s: no tag in the spec (every endpoint needs exactly one tag page)", e.Method, e.Path)
		}
		for _, t := range e.Op.Tags {
			byTag[t] = append(byTag[t], e)
		}
		if len(e.Op.Tags) > 1 {
			return nil, fmt.Errorf("%s %s: multiple tags %v — one tag per endpoint keeps the page set a partition", e.Method, e.Path, e.Op.Tags)
		}
	}
	tags := make([]string, 0, len(byTag))
	for t := range byTag {
		tags = append(tags, t)
	}
	sort.Strings(tags)

	var pages []page
	rendered := 0
	for _, t := range tags {
		eps := byTag[t]
		p := page{Tag: t, Desc: s.tagDesc(t), Endpoints: eps}
		var err error
		p.Schemas, err = schemaClosure(s, eps)
		if err != nil {
			return nil, fmt.Errorf("tag %s: %w", t, err)
		}
		p.MD, err = renderTagPage(s, p)
		if err != nil {
			return nil, fmt.Errorf("tag %s: %w", t, err)
		}
		pages = append(pages, p)
		rendered += len(eps)
	}
	if rendered != s.OpCount() {
		return nil, fmt.Errorf("coverage drift: rendered %d endpoints, spec has %d", rendered, s.OpCount())
	}
	idx := page{Count: s.OpCount(), Paths: len(s.Doc.Paths)}
	for _, t := range tags {
		idx.TagRows = append(idx.TagRows, tagRow{Tag: t, Desc: s.tagDesc(t), Count: len(byTag[t])})
	}
	idx.MD = renderIndex(idx)
	return append([]page{idx}, pages...), nil
}

// schemaClosure walks every $ref reachable from the tag's request/response
// schemas (transitively) and returns the sorted component names.
func schemaClosure(s *spec, eps []endpoint) ([]string, error) {
	seen := map[string]bool{}
	var visit func(sc *schema) error
	visit = func(sc *schema) error {
		if sc == nil {
			return nil
		}
		if sc.Ref != "" {
			name := strings.TrimPrefix(sc.Ref, "#/components/schemas/")
			if name == sc.Ref {
				return fmt.Errorf("unresolvable $ref %q (want #/components/schemas/NAME)", sc.Ref)
			}
			if seen[name] {
				return nil
			}
			seen[name] = true
			sub, ok := s.Doc.Components.Schemas[name]
			if !ok {
				return fmt.Errorf("$ref %q not in components.schemas", sc.Ref)
			}
			return visit(sub)
		}
		if err := visit(sc.Items); err != nil {
			return err
		}
		if mi := sc.MapItems(); mi != nil {
			if err := visit(mi); err != nil {
				return err
			}
		}
		names := make([]string, 0, len(sc.Properties))
		for n := range sc.Properties {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if err := visit(sc.Properties[n]); err != nil {
				return err
			}
		}
		return nil
	}
	for _, e := range eps {
		for _, p := range e.Op.Parameters {
			if err := visit(p.Schema); err != nil {
				return nil, fmt.Errorf("%s %s param %s: %w", e.Method, e.Path, p.Name, err)
			}
		}
		if e.Op.RequestBody != nil {
			for _, ct := range sortedKeysC(e.Op.RequestBody.Content) {
				if err := visit(e.Op.RequestBody.Content[ct].Schema); err != nil {
					return nil, fmt.Errorf("%s %s body %s: %w", e.Method, e.Path, ct, err)
				}
			}
		}
		for _, st := range sortedKeysR(e.Op.Responses) {
			for _, ct := range sortedKeysC(e.Op.Responses[st].Content) {
				if err := visit(e.Op.Responses[st].Content[ct].Schema); err != nil {
					return nil, fmt.Errorf("%s %s response %s: %w", e.Method, e.Path, st, err)
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	sort.Strings(out)
	return out, nil
}

// --- auth scope resolution ----------------------------------------------------

var paramRe = regexp.MustCompile(`\{([^}]+)\}`)

// concrete substitutes plausible values for path parameters so the auth
// middleware's route table (auth.ResolveRoute) can match the pattern.
func concrete(path string) string {
	return paramRe.ReplaceAllStringFunc(path, func(seg string) string {
		switch name := seg[1 : len(seg)-1]; name {
		case "project":
			return "demo"
		case "testRun":
			return "r3f9k2"
		default:
			return "x" + name
		}
	})
}

// scopeLine renders the endpoint's auth requirement from the LIVE
// middleware table: required scope, which project-role bundles grant it,
// and the plane note for non-project routes. Failing to resolve is drift —
// the auth specs table must cover every documented endpoint.
func scopeLine(method, path string) (string, error) {
	rt, _, ok := auth.ResolveRoute(method, concrete(path))
	if !ok {
		return "", fmt.Errorf("no auth enforcement rule for %s %s (missing from internal/auth routes specs)", method, path)
	}
	if rt.Scope == (auth.Scope{}) && rt.Kind == auth.KindPublic {
		return "Public: no authentication.", nil
	}
	sc := rt.Scope.Resource + ":" + rt.Scope.Action
	var roles []string
	for _, role := range auth.ProjectRoles {
		raw, ok := auth.ProjectRoleScopes(role)
		if !ok {
			continue
		}
		set, err := auth.ParseScopeSet(raw)
		if err != nil {
			return "", fmt.Errorf("role %s bundle invalid: %w", role, err)
		}
		if set.Grants(rt.Scope) {
			roles = append(roles, role)
		}
	}
	line := fmt.Sprintf("`%s`", sc)
	switch rt.Kind {
	case auth.KindGlobal, auth.KindOrgGov, auth.KindCapability:
		line += "; instance/governance plane (project roles do not carry it; an admin-issued key or org/instance admin)"
	case auth.KindSelf:
		line += "; self-service (the caller's own row)"
	}
	if len(roles) > 0 {
		line += "; project roles: " + strings.Join(roles, ", ")
	}
	line += "; or an API key carrying the scope."
	return line, nil
}

// --- markdown -------------------------------------------------------------------

const pageHeader = `<!-- GENERATED by cmd/gendocs-api from api/openapi-v1.json — do not edit.
     Regenerate: just docs api (a ` + "`_docs-api`" + ` dependency of the docs build). -->`

func renderTagPage(s *spec, p page) (string, error) {
	var b strings.Builder
	b.WriteString(pageHeader + "\n\n")
	fmt.Fprintf(&b, "# %s\n\n", p.Tag)
	if p.Desc != "" {
		fmt.Fprintf(&b, "%s\n\n", p.Desc)
	} else {
		b.WriteString("*(No tag description in the spec yet; `internal/server/openapi.go` owns the tag list.)*\n\n")
	}
	b.WriteString("All endpoints take `Authorization: Bearer <token>` (an API key or a login session) unless the row says otherwise. Scopes, roles and tokens: *Developers → Use the API*.\n\n")
	for _, e := range p.Endpoints {
		if err := renderEndpoint(&b, e); err != nil {
			return "", err
		}
	}
	if len(p.Schemas) > 0 {
		b.WriteString("## Schemas\n\n")
		for _, name := range p.Schemas {
			renderSchemaTable(&b, s, name)
		}
	}
	return b.String(), nil
}

func renderEndpoint(b *strings.Builder, e endpoint) error {
	fmt.Fprintf(b, "## %s %s\n\n", e.Method, e.Path)
	if e.Op.Summary != "" {
		fmt.Fprintf(b, "%s\n\n", e.Op.Summary)
	}
	scope, err := scopeLine(e.Method, e.Path)
	if err != nil {
		return err
	}
	fmt.Fprintf(b, "**Auth scope:** %s\n\n", scope)

	if params := e.Op.Parameters; len(params) > 0 {
		b.WriteString("**Parameters**\n\n")
		b.WriteString("| Name | In | Required | Description |\n| --- | --- | --- | --- |\n")
		for _, p := range params {
			desc := p.Description
			if desc == "" && p.In == "path" {
				desc = pathParamDesc(p.Name)
			}
			fmt.Fprintf(b, "| `%s` | %s | %s | %s |\n", p.Name, p.In, reqMark(p.Required), mdEscapeCell(desc))
		}
		b.WriteString("\n")
	}

	if rb := e.Op.RequestBody; rb != nil {
		b.WriteString("**Request body**")
		if rb.Required {
			b.WriteString(" *(required)*")
		}
		b.WriteString("\n\n")
		for _, ct := range sortedKeysC(rb.Content) {
			c := rb.Content[ct]
			fmt.Fprintf(b, "- `%s`", ct)
			if name := refName(c.Schema); name != "" {
				fmt.Fprintf(b, ": [`%s`](#%s) schema below", name, anchor(name))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if len(e.Op.Responses) > 0 {
		b.WriteString("**Responses**\n\n")
		b.WriteString("| Status | Body | Description |\n| --- | --- | --- |\n")
		for _, st := range sortedKeysR(e.Op.Responses) {
			r := e.Op.Responses[st]
			var bodies []string
			for _, ct := range sortedKeysC(r.Content) {
				c := r.Content[ct]
				if name := refName(c.Schema); name != "" {
					bodies = append(bodies, fmt.Sprintf("[`%s`](#%s) (`%s`)", name, anchor(name), ct))
				} else {
					bodies = append(bodies, "`"+ct+"`")
				}
			}
			fmt.Fprintf(b, "| %s | %s | %s |\n", st, strings.Join(bodies, ", "), mdEscapeCell(r.Description))
		}
		b.WriteString("\n")
	}

	writeCurlExample(b, e)
	return nil
}

// pathParamDesc fills the obvious path parameter names; the rest stay bare.
func pathParamDesc(name string) string {
	switch name {
	case "project":
		return "project id"
	case "testRun":
		return "testRun id"
	case "case":
		return "testcase id"
	case "result":
		return "result id"
	}
	return ""
}

// writeCurlExample renders the endpoint's curl example. The request body
// comes from the spec's `example` (route table, internal/server/openapi.go)
// or falls back to a schema-derived placeholder, always marked. Responses
// are never faked (design.md §3).
func writeCurlExample(b *strings.Builder, e endpoint) {
	path := samplePath(e.Path)
	fmt.Fprintf(b, "```bash\ncurl -s -X %s \"$TESTORAMA_API_URL%s\"", e.Method, path)
	if e.Method != "GET" && e.Method != "DELETE" && e.Method != "HEAD" {
		b.WriteString(" \\\n  -H \"Authorization: Bearer $TESTORAMA_API_KEY\"")
	} else {
		b.WriteString(" \\\n  -H \"Authorization: Bearer $TESTORAMA_API_KEY\"")
	}
	if body, ok, placeholder := requestBodyExample(e); ok {
		b.WriteString(" \\\n  -H \"Content-Type: application/json\" \\")
		if placeholder {
			b.WriteString("\n  # placeholder body derived from the schema — see the request schema")
		}
		b.WriteString("\n  -d '" + body + "'")
	}
	b.WriteString("\n```\n\n")
}

func requestBodyExample(e endpoint) (body string, ok bool, placeholder bool) {
	rb := e.Op.RequestBody
	if rb == nil {
		return "", false, false
	}
	c, has := rb.Content["application/json"]
	if !has {
		return "", false, false
	}
	if len(c.Example) > 0 {
		var buf bytes.Buffer
		json.Indent(&buf, c.Example, "", "  ")
		return strings.ReplaceAll(buf.String(), "\n", "\n  "), true, false
	}
	if c.Schema == nil {
		return "", false, false
	}
	v := placeholderJSON(c.Schema)
	if v == nil {
		return "", false, false
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return "", false, false
	}
	var buf bytes.Buffer
	json.Indent(&buf, raw, "", "  ")
	return strings.ReplaceAll(buf.String(), "\n", "\n  "), true, true
}

// placeholderJSON builds a minimal body from required fields only.
func placeholderJSON(sc *schema) any {
	if sc == nil {
		return nil
	}
	if sc.Ref != "" {
		return map[string]any{"…": "see the schema table"}
	}
	if len(sc.Required) == 0 {
		return map[string]any{}
	}
	out := map[string]any{}
	for _, name := range sc.Required {
		p := sc.Properties[name]
		if p == nil {
			continue
		}
		out[name] = placeholderValue(p)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func placeholderValue(sc *schema) any {
	switch sc.Type {
	case "string":
		return "<" + strings.ToLower(strings.TrimSpace(firstWord(sc.Description))) + ">"
	case "integer", "number":
		return 0
	case "boolean":
		return false
	case "array":
		return []any{}
	case "object":
		return map[string]any{}
	}
	return nil
}

func firstWord(s string) string {
	s = strings.SplitN(s, "(", 2)[0]
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return "value"
	}
	return fields[0]
}

func samplePath(path string) string {
	return paramRe.ReplaceAllStringFunc(path, func(seg string) string {
		switch name := seg[1 : len(seg)-1]; name {
		case "project":
			return "demo"
		case "testRun":
			return "r3f9k2"
		case "case":
			return "c81"
		case "result":
			return "res-1"
		case "id":
			return "1"
		default:
			return name
		}
	})
}

// renderSchemaTable renders one component's fields as a table; nested
// objects flatten to dotted names (depth-capped), $refs link to their own
// table anchor on the page.
func renderSchemaTable(b *strings.Builder, s *spec, name string) {
	sc := s.Doc.Components.Schemas[name]
	fmt.Fprintf(b, "### `%s`\n\n", name)
	if sc.Description != "" {
		fmt.Fprintf(b, "%s\n\n", sc.Description)
	}
	b.WriteString("| Field | Type | Required | Description |\n| --- | --- | --- | --- |\n")
	req := map[string]bool{}
	for _, r := range sc.Required {
		req[r] = true
	}
	renderRows(b, s, "", sc, req, 0)
	b.WriteString("\n")
}

func renderRows(b *strings.Builder, s *spec, prefix string, sc *schema, parentReq map[string]bool, depth int) {
	names := make([]string, 0, len(sc.Properties))
	for n := range sc.Properties {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		p := sc.Properties[n]
		field := prefix + n
		req := reqMark(parentReq[n])
		typ := typeLabel(p)
		desc := p.Description
		fmt.Fprintf(b, "| `%s` | %s | %s | %s |\n", field, typ, req, mdEscapeCell(desc))
		if p.Type == "object" && len(p.Properties) > 0 && depth < 2 {
			sub := map[string]bool{}
			for _, r := range p.Required {
				sub[r] = true
			}
			renderRows(b, s, field+".", p, sub, depth+1)
		}
	}
}

func typeLabel(sc *schema) string {
	if sc.Ref != "" {
		name := strings.TrimPrefix(sc.Ref, "#/components/schemas/")
		return fmt.Sprintf("[`%s`](#%s)", name, anchor(name))
	}
	switch sc.Type {
	case "array":
		return typeLabel(sc.Items) + "[]"
	case "object":
		if mi := sc.MapItems(); mi != nil {
			return "map: " + typeLabel(mi)
		}
		return "`object`"
	case "":
		return "any"
	default:
		t := sc.Type
		if sc.Format != "" {
			t += " (" + sc.Format + ")"
		}
		if len(sc.Enum) > 0 {
			t += ": " + strings.Join(sc.Enum, " \\| ")
		}
		if sc.Nullable {
			t += " | null"
		}
		return "`" + t + "`"
	}
}

func refName(sc *schema) string {
	if sc == nil || sc.Ref == "" {
		return ""
	}
	return strings.TrimPrefix(sc.Ref, "#/components/schemas/")
}

func anchor(name string) string {
	return strings.ToLower(name)
}

func reqMark(v bool) string {
	if v {
		return "✓"
	}
	return ""
}

func mdEscapeCell(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}

// --- the section index ---------------------------------------------------------

func renderIndex(p page) string {
	var b strings.Builder
	b.WriteString(pageHeader + "\n\n")
	b.WriteString("# HTTP API\n\n")
	fmt.Fprintf(&b, "Every endpoint of the v1 API, one page per tag: **%d operations over %d paths**, generated from `api/openapi-v1.json` (the drift-checked OpenAPI artifact; regenerate with `just docs api`).\n\n", p.Count, p.Paths)
	b.WriteString("| Tag | Endpoints | What it covers |\n| --- | --- | --- |\n")
	for _, r := range p.TagRows {
		desc := r.Desc
		if desc == "" {
			desc = "—"
		}
		fmt.Fprintf(&b, "| [%s](%s.md) | %d | %s |\n", r.Tag, r.Tag, r.Count, mdEscapeCell(desc))
	}
	b.WriteString(datasetsMD)
	b.WriteString("\nWant to click through the spec instead? The [API explorer](/reference/api/explorer/) serves the same document interactively (self-hosted, no CDN).\n")
	return b.String()
}

// datasetsMD documents the report-dataset URL grammar on the section
// index (folded from the retired how-to/results-tree page, its last
// unique content: the tree and report-status endpoints above cover the
// rest). These GET URLs are viewer surface, not v1 JSON API, so the
// OpenAPI spec cannot describe them; the section index is their home.
var datasetsMD = strings.Join([]string{
	"",
	"## Filtered report datasets (`?dims=`)",
	"",
	"The report viewer's data files accept dimension filters over the",
	"label / environment / parameter vocabulary shared with the filter",
	"builder and the metrics series API:",
	"",
	"```sh",
	`curl "http://localhost:8080/testruns/<runId>/report/awesome/widgets/statistic.json?dims=platform=android"`,
	`curl "http://localhost:8080/testruns/<runId>/report/awesome/widgets/default/tree.json?dims=label:severity=blocker&dims=param:env=staging"`,
	"```",
	"",
	"| Entry | Matches |",
	"| --- | --- |",
	"| `key=value` | a label or a parameter named `key` (Allure's `platform` / `serial` style) |",
	"| `label:key=value` | a label, pinned |",
	"| `param:key=value` | a test parameter, pinned |",
	"| `env:key=value` | a run-level environment property (the testrun's environment) |",
	"",
	"Entries repeat (`?dims=a=1&dims=b=2`) or comma-separate (`?dims=a=1,b=2`);",
	"values containing commas use the repeatable form. Filtered responses",
	"carry their own ETag (a 304 is always the same bytes for the same",
	"filter set). Requests without `dims=` are byte-identical to the",
	"unfiltered dataset: filters are a derived view, never a rewrite.",
	"",
}, "\n")

// --- writing -------------------------------------------------------------------

func writePages(outDir, pageDir string, pages []page) error {
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return err
	}
	if err := os.MkdirAll(pageDir, 0o750); err != nil {
		return err
	}
	want := map[string]bool{"explorer.md": true} // hand-written page in the same dir — never touched
	for _, p := range pages {
		name := "index.md"
		if p.Tag != "" {
			name = p.Tag + ".md"
		}
		want[name] = true
		var md string
		if p.Tag == "" {
			md = renderIndex(p)
		} else {
			md = p.MD
		}
		if err := write(filepath.Join(outDir, name), []byte(md)); err != nil {
			return err
		}
		// The nav-facing wrapper: a one-line include of the staged page
		// (paths are relative to docs/, the include-markdown base).
		wrapper := fmt.Sprintf("<!-- GENERATED wrapper (just docs api) — the content lives in _docs-api/%s -->\n\n{%% include \"../../_docs-api/%s\" %%}\n", name, name)
		if err := write(filepath.Join(pageDir, name), []byte(wrapper)); err != nil {
			return err
		}
	}
	// Stale-page cleanup: a renamed/removed tag must not leave an orphan
	// page (the strict build fails on pages outside the nav).
	for _, dir := range []string{outDir, pageDir} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".md") {
				continue
			}
			if !want[ent.Name()] {
				if err := os.Remove(filepath.Join(dir, ent.Name())); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// write is mtime-stable: unchanged content keeps the file as-is.
func write(path string, data []byte) error {
	if old, err := os.ReadFile(path); err == nil && string(old) == string(data) {
		return nil
	}
	return os.WriteFile(path, data, 0o644)
}

func sortedKeysC(m map[string]content) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysR(m map[string]resp) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
