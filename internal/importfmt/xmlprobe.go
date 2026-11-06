package importfmt

// xmlprobe.go — the JUnit XML root-element probe for TRANSPORT
// classification (single-file detection in location.go, transport
// estimation in estimate.go). The FORMAT implementation moved to
// plugins/junit (openspec add-plugin-platform); this core-side probe
// stays because the transport layer must recognize a lone JUnit XML
// document BEFORE any format (core or plugin) is asked — it answers
// "is this URL one file?", not "is this the junit format?".

import (
	"bytes"
	"encoding/xml"
)

// xmlRootElement returns the local name of the first XML start element
// in a bounded prefix. Prolog (`<?xml …?>`), BOM, comments, and DOCTYPE
// directives are tolerated; a prefix that truncates before the root
// start tag completes reports ok=false.
func xmlRootElement(prefix []byte) (string, bool) {
	dec := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(prefix, []byte("\xef\xbb\xbf"))))
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", false
		}
		if se, ok := tok.(xml.StartElement); ok {
			return se.Name.Local, true
		}
	}
}

// isJUnitRootElement matches the two JUnit dialect roots (the junit
// plugin accepts the same pair; namespace prefixes are ignored — some
// dialects declare xmlns). See plugins/junit/convert.go for the format
// implementation this transport probe hands off to.
func isJUnitRootElement(name string) bool {
	return name == "testsuites" || name == "testsuite"
}
