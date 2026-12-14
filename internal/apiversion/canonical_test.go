package apiversion

import (
	"testing"
)

func TestCanonicalJSONSortedKeys(t *testing.T) {
	// Same value, different key order in the raw bytes: canonical forms
	// must be byte-identical (byte compare on raw bodies would flake).
	a, err := CanonicalJSON([]byte(`{"z":1,"a":{"y":true,"b":[2,1]}}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := CanonicalJSON([]byte(`{"a":{"b":[2,1],"y":true},"z":1}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatalf("order-sensitive compare:\n%s\n%s", a, b)
	}
	if want := `{"a":{"b":[2,1],"y":true},"z":1}`; string(a) != want {
		t.Fatalf("canonical = %s, want %s", a, want)
	}
	// Array order is semantically significant and must be preserved.
	if want := `"b":[2,1]`; !contains(string(a), want) {
		t.Fatalf("array order changed: %s", a)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

func TestCanonicalJSONNormalizesFloats(t *testing.T) {
	cases := map[string]string{
		`1.0`:                  `1`,
		`1e2`:                  `100`,
		`1.50`:                 `1.5`,
		`0.30000000000000004`:  `0.30000000000000004`,
		`-3.0`:                 `-3`,
		`12345678901234567890`: `12345678901234567890`, // beyond float64: lexeme kept
		`3`:                    `3`,
	}
	for in, want := range cases {
		got, err := CanonicalJSON([]byte(in), nil)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if string(got) != want {
			t.Errorf("normalize(%s) = %s, want %s", in, got, want)
		}
	}
}

func TestCanonicalJSONScrubs(t *testing.T) {
	scrub := map[string]bool{"id": true, "createdAt": true, "next": true}
	in := `{"id":"abc","createdAt":1730000000000,"name":"fixed","data":[{"id":"x","seq":2}],"links":{"next":"/cursor"}}`
	got, err := CanonicalJSON([]byte(in), scrub)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"createdAt":"<scrubbed:createdAt>","data":[{"id":"<scrubbed:id>","seq":2}],"id":"<scrubbed:id>","links":{"next":"<scrubbed:next>"},"name":"fixed"}`
	if string(got) != want {
		t.Fatalf("scrubbed =\n%s\nwant\n%s", got, want)
	}
}

func TestCanonicalJSONRejectsNonJSON(t *testing.T) {
	if _, err := CanonicalJSON([]byte("not json"), nil); err == nil {
		t.Fatal("non-JSON body must error, not compare clean")
	}
	if _, err := CanonicalJSON([]byte("  "), nil); err == nil {
		t.Fatal("empty body must error")
	}
}
