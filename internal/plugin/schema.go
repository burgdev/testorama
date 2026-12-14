package plugin

// schema.go — everything the host does to a described configSchema
// beyond the validator's own compile: WHERE its subschemas sit (so a
// keyword is told apart from data that merely spells like one), the ONE
// dialect (design 2.2), the HERMETIC compile (design 5.3, row G15) and
// the bound on its EXPANSION (row G16). One file owns that law, and the
// host hands the schema it compiled to the save-time path
// (Host.DetectorCompiledSchema), so nothing compiles the text a second
// time under a second rule.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// DetectorSchemaDialect is the ONE dialect a described configSchema may
// declare (design 2.2: "configSchema is JSON Schema draft 2020-12 or
// null"): the identifier of the validator's embedded 2020-12 metaschema,
// which is the authority on the exact string (its own $schema and $id).
// A trailing "#" is tolerated, as the validator splits a fragment off.
// An absent $schema means the same dialect (the validator's default).
//
// The validator's resolver is MORE lenient than the metaschema it
// serves: it also maps the http spelling of 2020-12 and the bare
// json-schema.org/schema (the moving "latest" alias, 2020-12 today and
// whatever a newer validator calls latest tomorrow) onto the same
// draft, and it compiles draft-04, -06, -07 and 2019-09 from embedded
// metaschemas. None of those is the law's dialect, so the walk refuses
// them here, by name: the same plugin must describe identically on
// every host.
const DetectorSchemaDialect = "https://json-schema.org/draft/2020-12/schema"

// detectorSchemaBase is the location a described schema is registered
// under for its compile. HIERARCHICAL on purpose (scheme, authority,
// path): the validator resolves a relative $ref against it by the usual
// reference-resolution rules, so "$ref": "other.json" becomes a DIFFERENT
// location, one the document does not hold, and reaches the refusing
// loader. Under an opaque URN base the same reference resolves back onto
// the base itself (net/url drops the opaque part for a relative
// reference; the validator restores it) and silently compiled as a
// reference to the whole schema, a hole in the hermetic compile that the
// G15f oracle closed. Nothing is ever fetched from this location: the
// schema itself is the only document filed under it.
const detectorSchemaBase = "testorama://plugin-detector/config-schema"

// SchemaExpansionBound is the largest expansion a described configSchema
// may have: subschema applications over its subschema and reference
// graph, a reference cycle counted once (recursion is driven by the
// instance, not by the schema). The review of record's numbers: a chain
// of 20 levels where each level is allOf of two references to the next
// is 1307 bytes, compiles in 1.5 ms, and validating the empty config
// against it takes 1.7 to 2.6 s; at 30 levels, about 2 KB, half an
// hour; the 16 KiB cap allows far deeper. The grouping step re-validates
// configs, so a hostile plugin could wedge the triage consumer. The
// bound is exclusive: a schema AT it compiles.
const SchemaExpansionBound = 10000

// expansionSaturation stops the arithmetic of a schema far over the
// bound (a doubling chain of 180 levels fits under the cap and would
// overflow int64): a cost at or past it is reported as "at least".
const expansionSaturation = int64(1) << 53

// describedDetector is one detector of a validated describe: its
// descriptor and, when it declares a config schema, that schema as the
// host compiled it. The compiled schema is what the save-time path
// validates against (Host.DetectorCompiledSchema): a *jsonschema.Schema
// is immutable once compiled and safe for concurrent use, because the
// validator keeps the state of one validation in its own validator
// value, never in the schema.
type describedDetector struct {
	Desc     DetectorDescriptor
	Compiled *jsonschema.Schema // nil when configSchema is null or absent
}

// --- the compile: hermetic, one dialect, bounded -------------------------------

// compileDetectorSchemaCompiled proves a described configSchema is
// lawful and answers it compiled: HERMETICALLY (design 5.3, row G15), in
// the ONE dialect (design 2.2) and bounded in expansion (row G16), under
// the SAME validator the policy's save-time path uses (triage's
// detector_config.go: santhosh-tekuri/jsonschema v6), under the 16 KiB
// cap, which is applied before anything is parsed. null or absent = no
// schema (nil, nil).
//
// HERMETIC means the compile resolves nothing outside the schema text.
// The validator's DEFAULT loader reads file:// URLs (and refuses http:
// only because it ships no network loader), so a plugin's $ref could
// make the host open a file, and the parse error then carried the file's
// first offending character into the refusal, which reaches the audit
// row. So the compiler gets refusingSchemaLoader: the only documents it
// can resolve are the described schema (filed under detectorSchemaBase)
// and the validator's EMBEDDED metaschemas. Every other location (file://,
// http(s)://, another urn:, a relative spelling that resolves
// elsewhere, a remote $schema) is refused by name, and the host reads no
// file and makes no request on a plugin's behalf.
//
// The dialect is ruled BEFORE the validator sees the document, in our
// own words: the validator would happily compile other dialects from its
// embedded metaschemas, and would chase a remote $schema (which the
// hermetic loader then refuses; the honest diagnosis of a $schema that
// is not 2020-12 is the dialect, whatever it names).
//
// BOUNDED: the compile itself cannot loop on an internal reference (the
// validator compiles each subschema once; a $ref is a pointer, never an
// expansion: nine loop shapes in 43 to 302 us, a 60-level doubling
// chain in 8.9 ms). Validating an INSTANCE against such a chain is
// another matter, exponential in its levels, which is why the expansion
// is computed after the compile and refused above SchemaExpansionBound.
// No deadline goroutine wraps either step: it could not stop the work,
// and a runaway would then leak one goroutine per refused spawn.
func compileDetectorSchemaCompiled(raw json.RawMessage) (*jsonschema.Schema, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	if len(raw) > DetectorConfigSchemaCap {
		return nil, fmt.Errorf("%d bytes, over the %d-byte cap", len(raw), DetectorConfigSchemaCap)
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("not valid JSON: %w", err)
	}
	switch doc.(type) {
	case bool, map[string]any:
	default:
		return nil, errors.New("must be a JSON Schema object or a boolean")
	}
	// The ORDER is the law: the walk (and the dialect rule) runs before
	// the validator, the references resolve after it, so an external
	// reference keeps the hermetic loader's own words and a dangling one
	// the validator's.
	graph, err := walkSchema(doc)
	if err != nil {
		return nil, err
	}
	compiled, err := hermeticCompile(raw)
	if err != nil {
		return nil, err
	}
	if err := graph.resolveRefs(); err != nil {
		return nil, err
	}
	n, err := graph.expansion()
	if err != nil {
		return nil, err
	}
	if n > SchemaExpansionBound {
		return nil, &SchemaExpansionError{Expansion: n, Bound: SchemaExpansionBound}
	}
	return compiled, nil
}

// compileDetectorSchema is compileDetectorSchemaCompiled for a caller
// that only wants the verdict.
func compileDetectorSchema(raw json.RawMessage) error {
	_, err := compileDetectorSchemaCompiled(raw)
	return err
}

// hermeticCompile is the validator's compile under the refusing loader.
func hermeticCompile(raw json.RawMessage) (*jsonschema.Schema, error) {
	schema, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("not a JSON Schema: %w", err)
	}
	c := jsonschema.NewCompiler()
	c.UseLoader(refusingSchemaLoader{})
	if err := c.AddResource(detectorSchemaBase, schema); err != nil {
		return nil, err
	}
	compiled, err := c.Compile(detectorSchemaBase)
	if err != nil {
		// A refused reference arrives inside the validator's load error,
		// which does not Unwrap: read its Err and answer the refusal in
		// our own words (the wrapper would only repeat the URL).
		var lue *jsonschema.LoadURLError
		if errors.As(err, &lue) {
			var ext *ExternalSchemaRefError
			if errors.As(lue.Err, &ext) {
				return nil, ext
			}
		}
		return nil, fmt.Errorf("does not compile: %w", err)
	}
	return compiled, nil
}

// refusingSchemaLoader is the compile's jsonschema.URLLoader: it refuses
// every location. The validator asks it only for what is neither the
// described schema itself nor one of its embedded metaschemas, that is,
// exactly the references that leave the schema.
type refusingSchemaLoader struct{}

// Load implements jsonschema.URLLoader. It opens nothing and dials
// nothing; the refusal carries the location and nothing else.
func (refusingSchemaLoader) Load(loc string) (any, error) {
	return nil, &ExternalSchemaRefError{URL: loc}
}

// --- the walk: where the subschemas are, and the dialect ------------------------

// Where the subschemas of a 2020-12 schema sit. APPLIED positions are
// evaluated with their parent; the library ($defs) is reached only
// through references; everything else (enum, const, default, examples,
// the NAMES under properties) is data, however it spells. So a
// "$schema" KEY of a property, or a "$schema" inside an enum value, is
// not the keyword and is not refused (the review's note i).
var (
	schemaMapApplied  = []string{"properties", "patternProperties", "dependentSchemas"}
	schemaOneApplied  = []string{"additionalProperties", "unevaluatedProperties", "unevaluatedItems", "contains", "propertyNames", "if", "then", "else", "not", "items"}
	schemaManyApplied = []string{"allOf", "anyOf", "oneOf", "prefixItems"}
	schemaLibrary     = []string{"$defs", "definitions"}
)

// schemaNode is one subschema of a described schema, at its JSON pointer
// within the document ("" is the root).
type schemaNode struct {
	ptr      string
	resource string   // ptr of the enclosing resource root: the root, or the nearest subschema with an $id
	base     string   // that resource's absolute id: ids and references resolve against it
	children []string // the subschemas APPLIED when this one is
	rawRefs  []string // $ref as written
	refs     []string // their resolved targets
}

// schemaGraph is the described schema's subschema and reference graph
// ($ref alone: $dynamicRef and $recursiveRef are refused by the walk).
type schemaGraph struct {
	nodes   map[string]*schemaNode
	order   []string          // discovery order, the root first
	ids     map[string]string // resource id → its root ptr
	anchors map[string]string // resource root ptr + "\x00" + name → ptr ($anchor and $dynamicAnchor)
	// enforce runs the dialect rule and the keyword refusal during the
	// walk. The compile always enforces; the cost model alone (the
	// oracle's view of what a static model computes) runs without them.
	enforce bool
}

// walkSchema walks the subschema positions of a described schema,
// ruling its dialect on the way, and records every reference as
// written. It resolves nothing: an external reference must keep the
// hermetic compile's own refusal (compileDetectorSchemaCompiled runs
// the validator between this walk and resolveRefs).
func walkSchema(doc any) (*schemaGraph, error) {
	g := newSchemaGraph(true)
	if err := g.load(doc); err != nil {
		return nil, err
	}
	return g, nil
}

// newSchemaGraph answers an empty graph; enforce decides whether the
// walk rules the dialect and refuses the dynamic-reference keywords.
func newSchemaGraph(enforce bool) *schemaGraph {
	return &schemaGraph{nodes: map[string]*schemaNode{}, ids: map[string]string{detectorSchemaBase: ""}, anchors: map[string]string{}, enforce: enforce}
}

// load walks a document's root.
func (g *schemaGraph) load(doc any) error {
	if err := g.walk(doc, "", "", detectorSchemaBase); err != nil {
		return err
	}
	return nil
}

// resolveRefs names the subschema every recorded reference points at. A
// reference into a NON-schema position, a keyword's container (such as
// #/$defs) or a data value (such as #/default), is refused
// conservatively, by name and with the position named (G16k): the
// validator would compile such a schema, but its cost cannot be bounded.
func (g *schemaGraph) resolveRefs() error {
	for _, ptr := range g.order {
		n := g.nodes[ptr]
		for _, ref := range n.rawRefs {
			target, err := g.resolveRef(ref, n)
			if err != nil {
				return err
			}
			n.refs = append(n.refs, target)
		}
	}
	return nil
}

// walk registers the subschema at ptr, inside the resource rooted at
// resource whose id is base, and everything under it. A value in a
// subschema position that is neither an object nor a boolean is left to
// the validator's own refusal.
func (g *schemaGraph) walk(v any, ptr, resource, base string) error {
	if !isSubschema(v) {
		return nil
	}
	n := &schemaNode{ptr: ptr, resource: resource, base: base}
	g.nodes[ptr] = n
	g.order = append(g.order, ptr)
	m, _ := v.(map[string]any)
	if m == nil {
		return nil // a boolean schema
	}
	if g.enforce {
		if asked, ok := m["$schema"]; ok && !isDetectorSchemaDialect(asked) {
			return &SchemaDialectError{Asked: renderAskedDialect(asked)}
		}
	}
	if id, ok := m["$id"].(string); ok {
		// Every $id starts a resource: anchors and references scope to
		// it, and so does the dialect rule.
		base = resolveAgainst(base, id)
		n.base, n.resource, resource = base, ptr, ptr
		g.ids[base] = ptr
	}
	for _, kw := range []string{"$anchor", "$dynamicAnchor"} {
		if name, ok := m[kw].(string); ok {
			g.anchors[resource+"\x00"+name] = ptr
		}
	}
	// An edge is recorded only for a value that IS a subschema: an
	// absent keyword, or one holding something else, is no edge at all
	// (the validator refuses a malformed one; nothing dangles here).
	apply := func(child string, v any) error {
		if !isSubschema(v) {
			return nil
		}
		if err := g.walk(v, child, resource, base); err != nil {
			return err
		}
		n.children = append(n.children, child)
		return nil
	}
	for _, kw := range schemaMapApplied {
		if mm, ok := m[kw].(map[string]any); ok {
			for _, name := range sortedMapKeys(mm) {
				if err := apply(ptr+"/"+escPointerToken(kw)+"/"+escPointerToken(name), mm[name]); err != nil {
					return err
				}
			}
		}
	}
	for _, kw := range schemaOneApplied {
		if err := apply(ptr+"/"+escPointerToken(kw), m[kw]); err != nil {
			return err
		}
	}
	for _, kw := range schemaManyApplied {
		if arr, ok := m[kw].([]any); ok {
			for i, e := range arr {
				if err := apply(ptr+"/"+escPointerToken(kw)+"/"+strconv.Itoa(i), e); err != nil {
					return err
				}
			}
		}
	}
	for _, kw := range schemaLibrary {
		if mm, ok := m[kw].(map[string]any); ok {
			for _, name := range sortedMapKeys(mm) {
				if err := g.walk(mm[name], ptr+"/"+escPointerToken(kw)+"/"+escPointerToken(name), resource, base); err != nil {
					return err
				}
			}
		}
	}
	// $dynamicRef and $recursiveRef are refused outright (design 5.3, row
	// G16): the validator resolves them at validation time, to the
	// outermost $dynamicAnchor of that name in scope, so a static cost can
	// never see where they go. Only a KEYWORD is refused: this walk visits
	// subschema positions alone, so a property named $dynamicRef, or the
	// spelling inside enum or const data, never reaches here.
	if g.enforce {
		for _, kw := range []string{"$dynamicRef", "$recursiveRef"} {
			if _, ok := m[kw]; ok {
				return &SchemaKeywordError{Keyword: kw, At: ptr}
			}
		}
	}
	if ref, ok := m["$ref"].(string); ok {
		n.rawRefs = append(n.rawRefs, ref)
	}
	return nil
}

// isSubschema reports whether a JSON value can stand where a schema is
// expected: an object or a boolean.
func isSubschema(v any) bool {
	switch v.(type) {
	case map[string]any, bool:
		return true
	}
	return false
}

// resolveRef names the subschema a reference written in n points at: a
// fragment-only reference inside n's own resource, a pointer fragment
// (JSON-pointer escaping, percent-decoding) or an anchor, or a URL
// naming a resource of the schema by its $id.
func (g *schemaGraph) resolveRef(ref string, n *schemaNode) (string, error) {
	urlPart, frag := ref, ""
	if i := strings.IndexByte(ref, '#'); i >= 0 {
		urlPart, frag = ref[:i], ref[i+1:]
	}
	resource := n.resource
	if urlPart != "" {
		root, ok := g.ids[resolveAgainst(n.base, urlPart)]
		if !ok {
			return "", fmt.Errorf("the config schema cannot be bounded: reference %s names no resource of the described schema", echo(ref))
		}
		resource = root
	}
	if frag == "" {
		return resource, nil
	}
	tok, err := url.PathUnescape(frag)
	if err != nil {
		return "", fmt.Errorf("the config schema cannot be bounded: reference %s is not a valid reference", echo(ref))
	}
	if strings.HasPrefix(tok, "/") {
		if _, ok := g.nodes[resource+tok]; !ok {
			return "", fmt.Errorf("the config schema cannot be bounded: reference %s points at the position %s, which is not a subschema of the described schema (a keyword's container, or data): refused conservatively, because its cost cannot be bounded", echo(ref), echo(resource+tok))
		}
		return resource + tok, nil
	}
	target, ok := g.anchors[resource+"\x00"+tok]
	if !ok {
		return "", fmt.Errorf("the config schema cannot be bounded: reference %s points at no anchor of the described schema", echo(ref))
	}
	return target, nil
}

// --- the expansion: what validating one instance costs ---------------------------

// expansion answers the root's expansion: how many subschema
// applications validating one instance against the schema costs in the
// worst case (every anyOf and oneOf branch taken, if and else both),
// with a reference cycle counted once, because recursion is driven by
// the instance and not by the schema. Every subschema counts one; every
// applied child and every resolved reference adds its target's cost.
//
// The cost is computed over the condensation of the graph (its strongly
// connected components, Tarjan's algorithm): a component's cost is its
// size plus the cost of the components it reaches by an edge, each edge
// counted, so two references to one target count it twice and a cycle
// counts its members once. A component is numbered only after every
// component it can reach, so filling the costs in numbering order finds
// each successor's cost already done. The work is linear in the graph.
func (g *schemaGraph) expansion() (int64, error) {
	index := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	comp := map[string]int{}
	var stack []string
	var members [][]string
	next := 0
	var strong func(v string)
	strong = func(v string) {
		index[v], low[v] = next, next
		next++
		stack = append(stack, v)
		onStack[v] = true
		for _, w := range g.successors(v) {
			if _, seen := index[w]; !seen {
				strong(w)
				low[v] = min(low[v], low[w])
			} else if onStack[w] {
				low[v] = min(low[v], index[w])
			}
		}
		if low[v] == index[v] {
			var mem []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp[w] = len(members)
				mem = append(mem, w)
				if w == v {
					break
				}
			}
			members = append(members, mem)
		}
	}
	for _, v := range g.order {
		if _, seen := index[v]; !seen {
			strong(v)
		}
	}
	cost := make([]int64, len(members))
	for c, mem := range members {
		cost[c] = int64(len(mem))
		for _, v := range mem {
			for _, w := range g.successors(v) {
				if comp[w] != c {
					cost[c] = satAdd(cost[c], cost[comp[w]])
				}
			}
		}
	}
	return cost[comp[""]], nil
}

// successors lists the edges out of one subschema: its applied children
// and its resolved references.
func (g *schemaGraph) successors(v string) []string {
	n := g.nodes[v]
	return append(append([]string(nil), n.children...), n.refs...)
}

// satAdd adds two costs, saturating at expansionSaturation (two costs
// below it cannot overflow int64).
func satAdd(a, b int64) int64 {
	if a >= expansionSaturation || b >= expansionSaturation || a+b > expansionSaturation {
		return expansionSaturation
	}
	return a + b
}

// schemaExpansion answers what the cost model ALONE computes for a
// described schema, with the dialect rule and the keyword refusal off
// (the oracle's view: it shows what a static model can and cannot see).
// The compile never takes this path: it enforces both.
func schemaExpansion(raw json.RawMessage) (int64, error) {
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return 0, err
	}
	g := newSchemaGraph(false)
	if err := g.load(doc); err != nil {
		return 0, err
	}
	if err := g.resolveRefs(); err != nil {
		return 0, err
	}
	return g.expansion()
}

// --- small helpers ---------------------------------------------------------------

// isDetectorSchemaDialect reports whether a $schema value is the 2020-12
// identifier, with or without the trailing "#".
func isDetectorSchemaDialect(asked any) bool {
	s, ok := asked.(string)
	return ok && (s == DetectorSchemaDialect || s == DetectorSchemaDialect+"#")
}

// renderAskedDialect renders the dialect a plugin asked for: a string as
// written, any other JSON value in its JSON form (null, a number, an
// object); the refusal then quotes it.
func renderAskedDialect(asked any) string {
	if s, ok := asked.(string); ok {
		return s
	}
	if raw, err := json.Marshal(asked); err == nil {
		return string(raw)
	}
	return fmt.Sprint(asked)
}

// resolveAgainst resolves a reference or an id against the base it is
// written in, by the usual URL resolution rules.
func resolveAgainst(base, ref string) string {
	b, err := url.Parse(base)
	if err != nil {
		return ref
	}
	r, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	return b.ResolveReference(r).String()
}

// escPointerToken escapes one token for a JSON pointer ("~" is "~0" and
// "/" is "~1"), the escaping a reference's pointer fragment uses too.
func escPointerToken(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}
