package metrics

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Chart preferences: per-metric {"query": {...}, "option": {...}} where
// option is an ECharts option JSON restricted to the JSON-safe subset —
// no functions (ECharts' native format allows them; stored prefs must not),
// no eval-ish strings, no prototype-polluting keys. Auto-proposed defaults
// by value type; user overrides win; invalid stored prefs fall back to the
// default at read time (validation may have evolved since the write).

// MaxPrefBytes bounds one stored preference document.
const MaxPrefBytes = 64 << 10

// ChartQuery is the query block: it drives the series API call, the option
// block renders the result. group_by is one of the point-context keys
// (dim.<k> | env.<k> | label.<name> | param.<name> | tag).
type ChartQuery struct {
	GroupBy string            `json:"group_by,omitempty"`
	Filters map[string]string `json:"filters,omitempty"`
}

// ChartPref is the stored preference document.
type ChartPref struct {
	Query  ChartQuery      `json:"query"`
	Option json.RawMessage `json:"option"`
}

// evalish matches strings that could become code at render time (ECharts
// options can smuggle callbacks as strings into template-heavy wrappers).
var evalish = regexp.MustCompile(`(?i)\bfunction\b|=>|\beval\s*\(|new\s+function\b|javascript:|\bimport\s*\(|\brequire\s*\(`)

// unsafeKeys matches object keys that overwrite JS built-ins when a stored
// JSON is spread into an option object.
var unsafeKeys = regexp.MustCompile(`^(__proto__|constructor|prototype)$`)

// ValidateChartPref checks a preference for storage: JSON-safe subset,
// bounded size, a legal group_by. Returns a descriptive error for the API
// surface.
func ValidateChartPref(pref []byte) error {
	if len(pref) > MaxPrefBytes {
		return fmt.Errorf("chart preference exceeds %d bytes", MaxPrefBytes)
	}
	var doc ChartPref
	if err := json.Unmarshal(pref, &doc); err != nil {
		return fmt.Errorf("chart preference must be {query, option} JSON: %w", err)
	}
	if len(doc.Option) == 0 {
		return fmt.Errorf("chart preference needs an option object")
	}
	if gb := strings.TrimSpace(doc.Query.GroupBy); gb != "" && !ValidGroupBy(gb) {
		return fmt.Errorf("query.group_by %q is not a point-context key (dim.<k> | env.<k> | label.<name> | param.<name> | tag)", gb)
	}
	// Option arrives as RawMessage — decode before walking so the type
	// switch sees maps/slices/strings, not bytes.
	var opt any
	if err := json.Unmarshal(doc.Option, &opt); err != nil {
		return fmt.Errorf("option must be a JSON value: %w", err)
	}
	return walkJSONSafe(opt)
}

// ValidateOptionJSON checks a raw ECharts option document against the
// JSON-safe subset every STORED-option lane enforces at save time (chart
// prefs, dashboard widget overrides - run-6): a top-level JSON object of
// finite numbers, non-eval-ish strings and no prototype-polluting keys.
// A literal null is "unset" (the raw 4 bytes round-trip an absent field)
// and passes untouched.
func ValidateOptionJSON(raw []byte) error {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil // JSON null = unset option (historically legal)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return fmt.Errorf("option must be a JSON value: %w", err)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("option must be a JSON object")
	}
	return walkJSONSafe(m)
}

// walkJSONSafe rejects anything outside the JSON-safe subset: non-finite
// numbers, eval-ish strings and prototype-polluting keys.
func walkJSONSafe(v any) error {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if unsafeKeys.MatchString(k) {
				return fmt.Errorf("key %q is not allowed", k)
			}
			if err := walkJSONSafe(val); err != nil {
				return err
			}
		}
	case []any:
		for _, el := range t {
			if err := walkJSONSafe(el); err != nil {
				return err
			}
		}
	case string:
		if evalish.MatchString(t) {
			return fmt.Errorf("string %q is not JSON-safe (functions/eval-like content rejected)", truncate(t, 40))
		}
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return fmt.Errorf("non-finite numbers are not JSON-safe")
		}
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// ValidGroupBy checks one point-context group key.
func ValidGroupBy(key string) bool {
	switch {
	case key == "tag":
		return true
	case strings.HasPrefix(key, "dim.") && len(key) > 4,
		strings.HasPrefix(key, "env.") && len(key) > 4,
		strings.HasPrefix(key, "label.") && len(key) > 6,
		strings.HasPrefix(key, "param.") && len(key) > 6:
		return true
	}
	return false
}

// DefaultChartPref auto-proposes the ECharts option by value type and
// shape: number+series → line; number scalar (one value per run, e.g.
// boot_ms) → gauge over the run summary stats; state → timeline lanes
// (a stepped line over the 0/1 encoding — proper lanes arrive with the
// plot page); categorical → steps.
func DefaultChartPref(name string, typ ValueType, scalar bool) ChartPref {
	q := ChartQuery{}
	var option map[string]any
	switch {
	case typ == TypeNumber && !scalar:
		option = map[string]any{
			"tooltip": map[string]any{"trigger": "axis"},
			"xAxis":   map[string]any{"type": "time"},
			"yAxis":   map[string]any{"type": "value", "name": name},
			"series":  []any{map[string]any{"type": "line", "name": name, "encode": map[string]any{"x": "time", "y": "value"}, "symbol": "none"}},
		}
	case typ == TypeNumber && scalar:
		option = map[string]any{
			"series": []any{map[string]any{
				"type": "gauge", "name": name,
				"detail": map[string]any{"formatter": "{value}"},
				"data":   []any{map[string]any{"name": name}},
			}},
		}
	case typ == TypeState:
		// Timeline lanes approximation: stepped line over on/off == 1/0.
		option = map[string]any{
			"tooltip": map[string]any{"trigger": "axis"},
			"xAxis":   map[string]any{"type": "time"},
			"yAxis":   map[string]any{"type": "category", "data": []any{"off", "on"}},
			"series":  []any{map[string]any{"type": "line", "name": name, "step": "end", "symbol": "none"}},
		}
	default: // categorical
		option = map[string]any{
			"tooltip": map[string]any{"trigger": "axis"},
			"xAxis":   map[string]any{"type": "time"},
			"yAxis":   map[string]any{"type": "category"},
			"series":  []any{map[string]any{"type": "line", "name": name, "step": "middle", "symbol": "none"}},
		}
	}
	opt, _ := json.Marshal(option)
	return ChartPref{Query: q, Option: opt}
}
