package main

// apicall.go — the "allure.*" activity API (the oracle's
// parseAsAllureApiActivity + applyApiCalls): leaf activities titled
// "allure.<call>[:|=value]" carry metadata Testorama hoists onto the
// test result — name, description, labels, links, parameters,
// flaky/muted/known flags. Parsing mirrors the oracle exactly:
//
//   - the call text splits at the FIRST ':' or '=' (trimmed left part
//     is the call, the rest is the value)
//   - boolean flags parse "true"/empty as true (explicit <anything>
//     else is false — !value || value.toLowerCase() === "true")
//   - dotted calls carry a primary option (URL-decoded) and bracketed
//     secondary options ("label[sev]:v" → sev split by ',', decoded,
//     trimmed): label/link/issue/tms/parameter
//   - applications group by call type: name/flaky/muted/known take the
//     LAST value; description merges with blank lines; label/link/
//     parameter append in order

import (
	"strings"

	"github.com/klauspost/compress/zstd"
)

// apiCall is one parsed activity (oracle's AllureApiCall).
type apiCall struct {
	kind  string // name | description | precondition | expectedResult | flaky | muted | known | label | link | parameter
	value string
	// label fields
	labelName string
	// link fields
	linkName string
	linkType string
	// parameter fields
	excluded bool
	hidden   bool
	masked   bool
}

const allureAPIPrefix = "allure."

// parseAllureAPIActivity parses one leaf activity title.
func parseAllureAPIActivity(title string) (apiCall, bool) {
	if !strings.HasPrefix(title, allureAPIPrefix) {
		return apiCall{}, false
	}
	call, value := splitAPICallAndValue(title[len(allureAPIPrefix):])
	switch call {
	case "id":
		return apiCall{kind: "label", value: value, labelName: "ALLURE_ID"}, true
	case "name":
		return apiCall{kind: "name", value: value}, true
	case "description":
		return apiCall{kind: "description", value: value}, true
	case "precondition":
		return apiCall{kind: "precondition", value: value}, true
	case "expectedResult":
		return apiCall{kind: "expectedResult", value: value}, true
	case "flaky":
		return apiCall{kind: "flaky", value: parseAPIBool(value)}, true
	case "muted":
		return apiCall{kind: "muted", value: parseAPIBool(value)}, true
	case "known":
		return apiCall{kind: "known", value: parseAPIBool(value)}, true
	}
	// Complex calls: label.<name>[opts], link.<name>[opts],
	// issue.<name>[opts], tms.<name>[opts], parameter.<name>[opts].
	fn, primary, secondary := splitAPIFnAndOptions(call)
	switch fn {
	case "label":
		if primary == "" {
			return apiCall{}, false
		}
		return apiCall{kind: "label", value: value, labelName: primary}, true
	case "link":
		return apiCall{kind: "link", value: value, linkName: primary, linkType: firstOr(secondary, "")}, true
	case "issue":
		return apiCall{kind: "link", value: value, linkName: primary, linkType: "issue"}, true
	case "tms":
		return apiCall{kind: "link", value: value, linkName: primary, linkType: "tms"}, true
	case "parameter":
		if primary == "" {
			return apiCall{}, false
		}
		c := apiCall{kind: "parameter", value: value, labelName: primary}
		for _, opt := range secondary {
			switch strings.ToLower(opt) {
			case "hidden":
				c.hidden = true
			case "excluded":
				c.excluded = true
			case "masked":
				c.masked = true
			}
		}
		return c, true
	}
	return apiCall{}, false
}

// splitAPICallAndValue splits at the first ':' or '=' (min index — the
// oracle's indexOfAny).
func splitAPICallAndValue(text string) (call, value string) {
	ci, ei := strings.Index(text, ":"), strings.Index(text, "=")
	i := -1
	switch {
	case ci >= 0 && ei >= 0:
		if ci < ei {
			i = ci
		} else {
			i = ei
		}
	case ci >= 0:
		i = ci
	case ei >= 0:
		i = ei
	}
	if i == -1 {
		return text, ""
	}
	return strings.TrimSpace(text[:i]), text[i+1:]
}

// splitAPIFnAndOptions mirrors splitApiFnAndOptions: the call fn up to
// the first '.', the rest is options — a primary option up to '['
// (URL-decoded) and, when the text ends with ']', the comma-separated
// decoded secondary options inside the brackets.
func splitAPIFnAndOptions(call string) (fn, primary string, secondary []string) {
	dot := strings.Index(call, ".")
	if dot == -1 {
		p, s := parseAPIOptions(call)
		return p, "", s
	}
	fn = call[:dot]
	p, s := parseAPIOptions(call[dot+1:])
	return fn, p, s
}

func parseAPIOptions(options string) (primary string, secondary []string) {
	bracket := strings.Index(options, "[")
	if bracket == -1 {
		return unescapeAPI(options), nil
	}
	primary = unescapeAPI(options[:bracket])
	if strings.HasSuffix(options, "]") {
		for _, part := range strings.Split(options[bracket+1:len(options)-1], ",") {
			secondary = append(secondary, unescapeAPI(strings.TrimSpace(part)))
		}
	}
	return primary, secondary
}

// unescapeAPI is decodeURIComponentSafe (malformed escapes pass raw).
func unescapeAPI(s string) string {
	// %XX decoding with validation; on any malformed sequence the raw
	// string is returned whole (the oracle's try/catch).
	if !strings.Contains(s, "%") {
		return s
	}
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '%' && i+2 < len(s) {
			hi, ok1 := unhex(s[i+1])
			lo, ok2 := unhex(s[i+2])
			if ok1 && ok2 {
				b.WriteByte(hi<<4 | lo)
				i += 3
				continue
			}
			return s // malformed: whole string raw
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func unhex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}

// parseAPIBool mirrors parseBooleanApiArg: empty or "true" (any case)
// is true; anything else false.
func parseAPIBool(v string) string {
	if v == "" || strings.EqualFold(v, "true") {
		return "true"
	}
	return "false"
}

func firstOr(list []string, def string) string {
	if len(list) > 0 {
		return list[0]
	}
	return def
}

// applyAPICalls applies parsed calls to the result, grouped by type in
// first-seen type order (the oracle's applyApiCalls). precondition and
// expectedResult have no allure2 channel — dropped (README divergence).
func applyAPICalls(res *resultOut, calls []apiCall) {
	// Group preserving first-seen type order.
	var order []string
	grouped := map[string][]apiCall{}
	for _, c := range calls {
		if _, seen := grouped[c.kind]; !seen {
			order = append(order, c.kind)
		}
		grouped[c.kind] = append(grouped[c.kind], c)
	}
	boolPtr := func(s string) *bool { v := s == "true"; return &v }
	for _, kind := range order {
		g := grouped[kind]
		last := g[len(g)-1]
		switch kind {
		case "name":
			res.Name = last.value
		case "description":
			var blocks []string
			for _, c := range g {
				if c.value != "" || len(g) == 1 {
					blocks = append(blocks, c.value)
				}
			}
			res.Description = strings.Join(blocks, "\n\n")
		case "flaky":
			if res.StatusDet == nil {
				res.StatusDet = &statusDet{}
			}
			res.StatusDet.Flaky = boolPtr(last.value)
		case "muted":
			if res.StatusDet == nil {
				res.StatusDet = &statusDet{}
			}
			res.StatusDet.Muted = boolPtr(last.value)
		case "known":
			if res.StatusDet == nil {
				res.StatusDet = &statusDet{}
			}
			res.StatusDet.Known = boolPtr(last.value)
		case "label":
			for _, c := range g {
				res.Labels = append(res.Labels, labelOut{Name: c.labelName, Value: c.value})
			}
		case "link":
			for _, c := range g {
				res.Links = append(res.Links, linkOut{Name: c.linkName, URL: c.value, Type: c.linkType})
			}
		case "parameter":
			for _, c := range g {
				res.Parameters = append(res.Parameters, paramOut{
					Name: c.labelName, Value: c.value,
					Excluded: c.excluded, Hidden: c.hidden, Masked: c.masked,
				})
			}
		}
	}
}

// zstdDecompress decodes a zstd-framed payload via the compress
// dependency the host already ships (klauspost/compress).
func zstdDecompress(data []byte) ([]byte, error) {
	dec, err := zstd.NewReader(nil)
	if err != nil {
		return nil, err
	}
	defer dec.Close()
	return dec.DecodeAll(data, nil)
}
