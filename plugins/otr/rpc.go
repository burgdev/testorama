package main

// rpc.go — the wire surface of the OTR plugin: initialize negotiation,
// format.describe/detect/convert, health, shutdown and cancel (through
// plugins/wire; see docs/reference/plugin-protocol.md).

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/burgdev/testorama/plugins/wire"
)

const (
	formatID   = "otr"
	formatName = "Open Test Reporting"
	// detectConfidence: namespace-exact matching (0.2.0) is highly
	// specific — no other common format uses these namespaces.
	detectConfidence = 0.95
)

type detectParams struct {
	Format       string `json:"format"`
	Path         string `json:"path"`
	MaxReadBytes int64  `json:"maxReadBytes"`
}

type convertParams struct {
	Format     string `json:"format"`
	Path       string `json:"path"`
	ScratchDir string `json:"scratchDir"`
}

// newServer wires the dispatch table.
func newServer(cancelled *cancelFlag) *wire.Server {
	var mu sync.Mutex // guards the in-flight convert request id
	current := int64(0)

	srv := &wire.Server{
		Plugin: wire.Plugin{
			ID:           "testorama.otr",
			Name:         "Testorama Open Test Reporting format",
			Version:      "1.0.0",
			APIMax:       "1.1.0",
			Capabilities: []string{"provider:results.format"},
		},
	}
	srv.Requests = map[string]wire.Handler{
		"health.check": func(int64, json.RawMessage) (any, error) {
			return map[string]any{"status": "ok"}, nil
		},
		"format.describe": func(int64, json.RawMessage) (any, error) {
			return map[string]any{"formats": []any{descriptor()}}, nil
		},
		"format.detect": func(_ int64, raw json.RawMessage) (any, error) {
			var p detectParams
			if err := wire.Decode(raw, &p); err != nil {
				return nil, fmt.Errorf("format.detect: bad params: %w", err)
			}
			return detect(p)
		},
		"format.convert": func(id int64, raw json.RawMessage) (any, error) {
			var p convertParams
			if err := wire.Decode(raw, &p); err != nil {
				return nil, fmt.Errorf("format.convert: bad params: %w", err)
			}
			if p.Format != formatID {
				return nil, fmt.Errorf("format.convert: unknown format %q (this plugin serves %q)", p.Format, formatID)
			}
			if p.ScratchDir == "" {
				return nil, fmt.Errorf("format.convert: scratchDir is required")
			}
			mu.Lock()
			current = id
			mu.Unlock()
			defer func() {
				mu.Lock()
				current = 0
				mu.Unlock()
			}()
			prog := func(doneNodes, total int) {
				mu.Lock()
				id := current
				mu.Unlock()
				if id != 0 && !cancelled.get() {
					srv.Progress(id, fmt.Sprintf("converted %d/%d nodes", doneNodes, total), doneNodes*100/maxIntOne(total))
				}
			}
			return convertOTR(p.Path, p.ScratchDir, cancelled.get, prog, func() {})
		},
	}
	srv.Notifications = map[string]wire.NotifHandler{
		"cancel": func(json.RawMessage) bool {
			cancelled.set()
			return false
		},
	}
	return srv
}

// descriptor is the format.describe entry.
func descriptor() map[string]any {
	return map[string]any{
		"id":       formatID,
		"name":     formatName,
		"priority": 110,
		"hints":    []string{"XML root events (event-based) or execution (hierarchical) in an opentest4j reporting 0.2.0 namespace; recognized by namespace, any prefix"},
	}
}

// detect implements format.detect: the path is a FILE (root element
// must be an OTR 0.2.0 document — exact namespace match; older schema
// versions are not supported, matching the oracle) or a DIRECTORY
// (probed per *.xml-ish file until one proves OTR).
func detect(p detectParams) (map[string]any, error) {
	if p.Format != formatID {
		return nil, fmt.Errorf("format.detect: unknown format %q", p.Format)
	}
	if p.MaxReadBytes <= 0 {
		p.MaxReadBytes = 64 << 10
	}
	fi, err := os.Stat(p.Path)
	if err != nil {
		return map[string]any{"detected": false, "confidence": 0, "detail": "path unreadable"}, nil
	}
	if !fi.IsDir() {
		return detectFile(p.Path, p.MaxReadBytes)
	}
	found := false
	_ = filepath.WalkDir(p.Path, func(path string, d os.DirEntry, err error) error {
		if err != nil || found || d.IsDir() {
			return nil
		}
		if v, _ := detectFile(path, p.MaxReadBytes); v["detected"] == true {
			found = true
		}
		return nil
	})
	return verdict(found), nil
}

// detectFile probes one file.
func detectFile(path string, maxBytes int64) (map[string]any, error) {
	f, err := os.Open(path) //nolint:gosec // path is the detect protocol input (host-staged)
	if err != nil {
		return map[string]any{"detected": false, "confidence": 0, "detail": "path unreadable"}, nil
	}
	defer func() { _ = f.Close() }()
	prefix, err := io.ReadAll(io.LimitReader(f, maxBytes))
	if err != nil {
		return map[string]any{"detected": false, "confidence": 0, "detail": err.Error()}, nil
	}
	if !looksLikeOTR(prefix) {
		return map[string]any{"detected": false, "confidence": 0}, nil
	}
	return map[string]any{"detected": true, "confidence": detectConfidence}, nil
}

// verdict renders the detect answer.
func verdict(ok bool) map[string]any {
	if !ok {
		return map[string]any{"detected": false, "confidence": 0}
	}
	return map[string]any{"detected": true, "confidence": detectConfidence}
}

// looksLikeOTR scans a bounded prefix for a root start element whose
// resolved namespace is an OTR 0.2.0 namespace. A hand-rolled tag scan
// (not the full decoder) keeps detection cheap; convert re-parses
// strictly, so a false positive costs one refused convert.
func looksLikeOTR(prefix []byte) bool {
	s := string(prefix)
	for {
		i := indexOf(s, "<")
		if i < 0 {
			return false
		}
		s = s[i:]
		if strings.HasPrefix(s, "<?") || strings.HasPrefix(s, "<!--") {
			// Skip to the closing marker.
			var end string
			if strings.HasPrefix(s, "<?") {
				end = "?>"
			} else {
				end = "-->"
			}
			j := indexOf(s, end)
			if j < 0 {
				return false
			}
			s = s[j+len(end):]
			continue
		}
		if !isNameStart(s[1]) {
			s = s[1:]
			continue
		}
		// One start tag: find its end (>, respecting quotes).
		j := 0
		inQuote := byte(0)
		for j = 1; j < len(s); j++ {
			c := s[j]
			if inQuote != 0 {
				if c == inQuote {
					inQuote = 0
				}
				continue
			}
			if c == '"' || c == '\'' {
				inQuote = c
				continue
			}
			if c == '>' {
				break
			}
		}
		if j >= len(s) {
			return false // truncated before the tag closed
		}
		tag := s[1:j]
		// Local name + xmlns mappings inside this tag.
		name := tag
		if k := indexAny(tag, " \t\r\n"); k >= 0 {
			name = tag[:k]
		}
		local := name
		if k := lastIndexByte(name, ':'); k >= 0 {
			local = name[k+1:]
		}
		if local != "events" && local != "execution" {
			return false
		}
		attrs := tag[len(name):]
		// Default xmlns?
		if ns := attrValue(attrs, "xmlns"); ns != "" {
			return ns == nsEvents || ns == nsHierarchy
		}
		// Prefixed root: resolve the prefix used on the root tag.
		prefix := ""
		if k := indexByte(name, ':'); k >= 0 {
			prefix = name[:k]
		}
		ns := attrValue(attrs, "xmlns:"+prefix)
		return ns == nsEvents || ns == nsHierarchy
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func indexAny(s, set string) int {
	for i := 0; i < len(s); i++ {
		for j := 0; j < len(set); j++ {
			if s[i] == set[j] {
				return i
			}
		}
	}
	return -1
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func lastIndexByte(s string, b byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func isNameStart(r byte) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_'
}

// maxIntOne guards percent math against a zero total.
func maxIntOne(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

// attrValue extracts one attribute's value from a raw attribute string.
func attrValue(attrs, name string) string {
	i := indexOf(attrs, name+"=")
	if i < 0 {
		return ""
	}
	rest := attrs[i+len(name)+1:]
	if len(rest) < 2 {
		return ""
	}
	q := rest[0]
	if q != '"' && q != '\'' {
		return ""
	}
	if j := indexByte(rest[1:], q); j >= 0 {
		return rest[1 : 1+j]
	}
	return ""
}
