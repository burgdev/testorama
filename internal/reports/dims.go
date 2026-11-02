// Filtered synthesis (add-ui-refactor D6): the data-file synthesis accepts
// dimension filters (?dims=platform=android,serial=X) over the label/env/
// param vocabulary shared with the metrics series API and the Filter
// Builder, producing a FILTERED dataset for the wrapped viewer. The
// unfiltered default path is byte-identical to before — dims are applied
// as a derived view (Snapshot.Filtered), never a rewrite of the snapshot.
package reports

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// DimFilter is the parsed dimension filter. Entries carry an explicit
// vocabulary prefix (label:/param:/env:) or none — a bare key matches a
// label OR a parameter of that name (Allure's platform/serial style).
type DimFilter struct {
	labels map[string]string
	params map[string]string
	env    map[string]string
	any    map[string]string
}

// ParseDims parses ?dims= entries: key=value pairs, repeatable params and
// comma-separated lists within one param. Values containing commas use the
// repeatable form (same convention as the metrics series dims).
func ParseDims(vals []string) (DimFilter, error) {
	f := DimFilter{}
	put := func(m *map[string]string, k, v string) {
		if *m == nil {
			*m = map[string]string{}
		}
		(*m)[k] = v
	}
	for _, raw := range vals {
		for _, entry := range strings.Split(raw, ",") {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			k, v, found := strings.Cut(entry, "=")
			if !found || k == "" {
				return DimFilter{}, fmt.Errorf("dims filters are key=value pairs, got %q", entry)
			}
			switch {
			case strings.HasPrefix(k, "label:"):
				put(&f.labels, strings.TrimPrefix(k, "label:"), v)
			case strings.HasPrefix(k, "param:"):
				put(&f.params, strings.TrimPrefix(k, "param:"), v)
			case strings.HasPrefix(k, "env:"):
				put(&f.env, strings.TrimPrefix(k, "env:"), v)
			default:
				put(&f.any, k, v)
			}
		}
	}
	return f, nil
}

// Empty reports whether the filter selects everything.
func (f DimFilter) Empty() bool {
	return len(f.labels) == 0 && len(f.params) == 0 && len(f.env) == 0 && len(f.any) == 0
}

// digest derives the filtered ETag suffix: canonical (sorted, stable)
// encoding of the entries — every distinct filter set gets a distinct tag.
func (f DimFilter) digest() string {
	if f.Empty() {
		return ""
	}
	var b strings.Builder
	appendMap := func(prefix string, m map[string]string) {
		for _, k := range sortedKeys(m) {
			b.WriteString(prefix)
			b.WriteString(k)
			b.WriteByte('=')
			b.WriteString(m[k])
			b.WriteByte(';')
		}
	}
	appendMap("label:", f.labels)
	appendMap("param:", f.params)
	appendMap("env:", f.env)
	appendMap("", f.any)
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])[:16]
}

// matches reports whether one result passes the filter. env entries are
// run-level (the testRun's properties); label/param/any are per-result.
func (f DimFilter) matches(m *TestRunMeta, r *ResultRow) bool {
	for k, v := range f.env {
		if m.Prop(k) != v {
			return false
		}
	}
	for k, v := range f.labels {
		if r.Label(k) != v {
			return false
		}
	}
	if len(f.params) > 0 || len(f.any) > 0 {
		params := parseParams(r.Parameters)
		paramValue := func(name string) (string, bool) {
			for _, p := range params {
				if p.Name == name {
					return p.pvalue(), true
				}
			}
			return "", false
		}
		for k, v := range f.params {
			got, ok := paramValue(k)
			if !ok || got != v {
				return false
			}
		}
		for k, v := range f.any {
			if r.Label(k) == v {
				continue
			}
			if got, ok := paramValue(k); ok && got == v {
				continue
			}
			return false
		}
	}
	return true
}

// Filtered derives the dims-filtered view of the snapshot: the same data
// files, computed over the matching subset (attempts ride along — retries
// of matching results stay in the dataset, matching Build's selection).
// Trend/history context stays run-level (a filter narrows the run's tree,
// it does not fabricate a different history). The derived snapshot's ETag
// carries the filter digest so conditional requests for different filter
// sets never alias (a 304 is provably the same bytes for the same dims).
// The empty filter returns the receiver unchanged — the unfiltered serving
// path stays byte-identical.
func (s *Snapshot) Filtered(f DimFilter) *Snapshot {
	if f.Empty() {
		return s
	}
	out := *s
	out.Results = make([]ResultRow, 0, len(s.Results))
	for i := range s.Results {
		if f.matches(s.Meta, &s.Results[i]) {
			out.Results = append(out.Results, s.Results[i])
		}
	}
	out.Latest = nil
	out.byID = make(map[string]*ResultRow, len(out.Results))
	out.retries = map[string]int{}
	for i := range out.Results {
		r := &out.Results[i]
		out.byID[r.ID] = r
		if r.IsLatest {
			out.Latest = append(out.Latest, *r)
		} else {
			out.retries[r.CaseID]++
		}
	}
	out.etag = s.etag + "-" + f.digest()
	out.filtered = true
	return &out
}
