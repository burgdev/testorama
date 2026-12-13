package metrics

import (
	"reflect"
	"testing"
)

func TestParseLongCSVDetected(t *testing.T) {
	content := []byte("metric,value,unit,t,device\n" +
		"boot_ms,1234,ms,,SN-1\n" +
		"wifi_connected,true,,,SN-1\n" +
		"screen_theme,dark,,,SN-1\n" +
		"soc_temp,41.5,C,1.5,SN-1\n")
	pts, matched, err := ParseLongCSV(content)
	if err != nil || !matched {
		t.Fatalf("parse: matched=%v err=%v", matched, err)
	}
	if len(pts) != 4 {
		t.Fatalf("want 4 points, got %d", len(pts))
	}
	want := []struct {
		name  string
		typ   ValueType
		num   float64
		str   string
		unit  string
		dense bool
	}{
		{"boot_ms", TypeNumber, 1234, "1234", "ms", false},
		{"wifi_connected", TypeState, 1, "true", "", false},
		{"screen_theme", TypeCategorical, 0, "dark", "", false},
		{"soc_temp", TypeNumber, 41.5, "41.5", "C", true},
	}
	for i, w := range want {
		p := pts[i]
		if p.Name != w.name || p.Type != w.typ || p.ValueStr != w.str || p.Unit != w.unit {
			t.Errorf("point %d = %+v, want name=%s type=%s str=%s unit=%s", i, p, w.name, w.typ, w.str, w.unit)
		}
		if w.typ != TypeCategorical && p.ValueNum != w.num {
			t.Errorf("point %d value = %v, want %v", i, p.ValueNum, w.num)
		}
		if p.Dims["device"] != "SN-1" {
			t.Errorf("point %d dims = %v, want device=SN-1", i, p.Dims)
		}
		if p.Dense != w.dense {
			t.Errorf("point %d dense = %v, want %v (rows without t are forever scalars; rows carrying t are dense series samples)", i, p.Dense, w.dense)
		}
	}
	if pts[3].OffsetSec != 1.5 {
		t.Errorf("t offset = %v, want 1.5", pts[3].OffsetSec)
	}
}

func TestParseLongCSVNotDetectedWithoutReservedHeader(t *testing.T) {
	// Structurally identical to a wide table but WITHOUT the declared
	// marker: never auto-detected (wide headers are ambiguous).
	content := []byte("t,battery_v\n0,3.9\n")
	pts, matched, err := ParseLongCSV(content)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if matched || pts != nil {
		t.Fatalf("not a long carrier: matched=%v pts=%v", matched, pts)
	}
}

func TestParseLongCSVMalformed(t *testing.T) {
	cases := map[string][]byte{
		"empty value":         []byte("metric,value\nboot_ms,\n"),
		"empty metric name":   []byte("metric,value\n,1234\n"),
		"row too short":       []byte("metric,value\nboot_ms\n"),
		"row too long":        []byte("metric,value\nboot_ms,1,extra\n"),
		"header no rows":      []byte("metric,value,unit\n"),
		"bad t":               []byte("metric,value,t\nboot_ms,1,later\n"),
		"dup reserved column": []byte("metric,value,value\nboot_ms,1,2\n"),
	}
	for name, content := range cases {
		if _, _, err := ParseLongCSV(content); err == nil {
			t.Errorf("%s: expected strict error, got nil", name)
		}
	}
}

func TestParseWideCSVDeclared(t *testing.T) {
	content := []byte("t,battery_v,rssi_dbm,radio_on\n" +
		"0,3.9,-42,true\n" +
		"0.5,3.88,-44,true\n" +
		"1,,-45,false\n") // sparse battery_v at t=1
	pts, err := ParseWideCSV(content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	// fan-out: 2 rows battery_v + 3 rows rssi + 3 rows radio_on = 8 points
	if len(pts) != 8 {
		t.Fatalf("want 8 fanned-out points, got %d", len(pts))
	}
	byName := map[string][]Point{}
	for _, p := range pts {
		byName[p.Name] = append(byName[p.Name], p)
		if !p.Dense {
			t.Errorf("wide CSV points must be dense")
		}
		if p.Unit != "" {
			t.Errorf("wide CSV carries no units, got %q", p.Unit)
		}
	}
	if len(byName["battery_v"]) != 2 || len(byName["rssi_dbm"]) != 3 {
		t.Fatalf("fan-out counts wrong: %+v", byName)
	}
	if byName["rssi_dbm"][0].ValueNum != -42 || byName["rssi_dbm"][0].Type != TypeNumber {
		t.Errorf("rssi point 0 wrong: %+v", byName["rssi_dbm"][0])
	}
	if byName["radio_on"][2].Type != TypeState || byName["radio_on"][2].ValueNum != 0 {
		t.Errorf("radio point 2 wrong: %+v", byName["radio_on"][2])
	}
	// offsets in seconds
	if byName["battery_v"][1].OffsetSec != 0.5 {
		t.Errorf("offset = %v, want 0.5", byName["battery_v"][1].OffsetSec)
	}
}

func TestParseWideCSVMalformed(t *testing.T) {
	cases := map[string][]byte{
		"no t column":    []byte("ts,battery_v\n0,3.9\n"),
		"only t column":  []byte("t\n0\n"),
		"empty content":  []byte(""),
		"header only":    []byte("t,battery_v\n"),
		"bad t value":    []byte("t,battery_v\nzero,3.9\n"),
		"row too short":  []byte("t,battery_v\n0\n"),
		"empty col name": []byte("t,\n0,1\n"),
	}
	for name, content := range cases {
		if _, err := ParseWideCSV(content); err == nil {
			t.Errorf("%s: expected strict error, got nil", name)
		}
	}
}

func TestParseJSONEnvelopeScalarAndPoints(t *testing.T) {
	content := []byte(`[
		{"metric":"boot_ms","value":1234,"unit":"ms","dims":{"device":"SN-1"},"type":"number"},
		{"metric":"power_mode","value":"on"},
		{"metric":"battery","unit":"V","dims":{"cell":"1"},"points":[
			{"t":0,"value":3.9},
			{"t":0.5,"value":3.88,"dims":{"cell":"2"}}
		]}
	]`)
	pts, err := ParseJSONEnvelope(content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(pts) != 4 {
		t.Fatalf("want 4 points, got %d", len(pts))
	}
	boot := pts[0]
	if boot.Name != "boot_ms" || boot.Unit != "ms" || boot.ValueNum != 1234 || boot.Type != TypeNumber {
		t.Errorf("boot point: %+v", boot)
	}
	if boot.Dims["device"] != "SN-1" || boot.Dense {
		t.Errorf("boot dims/dense: %+v", boot)
	}
	power := pts[1]
	if power.Type != TypeState || power.ValueNum != 1 || power.ValueStr != "on" {
		t.Errorf("power point: %+v", power)
	}
	b0, b1 := pts[2], pts[3]
	if !b0.Dense || b0.OffsetSec != 0 || b0.Unit != "V" {
		t.Errorf("battery p0: %+v", b0)
	}
	if b1.Dims["cell"] != "2" || b1.Dims[""] != "" || len(b1.Dims) != 1 {
		// point dims merge over envelope dims: cell overridden to 2
		t.Errorf("battery p1 dims: %+v", b1.Dims)
	}
}

func TestParseJSONEnvelopeAutoShapeGate(t *testing.T) {
	// Exact shape: auto-detected.
	ok := []byte(`{"metric":"boot_ms","value":900,"unit":"ms"}`)
	pts, matched, err := ParseJSONEnvelopeAuto(ok)
	if err != nil || !matched || len(pts) != 1 {
		t.Fatalf("auto match failed: matched=%v err=%v", matched, err)
	}
	// Foreign key: NOT an envelope (a random JSON body happens to carry
	// metric+value) — silently not a carrier, never a mis-sniff.
	foreign := []byte(`{"metric":"boot","value":1,"query":"coffee","results":[1,2]}`)
	pts, matched, err = ParseJSONEnvelopeAuto(foreign)
	if err != nil || matched || pts != nil {
		t.Fatalf("foreign keys must not auto-match: matched=%v err=%v", matched, err)
	}
	// No payload key: not an envelope.
	noPayload := []byte(`{"metric":"boot_ms","unit":"ms"}`)
	if _, matched, _ := ParseJSONEnvelopeAuto(noPayload); matched {
		t.Fatalf("no-payload object must not auto-match")
	}
	// Both payloads: ambiguous, not an envelope.
	both := []byte(`{"metric":"boot_ms","value":1,"points":[{"value":1}]}`)
	if _, matched, _ := ParseJSONEnvelopeAuto(both); matched {
		t.Fatalf("ambiguous payload must not auto-match")
	}
	// Declared path still parses the exact shape (strictness is on the
	// DECLARED side too: foreign keys are an error there).
	if _, err := ParseJSONEnvelope(ok); err != nil {
		t.Fatalf("declared parse: %v", err)
	}
}

func TestParseJSONEnvelopeMalformed(t *testing.T) {
	cases := map[string][]byte{
		"invalid json":                   []byte("{not json"),
		"not an object":                  []byte("42"),
		"no points":                      []byte(`{"metric":"m","value":1,"points":[]}`), // value + empty points is ambiguous payload -> error via shape
		"bad declared":                   []byte(`{"query":"coffee"}`),
		"point no value":                 []byte(`{"metric":"m","points":[{"t":1}]}`),
		"declared number as categorical": []byte(`{"metric":"m","type":"categorical","value":3}`),
	}
	for name, content := range cases {
		if _, err := ParseJSONEnvelope(content); err == nil {
			t.Errorf("%s: expected strict error, got nil", name)
		}
	}
}

// TestFanOutEquality: a wide CSV and the equivalent long rows produce the
// same internal points (fan-out at parse is sugar only).
func TestFanOutEquality(t *testing.T) {
	wide := []byte("t,battery_v,rssi_dbm\n0,3.9,-42\n0.5,3.88,-44\n")
	wpts, err := ParseWideCSV(wide)
	if err != nil {
		t.Fatalf("wide: %v", err)
	}
	long := []byte("metric,value,t\nbattery_v,3.9,0\nbattery_v,3.88,0.5\nrssi_dbm,-42,0\nrssi_dbm,-44,0.5\n")
	lpts, matched, err := ParseLongCSV(long)
	if err != nil || !matched {
		t.Fatalf("long: %v %v", matched, err)
	}
	key := func(p Point) [4]any { return [4]any{p.Name, p.ValueNum, p.Type, p.OffsetSec} }
	wm := map[[4]any]bool{}
	for _, p := range wpts {
		wm[key(p)] = true
	}
	for _, p := range lpts {
		if !wm[key(p)] {
			t.Errorf("long point %+v has no wide counterpart", p)
		}
	}
	if len(wpts) != len(lpts) {
		t.Fatalf("fan-out size differs: wide=%d long=%d", len(wpts), len(lpts))
	}
}

// TestDetectAndParseModeGating: strict extracts declared carriers only;
// auto additionally auto-shapes JSON.
func TestDetectAndParseModeGating(t *testing.T) {
	undeclaredJSON := []byte(`{"metric":"boot_ms","value":900,"unit":"ms"}`)
	declaredWide := []byte("t,v\n0,1\n")

	if _, c, err := DetectAndParse("att.json", "application/json", undeclaredJSON, ModeStrict); err != nil || c != "" {
		t.Errorf("strict + undeclared JSON: carrier=%q err=%v (want none)", c, err)
	}
	pts, c, err := DetectAndParse("att.json", "application/json", undeclaredJSON, ModeAuto)
	if err != nil || c != CarrierJSON || len(pts) != 1 {
		t.Errorf("auto + undeclared JSON: carrier=%q pts=%d err=%v", c, len(pts), err)
	}
	if _, c, err := DetectAndParse("att.json", MIMEJSON, undeclaredJSON, ModeStrict); err != nil || c != CarrierJSON {
		t.Errorf("strict + declared JSON: carrier=%q err=%v", c, err)
	}
	if _, c, err := DetectAndParse("att.csv", "text/csv", declaredWide, ModeAuto); err != nil || c != "" {
		t.Errorf("undeclared wide CSV must never extract: carrier=%q err=%v", c, err)
	}
	if _, c, err := DetectAndParse("att.csv", MIMEWideCSV, declaredWide, ModeStrict); err != nil || c != CarrierWideCSV {
		t.Errorf("declared wide CSV: carrier=%q err=%v", c, err)
	}
	// Declared carrier that fails to parse: error (strict errors logged,
	// not fatal — the caller skips the attachment).
	if _, _, err := DetectAndParse("att.csv", MIMEWideCSV, []byte("x,y\n1,2\n"), ModeStrict); err == nil {
		t.Errorf("declared malformed carrier must error")
	}
	// Plain CSV (no reserved header) never extracts under any mode.
	plain := []byte("sku,title\nSKU-0,grinder\n")
	for _, m := range []Mode{ModeAuto, ModeStrict} {
		if _, c, err := DetectAndParse("cart.csv", "text/csv", plain, m); err != nil || c != "" {
			t.Errorf("plain csv mode=%v: carrier=%q err=%v", m, c, err)
		}
	}
}

func TestNormalizeServeMime(t *testing.T) {
	cases := map[string]string{
		"text/csv+metrics":          "text/csv",
		"application/json+metrics":  "application/json",
		"TEXT/CSV+METRICS":          "TEXT/CSV",
		"text/csv":                  "text/csv",
		"application/json":          "application/json",
		"":                          "",
		"image/png":                 "image/png",
		"text/csv+metrics; charset": "text/csv; charset", // params preserved, marker dropped
	}
	for in, want := range cases {
		if got := NormalizeServeMime(in); got != want {
			t.Errorf("NormalizeServeMime(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValueTypes(t *testing.T) {
	p, err := typedValue("m", " 12.5 ", "")
	if err != nil || p.Type != TypeNumber || p.ValueNum != 12.5 || p.ValueStr != "12.5" {
		t.Errorf("number: %+v err=%v", p, err)
	}
	p, err = typedValue("m", "FALSE", "")
	if err != nil || p.Type != TypeState || p.ValueNum != 0 || p.ValueStr != "false" {
		t.Errorf("state: %+v err=%v", p, err)
	}
	p, err = typedValue("m", "staging", "")
	if err != nil || p.Type != TypeCategorical || p.ValueStr != "staging" || p.ValueNum != 0 {
		t.Errorf("categorical: %+v err=%v", p, err)
	}
	if _, err := typedValue("m", "abc", TypeNumber); err == nil {
		t.Errorf("declared number with garbage must fail")
	}
	if _, err := typedValue("m", "maybe", TypeState); err == nil {
		t.Errorf("declared state with non-literal must fail")
	}
	if !reflect.DeepEqual(ValidMode("auto"), true) || ValidMode("nope") {
		t.Errorf("ValidMode broken")
	}
}

// TestMergeDimsNilAndOverlay pins fix-codeql-first-sweep mergeDims semantics:
// nil+nil stays nil, nil+overlay allocates, and base+overlay merges without
// mutating base.
func TestMergeDimsNilAndOverlay(t *testing.T) {
	if got := mergeDims(nil, nil); got != nil {
		t.Errorf("mergeDims(nil, nil) = %v, want nil", got)
	}
	if got := mergeDims(map[string]string{}, map[string]string{}); got != nil {
		t.Errorf("mergeDims(empty, empty) = %v, want nil", got)
	}
	onlyOverlay := mergeDims(nil, map[string]string{"a": "1"})
	if !reflect.DeepEqual(onlyOverlay, map[string]string{"a": "1"}) {
		t.Errorf("mergeDims(nil, overlay) = %v", onlyOverlay)
	}
	base := map[string]string{"a": "1", "b": "2"}
	got := mergeDims(base, map[string]string{"b": "override", "c": "3"})
	want := map[string]string{"a": "1", "b": "override", "c": "3"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mergeDims(base, overlay) = %v, want %v", got, want)
	}
	if base["b"] != "2" || len(base) != 2 {
		t.Errorf("mergeDims mutated base: %v", base)
	}
}
