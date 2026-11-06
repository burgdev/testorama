package main

// rpc.go — the wire surface of the junit plugin: initialize
// negotiation, format.describe/detect/convert, health, shutdown and
// cancel (all through plugins/wire; see docs/reference/plugin-protocol.md).

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/burgdev/testorama/plugins/wire"
)

const (
	formatID   = "junit"
	formatName = "JUnit XML"
	// detectConfidence: the testsuites/testsuite root probe is decisive
	// for JUnit dialects but can collide with other XML test formats;
	// 0.9 leaves room for a more specific plugin to win a claim.
	detectConfidence = 0.9
)

// detectParams mirrors the format.detect wire shape.
type detectParams struct {
	Format       string `json:"format"`
	Path         string `json:"path"`
	MaxReadBytes int64  `json:"maxReadBytes"`
}

// convertParams mirrors the format.convert wire shape.
type convertParams struct {
	Format     string `json:"format"`
	Path       string `json:"path"`
	ScratchDir string `json:"scratchDir"`
}

// newServer wires the dispatch table. cancelled carries the host's
// cancel notification into the in-flight convert.
func newServer(cancelled *cancelFlag) *wire.Server {
	var mu sync.Mutex // guards the in-flight convert request id
	current := int64(0)

	srv := &wire.Server{
		Plugin: wire.Plugin{
			ID:           "testorama.junit",
			Name:         "Testorama JUnit XML format",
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
			prog := func(done, total int) {
				mu.Lock()
				id := current
				mu.Unlock()
				if id != 0 && !cancelled.get() {
					pct := 0
					if total > 0 {
						pct = done * 100 / total
					}
					srv.Progress(id, fmt.Sprintf("converted %d/%d files", done, total), pct)
				}
			}
			return convert(p, cancelled.get, prog)
		},
	}
	srv.Notifications = map[string]wire.NotifHandler{
		"cancel": func(json.RawMessage) bool {
			cancelled.set() // in-flight convert aborts at the next check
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
		"priority": 100,
		"hints":    []string{"*.xml with testsuites or testsuite root (Ant/JUnit4/5, Surefire, pytest, Jest, Cypress dialects)"},
	}
}

// detect implements format.detect over a file or directory path.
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
		ok, derr := probeJUnitFile(p.Path, p.MaxReadBytes)
		if derr != nil {
			return map[string]any{"detected": false, "confidence": 0, "detail": derr.Error()}, nil
		}
		return verdict(ok), nil
	}
	// Directory: walk *.xml until one proves JUnit-shaped (bounded).
	found := false
	_ = filepath.WalkDir(p.Path, func(path string, d os.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".xml") {
			return nil
		}
		ok, perr := probeJUnitFile(path, p.MaxReadBytes)
		if perr != nil {
			return nil // unreadable candidates are skipped, not fatal
		}
		if ok {
			found = true
		}
		return nil
	})
	return verdict(found), nil
}

func verdict(ok bool) map[string]any {
	if !ok {
		return map[string]any{"detected": false, "confidence": 0}
	}
	return map[string]any{"detected": true, "confidence": detectConfidence}
}
