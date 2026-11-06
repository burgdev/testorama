package main

// metadata.go — per-node metadata extraction (ported from the oracle's
// metadata.ts): the JUnit extension's node TYPE (CONTAINER / TEST /
// CONTAINER_AND_TEST), core tags, source identities (core
// directory/file sources; the Java extension's class/method/
// classpath-resource/package sources with file positions), the
// infrastructure block (core + java fields), and result details
// (reason + the Java throwable's trace).

import (
	"encoding/json"
	"strings"
)

// nodeType returns the JUnit extension's declared node type from the
// LAST core metadata block's <type> ("" when undeclared — the
// container-vs-test decision then falls back to children presence).
func nodeType(n *reportNode) string {
	var last string
	for _, e := range n.Info {
		if e.Namespace != nsCore || e.Name != "metadata" {
			continue
		}
		for _, t := range e.kids("type", nsJUnit) {
			last = strings.TrimSpace(t.Text.String())
		}
	}
	return last
}

// label is one allure label.
type label struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// sourceDetails extracts one source element's identity + labels.
func sourceDetails(src *element) (identity string, labels []label) {
	switch {
	case src.Namespace == nsCore && (src.Name == "directorySource" || src.Name == "fileSource"):
		identity = src.attr("path")
		if identity != "" {
			labels = append(labels, label{Name: "path", Value: identity})
		}
	case src.Namespace == nsJava && (src.Name == "classSource" || src.Name == "methodSource"):
		className := src.attr("className")
		identity = className
		if className != "" {
			labels = append(labels, label{Name: "testClass", Value: className})
			if dot := strings.LastIndex(className, "."); dot != -1 {
				labels = append(labels, label{Name: "package", Value: className[:dot]})
			}
		}
		if src.Name == "methodSource" {
			if mn := src.attr("methodName"); mn != "" {
				labels = append(labels, label{Name: "testMethod", Value: mn})
				prefix := ""
				if className != "" {
					prefix = className + "."
				}
				identity = prefix + mn + "(" + src.attr("methodParameterTypes") + ")"
			}
		}
	case src.Namespace == nsJava && src.Name == "classpathResourceSource":
		identity = src.attr("resourceName")
		if identity != "" {
			labels = append(labels, label{Name: "path", Value: identity})
		}
	case src.Namespace == nsJava && src.Name == "packageSource":
		identity = src.attr("name")
		if identity != "" {
			labels = append(labels, label{Name: "package", Value: identity})
		}
	}
	if identity != "" {
		positions := src.kids("filePosition", src.Namespace)
		if len(positions) > 0 {
			pos := positions[0]
			for _, name := range []string{"line", "column"} {
				if v := pos.attr(name); v != "" {
					labels = append(labels, label{Name: name, Value: v})
					identity += ":" + v
				}
			}
		}
	}
	return identity, labels
}

// nodeMetadata collects tags + source labels along one node PATH
// (ancestors included), deduped, plus the deepest source identity.
func nodeMetadata(path []*reportNode) (sourceIdentity string, labels []label) {
	for _, n := range path {
		for _, e := range n.Info {
			if e.Namespace != nsCore {
				continue
			}
			switch e.Name {
			case "metadata":
				for _, tags := range e.kids("tags", nsCore) {
					for _, tag := range tags.kids("tag", nsCore) {
						labels = append(labels, label{Name: "tag", Value: strings.TrimSpace(tag.Text.String())})
					}
				}
			case "sources":
				for _, src := range e.Children {
					id, ls := sourceDetails(src)
					labels = append(labels, ls...)
					if id != "" {
						sourceIdentity = id
					}
				}
			}
		}
	}
	seen := map[string]bool{}
	dedup := labels[:0]
	for _, l := range labels {
		key := l.Name + "\x00" + l.Value
		if l.Value == "" || seen[key] {
			continue
		}
		seen[key] = true
		dedup = append(dedup, l)
	}
	return sourceIdentity, dedup
}

// infrastructureLabels maps the core infrastructure block + the Java
// extension's fields to labels.
func infrastructureLabels(root *element) []label {
	coreNames := map[string]string{
		"hostName":        "host",
		"userName":        "user",
		"operatingSystem": "os",
		"cpuCores":        "cpuCores",
	}
	javaNames := map[string]bool{"javaVersion": true, "fileEncoding": true}
	var out []label
	for _, infra := range root.kids("infrastructure", nsCore) {
		for _, f := range infra.Children {
			var name string
			switch {
			case f.Namespace == nsCore:
				name = coreNames[f.Name]
			case f.Namespace == nsJava && (javaNames[f.Name] || f.Name == "heapSize"):
				name = f.Name
			}
			if name == "" {
				continue
			}
			value := strings.TrimSpace(f.Text.String())
			if f.Name == "heapSize" {
				value = f.attr("max")
			}
			if value == "" {
				continue
			}
			out = append(out, label{Name: name, Value: value})
		}
	}
	return out
}

// details carries the failure surface of one result element.
type details struct {
	Message string
	Trace   string
}

// resultDetails extracts reason + java throwable (message = reason, or
// the throwable's first line, or its type attribute; trace = the
// throwable text).
func resultDetails(res *element) details {
	var d details
	if res == nil {
		return d
	}
	var throwable *element
	for _, t := range res.kids("throwable", nsJava) {
		throwable = t
		break
	}
	if throwable != nil {
		d.Trace = strings.TrimSpace(throwable.Text.String())
	}
	var reason *element
	for _, r := range res.kids("reason", nsCore) {
		reason = r
		break
	}
	if reason != nil {
		d.Message = strings.TrimSpace(reason.Text.String())
	}
	if d.Message == "" && d.Trace != "" {
		first, _, _ := strings.Cut(d.Trace, "\n")
		d.Message = strings.TrimSpace(first)
	}
	if d.Message == "" && throwable != nil {
		d.Message = throwable.attr("type")
	}
	return d
}

// suiteLabels derives parentSuite/suite/subSuite labels from ancestor
// names (the oracle's mapping: 1 ancestor → suite; 2+ → parentSuite,
// suite, subSuite joined).
func suiteLabels(ancestors []*reportNode) []label {
	names := make([]string, len(ancestors))
	for i, a := range ancestors {
		names[i] = a.Name
	}
	switch len(names) {
	case 0:
		return nil
	case 1:
		return []label{{Name: "suite", Value: names[0]}}
	case 2:
		return []label{
			{Name: "parentSuite", Value: names[0]},
			{Name: "suite", Value: names[1]},
		}
	default:
		return []label{
			{Name: "parentSuite", Value: names[0]},
			{Name: "suite", Value: names[1]},
			{Name: "subSuite", Value: strings.Join(names[2:], " > ")},
		}
	}
}

// fullNameFor renders the oracle's fullName: a JSON array of the
// source identity (when present) and the node-name path.
func fullNameFor(sourceIdentity string, names []string) string {
	parts := names
	if sourceIdentity != "" {
		parts = append([]string{sourceIdentity}, names...)
	}
	raw, _ := json.Marshal(parts)
	return string(raw)
}
