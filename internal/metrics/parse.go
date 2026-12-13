package metrics

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"strconv"
	"strings"
)

// Parse limits: one attachment's point set is bounded so a hostile or
// accidental huge CSV cannot fan the extraction pass into memory exhaustion
// (attachments are already size-capped at upload; this bounds the parse
// product). Exceeding the cap is a strict error: the attachment is skipped
// whole, never half-landed.
const MaxPointsPerAttachment = 100_000

// Carrier names the detected carrier of an attachment ("" = not a metric
// carrier; extraction skips those silently).
type Carrier string

const (
	CarrierLongCSV Carrier = "long-csv"
	CarrierWideCSV Carrier = "wide-csv"
	CarrierJSON    Carrier = "json"
)

// DetectAndParse resolves an attachment to points under the project's
// toggle mode. ok=false (nil points, nil error) means "not a metric
// carrier" — the common case, silently skipped. An error means "a declared
// or detected carrier that failed to parse" — strict errors are logged by
// the caller and the attachment stays a normal attachment; the upload is
// never failed.
func DetectAndParse(name string, declaredMime string, content []byte, mode Mode) (points []Point, carrier Carrier, err error) {
	switch {
	case DeclaredWideCSV(declaredMime):
		pts, perr := ParseWideCSV(content)
		return pts, CarrierWideCSV, perr
	case DeclaredJSON(declaredMime):
		pts, perr := ParseJSONEnvelope(content)
		return pts, CarrierJSON, perr
	}
	// Undeclared content: JSON envelopes auto-shape in `auto` mode only
	// (strict mode demands the declared marker for the shape-based
	// carriers — checked FIRST because a JSON object's first line can carry
	// commas and would otherwise trip the cheap CSV filter); long CSV
	// auto-detects via the reserved header (unambiguous by construction —
	// the header IS the declaration).
	if mode == ModeAuto && looksLikeJSON(content) {
		if pts, ok, perr := ParseJSONEnvelopeAuto(content); ok || perr != nil {
			return pts, CarrierJSON, perr
		}
	}
	if looksLikeCSV(content) {
		pts, matched, perr := ParseLongCSV(content)
		if !matched {
			return nil, "", nil
		}
		return pts, CarrierLongCSV, perr
	}
	return nil, "", nil
}

// looksLikeCSV reports whether the content plausibly starts a CSV table
// (first non-BOM, non-empty line with a comma). Cheap negative filter
// before the header check.
func looksLikeCSV(content []byte) bool {
	b := stripBOM(content)
	for len(b) > 0 {
		line, rest, _ := bytes.Cut(b, []byte("\n"))
		if len(bytes.TrimSpace(line)) > 0 {
			return bytes.ContainsRune(line, ',')
		}
		b = rest
	}
	return false
}

func looksLikeJSON(content []byte) bool {
	t := bytes.TrimSpace(stripBOM(content))
	return len(t) > 0 && (t[0] == '{' || t[0] == '[')
}

func stripBOM(b []byte) []byte {
	return bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
}

// newCSVReader builds the shared CSV reader (variable field count — the
// header fixes the arity, rows are validated against it by the parsers).
func newCSVReader(content []byte) (*csv.Reader, *bytes.Buffer) {
	buf := bytes.NewBuffer(stripBOM(content))
	r := csv.NewReader(buf)
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	return r, buf
}

// ParseLongCSV parses the long format: reserved header `metric,value` as
// the first two cells; optional `unit`, `t` and arbitrary dim columns.
// matched=false means the header is not the reserved one (not a carrier).
// Errors are strict: any malformed row fails the whole attachment.
func ParseLongCSV(content []byte) (points []Point, matched bool, err error) {
	r, _ := newCSVReader(content)
	header, err := r.Read()
	if err != nil || len(header) < 2 {
		return nil, false, nil
	}
	if strings.TrimSpace(header[0]) != "metric" || strings.TrimSpace(header[1]) != "value" {
		return nil, false, nil
	}
	unitCol, tCol := -1, -1
	dimCols := map[int]string{}
	for i, cell := range header[2:] {
		col := i + 2
		switch strings.TrimSpace(cell) {
		case "unit":
			unitCol = col
		case "t":
			tCol = col
		case "metric", "value":
			return nil, true, fmt.Errorf("long csv: duplicate reserved column %q", cell)
		default:
			dimCols[col] = strings.TrimSpace(cell)
		}
	}
	rowNo := 1
	for {
		rec, rerr := r.Read()
		if rerr != nil {
			break // io.EOF terminates the table
		}
		rowNo++
		if len(rec) == 0 || (len(rec) == 1 && rec[0] == "") {
			continue // blank line
		}
		if len(rec) < 2 {
			return nil, true, fmt.Errorf("long csv: row %d: need at least metric,value cells", rowNo)
		}
		if len(rec) > len(header) {
			return nil, true, fmt.Errorf("long csv: row %d: %d cells exceed the header's %d", rowNo, len(rec), len(header))
		}
		name := strings.TrimSpace(rec[0])
		if name == "" {
			return nil, true, fmt.Errorf("long csv: row %d: empty metric name", rowNo)
		}
		rawVal := strings.TrimSpace(rec[1])
		if rawVal == "" {
			return nil, true, fmt.Errorf("long csv: row %d: metric %q has an empty value", rowNo, name)
		}
		p, perr := typedValue(name, rawVal, "")
		if perr != nil {
			return nil, true, fmt.Errorf("long csv: row %d: %w", rowNo, perr)
		}
		if unitCol >= 0 && unitCol < len(rec) {
			p.Unit = strings.TrimSpace(rec[unitCol])
		}
		if tCol >= 0 && tCol < len(rec) && strings.TrimSpace(rec[tCol]) != "" {
			t, terr := strconv.ParseFloat(strings.TrimSpace(rec[tCol]), 64)
			if terr != nil {
				return nil, true, fmt.Errorf("long csv: row %d: bad t %q: %w", rowNo, rec[tCol], terr)
			}
			p.OffsetSec = t
			// A row carrying a t value is a point of a dense series and
			// prunes with its blob — the same posture as the wide-CSV and
			// JSON-points equivalents (review F9 consistency). Rows without
			// a t value are forever-lived scalars.
			p.Dense = true
		}
		for col, key := range dimCols {
			if col < len(rec) && strings.TrimSpace(rec[col]) != "" {
				if p.Dims == nil {
					p.Dims = map[string]string{}
				}
				p.Dims[key] = strings.TrimSpace(rec[col])
			}
		}
		points = append(points, p)
		if len(points) > MaxPointsPerAttachment {
			return nil, true, fmt.Errorf("long csv: exceeds %d points", MaxPointsPerAttachment)
		}
	}
	if len(points) == 0 {
		return nil, true, fmt.Errorf("long csv: reserved header with no data rows")
	}
	return points, true, nil
}

// ParseWideCSV parses the declared wide format (text/csv+metrics): first
// column must be exactly `t`, every further column is a metric name that
// fans out to one series per column. Units cannot be expressed in the wide
// header (documented); use the long format or a JSON envelope for units.
func ParseWideCSV(content []byte) ([]Point, error) {
	r, _ := newCSVReader(content)
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("wide csv: empty content")
	}
	if len(header) < 2 {
		return nil, fmt.Errorf("wide csv: need a t column and at least one metric column")
	}
	if strings.TrimSpace(header[0]) != "t" {
		return nil, fmt.Errorf("wide csv: first column must be t (got %q)", header[0])
	}
	names := make([]string, len(header)-1)
	for i, cell := range header[1:] {
		n := strings.TrimSpace(cell)
		if n == "" {
			return nil, fmt.Errorf("wide csv: empty metric column at position %d", i+2)
		}
		names[i] = n
	}
	var points []Point
	rowNo := 1
	for {
		rec, rerr := r.Read()
		if rerr != nil {
			break
		}
		rowNo++
		if len(rec) == 0 || (len(rec) == 1 && rec[0] == "") {
			continue
		}
		if len(rec) < 2 {
			return nil, fmt.Errorf("wide csv: row %d: need t + value cells", rowNo)
		}
		if len(rec) > len(header) {
			return nil, fmt.Errorf("wide csv: row %d: %d cells exceed the header's %d", rowNo, len(rec), len(header))
		}
		t, terr := strconv.ParseFloat(strings.TrimSpace(rec[0]), 64)
		if terr != nil {
			return nil, fmt.Errorf("wide csv: row %d: bad t %q: %w", rowNo, rec[0], terr)
		}
		for i, name := range names {
			cellIdx := i + 1
			if cellIdx >= len(rec) {
				break
			}
			rawVal := strings.TrimSpace(rec[cellIdx])
			if rawVal == "" {
				continue // sparse column: no point at this t
			}
			p, perr := typedValue(name, rawVal, "")
			if perr != nil {
				return nil, fmt.Errorf("wide csv: row %d, column %q: %w", rowNo, name, perr)
			}
			p.OffsetSec = t
			p.Dense = true
			points = append(points, p)
		}
		if len(points) > MaxPointsPerAttachment {
			return nil, fmt.Errorf("wide csv: exceeds %d points", MaxPointsPerAttachment)
		}
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("wide csv: header with no data rows")
	}
	return points, nil
}

// jsonEnvelope is the wire shape of one JSON-envelope metric. Exactly one
// of value/points carries the payload; dims annotate points; plot is
// accepted (chart hints travel with tests; v2) and ignored by slice-1
// storage.
type jsonEnvelope struct {
	Metric string            `json:"metric"`
	Unit   string            `json:"unit"`
	Type   string            `json:"type"`
	Value  json.RawMessage   `json:"value"`
	Points []jsonPoint       `json:"points"`
	Dims   map[string]string `json:"dims"`
	Plot   string            `json:"plot"`
}

type jsonPoint struct {
	T     *float64          `json:"t"`
	Value json.RawMessage   `json:"value"`
	Dims  map[string]string `json:"dims"`
}

// envelopeKeys is the closed key set of the envelope shape; auto-detection
// (auto mode) requires every key to be known — a random JSON object that
// happens to carry metric+value plus foreign keys is NOT an envelope
// (strict carrier detection; a mis-sniff is a permanent phantom series in a
// forever table).
var envelopeKeys = map[string]bool{
	"metric": true, "unit": true, "type": true, "value": true,
	"points": true, "dims": true, "plot": true,
}

// ParseJSONEnvelope parses one envelope or a top-level array of envelopes
// (the DECLARED carrier — application/json+metrics): strict, every failure
// is an error.
func ParseJSONEnvelope(content []byte) ([]Point, error) {
	pts, _, err := parseJSONEnvelope(content, false)
	if err != nil {
		return nil, err
	}
	return pts, nil
}

// ParseJSONEnvelopeAuto is the AUTO-mode gate: the document must match the
// exact envelope shape (see envelopeShapeOK); a non-match is silently not a
// carrier (ok=false, err=nil), a shape match that fails to convert is an
// error like on the declared path.
func ParseJSONEnvelopeAuto(content []byte) ([]Point, bool, error) {
	return parseJSONEnvelope(content, true)
}

// parseJSONEnvelope converts the document; auto switches the non-carrier
// outcomes from errors to silent skips.
func parseJSONEnvelope(content []byte, auto bool) ([]Point, bool, error) {
	var doc any
	if jerr := json.Unmarshal(stripBOM(content), &doc); jerr != nil {
		if auto {
			return nil, false, nil
		}
		return nil, true, fmt.Errorf("json envelope: invalid json: %w", jerr)
	}
	raw := rawObjects(doc)
	if raw == nil {
		if auto {
			return nil, false, nil
		}
		return nil, true, fmt.Errorf("json envelope: document is not an object or array of objects")
	}
	if auto {
		for _, obj := range raw {
			if !envelopeShapeOK(obj) {
				return nil, false, nil
			}
		}
	}
	var points []Point
	for oi, obj := range raw {
		pts, perr := envelopePoints(obj)
		if perr != nil {
			return nil, true, fmt.Errorf("json envelope[%d]: %w", oi, perr)
		}
		points = append(points, pts...)
	}
	if len(points) == 0 {
		return nil, true, fmt.Errorf("json envelope: no points")
	}
	if len(points) > MaxPointsPerAttachment {
		return nil, true, fmt.Errorf("json envelope: exceeds %d points", MaxPointsPerAttachment)
	}
	return points, true, nil
}

// rawObjects normalizes {…} and [ {…}, … ] documents to raw object maps;
// nil means "not envelope-shaped at all".
func rawObjects(doc any) []map[string]json.RawMessage {
	switch v := doc.(type) {
	case map[string]any:
		return []map[string]json.RawMessage{marshalObject(v)}
	case []any:
		var out []map[string]json.RawMessage
		for _, el := range v {
			m, ok := el.(map[string]any)
			if !ok {
				return nil
			}
			out = append(out, marshalObject(m))
		}
		return out
	}
	return nil
}

func marshalObject(m map[string]any) map[string]json.RawMessage {
	obj := make(map[string]json.RawMessage, len(m))
	for k, val := range m {
		raw, _ := json.Marshal(val)
		obj[k] = raw
	}
	return obj
}

// envelopeShapeOK implements the exact-shape gate: metric + (value|points)
// present, exactly one payload key, every key known.
func envelopeShapeOK(obj map[string]json.RawMessage) bool {
	if _, ok := obj["metric"]; !ok {
		return false
	}
	_, hasValue := obj["value"]
	_, hasPoints := obj["points"]
	if hasValue == hasPoints { // neither (no payload) or both (ambiguous)
		return false
	}
	for k := range obj {
		if !envelopeKeys[k] {
			return false
		}
	}
	return true
}

// envelopePoints converts one decoded envelope object to points.
func envelopePoints(obj map[string]json.RawMessage) ([]Point, error) {
	if !envelopeShapeOK(obj) {
		return nil, fmt.Errorf("not a metric envelope (need metric + exactly one of value|points, known keys only)")
	}
	var env jsonEnvelope
	if err := unmarshalObject(obj, &env); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(env.Metric)
	if name == "" {
		return nil, fmt.Errorf("empty metric name")
	}
	declared := ValueType(strings.TrimSpace(strings.ToLower(env.Type)))
	var points []Point
	if env.Value != nil {
		p, err := envelopeValue(name, env.Unit, declared, env.Value, env.Dims)
		if err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	for pi, jp := range env.Points {
		if jp.Value == nil {
			return nil, fmt.Errorf("point %d: missing value", pi)
		}
		p, err := envelopeValue(name, env.Unit, declared, jp.Value, mergeDims(env.Dims, jp.Dims))
		if err != nil {
			return nil, fmt.Errorf("point %d: %w", pi, err)
		}
		if jp.T != nil {
			p.OffsetSec = *jp.T
		}
		p.Dense = true
		points = append(points, p)
	}
	return points, nil
}

// envelopeValue types one JSON payload value: JSON numbers are numbers,
// strings auto-type (number literal → number, state literal → state, else
// categorical), booleans are states. A declared type is honored and must
// be compatible.
func envelopeValue(name, unit string, declared ValueType, raw json.RawMessage, dims map[string]string) (Point, error) {
	p := Point{Name: name, Unit: strings.TrimSpace(unit), Dims: dims}
	var docVal any
	if err := json.Unmarshal(raw, &docVal); err != nil {
		return p, fmt.Errorf("metric %q: bad value %s", name, raw)
	}
	switch v := docVal.(type) {
	case float64:
		if declared == TypeCategorical {
			return p, fmt.Errorf("metric %q: declared categorical but value is a number", name)
		}
		if declared == TypeState {
			return p, fmt.Errorf("metric %q: declared state but value is a number (use on/off/true/false)", name)
		}
		p.Type, p.ValueNum, p.ValueStr = TypeNumber, v, strconv.FormatFloat(v, 'g', -1, 64)
	case bool:
		if declared != "" && declared != TypeState {
			return p, fmt.Errorf("metric %q: declared %s but value is a boolean", name, declared)
		}
		num := 0.0
		s := "false"
		if v {
			num, s = 1.0, "true"
		}
		p.Type, p.ValueNum, p.ValueStr = TypeState, num, s
	case string:
		p, err := typedValue(name, v, declared)
		// typedValue builds a fresh point — restore the envelope context
		// (unit, dims) the typed value does not know about.
		p.Unit = strings.TrimSpace(unit)
		p.Dims = dims
		return p, err
	default:
		return p, fmt.Errorf("metric %q: value must be a number, string or boolean", name)
	}
	return p, nil
}

func unmarshalObject(obj map[string]json.RawMessage, into any) error {
	b, err := json.Marshal(obj)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, into)
}

func mergeDims(base, overlay map[string]string) map[string]string {
	if len(base) == 0 && len(overlay) == 0 {
		return nil
	}
	out := maps.Clone(base)
	if out == nil {
		out = make(map[string]string, len(overlay))
	}
	for k, v := range overlay {
		out[k] = v
	}
	return out
}

// stateValues maps state literals to their numeric encoding (timelines
// plot 0/1 lanes).
var stateValues = map[string]float64{
	"on": 1, "true": 1,
	"off": 0, "false": 0,
}

// typedValue types one raw cell/string: numeric literal → number, state
// literal → state, anything else → categorical. declared (an envelope's
// type field) is honored when present and must be compatible.
func typedValue(name, raw string, declared ValueType) (Point, error) {
	raw = strings.TrimSpace(raw)
	p := Point{Name: name}
	if declared != "" && declared != TypeNumber && declared != TypeState && declared != TypeCategorical {
		return p, fmt.Errorf("metric %q: unknown type %q", name, declared)
	}
	if declared != "" {
		p.Type = declared
	} else if f, err := strconv.ParseFloat(raw, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
		p.Type, p.ValueNum, p.ValueStr = TypeNumber, f, raw
		return p, nil
	} else if v, ok := stateValues[strings.ToLower(raw)]; ok {
		p.Type, p.ValueNum, p.ValueStr = TypeState, v, strings.ToLower(raw)
		return p, nil
	} else {
		p.Type, p.ValueStr = TypeCategorical, raw
		return p, nil
	}
	switch declared {
	case TypeNumber:
		f, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return p, fmt.Errorf("metric %q: %q is not a finite number", name, raw)
		}
		p.ValueNum, p.ValueStr = f, raw
	case TypeState:
		v, ok := stateValues[strings.ToLower(raw)]
		if !ok {
			return p, fmt.Errorf("metric %q: %q is not a state literal (on|off|true|false)", name, raw)
		}
		p.ValueNum, p.ValueStr = v, strings.ToLower(raw)
	default:
		p.ValueStr = raw
	}
	return p, nil
}
