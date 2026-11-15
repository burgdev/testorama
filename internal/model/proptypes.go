// Typed dimensions (openspec add-analytics-foundations, section 1): the
// ONE type system shared by run property keys (property_keys) and label
// kinds (label_kinds.type). Types are auto-inferred on first seen and
// changeable in settings; the CONFIRMED type drives RSQL comparison
// semantics (version.major > 1, git.commit == abc1234, build.date ==
// 2026-11-08).
//
// Type enum (user law): text | int | float | semver | date | enum | commit.
//
// Inference heuristics (checked in order, first hit wins):
//   - semver: the semver grammar (prerelease/build ok)
//   - date:   ISO 8601 / RFC 3339 / yyyy-MM-dd / epoch seconds (exactly
//     10 digits) / epoch millis (exactly 13 digits) — normalized
//     to unix ms for comparison
//   - int:    -?\d+ within int64
//   - commit: all-hex, length 6-64 (git short 7, sha1 40, sha256 64),
//     EXCLUDING exact-26-char strings (the ULID body length —
//     ULIDs stay text) — BEFORE float: an all-hex non-int value is a
//     hash shape (123e45, a 40-digit numeric sha1), never a float
//   - float:  strict decimal/scientific grammar only (never the loose
//     ParseFloat forms: NaN/Inf/Infinity spellings and hex floats like
//     0x1p4 are NOT numbers — they stay text)
//   - enum:   never auto-committed — a SUGGESTION when a sample holds
//     <=EnumSuggestDistinct distinct values (the settings UI
//     surfaces it; confirming writes type=enum)
//   - text:   fallback
package model

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// PropType is the typed-dimension value type.
type PropType string

// The type vocabulary (user law).
const (
	PropTypeText   PropType = "text"
	PropTypeInt    PropType = "int"
	PropTypeFloat  PropType = "float"
	PropTypeSemver PropType = "semver"
	PropTypeDate   PropType = "date"
	PropTypeEnum   PropType = "enum"
	PropTypeCommit PropType = "commit"
)

// ValidPropType reports whether t is in the normative set.
func ValidPropType(t string) bool {
	switch PropType(t) {
	case PropTypeText, PropTypeInt, PropTypeFloat, PropTypeSemver,
		PropTypeDate, PropTypeEnum, PropTypeCommit:
		return true
	}
	return false
}

// EnumSuggestDistinct is the enum suggestion bound: a key whose sample
// holds at most this many distinct values SUGGESTS enum (never
// auto-commits — the operator confirms).
const EnumSuggestDistinct = 20

// --- scalar heuristics ---------------------------------------------------------

var (
	intRe = regexp.MustCompile(`^-?\d+$`)
	hexRe = regexp.MustCompile(`^[0-9a-fA-F]+$`)
	// floatRe is the STRICT decimal/scientific grammar: [+-]digits[.digits]
	// (or .digits) with an optional decimal exponent. Go's ParseFloat
	// alone would also accept "nan", "inf", "Infinity" and hex floats
	// ("0x1p4") — inference poisoning this grammar walls out.
	floatRe = regexp.MustCompile(`^[+-]?(\d+(\.\d+)?|\.\d+)([eE][+-]?\d+)?$`)
	// semverRe is the official grammar, anchored: major.minor.patch with
	// optional prerelease and build (semver.org #is-it-1120-or-1121).
	semverRe = regexp.MustCompile(`^v?(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
		`(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?` +
		`(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)
	// rfc3339Full covers full timestamps; dateOnly is yyyy-MM-dd. Both
	// accept the exact RFC 3339 shape (T separator, offset or Z) — the
	// Go layout parse below is the real gate, the regex is the cheap one.
	rfc3339Full = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[Tt]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:[Zz]|[+-]\d{2}:\d{2})$`)
	dateOnly    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// ParseEpochMillis recognizes the epoch forms and answers unix ms:
// exactly 10 digits = seconds, exactly 13 digits = millis.
func ParseEpochMillis(v string) (int64, bool) {
	if len(v) == 10 || len(v) == 13 {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			if len(v) == 10 {
				return n * 1000, true
			}
			return n, true
		}
	}
	return 0, false
}

// ParseDateValueMs normalizes a date-typed value to unix ms. Accepted:
// yyyy-MM-dd, RFC 3339 / ISO 8601 timestamps, epoch seconds, epoch
// millis. ok=false: not a recognized date shape.
func ParseDateValueMs(v string) (int64, bool) {
	v = strings.TrimSpace(v)
	if dateOnly.MatchString(v) {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			return t.UnixMilli(), true
		}
	}
	if rfc3339Full.MatchString(v) {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t.UnixMilli(), true
		}
	}
	if n, ok := ParseEpochMillis(v); ok {
		return n, true
	}
	return 0, false
}

// looksLikeCommit: all-hex, 6-64 chars, NOT the ULID body length (26) —
// a 26-char hex-ish string is reserved for ULIDs, which stay text.
func looksLikeCommit(v string) bool {
	if len(v) < 6 || len(v) > 64 || len(v) == 26 {
		return false
	}
	return hexRe.MatchString(v)
}

// PropNumValue is the WRITE-TIME numeric projection grammar (fable
// B3-01): a property value projects into testrun_properties.num_value
// only when it matches the strict decimal/scientific grammar AND lands
// on a finite float64 — "abc"/"12abc" stay NULL (SQLite's CAST would
// coerce them to 0/12 and silently match the wrong rows; Postgres would
// raise 22P02 and 500), and "inf"/"nan"/hex-float spellings the
// inference already walls out stay unprojected too. The stored text is
// matched verbatim — no trimming, no case folding.
func PropNumValue(value string) (float64, bool) {
	if !floatRe.MatchString(value) {
		return 0, false
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
		return 0, false // e.g. "1e999": grammar-valid, out of float64 range
	}
	return n, true
}

// PropNumProjection is the SQL column value for the numeric projection:
// the float64 under the strict grammar, nil otherwise (SQL NULL). Every
// testrun_properties write carries it — the ingest seam maintains the
// projection so the compiler never casts at query time.
func PropNumProjection(value string) any {
	if n, ok := PropNumValue(value); ok {
		return n
	}
	return nil
}

// InferPropType classifies ONE value (the scalar heuristics, first hit
// wins). Enum is never returned here — it is a sample-level suggestion
// (see SuggestEnum). Commit runs BEFORE float so all-hex non-int shapes
// (123e45, 40-digit numeric sha1s) classify as commits; NaN/Inf/hex-float
// spellings match no branch and fall to text.
func InferPropType(value string) PropType {
	v := strings.TrimSpace(value)
	if v == "" {
		return PropTypeText
	}
	if semverRe.MatchString(v) {
		return PropTypeSemver
	}
	if _, ok := ParseDateValueMs(v); ok {
		return PropTypeDate
	}
	if intRe.MatchString(v) {
		if _, err := strconv.ParseInt(v, 10, 64); err == nil {
			return PropTypeInt
		}
	}
	if looksLikeCommit(v) {
		return PropTypeCommit
	}
	if floatRe.MatchString(v) {
		// The regex already excludes the ParseFloat poison (nan/inf/hex
		// floats); ErrRange (1e999 → +Inf) still refuses here — an
		// unrepresentable number is not a float value.
		if _, err := strconv.ParseFloat(v, 64); err == nil {
			return PropTypeFloat
		}
	}
	return PropTypeText
}

// PropTypeSample is the inference basis for one key: the scan's counters
// plus the inferred type. Confidence = "seen N values, M match" — the
// settings UI shows it; the operator override wins regardless.
type PropTypeSample struct {
	Key            string
	ValuesSeen     int64
	ValuesMatching int64
	Distinct       int64
	Inferred       PropType
}

// SuggestEnum answers whether a sample's distinct-value count suggests
// enum (<=EnumSuggestDistinct). A suggestion, never an auto-commit.
func SuggestEnum(distinct int64) bool {
	return distinct > 0 && distinct <= EnumSuggestDistinct
}

// InferPropTypeSample folds values into one sample: the inferred type is
// the FIRST heuristic type over the values (text when nothing matches
// uniformly — mixed shapes stay text, the honest answer), and
// ValuesMatching counts the values matching the FINAL type — the
// confidence surface reads "seen N, M match <type>" honestly (a mixed
// sample collapsing to text carries only its text-value count).
func InferPropTypeSample(key string, values []string) PropTypeSample {
	s := PropTypeSample{Key: key, ValuesSeen: int64(len(values))}
	seen := map[string]bool{}
	types := make([]PropType, 0, len(values))
	var inferred PropType
	for _, v := range values {
		seen[v] = true
		t := InferPropType(v)
		types = append(types, t)
		if inferred == "" {
			inferred = t
		} else if t != inferred {
			inferred = PropTypeText // any disagreement collapses to text
		}
	}
	if inferred == "" {
		inferred = PropTypeText
	}
	for _, t := range types {
		if t == inferred {
			s.ValuesMatching++
		}
	}
	s.Distinct = int64(len(seen))
	s.Inferred = inferred
	return s
}

// --- named-group derivation ---------------------------------------------------

// SemverPresetPattern is the semver preset: the typed regex whose named
// int groups make `version` = 1.2.3-rc.4 queryable as version.major,
// version.minor, version.patch (the user's major.minor example falls out
// free). prerelease/build stay text (not orderable).
const SemverPresetPattern = `^(?P<major>0|[1-9]\d*)\.(?P<minor>0|[1-9]\d*)\.(?P<patch>0|[1-9]\d*)` +
	`(?:-(?P<prerelease>[0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?` +
	`(?:\+(?P<build>[0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`

// MaxDerivedGroups bounds one key's named-group count (a derivation
// regex with dozens of groups is a config bug, not a dimension).
const MaxDerivedGroups = 16

// DerivedGroup is one named group of a derivation regex: a queryable
// field `<parent>.<name>` with its own type.
type DerivedGroup struct {
	Name string   // group name (the queryable suffix)
	Type PropType // the group's type (int/float/text/date...)
}

// DerivedFieldRegex compiles and validates a derivation regex: it must
// compile, carry 1..MaxDerivedGroups NAMED groups (numbered groups do
// not derive fields), and every named group must name a typeable scalar.
// Duplicate group names are rejected by Go's regexp compile already.
func DerivedFieldRegex(pattern string) (*regexp.Regexp, []DerivedGroup, error) {
	if pattern == "" {
		return nil, nil, nil
	}
	if len(pattern) > MilestoneKeyPatternMax {
		return nil, nil, errPropType("regex longer than %d chars", MilestoneKeyPatternMax)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, nil, errPropType("regex does not compile: %v", err)
	}
	names := re.SubexpNames()
	groups := make([]DerivedGroup, 0, len(names))
	for _, name := range names {
		if name == "" {
			continue // numbered group / whole match
		}
		if !ValidDerivedGroupName(name) {
			return nil, nil, errPropType("group name %q is not a valid derived-field name", name)
		}
		groups = append(groups, DerivedGroup{Name: name})
	}
	if len(groups) == 0 {
		return nil, nil, errPropType("regex has no named groups (use (?P<name>...) to derive fields)")
	}
	if len(groups) > MaxDerivedGroups {
		return nil, nil, errPropType("regex derives %d groups (max %d)", len(groups), MaxDerivedGroups)
	}
	return re, groups, nil
}

// ValidDerivedGroupName: the derived key is `<parent>.<name>` — same
// identifier shape as a property key segment.
func ValidDerivedGroupName(name string) bool {
	if name == "" || len(name) > 128 {
		return false
	}
	for _, c := range name {
		if !(c == '-' || c == '_' || (c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

// DerivedValue is one extracted group of one value.
type DerivedValue struct {
	Key   string  // parent.name
	Value string  // matched text
	Num   float64 // typed numeric projection (int/float/date-ms); ok=false for text
	NumOK bool
}

// ExtractDerivedGroups parses one value against a compiled derivation
// regex and answers the derived fields' values with their typed numeric
// projections. A non-matching value answers nil (nothing derives — the
// raw value stays queryable as the parent key).
func ExtractDerivedGroups(re *regexp.Regexp, parent string, value string) []DerivedValue {
	if re == nil || parent == "" {
		return nil
	}
	m := re.FindStringSubmatch(value)
	if m == nil {
		return nil
	}
	out := make([]DerivedValue, 0, len(re.SubexpNames()))
	for i, name := range re.SubexpNames() {
		if i == 0 || name == "" {
			continue
		}
		raw := m[i]
		if raw == "" {
			continue // group did not participate
		}
		dv := DerivedValue{Key: parent + "." + name, Value: raw}
		t := InferPropType(raw)
		switch t {
		case PropTypeInt:
			if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
				dv.Num, dv.NumOK = float64(n), true
			}
		case PropTypeFloat:
			if n, err := strconv.ParseFloat(raw, 64); err == nil {
				dv.Num, dv.NumOK = n, true
			}
		case PropTypeDate:
			if ms, ok := ParseDateValueMs(raw); ok {
				dv.Num, dv.NumOK = float64(ms), true
			}
		}
		out = append(out, dv)
	}
	return out
}

// InferDerivedGroupTypes infers one group's type from its extracted
// values (the same first-hit-collapse fold as InferPropTypeSample).
func InferDerivedGroupTypes(values []DerivedValue) PropType {
	var inferred PropType
	for _, dv := range values {
		t := InferPropType(dv.Value)
		if inferred == "" {
			inferred = t
		} else if t != inferred {
			inferred = PropTypeText
		}
	}
	if inferred == "" {
		return PropTypeText
	}
	return inferred
}

type propTypeError struct{ msg string }

func (e *propTypeError) Error() string { return e.msg }

func errPropType(format string, a ...any) error {
	return &propTypeError{msg: fmt.Sprintf(format, a...)}
}
