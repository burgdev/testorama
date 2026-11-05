package plugin

// manifest.go — the plugin manifest (openspec: add-plugin-system, slice 1).
//
// A plugin is a directory below the configured plugin dir containing
// exactly one `plugin.yaml` manifest and the entrypoint it points at:
//
//	/plugins/
//	  testorama.hello/
//	    plugin.yaml      ← this manifest
//	    hello            ← entrypoint: ./hello (executable)
//
// The manifest is the load-time contract: everything the host needs to
// decide compatibility WITHOUT starting a process. Fields map onto spec
// 07's draft manifest (id/name/version/capabilities/transforms) with one
// deliberate merge: spec 07's `contract: 1` + `api_versions: [dated]`
// pair collapses into a single semver range `api:` for the subprocess
// lane (recorded in the change's design.md).

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ManifestFile is the manifest file name inside a plugin directory.
const ManifestFile = "plugin.yaml"

// Capability vocabulary (spec 07 hooks, slice-1 subset). `events` may be
// declared already — event webhook delivery itself is slice 2.
const (
	CapTransform     = "transform"
	CapImportFormat  = "import-format"
	CapIssueTemplate = "issue-template"
	CapRequestEvent  = "request-event"
	CapEvents        = "events"
)

// knownCapabilities is the closed set a manifest may declare.
var knownCapabilities = map[string]bool{
	CapTransform: true, CapImportFormat: true, CapIssueTemplate: true,
	CapRequestEvent: true, CapEvents: true,
}

// SubscribableEvents is the closed set of event types a manifest may
// subscribe to (add-notifications). The names come from the canonical
// event registry (internal/events + triage's defect events): the set
// deliberately re-declares them so internal/plugin stays the wire
// contract authority without importing the data plane.
var SubscribableEvents = map[string]bool{
	"testrun.finished":     true, // payload carries reason + presented verdict + counters
	"defect.created":       true,
	"defect.updated":       true,
	"defect.state_changed": true, // payload from/to — "resolved" is a state change
	"schedule.failed":      true, // add-scheduling: consecutive-failure alert (schedule, action, streak)
	"gate.outcome":         true, // add-quality-gates: policy evaluated at finish (outcome, verdict, violatedCount)
	// add-case-collaboration (slice 3.1): comment lifecycle on a test case
	// (payload carries caseId + commentId). Mirrors notify.SubscribableEvents
	// by the wire-contract law: neither package imports the other's set.
	"case.comment.created": true,
	"case.comment.edited":  true,
	"case.comment.deleted": true,
}

// FailPolicy mirrors ingest.Policy (spec 02/07): what a transform failure
// does to the batch. Re-declared here so internal/plugin does not depend
// on internal/ingest (which pulls the whole data plane); slice 2 adapts.
const (
	FailOpen   FailPolicyName = "fail-open"
	FailClosed FailPolicyName = "fail-closed"
)

// FailPolicyName is "fail-open" or "fail-closed".
type FailPolicyName string

// Valid reports a known policy.
func (p FailPolicyName) Valid() bool { return p == FailOpen || p == FailClosed }

// TransformDecl is one transform-chain declaration (pipeline position is
// host-declared chain order in slice 1; spec 07's `position` lands with
// the ingest wiring).
type TransformDecl struct {
	Hook string         `yaml:"hook"` // only transform_results exists today
	Fail FailPolicyName `yaml:"fail"` // fail-open (default) | fail-closed
}

// Manifest is the parsed, validated plugin.yaml.
type Manifest struct {
	ID           string          `yaml:"id"`
	Name         string          `yaml:"name"`
	Description  string          `yaml:"description"`
	Version      string          `yaml:"version"` // plugin's own semver
	API          string          `yaml:"api"`     // semver range of host plugin-API versions supported
	Entrypoint   string          `yaml:"entrypoint"`
	Capabilities []string        `yaml:"capabilities"`
	Transforms   []TransformDecl `yaml:"transforms"`
	// Subscriptions declares the event types the plugin wants pushed via
	// the events capability (add-notifications). Requires `events` in
	// capabilities; every entry must be in SubscribableEvents.
	Subscriptions []string `yaml:"subscriptions"`
	// Scopes declares the Testorama API scopes the plugin will need once
	// tokens exist (slice 2); validated for shape only.
	Scopes []string `yaml:"scopes"`

	// dir is the plugin root directory (set by the loader, not YAML).
	dir string
}

// idPattern: identifier-shaped with optional dots (reverse-DNS style);
// no spaces, no slashes, no case mixing that breaks file systems.
var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*(\.[a-z0-9][a-z0-9-]*)*$`)

// LoadManifest reads and validates plugin.yaml from a plugin directory.
func LoadManifest(dir string) (Manifest, error) {
	raw, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		return Manifest{}, fmt.Errorf("plugin manifest: %w", err)
	}
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	dec.KnownFields(true) // unknown keys are loud (config: spec 09 discipline)
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("plugin manifest %s: %w", filepath.Join(dir, ManifestFile), err)
	}
	m.dir = dir
	if err := m.Validate(); err != nil {
		return Manifest{}, fmt.Errorf("plugin manifest %s: %w", filepath.Join(dir, ManifestFile), err)
	}
	return m, nil
}

// Validate checks every manifest field (fail-loud at load, never at call
// time). Errors name the field and the offending value.
func (m Manifest) Validate() error {
	if !idPattern.MatchString(m.ID) {
		return fmt.Errorf("id %q must match %s (e.g. testorama.hello)", m.ID, idPattern.String())
	}
	if m.Version == "" {
		return fmt.Errorf("version is required (semver)")
	}
	if _, err := parseSemver(m.Version); err != nil {
		return fmt.Errorf("version: %w", err)
	}
	if m.API == "" {
		return fmt.Errorf("api is required (semver range of host plugin-API versions, e.g. %q)", ">=1.0.0 <2.0.0")
	}
	if _, err := parseSemRange(m.API); err != nil {
		return fmt.Errorf("api: %w", err)
	}
	if err := m.validateEntrypoint(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, c := range m.Capabilities {
		if !knownCapabilities[c] {
			return fmt.Errorf("capabilities: %q is not a known capability (known: transform, import-format, issue-template, request-event, events)", c)
		}
		if seen[c] {
			return fmt.Errorf("capabilities: %q declared twice", c)
		}
		seen[c] = true
	}
	for i, t := range m.Transforms {
		if t.Hook == "" {
			return fmt.Errorf("transforms[%d]: hook is required (transform_results)", i)
		}
		if t.Hook != "transform_results" {
			return fmt.Errorf("transforms[%d]: hook %q is not a known transform hook (transform_results)", i, t.Hook)
		}
		if t.Fail != "" && !t.Fail.Valid() {
			return fmt.Errorf("transforms[%d]: fail must be fail-open or fail-closed, got %q", i, t.Fail)
		}
	}
	if len(m.Subscriptions) > 0 && !m.HasCapability(CapEvents) {
		return fmt.Errorf("subscriptions: declared without the %q capability — event delivery requires it", CapEvents)
	}
	seenSubs := map[string]bool{}
	for i, s := range m.Subscriptions {
		if !SubscribableEvents[s] {
			return fmt.Errorf("subscriptions[%d]: %q is not a subscribable event type (subscribable: %s)",
				i, s, strings.Join(subscribableNames(), ", "))
		}
		if seenSubs[s] {
			return fmt.Errorf("subscriptions[%d]: %q declared twice", i, s)
		}
		seenSubs[s] = true
	}
	for _, s := range m.Scopes {
		if s == "" || strings.ContainsAny(s, " \t") {
			return fmt.Errorf("scopes: %q must be non-empty and space-free (e.g. %q)", s, "defects:write")
		}
	}
	return nil
}

// validateEntrypoint pins the path shape: relative, ./-prefixed, no
// traversal — the entrypoint lives INSIDE the plugin dir.
func (m Manifest) validateEntrypoint() error {
	if m.Entrypoint == "" {
		return fmt.Errorf("entrypoint is required (relative path within the plugin dir, e.g. %q)", "./hello")
	}
	if !strings.HasPrefix(m.Entrypoint, "./") || len(m.Entrypoint) <= 2 {
		return fmt.Errorf("entrypoint %q must be a ./-relative path within the plugin dir", m.Entrypoint)
	}
	inner := m.Entrypoint[len("./"):]
	clean := filepath.Clean(inner)
	if clean != inner || clean == "." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return fmt.Errorf("entrypoint %q must be a clean ./-relative path (no .., no trailing slash)", m.Entrypoint)
	}
	return nil
}

// Dir is the plugin root directory.
func (m Manifest) Dir() string { return m.dir }

// EntrypointPath is the absolute path to the executable.
func (m Manifest) EntrypointPath() string {
	return filepath.Join(m.dir, filepath.Clean(m.Entrypoint))
}

// HasCapability reports a declared capability.
func (m Manifest) HasCapability(cap string) bool {
	for _, c := range m.Capabilities {
		if c == cap {
			return true
		}
	}
	return false
}

// SubscribesTo reports whether the manifest subscribed to eventType.
func (m Manifest) SubscribesTo(eventType string) bool {
	for _, s := range m.Subscriptions {
		if s == eventType {
			return true
		}
	}
	return false
}

// subscribableNames renders SubscribableEvents sorted (error detail).
func subscribableNames() []string {
	out := make([]string, 0, len(SubscribableEvents))
	for k := range SubscribableEvents {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// DefaultFailPolicy resolves the transform fail policy from the manifest:
// first transform declaration wins, fail-open default (spec 07).
func (m Manifest) DefaultFailPolicy() FailPolicyName {
	for _, t := range m.Transforms {
		if t.Fail != "" {
			return t.Fail
		}
	}
	return FailOpen
}
