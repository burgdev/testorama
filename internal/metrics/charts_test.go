package metrics

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDefaultChartPrefByType(t *testing.T) {
	// number + dense series → line
	p := DefaultChartPref("battery_v", TypeNumber, false)
	if s := string(p.Option); !strings.Contains(s, `"line"`) {
		t.Errorf("number dense → line, got %s", s)
	}
	if err := walkJSONSafe(json.RawMessage(p.Option)); err != nil {
		t.Errorf("default option not JSON-safe: %v", err)
	}
	// number + scalar → gauge
	p = DefaultChartPref("boot_ms", TypeNumber, true)
	if s := string(p.Option); !strings.Contains(s, `"gauge"`) {
		t.Errorf("number scalar → gauge, got %s", s)
	}
	// state → timeline lanes (stepped line approximation)
	p = DefaultChartPref("power_mode", TypeState, true)
	if s := string(p.Option); !strings.Contains(s, `"step"`) {
		t.Errorf("state → stepped timeline, got %s", s)
	}
	// categorical → steps
	p = DefaultChartPref("theme", TypeCategorical, true)
	if s := string(p.Option); !strings.Contains(s, `"step"`) {
		t.Errorf("categorical → steps, got %s", s)
	}
}

func TestValidateChartPrefJSONSafe(t *testing.T) {
	good := []byte(`{"query":{"group_by":"env.serial_number"},"option":{"series":[{"type":"line"}]}}`)
	if err := ValidateChartPref(good); err != nil {
		t.Fatalf("good pref rejected: %v", err)
	}
	bad := map[string][]byte{
		"function string": []byte(`{"option":{"formatter":"function(p){return p}"}}`),
		"arrow fn":        []byte(`{"option":{"title":{"text":"(a,b) => a*b"}}}`),
		"eval":            []byte(`{"option":{"f":"eval(1+1)"}}`),
		"new Function":    []byte(`{"option":{"f":"new Function('x')"}}`),
		"javascript URL":  []byte(`{"option":{"url":"javascript:alert(1)"}}`),
		"proto key":       []byte(`{"option":{"__proto__":{"x":1}}}`),
		"constructor key": []byte(`{"option":{"constructor":{"x":1}}}`),
		"no option":       []byte(`{"query":{}}`),
		"bad group_by":    []byte(`{"query":{"group_by":"testRuns.total"},"option":{}}`),
		"not json":        []byte(`nope`),
	}
	for name, doc := range bad {
		if err := ValidateChartPref(doc); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

func TestValidGroupBy(t *testing.T) {
	for _, ok := range []string{"tag", "dim.cell", "env.serial_number", "label.env", "param.browser"} {
		if !ValidGroupBy(ok) {
			t.Errorf("ValidGroupBy(%q) = false", ok)
		}
	}
	for _, no := range []string{"", "tags", "dim.", "env", "metric", "name"} {
		if ValidGroupBy(no) {
			t.Errorf("ValidGroupBy(%q) = true", no)
		}
	}
}
