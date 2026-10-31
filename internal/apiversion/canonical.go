package apiversion

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// Canonicalize normalizes a decoded JSON value for golden comparison
// (spec 10 fixture gate):
//
//   - volatile fields (the scrub set) collapse to a placeholder,
//   - numbers normalize (1.0 → 1, 1e2 → 100, 1.50 → 1.5),
//   - object keys compare order-insensitively (encoding/json marshals
//     map keys sorted, so byte comparison after this pass is canonical).
//
// Byte comparison of raw bodies would red-flake on map order; this walk is
// the canonical form the fixture gate commits to.
func Canonicalize(v any, scrub map[string]bool) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if scrub[k] {
				out[k] = "<scrubbed:" + k + ">"
				continue
			}
			out[k] = Canonicalize(val, scrub)
		}
		return out
	case []any:
		out := make([]any, 0, len(t))
		for _, e := range t {
			out = append(out, Canonicalize(e, scrub))
		}
		return out
	case json.Number:
		return normalizeNumber(t)
	default:
		return v
	}
}

// CanonicalJSON decodes a response body with number lexemes preserved,
// canonicalizes it and re-encodes deterministically (sorted keys).
func CanonicalJSON(raw []byte, scrub map[string]bool) ([]byte, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("canonicalize: empty body")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("canonicalize: decode: %w", err)
	}
	out, err := marshalCanonical(Canonicalize(v, scrub))
	if err != nil {
		return nil, fmt.Errorf("canonicalize: encode: %w", err)
	}
	return out, nil
}

// marshalCanonical encodes without HTML escaping so scrub placeholders and
// response text stay byte-stable in the committed goldens.
func marshalCanonical(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// normalizeNumber maps a JSON number to its canonical value: integers stay
// int64 (any lexeme: 1, 1.0, 1e2 all become 1); genuine fractions keep the
// shortest round-trip float form. Large integers beyond float64 precision
// keep their lexeme untouched.
func normalizeNumber(n json.Number) any {
	s := n.String()
	if !hasFloatMark(s) {
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return i
		}
		return json.Number(s) // beyond int64: lexeme is exact
	}
	f, err := n.Float64()
	if err != nil {
		return s
	}
	if f == math.Trunc(f) && math.Abs(f) <= 1<<53 {
		return int64(f)
	}
	return json.Number(strconv.FormatFloat(f, 'g', -1, 64))
}

func hasFloatMark(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '.' || s[i] == 'e' || s[i] == 'E' {
			return true
		}
	}
	return false
}
