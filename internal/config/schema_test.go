package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/apiversion"
	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config/cfgfile"
	"github.com/burgdev/testorama/internal/obs"
)

// schemaUpdateGolden rewrites the committed schema artifacts — same
// pattern as the OpenAPI golden (internal/server/openapi_test.go):
// `just config-schema` runs this with -update-golden.
var schemaUpdateGolden = flag.Bool("update-golden", false, "rewrite golden schema artifacts")

// schemaGoldenDir is the committed artifact directory at the repo root.
var schemaGoldenDir = filepath.Join("..", "..", "schemas")

// schemaFloatFiles are the artifacts `just config-schema` maintains —
// under the alpha policy EXACTLY TWO: the major float (the '#:schema'
// directive target) and the dev-pointer latest. No minor floats, no
// release-tag snapshots (git history keeps every shipped state).
func schemaFloatFiles() []string {
	return []string{
		filepath.Join(schemaGoldenDir, "config.v"+strconv.Itoa(SchemaMajor)+".json"),
		filepath.Join(schemaGoldenDir, "config.latest.json"),
	}
}

// TestSchemaGolden pins the committed schemas/ artifacts byte-for-byte
// against the generator: a mirror-struct or doc-comment edit without
// regenerating reds CI (drift = a schema edit nobody reviewed). Update
// with `just config-schema`.
func TestSchemaGolden(t *testing.T) {
	doc, err := FileSchemaJSON()
	if err != nil {
		t.Fatalf("render schema: %v", err)
	}
	for _, path := range schemaFloatFiles() {
		if *schemaUpdateGolden {
			if werr := os.WriteFile(path, doc, 0o644); werr != nil { //nolint:gosec // G306: a golden file committed to the tree, written by -update-golden: 0644 is the repository's file mode (fix-lint-gosec, R-LG-3)
				t.Fatalf("write golden %s: %v", path, werr)
			}
			t.Logf("golden updated: %s", path)
			continue
		}
		want, rerr := os.ReadFile(path) //nolint:gosec // G304: the test's own committed artifact: a path of schemaFloatFiles() under this package's sources (fix-lint-gosec, R-LG-4)
		if rerr != nil {
			t.Fatalf("read committed artifact %s (run `just config-schema`): %v", path, rerr)
		}
		if string(doc) != string(want) {
			t.Fatalf("%s is stale — regenerate with `just config-schema`", filepath.Base(path))
		}
	}
}

// TestSchemaDeterministic: generation is byte-stable (sorted keys at
// every level) — the golden byte comparison depends on it.
func TestSchemaDeterministic(t *testing.T) {
	a, err := FileSchemaJSON()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	b, err := FileSchemaJSON()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if string(a) != string(b) {
		t.Fatalf("schema generation is not deterministic")
	}
}

// schemaLeafPaths lists every leaf key path in the generated schema
// ("server.addr", "server.tls.cert_file", …), descending into nested
// object sections.
func schemaLeafPaths(doc map[string]any) []string {
	var out []string
	var walk func(obj map[string]any, prefix string)
	walk = func(obj map[string]any, prefix string) {
		props, _ := obj["properties"].(map[string]any)
		for key, raw := range props {
			child, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if child["type"] == "object" {
				walk(child, prefix+key+".")
			} else {
				out = append(out, prefix+key)
			}
		}
	}
	walk(doc, "")
	return out
}

// TestSchemaMirrorsClosedKeySet cross-checks the generated schema
// against fileSchema (the loader's closed key set): every known section
// and leaf must appear, and the schema may add only the documented
// env-only knobs. The two structures can never drift apart silently.
func TestSchemaMirrorsClosedKeySet(t *testing.T) {
	doc, err := FileSchema()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	envOnly := map[string]bool{}
	for _, k := range envOnlyKnobs {
		envOnly[k.section+"."+k.key] = true
	}
	inSchema := map[string]bool{}
	for _, p := range schemaLeafPaths(doc) {
		inSchema[p] = true
	}
	// Direction 1: every closed key set entry is in the schema.
	for sec, leaves := range fileSchema {
		for _, leaf := range leaves {
			if !inSchema[sec+"."+leaf] {
				t.Fatalf("closed key %s.%s missing from the generated schema", sec, leaf)
			}
		}
	}
	// Direction 2: every schema leaf is closed-key-known or env-only.
	for p := range inSchema {
		if envOnly[p] {
			continue
		}
		i := strings.LastIndex(p, ".")
		sec, leaf := p[:i], p[i+1:]
		known := false
		for _, l := range fileSchema[sec] {
			if l == leaf {
				known = true
			}
		}
		if !known {
			t.Fatalf("schema key %s is not in the loader's closed key set", p)
		}
	}
}

// hintValidators maps every schema key that advertises string values
// (enum members, examples, string defaults) to the REAL validator the
// loader runs on that key — the same code path validateConfigFile
// uses. TestSchemaAdvertisedValuesPassValidators drives every
// advertised value through it, so nothing the schema shows can lie
// about boot behavior.
var hintValidators = map[string]func(string) error{
	"server.addr":  nonEmptyAdvertised,
	"db.url":       nonEmptyAdvertised,
	"storage.url":  nonEmptyAdvertised,
	"server.roles": boolAdvertised("server.roles", ValidRole),
	"auth.mode":    boolAdvertised("auth.mode", ValidAuthMode),
	"auth.oidc_issuer_url": func(s string) error {
		return cfgfile.ValidateOIDCIssuer(s)
	},
	"auth.oidc_client_id": nonEmptyAdvertised,
	"auth.mcp_oidc_issuer_url": func(s string) error {
		return cfgfile.ValidateOIDCIssuer(s)
	},
	"auth.mcp_oidc_audience": func(s string) error {
		return cfgfile.ValidateMCPOIDCAudience(s)
	},
	"auth.mcp_oidc_client_id": nonEmptyAdvertised,
	"auth.oidc_roles_claim": func(s string) error {
		return cfgfile.ValidateOIDCRolesClaim(s)
	},
	"auth.oidc_org_role_map": func(s string) error {
		_, err := auth.ParseOIDCRoleMap(s)
		return err
	},
	"auth.oidc_default_role": boolAdvertised("auth.oidc_default_role", auth.ValidOrgRole),
	"auth.oidc_require_claim": func(s string) error {
		return cfgfile.ValidateOIDCRequireClaim(s)
	},
	"server.api_version": func(s string) error {
		return apiversion.Default().ValidateDefault(s)
	},
	"observability.otel_endpoint": func(s string) error {
		_, err := obs.NormalizeOTelEndpoint(s)
		return err
	},
	"server.sse_poll_interval": validAdvertisedDuration,
	"ingest.heartbeat_timeout": validAdvertisedDuration,
	"ingest.batch_timeout":     validAdvertisedDuration,
	"storage.inflight_wait":    validAdvertisedDuration,
	"jobs.sweep_interval":      validAdvertisedDuration,
	"jobs.export_job_ttl":      validAdvertisedDuration,
	"imports.request_timeout":  validAdvertisedDuration,
}

// nonEmptyAdvertised mirrors the loader's empty-boot-value contract for
// addr / db.url / storage.url (an empty string is never intentional).
func nonEmptyAdvertised(s string) error {
	if strings.TrimSpace(s) == "" {
		return fmt.Errorf("must not be empty — remove the line to keep the default")
	}
	return nil
}

func boolAdvertised(key string, valid func(string) bool) func(string) error {
	return func(s string) error {
		if !valid(s) {
			return fmt.Errorf("%s: %q is not a valid value", key, s)
		}
		return nil
	}
}

// validAdvertisedDuration mirrors the loader's duration contract: a
// parseable, positive Go duration string.
func validAdvertisedDuration(s string) error {
	d, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	if d <= 0 {
		return fmt.Errorf("duration must be positive, got %q", s)
	}
	return nil
}

// advertisedValues lists every string value a property advertises:
// enum members, examples, string defaults, and the enums/examples
// nested in anyOf branches (the otel_endpoint shape). Non-string
// defaults (bools, numbers) carry no validator entry by design — their
// contracts are range hints, checked in TestSchemaRangeHintsMirrorLoader.
func advertisedValues(prop map[string]any) []string {
	var out []string
	collect := func(sub map[string]any) {
		for _, k := range []string{"enum", "examples"} {
			if vs, ok := sub[k].([]string); ok {
				out = append(out, vs...)
			}
		}
		if d, ok := sub["default"].(string); ok {
			out = append(out, d)
		}
	}
	collect(prop)
	if branches, ok := prop["anyOf"].([]any); ok {
		for _, b := range branches {
			if bm, ok := b.(map[string]any); ok {
				collect(bm)
			}
		}
	}
	return out
}

// TestSchemaAdvertisedValuesPassValidators: EVERY value the schema
// advertises — enum members, examples, string defaults, anyOf branch
// enums — must pass the real loader validator for that key, and a key
// that advertises values without a registered validator fails too (so
// the guarantee cannot be silently narrowed). Guards the bug class
// where the schema advertised a dated api_version example that
// ValidateDefault rejects at boot.
func TestSchemaAdvertisedValuesPassValidators(t *testing.T) {
	doc, err := FileSchema()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	var check func(obj map[string]any, prefix string)
	check = func(obj map[string]any, prefix string) {
		props, _ := obj["properties"].(map[string]any)
		for key, raw := range props {
			child, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			path := prefix + key
			if child["type"] == "object" {
				check(child, path+".")
				continue
			}
			vals := advertisedValues(child)
			if len(vals) == 0 {
				continue
			}
			validate, ok := hintValidators[path]
			if !ok {
				t.Errorf("%s advertises %v but has no hintValidators entry — every advertised value must be checked", path, vals)
				continue
			}
			for _, v := range vals {
				if err := validate(v); err != nil {
					t.Errorf("schema value %q for %s fails its loader validator: %v", v, path, err)
				}
			}
		}
	}
	check(doc, "")
}

// TestSchemaEnumsCoverAllValidValues is the REVERSE direction of the
// enum cross-check: every valid value of each finite value set must
// appear in the schema, so adding a constant (a new auth mode, a new
// role, a registry version) cannot leave the schema squiggling valid
// configs. The enums are generated FROM these sources, so equality
// holds by construction — this test exists to fail loudly if a hand
// list ever sneaks back. Open-ended sets (otel_endpoint's host:port)
// are checked one-way by TestSchemaAdvertisedValuesPassValidators only.
func TestSchemaEnumsCoverAllValidValues(t *testing.T) {
	doc, err := FileSchema()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	for path, valid := range map[string][]string{
		"auth.mode":              {AuthNone, AuthSingleAdmin, AuthKeys},
		"server.roles":           {RoleAPI, RoleWorker, RoleAll},
		"server.api_version":     apiversion.Default().Codes(),
		"auth.oidc_default_role": auth.OrgRoles,
	} {
		prop := schemaPropAt(t, doc, path)
		enum, ok := prop["enum"].([]string)
		if !ok {
			t.Fatalf("%s carries no enum", path)
		}
		have := map[string]bool{}
		for _, v := range enum {
			have[v] = true
		}
		for _, v := range valid {
			if !have[v] {
				t.Errorf("valid value %q of %s missing from the schema enum %v — configs using it would be squiggled", v, path, enum)
			}
		}
		if len(have) != len(valid) {
			t.Errorf("%s enum %v != the valid set %v", path, enum, valid)
		}
	}
}

// schemaPropAt walks a dotted path through the generated schema to one
// property map (test helper).
func schemaPropAt(t *testing.T, doc map[string]any, path string) map[string]any {
	t.Helper()
	obj := doc
	parts := strings.Split(path, ".")
	for i, p := range parts {
		props, ok := obj["properties"].(map[string]any)
		if !ok {
			t.Fatalf("%s: no properties below %v", path, parts[:i])
		}
		next, ok := props[p].(map[string]any)
		if !ok {
			t.Fatalf("%s: no property %q", path, p)
		}
		obj = next
	}
	return obj
}

// TestSchemaRangeHintsMirrorLoader: numeric hints mirror the boot
// contracts — disk_cap is (0,1], the limits caps are positive integers.
func TestSchemaRangeHintsMirrorLoader(t *testing.T) {
	p := map[string]any{}
	schemaHints["storage.disk_cap"](p)
	if p["exclusiveMinimum"] != 0 || p["maximum"] != 1 {
		t.Fatalf("disk_cap hint %v does not mirror the (0,1] boot contract", p)
	}
	for _, k := range []string{"limits.max_body_mb", "limits.max_file_mb", "limits.max_multipart_parts", "limits.zip_bomb_factor"} {
		h := map[string]any{}
		schemaHints[k](h)
		if h["minimum"] != 1 {
			t.Fatalf("%s hint %v does not mirror the positive-integer boot contract", k, h)
		}
	}
	// The two limits knobs where 0 is a legal, meaningful value mirror the
	// non-negative boot contract (TESTORAMA_MAX_BATCH_FILES, TESTORAMA_PACK_CEILING_KB).
	for _, k := range []string{"limits.max_batch_files", "limits.pack_ceiling_kb"} {
		h := map[string]any{}
		schemaHints[k](h)
		if h["minimum"] != 0 {
			t.Fatalf("%s hint %v does not mirror the non-negative boot contract", k, h)
		}
	}
}

// TestSchemaDefaultsMirrorDefaultConfig: every `default` keyword in
// the schema equals the value a FRESH defaultConfig() actually boots
// with (durations compare by parsing, so the display spelling stays
// free), both directions — no schema default unchecked, no wanted
// default silently missing — and numeric defaults respect their own
// range hints.
func TestSchemaDefaultsMirrorDefaultConfig(t *testing.T) {
	doc, err := FileSchema()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	c := defaultConfig()
	want := map[string]any{
		"server.addr":                 c.Addr,
		"server.api_version":          apiversion.LatestCode,
		"server.roles":                c.Roles,
		"server.sse_poll_interval":    c.SSEPollInterval,
		"server.event_window":         c.EventWindow,
		"server.rate_read_per_min":    c.RateReadPerMin,
		"server.public_attachments":   c.PublicAttachments,
		"server.migrate_on_boot":      c.MigrateOnBoot,
		"server.tls.redirect_http":    c.TLSRedirectHTTP,
		"db.url":                      c.DBURL,
		"storage.url":                 c.StorageURL,
		"storage.disk_cap":            c.DiskCapRatio,
		"storage.max_inflight":        c.StorageMaxInflight,
		"storage.inflight_wait":       c.StorageInflightWait,
		"storage.slow_p95_ms":         c.StorageSlowP95MS,
		"ingest.auto_create_projects": c.AutoCreateProjects,
		"ingest.heartbeat_timeout":    c.HeartbeatTimeout,
		"ingest.rate_per_min":         c.RateIngestPerMin,
		"ingest.batch_timeout":        c.IngestBatchTimeout,
		"auth.mode":                   c.AuthMode,
		"auth.anonymous_read":         c.AnonymousRead,
		"auth.insecure_bind":          c.InsecureBind,
		// the OIDC scope default is CONDITIONAL (applies when OIDC login
		// is on; defaultConfig ships OIDC off with nil scopes) — pinned to
		// DefaultOIDCScopes, the set applyEnv fills in when the knobs turn
		// the login on without an explicit scope list.
		"auth.oidc_scopes":                       DefaultOIDCScopes,
		"auth.oidc_allow_missing_email_verified": c.OIDCAllowMissingEmailVerified,
		"auth.oidc_default_role":                 c.OIDCDefaultRole,
		"auth.oidc_auto_create_users":            c.OIDCAutoCreateUsers,
		"auth.oidc_takeover_existing":            c.OIDCTakeoverExisting,
		"observability.otel_endpoint":            c.OTelEndpoint,
		"observability.metrics_max_series":       c.MetricsMaxSeries,
		"jobs.sweep_interval":                    c.SweepInterval,
		"jobs.export_cap_rows":                   c.ExportCapRows,
		"jobs.export_job_ttl":                    c.ExportJobTTL,
		"jobs.max_export_jobs":                   c.MaxExportJobs,
		"limits.max_body_mb":                     c.Limits.MaxBodyBytes >> 20,
		"limits.max_file_mb":                     c.Limits.MaxFileBytes >> 20,
		"limits.max_multipart_parts":             c.Limits.MaxMultipartParts,
		"limits.zip_bomb_factor":                 c.Limits.ZipBombFactor,
		"limits.max_batch_files":                 c.Limits.MaxBatchFiles,
		"limits.pack_ceiling_kb":                 c.Limits.PackCeilingKB,
		"imports.allow_private_hosts":            c.Imports.AllowPrivateHosts,
		"imports.ref_salt_url":                   c.Imports.RefSaltURL,
		"imports.max_attachment_mb":              c.Imports.MaxAttachmentBytes >> 20,
		"imports.max_file_mb":                    c.Imports.MaxFileBytes >> 20,
		"imports.max_total_mb":                   c.Imports.MaxTotalBytes >> 20,
		"imports.max_files":                      c.Imports.MaxFiles,
		"imports.request_timeout":                c.Imports.RequestTimeout,
		"trackers.allow_private_hosts":           c.Trackers.AllowPrivateHosts,
	}
	got := map[string]any{}
	var walk func(obj map[string]any, prefix string)
	walk = func(obj map[string]any, prefix string) {
		props, _ := obj["properties"].(map[string]any)
		for key, raw := range props {
			child, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if child["type"] == "object" {
				walk(child, prefix+key+".")
				continue
			}
			if d, ok := child["default"]; ok {
				got[prefix+key] = d
			}
		}
	}
	walk(doc, "")
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Errorf("schema default for %s is not cross-checked against defaultConfig() — add it to the want table (or drop the default)", path)
		}
	}
	for path, w := range want {
		g, ok := got[path]
		if !ok {
			t.Errorf("%s: schema carries no default keyword (want %v)", path, w)
			continue
		}
		// Durations compare by parsing: "15m" == "15m0s".
		if wd, isDur := w.(time.Duration); isDur {
			gs, _ := g.(string)
			gd, derr := time.ParseDuration(gs)
			if derr != nil || gd != wd {
				t.Errorf("%s default = %v, want %v", path, g, wd)
			}
			continue
		}
		if !reflect.DeepEqual(g, w) {
			t.Errorf("%s default = %v (%T), want %v (%T)", path, g, g, w, w)
		}
	}
	asFloat := func(v any) (float64, bool) {
		switch n := v.(type) {
		case int:
			return float64(n), true
		case int64:
			return float64(n), true
		case float64:
			return n, true
		}
		return 0, false
	}
	if dc, ok := asFloat(got["storage.disk_cap"]); !ok || dc <= 0 || dc > 1 {
		t.Errorf("storage.disk_cap default %v violates its own (0,1] hint", got["storage.disk_cap"])
	}
	for _, path := range []string{"limits.max_body_mb", "limits.max_file_mb", "limits.max_multipart_parts", "limits.zip_bomb_factor"} {
		if v, ok := asFloat(got[path]); !ok || v < 1 {
			t.Errorf("%s default %v violates its own minimum-1 hint", path, got[path])
		}
	}
}

// TestExportTOMLSchemaDirective: TOML exports open with the Taplo
// '#:schema' directive pinning the canonical URL — the single
// definition site is SchemaDirectiveURL.
func TestExportTOMLSchemaDirective(t *testing.T) {
	want := "https://burgdev.github.io/testorama/schemas/config.v" + strconv.Itoa(SchemaMajor) + ".json"
	if got := SchemaDirectiveURL(); got != want {
		t.Fatalf("SchemaDirectiveURL() = %q, want %q", got, want)
	}
	out := string(ExportTOML(&Config{}))
	if !strings.HasPrefix(out, "#:schema "+SchemaDirectiveURL()+"\n") {
		t.Fatalf("TOML export must open with the '#:schema %s' directive:\n%.120s", SchemaDirectiveURL(), out)
	}
}

// TestSchemaVersionNaming: the schema surface is exactly the major
// float + latest (alpha policy) — the directive URL pins the major
// float and the embedded schema_version matches SchemaVersion().
func TestSchemaVersionNaming(t *testing.T) {
	if got, want := SchemaVersion(), "1.9.0"; got != want {
		t.Fatalf("SchemaVersion() = %q, want %q (bump with intent — see schema.go)", got, want)
	}
	doc, err := FileSchema()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	if doc["schema_version"] != SchemaVersion() {
		t.Fatalf("schema_version field %v != SchemaVersion() %v", doc["schema_version"], SchemaVersion())
	}
}
