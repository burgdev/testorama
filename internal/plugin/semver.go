package plugin

// semver.go — minimal (re-analyzed) semantic-version parsing and range matching for the
// plugin contract (openspec: add-plugin-system, slice 1). Stdlib only: the
// negotiation gate must never grow dependencies.
//
// Grammar (deliberately small — recorded in design.md):
//
//	version  := [v] MAJOR "." MINOR "." PATCH ["-" prerelease]
//	range    := "*" | constraint { " " constraint }   // AND of all
//	constraint := ( ">=" | ">" | "<=" | "<" | "=" ) version
//	            | "^" version   // >= version, < next major
//	            | "~" version   // >= version, < next minor
//	            | MAJOR [ "." ( MINOR [ "." PATCH ] )? ] with optional x/X/*
//	              wildcards: "1" == "1.x" == ">=1.0.0 <2.0.0"
//
// Prerelease versions sort before their release (identifiers compared
// per semver 2.0.0 §11: numeric < alphanumeric). Ranges do NOT implement
// the full npm prerelease-exclusion semantics: a prerelease satisfies a
// comparator iff it satisfies it by plain ordering. Host and plugin API
// versions are plain releases, so this never bites in practice.

import (
	"fmt"
	"strconv"
	"strings"
)

// semver is one parsed semantic version.
type semver struct {
	major, minor, patch uint64
	pre                 string // raw prerelease, without the leading '-'
}

// parseSemver parses MAJOR.MINOR.PATCH[-pre] (an optional leading "v" is
// tolerated — manifests in the wild copy both shapes).
func parseSemver(s string) (semver, error) {
	raw := strings.TrimSpace(s)
	v := strings.TrimPrefix(raw, "v")
	major, rest, ok := cutUint(v, ".")
	if !ok {
		return semver{}, fmt.Errorf("not a semver (want MAJOR.MINOR.PATCH): %q", s)
	}
	minor, rest, ok := cutUint(rest, ".")
	if !ok {
		return semver{}, fmt.Errorf("not a semver (want MAJOR.MINOR.PATCH): %q", s)
	}
	patchStr, pre := rest, ""
	if i := strings.IndexByte(rest, '-'); i >= 0 {
		patchStr, pre = rest[:i], rest[i+1:]
		if pre == "" {
			return semver{}, fmt.Errorf("empty prerelease identifier in %q", s)
		}
	}
	patch, ok := parseUint(patchStr)
	if !ok || patchStr == "" {
		return semver{}, fmt.Errorf("not a semver (want MAJOR.MINOR.PATCH): %q", s)
	}
	if pre != "" {
		for _, id := range strings.Split(pre, ".") {
			if id == "" {
				return semver{}, fmt.Errorf("empty prerelease identifier in %q", s)
			}
		}
	}
	return semver{major: major, minor: minor, patch: patch, pre: pre}, nil
}

// String renders the normalized form.
func (v semver) String() string {
	if v.pre != "" {
		return fmt.Sprintf("%d.%d.%d-%s", v.major, v.minor, v.patch, v.pre)
	}
	return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch)
}

// compare orders two versions per semver 2.0.0 §11 (build metadata
// ignored, as the spec mandates).
func (v semver) compare(o semver) int {
	if c := cmpU64(v.major, o.major); c != 0 {
		return c
	}
	if c := cmpU64(v.minor, o.minor); c != 0 {
		return c
	}
	if c := cmpU64(v.patch, o.patch); c != 0 {
		return c
	}
	// No prerelease > any prerelease.
	switch {
	case v.pre == "" && o.pre == "":
		return 0
	case v.pre == "":
		return 1
	case o.pre == "":
		return -1
	}
	a, b := strings.Split(v.pre, "."), strings.Split(o.pre, ".")
	for i := 0; i < len(a) && i < len(b); i++ {
		an, aok := parseUint(a[i])
		bn, bok := parseUint(b[i])
		switch {
		case aok && bok:
			if c := cmpU64(an, bn); c != 0 {
				return c
			}
		case aok: // numeric identifiers sort lower than alphanumeric
			return -1
		case bok:
			return 1
		default:
			if c := strings.Compare(a[i], b[i]); c != 0 {
				return c
			}
		}
	}
	return cmpInt(len(a), len(b))
}

// semRange is an AND-list of comparators.
type semRange struct {
	raw  string
	cons []comparator
}

// comparator is one resolved bound: op applied to ver.
type comparator struct {
	op  string // "=" | ">=" | ">" | "<=" | "<"
	ver semver
}

// parseSemRange parses a range expression (see file comment for grammar).
func parseSemRange(s string) (semRange, error) {
	raw := strings.TrimSpace(s)
	if raw == "" {
		return semRange{}, fmt.Errorf("empty semver range")
	}
	if raw == "*" || raw == "x" || raw == "X" {
		return semRange{raw: raw}, nil
	}
	var cons []comparator
	for _, tok := range strings.Fields(raw) {
		cs, err := parseConstraint(tok)
		if err != nil {
			return semRange{}, fmt.Errorf("range %q: %w", raw, err)
		}
		cons = append(cons, cs...)
	}
	if len(cons) == 0 {
		return semRange{}, fmt.Errorf("range %q has no constraints", raw)
	}
	return semRange{raw: raw, cons: cons}, nil
}

// parseConstraint expands one token into zero or more comparators.
func parseConstraint(tok string) ([]comparator, error) {
	for _, op := range []string{">=", "<=", ">", "<", "="} {
		if strings.HasPrefix(tok, op) {
			v, err := parseSemver(strings.TrimPrefix(tok, op))
			if err != nil {
				return nil, err
			}
			return []comparator{{op: op, ver: v}}, nil
		}
	}
	switch {
	case strings.HasPrefix(tok, "^"):
		v, err := parseSemver(strings.TrimPrefix(tok, "^"))
		if err != nil {
			return nil, err
		}
		// npm semantics: ^1.y.z → <2.0.0; ^0.y.z (y>0) → <0.(y+1).0;
		// ^0.0.z → <0.0.(z+1) — 0.0.x is patch-pinned, the patch IS the
		// compat surface while the API is still moving.
		hi := semver{major: v.major + 1}
		switch {
		case v.major == 0 && v.minor == 0:
			hi = semver{major: 0, minor: 0, patch: v.patch + 1}
		case v.major == 0:
			hi = semver{major: 0, minor: v.minor + 1}
		}
		return []comparator{{op: ">=", ver: v}, {op: "<", ver: hi}}, nil
	case strings.HasPrefix(tok, "~"):
		v, err := parseSemver(strings.TrimPrefix(tok, "~"))
		if err != nil {
			return nil, err
		}
		hi := semver{major: v.major, minor: v.minor + 1}
		return []comparator{{op: ">=", ver: v}, {op: "<", ver: hi}}, nil
	}
	// Bare version or wildcard: "1.2.3" (=), "1.2.x"/"1.2"/"1"/"1.x".
	parts := strings.Split(tok, ".")
	if len(parts) > 3 {
		return nil, fmt.Errorf("constraint %q: too many components", tok)
	}
	// A wildcard truncates everything after it ("1.x.3" is malformed).
	wildAt := -1
	for i, p := range parts {
		if p == "x" || p == "X" || p == "*" {
			if wildAt != -1 {
				return nil, fmt.Errorf("constraint %q: multiple wildcards", tok)
			}
			if i != len(parts)-1 {
				return nil, fmt.Errorf("constraint %q: wildcard must be the last component", tok)
			}
			wildAt = i
		}
	}
	if wildAt == 0 {
		return nil, nil // "x"/"*" alone: no constraint
	}
	if wildAt > 0 {
		parts = parts[:wildAt]
	}
	major, err := compUint(parts[0])
	if err != nil {
		return nil, fmt.Errorf("constraint %q: %w", tok, err)
	}
	switch len(parts) {
	case 1: // "1" / "1.x"
		return []comparator{
			{op: ">=", ver: semver{major: major}},
			{op: "<", ver: semver{major: major + 1}},
		}, nil
	case 2: // "1.2" / "1.2.x"
		minor, err := compUint(parts[1])
		if err != nil {
			return nil, fmt.Errorf("constraint %q: %w", tok, err)
		}
		return []comparator{
			{op: ">=", ver: semver{major: major, minor: minor}},
			{op: "<", ver: semver{major: major, minor: minor + 1}},
		}, nil
	default: // "1.2.3" (with optional prerelease)
		v, err := parseSemver(tok)
		if err != nil {
			return nil, err
		}
		return []comparator{{op: "=", ver: v}}, nil
	}
}

// matches reports whether v satisfies every comparator.
func (r semRange) matches(v semver) bool {
	for _, c := range r.cons {
		switch c.op {
		case "=":
			if v.compare(c.ver) != 0 {
				return false
			}
		case ">=":
			if v.compare(c.ver) < 0 {
				return false
			}
		case ">":
			if v.compare(c.ver) <= 0 {
				return false
			}
		case "<=":
			if v.compare(c.ver) > 0 {
				return false
			}
		case "<":
			if v.compare(c.ver) >= 0 {
				return false
			}
		}
	}
	return true
}

// String re-renders the original expression (used in refusal errors).
func (r semRange) String() string { return r.raw }

// intersects reports whether some version satisfies BOTH ranges (the
// load-time gate: a plugin whose range merely OVERLAPS the host range
// loads; the handshake then pins the exact common version — a "=1.0.0"
// plugin runs against a 1.1.0 host speaking 1.0.0).
// Candidate-driven: every comparator bound of both ranges (plus a
// patch-step on each side of every bound) is tested against the MERGED
// comparator set. For this grammar's closed comparator form this is
// exact: a non-empty intersection must contain a bound-adjacent
// version (only = creates isolated points, and those are bounds).
func (r semRange) intersects(o semRange) bool {
	if len(r.cons) == 0 || len(o.cons) == 0 {
		return true // "*" matches everything
	}
	merged := append(append([]comparator(nil), r.cons...), o.cons...)
	var cands []semver
	addCand := func(v semver) {
		cands = append(cands, v)
		cands = append(cands, semver{major: v.major, minor: v.minor, patch: v.patch + 1, pre: v.pre})
		if v.patch > 0 || v.pre != "" {
			cands = append(cands, semver{major: v.major, minor: v.minor, patch: v.patch - 1})
		} else {
			cands = append(cands, semver{major: v.major, minor: v.minor - 1, patch: 0})
			if v.minor > 0 {
				cands = append(cands, semver{major: v.major, minor: v.minor - 1, patch: maxUint64Patch})
			}
		}
	}
	for _, c := range merged {
		if c.op == "=" {
			addCand(c.ver)
		}
	}
	for _, c := range merged {
		addCand(semver{major: c.ver.major, minor: c.ver.minor, patch: c.ver.patch})
	}
	for _, v := range cands {
		ok := true
		for _, c := range merged {
			if !satisfies(v, c) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

const maxUint64Patch = ^uint64(0)

// satisfies checks one comparator.
func satisfies(v semver, c comparator) bool {
	switch c.op {
	case "=":
		return v.compare(c.ver) == 0
	case ">=":
		return v.compare(c.ver) >= 0
	case ">":
		return v.compare(c.ver) > 0
	case "<=":
		return v.compare(c.ver) <= 0
	case "<":
		return v.compare(c.ver) < 0
	}
	return false
}

func cutUint(s, sep string) (uint64, string, bool) {
	i := strings.Index(s, sep)
	if i < 0 {
		return 0, "", false
	}
	n, ok := parseUint(s[:i])
	if !ok {
		return 0, "", false
	}
	return n, s[i+len(sep):], true
}

func parseUint(s string) (uint64, bool) {
	if s == "" {
		return 0, false
	}
	n, err := strconv.ParseUint(s, 10, 64)
	return n, err == nil
}

func compUint(s string) (uint64, error) {
	if n, ok := parseUint(s); ok {
		return n, nil
	}
	return 0, fmt.Errorf("expected a number, got %q", s)
}

// cmpU64 orders two uint64s directly — no int cast: a cast overflows
// for values ≥ 2^63 and flips the ordering (parseUint accepts the full
// uint64 range, so huge components are in-bounds input).
func cmpU64(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
