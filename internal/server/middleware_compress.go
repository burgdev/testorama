// Wire compression (openspec change fix-b5-quick, B5-05 — the Block 5
// judgment's must): the server shipped NO compression anywhere — 1.15MB
// raw entry (~331KB gzipped), 2.9MB report opens, 150-161KiB defect-tree
// JSON per refresh, all identity on the wire (block-5-evidence §2.6,
// PROBE-FINDING 5-5). One middleware negotiates gzip over the whole
// handler tree: API JSON, the UI shell's static assets, the report
// viewer's documents.
//
// Scope law (the judgment's named set):
//
//   - GET only. POST/PUT/DELETE responses stay identity: every
//     token-mint route is a POST (login, PAT mint, key mint, OIDC
//     claim), so the BREACH class (a compression oracle next to a
//     minted secret) is excluded STRUCTURALLY, before any path list.
//     Small API acks lose nothing; the heavy surfaces are all GETs.
//   - Path exclusions (belt under the method gate): the /files byte
//     plane and run-artifact bodies (stored bytes ship in their stored
//     encoding, opaque to the server), the SSE events route, and the
//     auth/token plane in case a future GET lands there.
//   - Content-type allowlist at write time: JSON, text/*, JavaScript,
//     SVG. Anything else (event-stream, png, zip, octet-stream) is
//     identity even on an eligible path — this is what actually keeps
//     SSE frame flushing out of the compressor.
//   - 1KiB threshold: sub-threshold bodies stay identity (CPU and
//     framing overhead would exceed the saving); the decision buffers
//     at most threshold bytes before committing.
//   - Vary: Accept-Encoding rides every eligible response — identity
//     ones too — so the immutable /assets cache never mixes encodings.
//   - Flush-aware: a handler Flush before the threshold commits the
//     response as identity (SSE-shaped handlers never see a compressor
//     in front of their frames).
//
// Brotli is DEFERRED (recorded in the change's proposal): no stdlib
// implementation, and the dependency needs go.mod ownership this lane
// does not hold.
package server

import (
	"compress/gzip"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// compressThreshold is the smallest body worth coding: below it the
// gzip header/trailer (≈23B) plus CPU outweigh the saving on typical
// JSON envelopes.
const compressThreshold = 1024

// compressResponses wraps the handler tree with gzip negotiation.
// Mounted in Handler() OUTERMOST of the core plane (inside the error
// and security-header middleware) so every plane — API, UI shell, report
// viewer — shares one compressor; the path classifier sees through the
// org URL seam exactly like apiPlane does.
func (s *Server) compressResponses(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !s.compressiblePath(r.URL.Path) {
			h.ServeHTTP(w, r)
			return
		}
		// The wrapper engages on every eligible GET, even without
		// Accept-Encoding: an identity-served response still carries
		// Vary: Accept-Encoding, or a shared cache could mix encodings
		// across clients.
		cw := &compressWriter{w: w, forceIdentity: !acceptsGzip(r)}
		defer cw.close()
		h.ServeHTTP(cw, r)
	})
}

// acceptsGzip parses Accept-Encoding with q-values: "gzip", "gzip,
// deflate", "*;q=0.5" accept; "deflate" or "gzip;q=0" do not. The
// pathological "gzip;q=0, *;q=1" override is not honored (no browser
// emits it; the conservative failure is identity, never a broken
// negotiation).
func acceptsGzip(r *http.Request) bool {
	ae := r.Header.Get("Accept-Encoding")
	if ae == "" {
		return false
	}
	for _, part := range strings.Split(ae, ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		q := 1.0
		if p := strings.TrimSpace(params); strings.HasPrefix(p, "q=") {
			if v, err := strconv.ParseFloat(strings.TrimPrefix(p, "q="), 64); err == nil {
				q = v
			}
		}
		if (strings.TrimSpace(coding) == "gzip" || strings.TrimSpace(coding) == "*") && q > 0 {
			return true
		}
	}
	return false
}

// compressiblePath classifies a RAW request path (org seam stripped like
// apiPlane): the byte planes and the secret-bearing plane are excluded
// outright; everything else is eligible pending the content-type gate.
func (s *Server) compressiblePath(p string) bool {
	if _, rest, ok := s.orgRoutes.pathLabel(p); ok {
		p = rest
	}
	switch {
	case p == "/files" || strings.HasPrefix(p, "/files/"):
		return false // stored bytes: stored encoding, opaque
	case strings.Contains(p, "/artifacts/"):
		return false // run-artifact BODY routes (the list stays eligible)
	case p == "/api/v1/events" || strings.HasPrefix(p, "/api/v1/events/"):
		return false // SSE: frames must flush uncompressed
	case strings.HasPrefix(p, "/api/v1/auth/"):
		return false // login/sessions/OIDC: the token plane (BREACH belt)
	case p == "/api/v1/me/tokens" || strings.HasPrefix(p, "/api/v1/me/tokens/"):
		return false // PAT mint
	case p == "/api/v1/admin/keys" || strings.HasPrefix(p, "/api/v1/admin/keys/"):
		return false // ingest-key mint
	}
	return true
}

// compressibleContentType is the write-time gate: only textual wire
// types code. The event-stream and binary types fail here even on an
// eligible path.
func compressibleContentType(ct string) bool {
	ct = strings.ToLower(ct)
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = ct[:i]
	}
	ct = strings.TrimSpace(ct)
	if ct == "" {
		return false
	}
	// the event-stream never compresses (review note): the text/* pass
	// below would otherwise admit a future SSE route before its first
	// flush — the path exclusion protects the one route today, this
	// makes the gate itself honest
	if ct == "text/event-stream" {
		return false
	}
	switch {
	case strings.HasPrefix(ct, "text/"):
		return true
	case strings.Contains(ct, "json"), strings.Contains(ct, "javascript"):
		return true
	case ct == "image/svg+xml":
		return true
	}
	return false
}

// compressWriter buffers up to compressThreshold bytes, then commits:
// gzip when the content type is eligible and no coding is already set,
// identity otherwise (and permanently on early Flush). Once committed,
// writes stream through the chosen lane; the deferred close() finishes
// either shape.
type compressWriter struct {
	w             http.ResponseWriter
	status        int  // recorded WriteHeader code (0 = not called → 200)
	forceIdentity bool // client sent no usable Accept-Encoding
	buf           []byte
	gz            *gzip.Writer // non-nil once compressing
	started       bool         // the underlying header has been written
}

func (c *compressWriter) Header() http.Header { return c.w.Header() }

// WriteHeader records the status; the actual header write waits for the
// body decision (first Write, early Flush, or close). Bodyless statuses
// (1xx/204/304) commit identity immediately — there is nothing to code.
func (c *compressWriter) WriteHeader(code int) {
	if c.started {
		return // net/http law: the second call is ignored
	}
	c.status = code
	if code < 200 || code == http.StatusNoContent || code == http.StatusNotModified {
		c.commitIdentity()
	}
}

func (c *compressWriter) Write(p []byte) (int, error) {
	if c.gz != nil {
		return c.gz.Write(p)
	}
	if c.started {
		return c.w.Write(p)
	}
	c.buf = append(c.buf, p...)
	if len(c.buf) < compressThreshold {
		return len(p), nil
	}
	c.decide() // always commits; the threshold was crossed
	buf := c.buf
	c.buf = nil
	// The io.Writer contract is per-CALL: success reports len(p) — the
	// bytes THIS write was handed — never the buffered total. Reporting
	// the combined length made io.Copy see n > len(p) and abort with
	// errInvalidWrite, silently truncating chunked identity streams
	// (the scale audit's 82 MB attachment delivered 32,784 bytes;
	// openspec scale-audit-generator evidence F7).
	if c.gz != nil {
		if _, err := c.gz.Write(buf); err != nil {
			return 0, err
		}
		return len(p), nil
	}
	if _, err := c.w.Write(buf); err != nil { //nolint:gosec // G705: buf holds the handler's own response bytes buffered below the threshold, passed on byte for byte (the identity commit: never re-typed, the handler's Content-Type stands) (fix-lint-gosec, R-LG-8)
		return 0, err
	}
	return len(p), nil
}

// Flush passes a handler flush through: before the threshold it commits
// identity (never start a compressor in front of frame flushing), after
// it drains the gzip buffer first.
func (c *compressWriter) Flush() {
	if c.gz != nil {
		_ = c.gz.Flush()
	} else if !c.started {
		c.commitIdentity()
		if len(c.buf) > 0 {
			_, _ = c.w.Write(c.buf)
			c.buf = nil
		}
	}
	if f, ok := c.w.(http.Flusher); ok {
		f.Flush()
	}
}

// close finishes the response: gzip trailer (the writer returns to the
// pool — Reset after Close is legal), or the identity emit of a
// sub-threshold body.
func (c *compressWriter) close() {
	if c.gz != nil {
		gz := c.gz
		c.gz = nil
		_ = gz.Close()
		gzPool.Put(gz)
		return
	}
	if !c.started {
		c.commitIdentity()
	}
	if len(c.buf) > 0 {
		_, _ = c.w.Write(c.buf)
		c.buf = nil
	}
}

// decide commits on a body that crossed the threshold: gzip when the
// content type is eligible and no coding is already set, identity
// otherwise.
func (c *compressWriter) decide() {
	ct := c.w.Header().Get("Content-Type")
	if ct == "" && len(c.buf) > 0 {
		ct = http.DetectContentType(c.buf)
	}
	if !c.forceIdentity && compressibleContentType(ct) && c.w.Header().Get("Content-Encoding") == "" {
		h := c.w.Header()
		h.Del("Content-Length")          // the body changes; a stale CL corrupts
		h.Add("Vary", "Accept-Encoding") // never mix encodings in a cache
		h.Set("Content-Encoding", "gzip")
		c.writeHead()
		gz := gzPool.Get().(*gzip.Writer)
		gz.Reset(c.w)
		c.gz = gz
		return
	}
	c.commitIdentity()
}

// commitIdentity writes the underlying header with Vary stamped when the
// content type is one that COULD have been coded (an identity-served
// eligible response still varies by request encoding for caches).
func (c *compressWriter) commitIdentity() {
	if c.started {
		return
	}
	if ct := c.w.Header().Get("Content-Type"); compressibleContentType(ct) {
		c.w.Header().Add("Vary", "Accept-Encoding")
	}
	c.writeHead()
}

func (c *compressWriter) writeHead() {
	if c.started {
		return
	}
	code := c.status
	if code == 0 {
		code = http.StatusOK
	}
	c.w.WriteHeader(code)
	c.started = true
}

// Unwrap lets http.ResponseController reach the underlying writer for
// the identity lanes (deadlines, hijack passthrough) — writes themselves
// must keep flowing through Write above when gz is active.
func (c *compressWriter) Unwrap() http.ResponseWriter { return c.w }

// gzPool recycles gzip writers (they carry sizable dictionaries; the
// entry chunk alone is ~700KB of window state).
var gzPool = sync.Pool{New: func() any { return gzip.NewWriter(nil) }}
