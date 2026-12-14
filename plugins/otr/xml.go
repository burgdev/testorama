package main

// xml.go — namespace-aware XML element tree for Open Test Reporting
// documents (schema 0.2.0). Go's encoding/xml resolves prefixes to
// URIs in Name.Space, which is exactly the oracle's namespace match:
// recognition NEVER depends on prefixes or filenames (any producer).
//
// Namespaces (0.2.0 only — older schema versions are not supported,
// matching the oracle; unknown extensions are ignored).

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	nsCore      = "https://schemas.opentest4j.org/reporting/core/0.2.0"
	nsEvents    = "https://schemas.opentest4j.org/reporting/events/0.2.0"
	nsHierarchy = "https://schemas.opentest4j.org/reporting/hierarchy/0.2.0"
	nsJava      = "https://schemas.opentest4j.org/reporting/java/0.2.0"
	nsJUnit     = "https://schemas.junit.org/open-test-reporting"
)

// element is one XML element: local name, resolved namespace URI,
// attributes, children in document order, and concatenated direct
// character data (the oracle's `text`).
type element struct {
	Name      string
	Namespace string
	Attrs     map[string]string
	Children  []*element
	Text      strings.Builder
}

// attr returns one attribute ("" when absent).
func (e *element) attr(name string) string {
	if e.Attrs == nil {
		return ""
	}
	return e.Attrs[name]
}

// kids returns the children with the given local name in the given
// namespace ("" = any namespace).
func (e *element) kids(name, namespace string) []*element {
	var out []*element
	for _, c := range e.Children {
		if c.Name == name && (namespace == "" || c.Namespace == namespace) {
			out = append(out, c)
		}
	}
	return out
}

// parseXMLTree decodes one document into its root element. DOCTYPE is
// refused (XXE posture, matching the oracle's validator gate).
func parseXMLTree(data []byte) (*element, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	var root *element
	var stack []*element
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.Directive:
			if bytes.HasPrefix(bytes.TrimSpace([]byte(string(t))), []byte("DOCTYPE")) {
				return nil, fmt.Errorf("DOCTYPE is not allowed")
			}
		case xml.StartElement:
			el := &element{Name: t.Name.Local, Namespace: t.Name.Space, Attrs: map[string]string{}}
			for _, a := range t.Attr {
				name := a.Name.Local
				if a.Name.Space != "" {
					// Qualified attribute (xml:*, xmlns:*) — keep the prefix
					// form for xmlns bookkeeping; plain attrs stay local.
					name = a.Name.Space + ":" + name
				}
				el.Attrs[name] = a.Value
			}
			if root == nil {
				root = el
			} else if n := len(stack); n > 0 {
				parent := stack[n-1]
				parent.Children = append(parent.Children, el)
			}
			stack = append(stack, el)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if n := len(stack); n > 0 {
				stack[n-1].Text.Write(t)
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("no root element")
	}
	return root, nil
}
