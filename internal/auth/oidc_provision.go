package auth

// oidc_provision.go — the just-in-time provisioning policy (openspec
// add-oidc-jit-provisioning, design §2 and §5): the operator's role map
// compiled once at boot, the claim reader, the created account's login
// and display name, and the policy the single sign-on callback runs.
// Nothing here touches the database — the store's ApplyOIDCOrgRole
// (users.go) is the one writer of the home-org role outside the admin
// routes, and CreateUserFromOIDC the one creator outside them.

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/config/cfgfile"
)

// OIDCRoleRule is one entry of the compiled role map, in the written
// order (the order IS the law: the first entry whose pattern matches
// wins, design §5).
type OIDCRoleRule struct {
	Pattern string // as written, trimmed
	Role    string
	re      *regexp.Regexp
}

// OIDCRoleMap is the compiled map; empty = the role sync is off (THE MAP
// IS THE SWITCH, design §2).
type OIDCRoleMap []OIDCRoleRule

// Patterns lists the map's patterns in order (the boot log line).
func (m OIDCRoleMap) Patterns() []string {
	out := make([]string, 0, len(m))
	for _, r := range m {
		out = append(out, r.Pattern)
	}
	return out
}

// Match returns the role of the FIRST entry whose pattern matches any of
// the values, the entry's pattern and the value that matched. `*`
// matches any run of characters including `/`, `?` one character; the
// match is anchored and case-sensitive (design §5). The value order
// does not matter; the entry order does.
func (m OIDCRoleMap) Match(values []string) (role, pattern, matched string, ok bool) {
	for _, r := range m {
		for _, v := range values {
			if r.re.MatchString(v) {
				return r.Role, r.Pattern, v, true
			}
		}
	}
	return "", "", "", false
}

// oidcPatternMaxRunes bounds one pattern; a pattern carries no `,`, no
// `=` (the entry's separators) and no control character.
const oidcPatternMaxRunes = 256

func validateOIDCRolePattern(pat string) error {
	if n := utf8.RuneCountInString(pat); n == 0 || n > oidcPatternMaxRunes {
		return fmt.Errorf("the pattern must be 1-%d characters (got %d)", oidcPatternMaxRunes, n)
	}
	for _, r := range pat {
		if r == ',' || r == '=' {
			return fmt.Errorf("the pattern must not carry %q (the entry's separators; a group name with it cannot be written)", r)
		}
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("the pattern must not carry control characters")
		}
	}
	return nil
}

// globRegexp translates one pattern to an anchored regexp: `path.Match`'s
// `*` stops at `/`, so the translation is explicit — `*` is `.*` across
// everything (`(?s)` lets `.` span newlines too), `?` is `.`, and every
// other character is literal.
func globRegexp(pat string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString(`(?s)^`)
	for _, r := range pat {
		switch r {
		case '*':
			b.WriteString(`.*`)
		case '?':
			b.WriteString(`.`)
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	b.WriteString(`$`)
	return regexp.MustCompile(b.String())
}

// ParseOIDCRoleMap compiles the operator's string (design §2's shape):
// entries separated by commas, the whitespace around an entry and
// around its `=` trimmed, `pattern=role` with the role one of OrgRoles.
// An entry without `=`, an unknown role, an empty entry (a trailing
// comma is one) and a pattern written twice are errors naming the entry
// — a malformed map fails the boot, never a sign-in.
func ParseOIDCRoleMap(raw string) (OIDCRoleMap, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return OIDCRoleMap{}, nil
	}
	entries := strings.Split(raw, ",")
	rules := make(OIDCRoleMap, 0, len(entries))
	seen := map[string]bool{}
	for i, e := range entries {
		entry := strings.TrimSpace(e)
		if entry == "" {
			return nil, fmt.Errorf("auth: oidc org role map: entry %d is empty (a trailing comma is an empty entry)", i+1)
		}
		pat, role, ok := strings.Cut(entry, "=")
		if !ok {
			return nil, fmt.Errorf("auth: oidc org role map: entry %d %q has no \"=\" (want pattern=role)", i+1, entry)
		}
		pat, role = strings.TrimSpace(pat), strings.TrimSpace(role)
		if err := validateOIDCRolePattern(pat); err != nil {
			return nil, fmt.Errorf("auth: oidc org role map: entry %d %q: %w", i+1, entry, err)
		}
		if !ValidOrgRole(role) {
			return nil, fmt.Errorf("auth: oidc org role map: entry %d %q: unknown org role %q (want one of %s)", i+1, entry, role, strings.Join(OrgRoles, "|"))
		}
		if seen[pat] {
			return nil, fmt.Errorf("auth: oidc org role map: the pattern %q is written twice (entry %d; a shadowed entry is never a silent first match)", pat, i+1)
		}
		seen[pat] = true
		rules = append(rules, OIDCRoleRule{Pattern: pat, Role: role, re: globRegexp(pat)})
	}
	return rules, nil
}

// ClaimStrings reads the values of a roles claim (design §5's shapes):
// an array of strings is the list (non-string members are skipped —
// skipping can only LOSE a match, fail-closed); one string is split on
// whitespace and commas; any other shape reads as the empty list; nil
// (a MISSING claim) is nil.
func ClaimStrings(raw any) []string {
	switch v := raw.(type) {
	case nil:
		return nil
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, it := range v {
			if s, ok := it.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case string:
		return strings.FieldsFunc(v, func(r rune) bool { return unicode.IsSpace(r) || r == ',' })
	}
	return nil
}

// ClaimPresent reports whether the claim is in the userinfo at all: an
// absent key and a JSON null are MISSING (ABSENT IS NOT EMPTY, design
// §5); an explicit `[]` or `""` is present and empty.
func ClaimPresent(raw any) bool { return raw != nil }

// OIDCDerivedRole is the map's verdict for one sign-in.
type OIDCDerivedRole struct {
	Role    string
	Via     string // "map:<pattern>" | "default"
	Matched string // the claim value that matched ("" via default)
}

// OIDCProvisioning is the compiled policy the single sign-on callback
// runs: the six keys resolved once at boot (design §2). The zero value
// is every provision off — the required-claim gate among them: it admits
// every sign-in (the configured default, `oidc_require_claim` off), never
// a restriction dropped.
type OIDCProvisioning struct {
	AutoCreate       bool
	RolesClaim       string
	Roles            OIDCRoleMap
	DefaultRole      string
	RequireClaim     string
	TakeoverExisting bool
	// GateClosed carries the required-claim gate's CLOSED verdict
	// (fix-oidc-gate-keeps-on, design §3): set by BuildOIDCProvisioning
	// ALONE, when the required value or its claim name fails the shape the
	// boot demands of it at a policy built past the validation — a
	// restriction that cannot be read refuses every sign-in, and is never
	// switched off by another key's fault. The zero value is false.
	GateClosed bool
}

// SyncOn reports whether the role map applies: the map is the switch,
// and it needs its claim (design §2).
func (p OIDCProvisioning) SyncOn() bool { return p.RolesClaim != "" && len(p.Roles) > 0 }

// EffectiveDefaultRole is the default role, viewer when unset or unknown
// (the store's own default; the boot validation refuses the unknown).
func (p OIDCProvisioning) EffectiveDefaultRole() string {
	if ValidOrgRole(p.DefaultRole) {
		return p.DefaultRole
	}
	return OrgViewer
}

// Derive reads the configured claim: nil when it is ABSENT (no role
// changes, design §5); the map's verdict over the values otherwise —
// the first matching entry's role, or the default role for an empty
// reading or no match.
func (p OIDCProvisioning) Derive(claims map[string]any) *OIDCDerivedRole {
	raw, ok := claims[p.RolesClaim]
	if !ok || raw == nil {
		return nil
	}
	values := ClaimStrings(raw)
	if role, pattern, matched, hit := p.Roles.Match(values); hit {
		return &OIDCDerivedRole{Role: role, Via: "map:" + pattern, Matched: matched}
	}
	return &OIDCDerivedRole{Role: p.EffectiveDefaultRole(), Via: "default"}
}

// Admits is the required-claim gate (design §7): with no value required
// every sign-in is admitted; otherwise the claim must carry that exact
// value — a MISSING claim refuses (the value is not in it). A CLOSED
// gate (GateClosed, the builder's verdict) refuses every sign-in before
// any read: the value or its claim name did not carry its shape.
func (p OIDCProvisioning) Admits(claims map[string]any) bool {
	if p.GateClosed {
		return false
	}
	if p.RequireClaim == "" {
		return true
	}
	for _, v := range ClaimStrings(claims[p.RolesClaim]) {
		if v == p.RequireClaim {
			return true
		}
	}
	return false
}

// GateState names the required-claim gate's verdict for the log lines:
// "off" (no value required — the default), "on" (the value gates) or
// "closed" (every sign-in is refused: a restriction that cannot be read
// refuses). The boot line carries it at every boot, so a closed gate is
// never mistaken for a healthy one.
func (p OIDCProvisioning) GateState() string {
	switch {
	case p.GateClosed:
		return "closed"
	case p.RequireClaim != "":
		return "on"
	default:
		return "off"
	}
}

// resolveOIDCGate decides the required-claim gate from its own two keys
// ALONE — never from the map's health (fix-oidc-gate-keeps-on, design
// §3): both keys trimmed at their edges, as the environment reader hands
// them to the boot; a trimmed value that is empty leaves the gate OFF,
// whatever the claim name; a claim name that fails the boot's shape
// (an empty name included — a value with nothing to read it from) or a
// value that fails its shape CLOSES the gate; otherwise it is ON. The
// verdict is decided ONCE here, on the map's error path as on its
// success path (ONE LAW), with the boot's own validators, and is never
// read again on the sign-in path.
func resolveOIDCGate(rolesClaim, requireClaim string) (claim, value string, closed bool) {
	claim, value = strings.TrimSpace(rolesClaim), strings.TrimSpace(requireClaim)
	if value == "" {
		return claim, "", false
	}
	if cfgfile.ValidateOIDCRolesClaim(claim) != nil || cfgfile.ValidateOIDCRequireClaim(value) != nil {
		return claim, value, true
	}
	return claim, value, false
}

// BuildOIDCProvisioning resolves the six keys into the policy; the map
// is parsed here, once, so a malformed string fails the boot that calls
// this (the config validator) and is never parsed on the sign-in path.
// On the map's error the returned policy is the FALLBACK (design §3,
// fix-oidc-gate-keeps-on): provisioning OFF — no creation, no role sync,
// no take-over — and the gate's own verdict beside the error, so an
// embedder that skipped the boot validation never finds a restriction
// switched off by the map's fault. The error still names the entry, for
// the boot line.
func BuildOIDCProvisioning(autoCreate bool, rolesClaim, orgRoleMap, defaultRole, requireClaim string, takeoverExisting bool) (OIDCProvisioning, error) {
	claim, value, closed := resolveOIDCGate(rolesClaim, requireClaim)
	pol := OIDCProvisioning{RolesClaim: claim, RequireClaim: value, GateClosed: closed}
	rules, err := ParseOIDCRoleMap(orgRoleMap)
	if err != nil {
		return pol, err
	}
	pol.AutoCreate, pol.Roles = autoCreate, rules
	pol.DefaultRole, pol.TakeoverExisting = strings.TrimSpace(defaultRole), takeoverExisting
	return pol, nil
}

// OIDCLoginHandle derives a created account's login (design §4): the
// preferred_username claim trimmed and lowercased when it is a login
// handle; else the email's local part under the same rule (Zitadel's
// preferred_username is often email-shaped); "" when neither is — no
// account.
func OIDCLoginHandle(preferredUsername, email string) string {
	if l := strings.ToLower(strings.TrimSpace(preferredUsername)); validateLogin(l) == nil {
		return l
	}
	local := strings.SplitN(strings.TrimSpace(email), "@", 2)[0]
	if l := strings.ToLower(local); validateLogin(l) == nil {
		return l
	}
	return ""
}

// OIDCDisplayNameMaxRunes bounds a created account's display name
// (design §4, D7): the first self-service write into users.display_name
// — the userinfo body may be 1 MiB. The count is runes: the house's own
// 128 counts an identifier's bytes, and a name is prose.
const OIDCDisplayNameMaxRunes = 128

// OIDCDisplayName prepares the display name of a created account: the
// name claim trimmed, cut at OIDCDisplayNameMaxRunes runes; blank → the
// login handle.
func OIDCDisplayName(name, login string) string {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > OIDCDisplayNameMaxRunes {
		name = strings.TrimSpace(string([]rune(name)[:OIDCDisplayNameMaxRunes]))
	}
	if name == "" {
		return login
	}
	return name
}
