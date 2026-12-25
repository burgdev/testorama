// Retention semantics (spec 03, authoritative): a layered ladder —
// attachments.large → attachments → raw.passed → raw.failed → result rows
// → testRun rows; aggregates live forever — plus per-project first-match
// attachment pattern rules (keep / purge_after on name globs, type: mime
// globs, case: full-name globs). The ladder is validated monotonic where
// layers nest (see Ladder.Validate); invalid patterns are rejected at
// config load.
//
// add-storage-analytics-retention amendments: per-project ladder
// overrides may only SHORTEN relative to the org (global) default
// (Ladder.ShortenOnly, enforced on every config write/load), and the
// "pin forever" vocabulary maps to the testruns.pinned rung — a pinned
// run is exempt from the TTL purge walks and quota enforcement tiers
// (see gc.go/quota.go); pin never changes visibility and pinned bytes
// keep counting toward quota.
package ops

import (
	"fmt"
	"log/slog"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
)

// Ladder is the retention ladder (spec 03 table). Days are positive ints;
// a zero field means "unset" while resolving (see ResolveRetention).
// The JSON tags are the WIRE CONTRACT (OpenAPI usage envelope, the web
// client's UsageRetention, the TUI api struct): the fields are consumed
// snake_case everywhere — without tags the Go encoder emits capitalized
// names and every reader sees zero values (the "d large attachments"
// render bug: missing keys render empty in Vue text interpolation).
type Ladder struct {
	AttachmentsLargeDays int   `json:"attachments_large_days"` // blobs over LargeSizeBytes (default 7)
	AttachmentsDays      int   `json:"attachments_days"`       // all attachment blobs (default 30)
	RawPassedDays        int   `json:"raw_passed_days"`        // raw of passed/skipped results (default 14)
	RawFailedDays        int   `json:"raw_failed_days"`        // raw of failed/broken/unknown results (default 180)
	ResultGraceDays      int   `json:"result_grace_days"`      // result rows live their raw TTL + grace (default 30)
	TestRunDays          int   `json:"testrun_days"`           // testRun metadata rows (default 365)
	LargeSizeBytes       int64 `json:"large_size_bytes"`
	// AccessGraceDays is THE DELETE GRACE (add-access-aware-retention,
	// design §3.1): every TTL tier deletes only when BOTH hold — the
	// layer's age past the tier's TTL AND the run's effective last access
	// older than the grace (a hold, not a rung that nests: it joins NO
	// monotonic check). 0 = OFF, the age-only ladder; negative is
	// invalid. One grace for all tiers (design R6 — "recently accessed"
	// answers one question, layer-independent). The JSON tag is the wire
	// contract like every other rung (snake_case).
	AccessGraceDays int `json:"access_grace_days"` // the delete grace (default 14, 0 = off)
}

// Spec-03 defaults.
const (
	defAttachLargeDays = 7
	defAttachDays      = 30
	defRawPassedDays   = 14
	defRawFailedDays   = 180
	defResultGraceDays = 30
	defTestRunDays     = 365
	defLargeSizeBytes  = 10 << 20 // 10 MB
	defAccessGraceDays = 14       // add-access-aware-retention R5: the owner's "2 weeks"
	defColdAfterDays   = 14       // add-cold-storage-tier: the same two weeks
)

// DefaultLadder returns the spec-03 default ladder.
func DefaultLadder() Ladder {
	return Ladder{
		AttachmentsLargeDays: defAttachLargeDays,
		AttachmentsDays:      defAttachDays,
		RawPassedDays:        defRawPassedDays,
		RawFailedDays:        defRawFailedDays,
		ResultGraceDays:      defResultGraceDays,
		TestRunDays:          defTestRunDays,
		LargeSizeBytes:       defLargeSizeBytes,
		AccessGraceDays:      defAccessGraceDays,
	}
}

// Validate enforces the monotonic ladder where layers nest (spec 03:
// "config validated monotonic"): a large attachment cannot outlive the
// general attachment floor; successes die no later than failures; result
// rows (raw TTL + grace) must expire before testRun rows so the cascade
// never deletes live results early.
func (l Ladder) Validate() error {
	for name, v := range map[string]int{
		"attachments_large_days": l.AttachmentsLargeDays,
		"attachments_days":       l.AttachmentsDays,
		"raw_passed_days":        l.RawPassedDays,
		"raw_failed_days":        l.RawFailedDays,
		"result_grace_days":      l.ResultGraceDays,
		"testrun_days":           l.TestRunDays,
	} {
		if v <= 0 {
			return fmt.Errorf("retention: %s must be positive, got %d", name, v)
		}
	}
	// The access grace is a HOLD, not a rung that nests: only the
	// non-negative check applies (0 = OFF is legal — the age-only
	// ladder; add-access-aware-retention design §3.1). It joins no
	// monotonic comparison.
	if l.AccessGraceDays < 0 {
		return fmt.Errorf("retention: access_grace_days must be non-negative (0 = off), got %d", l.AccessGraceDays)
	}
	if l.LargeSizeBytes <= 0 {
		return fmt.Errorf("retention: large_size_mb must be positive")
	}
	if l.AttachmentsLargeDays > l.AttachmentsDays {
		return fmt.Errorf("retention: attachments_large_days (%d) must not exceed attachments_days (%d)",
			l.AttachmentsLargeDays, l.AttachmentsDays)
	}
	if l.RawPassedDays > l.RawFailedDays {
		return fmt.Errorf("retention: raw_passed_days (%d) must not exceed raw_failed_days (%d)",
			l.RawPassedDays, l.RawFailedDays)
	}
	if max := l.RawFailedDays + l.ResultGraceDays; max > l.TestRunDays {
		return fmt.Errorf("retention: testrun_days (%d) must cover raw_failed_days + result_grace_days (%d)",
			l.TestRunDays, max)
	}
	return nil
}

// ShortenOnly enforces the override direction (add-storage-analytics-
// retention A1/A6): a per-project ladder may only SHORTEN retention
// relative to the org (self-host: global) default — a project may keep
// LESS, never more. Every TTL day that exceeds the base extends that
// tier past the org policy, and a LARGER large_size_bytes moves blobs
// from the short large tier onto the longer attachments floor (also an
// extension), so both directions are violations. Violations do NOT
// halt the org (the fix-first ruling): the caller CLAMPS the project to
// the org default with a loud warning — the house self-heal precedent —
// while Ladder.Validate failures (non-monotonic ladders) stay fatal.
func (l Ladder) ShortenOnly(base Ladder) (violations []string) {
	for name, v := range map[string][2]int{
		"attachments_large_days": {l.AttachmentsLargeDays, base.AttachmentsLargeDays},
		"attachments_days":       {l.AttachmentsDays, base.AttachmentsDays},
		"raw_passed_days":        {l.RawPassedDays, base.RawPassedDays},
		"raw_failed_days":        {l.RawFailedDays, base.RawFailedDays},
		"result_grace_days":      {l.ResultGraceDays, base.ResultGraceDays},
		"testrun_days":           {l.TestRunDays, base.TestRunDays},
	} {
		if v[0] > v[1] {
			violations = append(violations, fmt.Sprintf("%s (%d > %d)", name, v[0], v[1]))
		}
	}
	// The access grace override may only SHORTEN or disable the grace
	// (a longer grace holds more data — it extends retention), the same
	// clamp-with-warning as every other rung (design §3.1).
	if l.AccessGraceDays > base.AccessGraceDays {
		violations = append(violations, fmt.Sprintf("access_grace_days (%d > %d)", l.AccessGraceDays, base.AccessGraceDays))
	}
	if l.LargeSizeBytes > base.LargeSizeBytes {
		violations = append(violations, fmt.Sprintf("large_size_mb (%d > %d bytes)", l.LargeSizeBytes, base.LargeSizeBytes))
	}
	return violations
}

// RawTTLFor returns the raw-layer TTL for a result status.
func (l Ladder) RawTTLFor(status string) int {
	if status == "passed" || status == "skipped" {
		return l.RawPassedDays
	}
	return l.RawFailedDays
}

// --- pattern rules -----------------------------------------------------------

type ruleKind int

const (
	ruleName ruleKind = iota // attachment name glob (bare pattern or "attachment:")
	ruleMime                 // declared mime glob ("type:video/*")
	ruleCase                 // result case full-name glob ("case:login.*")
)

// Rule is one compiled per-project pattern rule; rules evaluate in config
// order and the FIRST match wins (spec 03).
type Rule struct {
	Pattern        string // original pattern text
	Keep           bool   // exempt until the result row itself expires
	PurgeAfterDays int
	kind           ruleKind
	glob           string
}

// ParseRule compiles one pattern spec. maxPurgeAfterDays bounds
// purge_after to the effective attachments ladder days (the tier the rule
// prunes; pass 0 to skip the bound for standalone validation): a rule may
// only SHORTEN retention — a purge_after past the ladder floor would
// silently extend it (the matched TTL replaces the ladder entirely), so
// such configs are rejected here, at load time.
func ParseRule(pattern string, keep bool, purgeAfterDays, maxPurgeAfterDays int) (Rule, error) {
	r := Rule{Pattern: pattern, Keep: keep, PurgeAfterDays: purgeAfterDays}
	p := pattern
	switch {
	case strings.HasPrefix(p, "attachment:"):
		r.kind, r.glob = ruleName, strings.TrimPrefix(p, "attachment:")
	case strings.HasPrefix(p, "type:"):
		// Mime types are case-insensitive on both sides: matching lowercases
		// the declared mime, so the glob is lowercased too — `type:Video/*`
		// must match `video/mp4` exactly as `video/*` does.
		r.kind, r.glob = ruleMime, strings.ToLower(strings.TrimPrefix(p, "type:"))
	case strings.HasPrefix(p, "case:"):
		r.kind, r.glob = ruleCase, strings.TrimPrefix(p, "case:")
	default:
		r.kind, r.glob = ruleName, p
	}
	if r.glob == "" {
		return r, fmt.Errorf("retention: rule pattern %q is empty", pattern)
	}
	if _, err := path.Match(r.glob, ""); err != nil {
		return r, fmt.Errorf("retention: rule pattern %q is not a valid glob: %w", pattern, err)
	}
	if !keep && purgeAfterDays <= 0 {
		return r, fmt.Errorf("retention: rule %q needs purge_after > 0 (or keep: true)", pattern)
	}
	if !keep && maxPurgeAfterDays > 0 && purgeAfterDays > maxPurgeAfterDays {
		return r, fmt.Errorf("retention: rule %q purge_after (%dd) must not exceed the attachments ladder days (%dd) — rules can only shorten retention; raise attachments_days if you need longer", pattern, purgeAfterDays, maxPurgeAfterDays)
	}
	return r, nil
}

// match reports whether this rule matches the attachment candidate.
func (r Rule) match(name, mime, caseFullName string) bool {
	switch r.kind {
	case ruleMime:
		if mime == "" {
			return false
		}
		ok, err := path.Match(r.glob, strings.ToLower(mime))
		return err == nil && ok
	case ruleCase:
		if caseFullName == "" {
			return false
		}
		ok, err := path.Match(r.glob, caseFullName)
		return err == nil && ok
	default:
		ok, err := path.Match(r.glob, name)
		return err == nil && ok
	}
}

// ruleAction is the resolved action for one attachment candidate.
type ruleAction struct {
	keep    bool
	ttlDays int
}

// evalRules returns the first-match action (nil = unmatched; the ladder
// applies).
func evalRules(rules []Rule, name, mime, caseFullName string) *ruleAction {
	for _, r := range rules {
		if r.match(name, mime, caseFullName) {
			return &ruleAction{keep: r.Keep, ttlDays: r.PurgeAfterDays}
		}
	}
	return nil
}

// --- resolution ---------------------------------------------------------------

// ProjectRetention is the effective per-project retention surface.
type ProjectRetention struct {
	Ladder Ladder
	Rules  []Rule
}

// RetentionView is the resolved configuration the GC job reads each run
// (hot through the config manager: a reload applies on the next pass).
// Quota carries the resolved byte-quota limits (add-storage-quotas) so the
// single retention-resolution closure feeds both jobs — the quota job
// reuses the same ladders and rules for enforcement.
type RetentionView struct {
	Global    Ladder
	Projects  map[string]ProjectRetention // per-project overrides (rules always per project)
	AuditDays int                         // audit_log retention (spec 09, default 180)
	// ColdAfterDays is the cold tier's age (add-cold-storage-tier, design
	// §3.1): an object neither read, written nor changed in place for this
	// long moves to the cold root. An instance setting, not a ladder rung:
	// no project override, no shorten-only clamp. 0 = the pass is off;
	// without a cold root it has no effect.
	ColdAfterDays int
	Quota         QuotaView // byte quotas (storage.yaml + projects/*.yaml + env)
}

// LadderFor resolves the ladder for a project (global + project override).
func (v RetentionView) LadderFor(project string) Ladder {
	if p, ok := v.Projects[project]; ok && p.Ladder != (Ladder{}) {
		return p.Ladder
	}
	return v.Global
}

// RulesFor resolves the pattern rules for a project.
func (v RetentionView) RulesFor(project string) []Rule {
	if p, ok := v.Projects[project]; ok {
		return p.Rules
	}
	return nil
}

// EnvLadder carries TESTORAMA_RETENTION_* overrides (env wins over the
// config dir per-key, spec 09 precedence). Zero fields are unset. The
// quota knob rides along (one env-resolution pass feeds the whole storage
// policy view). The access grace carries its OWN set flag: 0 is a legal,
// effective value (the grace OFF), so the zero-value convention cannot
// tell "unset" from "off" — AccessGraceSet does.
type EnvLadder struct {
	Ladder     Ladder
	AuditSet   bool
	AuditDays  int
	QuotaSet   bool
	QuotaBytes int64 // TESTORAMA_QUOTA_GLOBAL_BYTES (0 = off)

	AccessGraceSet  bool
	AccessGraceDays int // TESTORAMA_RETENTION_ACCESS_GRACE_DAYS (0 = off; negative refused)

	ColdAfterSet  bool
	ColdAfterDays int // TESTORAMA_RETENTION_COLD_AFTER_DAYS (0 = off; negative refused)
}

// RetentionFromEnv parses the TESTORAMA_RETENTION_* knobs (all optional):
// _ATTACHMENTS_LARGE_DAYS, _ATTACHMENTS_DAYS, _RAW_PASSED_DAYS,
// _RAW_FAILED_DAYS, _RESULT_GRACE_DAYS, _TESTRUN_DAYS, _LARGE_SIZE_MB and
// _AUDIT_DAYS. Malformed or non-positive values fail loudly.
func RetentionFromEnv(getenv func(string) string) (EnvLadder, error) {
	var out EnvLadder
	if n, set, err := QuotaFromEnv(getenv); err != nil {
		return out, err
	} else if set {
		out.QuotaSet, out.QuotaBytes = true, n
	}
	l := &out.Ladder
	ints := []struct {
		key string
		dst *int
	}{
		{"TESTORAMA_RETENTION_ATTACHMENTS_LARGE_DAYS", &l.AttachmentsLargeDays},
		{"TESTORAMA_RETENTION_ATTACHMENTS_DAYS", &l.AttachmentsDays},
		{"TESTORAMA_RETENTION_RAW_PASSED_DAYS", &l.RawPassedDays},
		{"TESTORAMA_RETENTION_RAW_FAILED_DAYS", &l.RawFailedDays},
		{"TESTORAMA_RETENTION_RESULT_GRACE_DAYS", &l.ResultGraceDays},
		{"TESTORAMA_RETENTION_TESTRUN_DAYS", &l.TestRunDays},
	}
	for _, e := range ints {
		v := strings.TrimSpace(getenv(e.key))
		if v == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return out, fmt.Errorf("retention: %s must be a positive integer, got %q", e.key, v)
		}
		*e.dst = n
	}
	// The access grace's env knob (add-access-aware-retention): 0 is
	// legal (the grace OFF — the age-only ladder); a negative or
	// non-integer value is refused loudly, like every retention knob.
	if v := strings.TrimSpace(getenv("TESTORAMA_RETENTION_ACCESS_GRACE_DAYS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return out, fmt.Errorf("retention: TESTORAMA_RETENTION_ACCESS_GRACE_DAYS must be a non-negative integer (0 = off), got %q", v)
		}
		out.AccessGraceSet, out.AccessGraceDays = true, n
	}
	if v := strings.TrimSpace(getenv("TESTORAMA_RETENTION_COLD_AFTER_DAYS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return out, fmt.Errorf("retention: TESTORAMA_RETENTION_COLD_AFTER_DAYS must be a non-negative integer (0 = off), got %q", v)
		}
		out.ColdAfterSet, out.ColdAfterDays = true, n
	}
	if v := strings.TrimSpace(getenv("TESTORAMA_RETENTION_LARGE_SIZE_MB")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return out, fmt.Errorf("retention: TESTORAMA_RETENTION_LARGE_SIZE_MB must be a positive integer, got %q", v)
		}
		l.LargeSizeBytes = int64(n) << 20
	}
	if v := strings.TrimSpace(getenv("TESTORAMA_RETENTION_AUDIT_DAYS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return out, fmt.Errorf("retention: TESTORAMA_RETENTION_AUDIT_DAYS must be a positive integer, got %q", v)
		}
		out.AuditSet, out.AuditDays = true, n
	}
	return out, nil
}

// ResolveRetention combines defaults < config dir < env (spec 09) into the
// effective view (retention ladders/rules AND the byte quotas). dir may be
// nil (env-only deployment). The resolved global ladder is validated
// monotonic; per-project ladders validate the same way and may only
// SHORTEN relative to the global default (Ladder.ShortenOnly).
func ResolveRetention(env EnvLadder, dir *config.DirConfig) (RetentionView, error) {
	view := RetentionView{Global: DefaultLadder(), Projects: map[string]ProjectRetention{}, AuditDays: auth.DefaultAuditDays,
		Quota: resolveQuota(env.QuotaBytes, env.QuotaSet, dir), ColdAfterDays: defColdAfterDays}
	if dir != nil && dir.Retention != nil {
		r := dir.Retention
		if r.AttachmentsLargeDays != nil {
			view.Global.AttachmentsLargeDays = *r.AttachmentsLargeDays
		}
		if r.AttachmentsDays != nil {
			view.Global.AttachmentsDays = *r.AttachmentsDays
		}
		if r.RawPassedDays != nil {
			view.Global.RawPassedDays = *r.RawPassedDays
		}
		if r.RawFailedDays != nil {
			view.Global.RawFailedDays = *r.RawFailedDays
		}
		if r.ResultGraceDays != nil {
			view.Global.ResultGraceDays = *r.ResultGraceDays
		}
		if r.TestRunDays != nil {
			view.Global.TestRunDays = *r.TestRunDays
		}
		if r.LargeSizeMB != nil {
			view.Global.LargeSizeBytes = int64(*r.LargeSizeMB) << 20
		}
		if r.AccessGraceDays != nil {
			view.Global.AccessGraceDays = *r.AccessGraceDays
		}
		if r.AuditDays != nil {
			view.AuditDays = *r.AuditDays
		}
		if r.ColdAfterDays != nil {
			view.ColdAfterDays = int(*r.ColdAfterDays)
		}
	}
	// Env wins per-key (coarse switches; spec 09 precedence).
	e := env.Ladder
	if e.AttachmentsLargeDays != 0 {
		view.Global.AttachmentsLargeDays = e.AttachmentsLargeDays
	}
	if e.AttachmentsDays != 0 {
		view.Global.AttachmentsDays = e.AttachmentsDays
	}
	if e.RawPassedDays != 0 {
		view.Global.RawPassedDays = e.RawPassedDays
	}
	if e.RawFailedDays != 0 {
		view.Global.RawFailedDays = e.RawFailedDays
	}
	if e.ResultGraceDays != 0 {
		view.Global.ResultGraceDays = e.ResultGraceDays
	}
	if e.TestRunDays != 0 {
		view.Global.TestRunDays = e.TestRunDays
	}
	if e.LargeSizeBytes != 0 {
		view.Global.LargeSizeBytes = e.LargeSizeBytes
	}
	// The env's grace knob WINS set-or-not (0 = off is an effective
	// value, not "unset" — AccessGraceSet is the tie-breaker; the config
	// delta's scenario: retention.yaml 30, env 0 → the age-only ladder).
	if env.AccessGraceSet {
		view.Global.AccessGraceDays = env.AccessGraceDays
	}
	if env.AuditSet {
		view.AuditDays = env.AuditDays
	}
	if env.ColdAfterSet {
		view.ColdAfterDays = env.ColdAfterDays
	}
	if view.ColdAfterDays < 0 {
		return view, fmt.Errorf("retention: cold_after_days must be non-negative (0 = off), got %d", view.ColdAfterDays)
	}
	if err := view.Global.Validate(); err != nil {
		return view, err
	}
	if dir != nil {
		for id, pf := range dir.Projects {
			pr := ProjectRetention{Ladder: view.Global, Rules: nil}
			// Per-project ladder override: the project's set keys replace
			// the global values.
			if pf.Retention.AttachmentsLargeDays != nil {
				pr.Ladder.AttachmentsLargeDays = *pf.Retention.AttachmentsLargeDays
			}
			if pf.Retention.AttachmentsDays != nil {
				pr.Ladder.AttachmentsDays = *pf.Retention.AttachmentsDays
			}
			if pf.Retention.RawPassedDays != nil {
				pr.Ladder.RawPassedDays = *pf.Retention.RawPassedDays
			}
			if pf.Retention.RawFailedDays != nil {
				pr.Ladder.RawFailedDays = *pf.Retention.RawFailedDays
			}
			if pf.Retention.ResultGraceDays != nil {
				pr.Ladder.ResultGraceDays = *pf.Retention.ResultGraceDays
			}
			if pf.Retention.TestRunDays != nil {
				pr.Ladder.TestRunDays = *pf.Retention.TestRunDays
			}
			if pf.Retention.LargeSizeMB != nil {
				pr.Ladder.LargeSizeBytes = int64(*pf.Retention.LargeSizeMB) << 20
			}
			if pf.Retention.AccessGraceDays != nil {
				pr.Ladder.AccessGraceDays = *pf.Retention.AccessGraceDays
			}
			if pr.Ladder != view.Global {
				if err := pr.Ladder.Validate(); err != nil {
					return view, fmt.Errorf("retention: project %s: %w", id, err)
				}
				// Overrides only SHORTEN (A1/A6). A STALE override that now
				// extends past the org default (the org default was lowered
				// after the project file was written) does NOT halt the org —
				// the fix-first ruling: CLAMP the project to the org default
				// for this resolution with a loud warning (the house self-heal
				// precedent: stale custom:<id> tokens vanish, never 500), and
				// gc/quota continue for every other project. The warning
				// re-emits per resolution until the file is fixed — loud on
				// purpose.
				if violations := pr.Ladder.ShortenOnly(view.Global); len(violations) > 0 {
					slog.Warn("retention: stale project override extends past the org default — clamped to the org default",
						"project", id, "violations", strings.Join(violations, ", "))
					pr = ProjectRetention{Ladder: view.Global} // the ORG DEFAULT, whole: ladder and rules both
					view.Projects[id] = pr
					continue // nothing else from this project file applies this run
				}
			}
			for _, rf := range pf.Attachments.Rules {
				days := 0
				if rf.PurgeAfterDays != nil {
					days = *rf.PurgeAfterDays
				}
				rule, err := ParseRule(rf.Pattern, rf.Keep, days, pr.Ladder.AttachmentsDays)
				if err != nil {
					return view, fmt.Errorf("retention: project %s: %w", id, err)
				}
				pr.Rules = append(pr.Rules, rule)
			}
			view.Projects[id] = pr
		}
	}
	return view, nil
}

// msPerDay is the fixed day-to-ms conversion the purge walk uses (ages are
// compared in unix-ms).
const msPerDay = int64(24 * time.Hour / time.Millisecond)

// daysBefore returns the unix-ms cutoff n days before nowMs.
func daysBefore(nowMs int64, days int) int64 {
	return nowMs - int64(days)*msPerDay
}
