// Template variables: the {var.*} settings and the {env.*} allowlist
// (port of the PoC's settings.py, openspec add-link-templates task 1.2).
//
// Two sources feed {var.*}:
//
//   - locked — a config file (TESTORAMA_VARS_FILE, JSON or YAML) and
//     TESTORAMA_VAR_<NAME> environment variables. Deployment owns these,
//     the API reports them read-only and refuses to change them.
//   - editable — the template_vars table, written through the API.
//
// Locked values win, so a deployment can pin gitlab_host no matter what
// is in the database.
//
// {env.*} is not a free pass to the process environment: only names
// listed in TESTORAMA_TEMPLATE_ENV are readable, and never one that looks
// like a secret (templates are world-readable).
package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"go.yaml.in/yaml/v3"
)

// Env vars holding locked template variables / the allowlist (spec 09 env
// mapping, PoC names carried over).
const (
	EnvVarsFile    = "TESTORAMA_VARS_FILE"
	EnvVarPrefix   = "TESTORAMA_VAR_"
	EnvTemplateEnv = "TESTORAMA_TEMPLATE_ENV"
)

// varPrefix is the env prefix for a locked template variable, e.g.
// TESTORAMA_VAR_GITLAB_HOST.
const varPrefix = EnvVarPrefix

// secretRe refuses names for {env.*} even when allowlisted — templates
// are world-readable (PoC regex carried over verbatim, case-insensitive).
var secretRe = regexp.MustCompile(`(?i)TOKEN|SECRET|PASSWORD|PASSWD|CREDENTIAL|API_?KEY|PRIVATE`)

// varNameRe is the identifier shape a variable name must have.
var varNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ErrVarLocked rejects writes to variables the deployment pins.
var ErrVarLocked = errors.New("variable is set by the deployment (TESTORAMA_VARS_FILE / TESTORAMA_VAR_*) and cannot be changed here")

// ErrVarName rejects invalid variable names.
type ErrVarName struct{ Name string }

func (e *ErrVarName) Error() string {
	return fmt.Sprintf("Invalid variable name: %q", e.Name)
}

// VarView is one variable in the API payload with its origin.
type VarView struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Locked      bool   `json:"locked"`
	Description string `json:"description,omitempty"`
}

// VarsPayload is the API view: every variable with its origin, plus the
// readable {env.*} names. The locked layer is resolved ONCE at startup
// (deployment-owns semantics — deliberate): editing TESTORAMA_VAR_* or
// the TESTORAMA_VARS_FILE requires a server restart before the payload
// and renders pick it up; the editable rows, by contrast, apply
// immediately.
type VarsPayload struct {
	Vars          []VarView `json:"vars"`
	Env           []string  `json:"env"`
	VarsFileError string    `json:"vars_file_error,omitempty"`
}

// Vars is the template-variable service: DB-stored editable values,
// deployment-locked overrides, and the {env.*} allowlist.
type Vars struct {
	db     *db.DB
	getenv func(string) string
	audit  AuditFunc
	locked map[string]string
	// fileErr records an unusable TESTORAMA_VARS_FILE (surfaced in the
	// payload — visible, not fatal: renders keep working without the
	// locked layer).
	fileErr error
}

// NewVars resolves the locked layer once (file + env) and binds the DB.
// A broken vars file does not fail construction — the error is reported
// through the payload — but nothing from the file leaks in.
func NewVars(d *db.DB, getenv func(string) string, audit AuditFunc) *Vars {
	if getenv == nil {
		getenv = os.Getenv
	}
	v := &Vars{db: d, getenv: getenv, audit: audit, locked: map[string]string{}}
	if path := getenv(EnvVarsFile); path != "" {
		values, err := varsFromFile(path)
		if err != nil {
			v.fileErr = err
		}
		for k, val := range values {
			v.locked[k] = val
		}
	}
	for _, kv := range os.Environ() {
		key, val, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(key, varPrefix) {
			continue
		}
		name := key[len(varPrefix):]
		if !varNameRe.MatchString(name) {
			continue
		}
		v.locked[strings.ToLower(name)] = val
	}
	return v
}

// varsFromFile reads a JSON or YAML mapping ({"vars": {...}} wrapper
// allowed, PoC semantics: invalid names skipped, null values empty).
func varsFromFile(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the operator's configuration: path is the TESTORAMA_VARS_FILE environment variable (EnvVarsFile), the operator's own vars file, never a network input (fix-lint-gosec, R-LG-4)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	// UTF-8 BOM tolerance (PoC utf-8-sig).
	raw = []byte(strings.TrimPrefix(string(raw), "\ufeff"))
	var data map[string]any
	if strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml") {
		if err := yaml.Unmarshal(raw, &data); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	} else if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if wrapped, ok := data["vars"].(map[string]any); ok {
		data = wrapped
	}
	out := map[string]string{}
	for k, v := range data {
		if !varNameRe.MatchString(k) {
			continue
		}
		if v == nil {
			out[k] = ""
			continue
		}
		out[k] = fmt.Sprintf("%v", v)
	}
	return out, nil
}

// isLocked reports whether name collides with a deployment-pinned variable,
// case-insensitively. Env-sourced locks are lowercased at load time while
// file-sourced locks keep their file's case, so a plain map lookup would let
// a case-variant project var shadow a mixed-case file-locked name. The write
// guards compare case-insensitively to close that gap.
func (v *Vars) isLocked(name string) bool {
	if _, ok := v.locked[name]; ok {
		return true
	}
	lower := strings.ToLower(name)
	for k := range v.locked {
		if strings.ToLower(k) == lower {
			return true
		}
	}
	return false
}

// Locked returns the deployment-pinned variables (read-only surface).
func (v *Vars) Locked() map[string]string {
	out := make(map[string]string, len(v.locked))
	for k, val := range v.locked {
		out[k] = val
	}
	return out
}

// Stored returns the editable (DB) variables.
func (v *Vars) Stored(ctx context.Context) (map[string]string, error) {
	rows, err := v.db.Read.QueryContext(ctx, v.db.Rebind(
		`SELECT name, value FROM template_vars ORDER BY name`))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var k, val string
		if err := rows.Scan(&k, &val); err != nil {
			return nil, err
		}
		out[k] = val
	}
	return out, rows.Err()
}

// Effective is {var.*} as templates see it: stored values, overridden by
// locked ones. This is the GLOBAL resolution (scope-free surfaces like
// the tracker plane); run-link rendering uses EffectiveFor — project >
// global > locked (add-project-properties).
func (v *Vars) Effective(ctx context.Context) map[string]string {
	out := map[string]string{}
	if stored, err := v.Stored(ctx); err == nil {
		for k, val := range stored {
			out[k] = val
		}
	}
	for k, val := range v.locked {
		out[k] = val
	}
	return out
}

// EffectiveFor is {var.*} for one project: project vars override global
// stored vars, and the deployment-locked layer wins over both (the same
// pin semantics as the global surface). Absent project rows = plain
// global resolution, byte-for-byte the pre-project-plane behavior.
func (v *Vars) EffectiveFor(ctx context.Context, project string) map[string]string {
	out := v.Effective(ctx)
	if project == "" {
		return out
	}
	rows, err := v.db.Read.QueryContext(ctx, v.db.Rebind(
		`SELECT name, value FROM project_vars WHERE project_id = ?`), project)
	if err != nil {
		return out // render-path read: degrade to global
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k, val string
		if err := rows.Scan(&k, &val); err == nil {
			out[k] = val
		}
	}
	// A walk that fails midway takes the query failure's own posture: the
	// project layer is dropped whole and the render degrades to the global
	// resolution, never a half-read project layer over it.
	if err := rows.Err(); err != nil {
		out = map[string]string{}
		for k, val := range v.Effective(ctx) {
			out[k] = val
		}
	}
	for k, val := range v.locked {
		out[k] = val
	}
	return out
}

// StoredProject returns one project's editable variables.
func (v *Vars) StoredProject(ctx context.Context, project string) (map[string]string, error) {
	rows, err := v.db.Read.QueryContext(ctx, v.db.Rebind(
		`SELECT name, value FROM project_vars WHERE project_id = ? ORDER BY name`), project)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var k, val string
		if err := rows.Scan(&k, &val); err != nil {
			return nil, err
		}
		out[k] = val
	}
	return out, rows.Err()
}

// SetProjectMany writes a batch of one project's variables in ONE
// transaction (all-or-nothing, SetMany's contract): invalid or locked
// names roll the whole list back; an unknown project fails the FK.
func (v *Vars) SetProjectMany(ctx context.Context, project string, entries []VarEntry, actor, ip string) error {
	for _, e := range entries {
		if !varNameRe.MatchString(e.Name) {
			return &ErrVarName{Name: e.Name}
		}
		if v.isLocked(e.Name) {
			return fmt.Errorf("%w: %q", ErrVarLocked, e.Name)
		}
	}
	tx, err := v.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().UnixMilli()
	for _, e := range entries {
		if _, err := tx.ExecContext(ctx, v.db.Rebind(
			`INSERT INTO project_vars (project_id, name, value, description, updated_at, updated_by)
			 VALUES (?, ?, ?, ?, ?, ?)
			 ON CONFLICT(project_id, name) DO UPDATE SET value = excluded.value,
			                                 description = excluded.description,
			                                 updated_at = excluded.updated_at,
			                                 updated_by = excluded.updated_by`),
			project, e.Name, e.Value, e.Description, now, actor); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if v.audit != nil {
		for _, e := range entries {
			v.audit(actor, "vars.project.set", "project."+project+"/var."+e.Name, ip, nil, e.Value)
		}
	}
	return nil
}

// DeleteProject removes one project variable. Locked names refuse;
// missing names answer os.ErrNotExist.
func (v *Vars) DeleteProject(ctx context.Context, project, name, actor, ip string) error {
	if v.isLocked(name) {
		return fmt.Errorf("%w: %q", ErrVarLocked, name)
	}
	res, err := v.db.Write.ExecContext(ctx, v.db.Rebind(
		`DELETE FROM project_vars WHERE project_id = ? AND name = ?`), project, name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return os.ErrNotExist
	}
	if v.audit != nil {
		v.audit(actor, "vars.project.delete", "project."+project+"/var."+name, ip, nil, nil)
	}
	return nil
}

// ProjectPayload is the per-project API view: the project's own rows
// (origin "project"), the global rows it falls back to, and the merged
// effective set with every origin stated (the config-exporter precedent).
// Locked names carry their locked value and locked=true in every list.
func (v *Vars) ProjectPayload(ctx context.Context, project string) map[string]any {
	projectVars, _ := v.StoredProject(ctx, project)
	globalStored, _ := v.Stored(ctx)
	effective := map[string]string{}
	for k, val := range globalStored {
		effective[k] = val
	}
	for k, val := range projectVars {
		effective[k] = val
	}
	view := func(m map[string]string, table, scopeProject string) []VarView {
		names := make([]string, 0, len(m))
		for k := range m {
			names = append(names, k)
		}
		sort.Strings(names)
		out := make([]VarView, 0, len(names))
		for _, name := range names {
			val, lk := m[name], false
			if lv, ok := v.locked[name]; ok {
				val, lk = lv, true
			}
			out = append(out, VarView{Name: name, Value: val, Locked: lk,
				Description: v.describe(ctx, table, scopeProject, name)})
		}
		return out
	}
	return map[string]any{
		"project":   view(projectVars, "project_vars", project),
		"global":    view(globalStored, "template_vars", ""),
		"effective": view(v.EffectiveFor(ctx, project), "", ""),
	}
}

// describe reads a var's description from its table (template_vars for
// the global scope, project_vars for the project scope).
func (v *Vars) describe(ctx context.Context, table, project, name string) string {
	q := `SELECT COALESCE(description, '') FROM template_vars WHERE name = ?`
	args := []any{name}
	if table == "project_vars" {
		q = `SELECT COALESCE(description, '') FROM project_vars WHERE project_id = ? AND name = ?`
		args = []any{project, name}
	}
	var desc string
	if err := v.db.Read.QueryRowContext(ctx, v.db.Rebind(q), args...).Scan(&desc); err != nil {
		return ""
	}
	return desc
}

// Set stores an editable variable; refuses an invalid or locked name.
// Audited. (One entry — batches go through SetMany's transaction.)
func (v *Vars) Set(ctx context.Context, name, value, description, actor, ip string) error {
	return v.SetMany(ctx, []VarEntry{{Name: name, Value: value, Description: description}}, actor, ip)
}

// VarEntry is one variable in a SetMany batch.
type VarEntry struct {
	Name        string
	Value       string
	Description string
}

// SetMany writes a batch of editable variables in ONE transaction:
// all-or-nothing — a mid-list failure (bad name, locked name, DB error)
// rolls back the earlier entries instead of leaving a partial list (the
// same contract as the link-replace surface). Validation runs over the
// whole batch before anything is written; audit entries land after the
// commit, so the log never records rolled-back rows.
func (v *Vars) SetMany(ctx context.Context, entries []VarEntry, actor, ip string) error {
	for _, e := range entries {
		if !varNameRe.MatchString(e.Name) {
			return &ErrVarName{Name: e.Name}
		}
		if v.isLocked(e.Name) {
			return fmt.Errorf("%w: %q", ErrVarLocked, e.Name)
		}
	}
	tx, err := v.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().UnixMilli()
	for _, e := range entries {
		if _, err := tx.ExecContext(ctx, v.db.Rebind(
			`INSERT INTO template_vars (name, value, description, updated_at, updated_by)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(name) DO UPDATE SET value = excluded.value,
			                                 description = excluded.description,
			                                 updated_at = excluded.updated_at,
			                                 updated_by = excluded.updated_by`),
			e.Name, e.Value, e.Description, now, actor); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if v.audit != nil {
		for _, e := range entries {
			v.audit(actor, "vars.set", "var."+e.Name, ip, nil, e.Value)
		}
	}
	return nil
}

// Delete removes an editable variable; refuses a locked name. Audited.
func (v *Vars) Delete(ctx context.Context, name, actor, ip string) error {
	if v.isLocked(name) {
		return fmt.Errorf("%w: %q", ErrVarLocked, name)
	}
	res, err := v.db.Write.ExecContext(ctx, v.db.Rebind(
		`DELETE FROM template_vars WHERE name = ?`), name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return os.ErrNotExist
	}
	if v.audit != nil {
		v.audit(actor, "vars.delete", "var."+name, ip, nil, nil)
	}
	return nil
}

// EnvAllowlist lists the env names templates may read
// (TESTORAMA_TEMPLATE_ENV, comma separated); secret-shaped names are
// refused even when listed.
func (v *Vars) EnvAllowlist() []string {
	raw := v.getenv(EnvTemplateEnv)
	var out []string
	for _, name := range strings.Split(raw, ",") {
		name = strings.TrimSpace(name)
		if name == "" || secretRe.MatchString(name) {
			continue
		}
		out = append(out, name)
	}
	return out
}

// EnvVars is the {env.*} context: allowlisted names only, secrets never
// included, and only names that actually exist in the environment.
func (v *Vars) EnvVars() map[string]string {
	out := map[string]string{}
	for _, name := range v.EnvAllowlist() {
		if val, ok := os.LookupEnv(name); ok {
			out[name] = val
		}
	}
	return out
}

// Payload is the API view: every variable with its origin plus the
// readable env names (sorted, like the PoC payload).
func (v *Vars) Payload(ctx context.Context) VarsPayload {
	stored, _ := v.Stored(ctx)
	desc := map[string]string{}
	if rows, err := v.db.Read.QueryContext(ctx, v.db.Rebind(
		`SELECT name, description FROM template_vars WHERE description IS NOT NULL AND description != ''`)); err == nil {
		defer rows.Close()
		for rows.Next() {
			var k, d string
			if rows.Scan(&k, &d) == nil {
				desc[k] = d
			}
		}
		// A walk that fails midway takes the query failure's posture: no
		// descriptions in the view, never a half-read set.
		if err := rows.Err(); err != nil {
			desc = map[string]string{}
		}
	}
	names := map[string]bool{}
	for k := range v.locked {
		names[k] = true
	}
	for k := range stored {
		names[k] = true
	}
	sorted := make([]string, 0, len(names))
	for k := range names {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	out := VarsPayload{Vars: make([]VarView, 0, len(sorted))}
	for _, name := range sorted {
		val := stored[name]
		_, locked := v.locked[name]
		if locked {
			val = v.locked[name]
		}
		out.Vars = append(out.Vars, VarView{Name: name, Value: val,
			Locked: locked, Description: desc[name]})
	}
	env := make([]string, 0)
	for name := range v.EnvVars() {
		env = append(env, name)
	}
	sort.Strings(env)
	out.Env = env
	if v.fileErr != nil {
		out.VarsFileError = v.fileErr.Error()
	}
	return out
}
