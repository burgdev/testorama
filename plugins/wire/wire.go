// Package wire is a minimal, stdlib-only JSON-RPC-over-stdio helper for
// Testorama's FIRST-PARTY plugin processes (plugins/junit, plugins/otr).
//
// It deliberately imports NOTHING from internal/ — a plugin speaks only
// the PUBLIC wire contract (docs/reference/plugin-protocol.md), and the
// same ~150 lines are re-implementable in any language (the non-Go
// example in the docs proves it). Third-party plugin authors are free
// to copy this file or write their own.
package wire

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

// MaxLine mirrors the host's 64 MiB wire cap.
const MaxLine = 64 << 20

// Frame is one decoded JSON-RPC frame (request, response or notification).
type Frame struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int64          `json:"id"` // nil ⇒ notification
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// Handler answers one request, receiving the request id (progress
// notifications carry it) and the raw params. Returning an error sends
// a JSON-RPC error response with code -32001 (plugin-level failure).
type Handler func(id int64, params json.RawMessage) (any, error)

// NotifHandler handles one host→plugin notification. A "shutdown"
// handler that returns true stops the Serve loop.
type NotifHandler func(params json.RawMessage) (stop bool)

// Plugin carries the identity a plugin answers initialize with.
type Plugin struct {
	ID           string
	Name         string
	Version      string
	Capabilities []string
	// APIMax is the highest plugin API version the plugin implements
	// ("1.1.0"); the negotiate helper clamps it against the host's
	// proposal (the version law: answer what you WILL speak, within
	// both ranges).
	APIMax string
}

// Server is the stdio JSON-RPC serve loop.
type Server struct {
	Plugin Plugin
	// Requests maps method → handler (initialize handled by Serve).
	Requests map[string]Handler
	// Notifications maps method → handler (shutdown handled by Serve).
	Notifications map[string]NotifHandler
	// OnInitialize runs after a successful handshake (config delivery
	// is a host→plugin notification arriving right after initialized).
	OnInitialize func()

	out *bufio.Writer
	mu  sync.Mutex
}

// Serve runs the loop over stdio until shutdown (or EOF). Exits 0.
func (s *Server) Serve() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 256<<10), MaxLine)
	s.out = bufio.NewWriter(os.Stdout)
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		var f Frame
		if err := json.Unmarshal([]byte(line), &f); err != nil {
			fmt.Fprintf(os.Stderr, "%s: unreadable frame: %v\n", s.Plugin.ID, err)
			continue
		}
		if f.Method == "" {
			continue // stray response frame
		}
		if f.ID == nil { // notification
			if f.Method == "shutdown" {
				s.flush()
				return
			}
			if h := s.Notifications[f.Method]; h != nil {
				if h(f.Params) {
					s.flush()
					return
				}
			}
			continue
		}
		if f.Method == "initialize" {
			s.respondInit(f)
			continue
		}
		h := s.Requests[f.Method]
		if h == nil {
			s.error(f.ID, -32601, "method not found: "+f.Method)
			s.flush()
			continue
		}
		res, err := h(*f.ID, f.Params)
		if err != nil {
			s.error(f.ID, -32001, err.Error())
		} else {
			s.result(f.ID, res)
		}
		s.flush()
	}
}

// respondInit implements the version law: the answer is the highest
// implemented version clamped to the host's proposal — a 1.0.0 host
// (no apiRange, api 1.0.0) gets the 1.0.0 exact echo it expects; a
// 1.1.0 host gets 1.1.0.
func (s *Server) respondInit(f Frame) {
	var p struct {
		API      string `json:"api"`
		APIRange string `json:"apiRange"`
	}
	_ = json.Unmarshal(f.Params, &p)
	api := "1.0.0"
	if p.API != "" && versionAtLeast(p.API, s.Plugin.APIMax) && s.Plugin.APIMax != "" {
		api = s.Plugin.APIMax
	} else if s.Plugin.APIMax != "" && versionAtLeast(s.Plugin.APIMax, "1.1.0") && p.APIRange != "" && p.API >= "1.1.0" {
		api = "1.1.0"
	}
	s.result(f.ID, map[string]any{
		"plugin":       map[string]any{"id": s.Plugin.ID, "name": s.Plugin.Name, "version": s.Plugin.Version},
		"api":          api,
		"capabilities": s.Plugin.Capabilities,
	})
	s.flush()
}

// versionAtLeast compares dotted numeric prefixes lexically per part.
func versionAtLeast(a, b string) bool {
	ap := strings.Split(a, ".")
	bp := strings.Split(b, ".")
	for i := 0; i < len(ap) && i < len(bp); i++ {
		if ap[i] != bp[i] {
			return ap[i] > bp[i]
		}
	}
	return len(ap) >= len(bp)
}

// Notify sends a plugin→host notification (log, progress).
func (s *Server) Notify(method string, params any) {
	raw, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.out != nil {
		_, _ = s.out.Write(append(raw, '\n'))
		_ = s.out.Flush()
	}
}

// Progress sends one progress notification (deadline reset) for the
// in-flight request id.
func (s *Server) Progress(id int64, message string, percent int) {
	s.Notify("progress", map[string]any{"id": id, "message": message, "percent": percent})
}

// Log emits one structured log line.
func (s *Server) Log(level, message string) {
	s.Notify("log", map[string]any{"level": level, "message": message})
}

func (s *Server) result(id *int64, result any) {
	raw, _ := json.Marshal(result)
	s.write(map[string]any{"jsonrpc": "2.0", "id": *id, "result": json.RawMessage(raw)})
}

func (s *Server) error(id *int64, code int, msg string) {
	s.write(map[string]any{"jsonrpc": "2.0", "id": *id,
		"error": map[string]any{"code": code, "message": msg}})
}

func (s *Server) write(frame any) {
	raw, _ := json.Marshal(frame)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.out != nil {
		_, _ = s.out.Write(append(raw, '\n'))
	}
}

func (s *Server) flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.out != nil {
		_ = s.out.Flush()
	}
}

// RequestID extracts the id from params-adjacent state: handlers that
// need their request id for progress receive it via this helper by
// keeping the raw frame around.
func RequestID(f Frame) int64 {
	if f.ID == nil {
		return 0
	}
	return *f.ID
}

// Decode unmarshals params into v (tolerant of absent params).
func Decode(params json.RawMessage, v any) error {
	if len(params) == 0 {
		return nil
	}
	return json.Unmarshal(params, v)
}

var _ = io.EOF
