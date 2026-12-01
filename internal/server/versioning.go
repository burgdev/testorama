// Versioning middleware (spec 10, docs/explanation/specs/10): resolves the
// effective version for every /api/v1 request (Testorama-Version header >
// project default > latest), echoes it, rejects unknown versions with a
// Supported-Versions list, applies the floor policy for removed pins, and
// runs the (currently empty) request-upgrader / response-shaper hooks so
// dated versions slot in at the edge without touching handlers.
package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/burgdev/testorama/internal/apiversion"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

// initVersioning prepares the version registry and the project default
// (TESTORAMA_API_VERSION). A default naming a never-existing version is a
// misconfiguration: log loudly and serve latest rather than failing every
// request; a removed default floors per the policy (config validates the
// common case at startup).
func (s *Server) initVersioning() {
	s.versions = apiversion.Default()
	s.apiDefault = strings.TrimSpace(s.cfg.APIVersion)
	if s.apiDefault != "" && !s.versions.IsSupported(s.apiDefault) &&
		!s.versions.IsRemoved(s.apiDefault) {
		s.log.Warn("apiversion: unknown default API version; serving latest",
			"version", s.apiDefault, "supported", s.versions.Codes())
		s.apiDefault = ""
	}
}

// NewWithVersions builds the server with a custom version registry and
// project default — the integration-test entrypoint for the resolution
// matrix; production uses New + TESTORAMA_API_VERSION.
func NewWithVersions(cfg *config.Config, d *db.DB, st storage.Storage, svc *ingest.Service,
	checker *ops.Checker, reg *apiversion.Registry, defaultVersion string) *Server {
	s := New(cfg, d, st, svc, checker)
	s.versions = reg
	s.apiDefault = strings.TrimSpace(defaultVersion)
	return s
}

// versioned wraps the mux with the resolution middleware. Non-/api/v1
// paths (the /files read path) are not versioned and pass through. The
// KEY PIN resolver completes the spec-10 resolution order:
// header > key pin > project default > latest.
func (s *Server) versioned(h http.Handler) http.Handler {
	return versionMiddlewarePin(s.log, s.versions, s.apiDefault, s.keyPin, h)
}

// versionMiddleware is the standalone resolution step so it can be unit
// tested without a full server.
func versionMiddleware(log *slog.Logger, reg *apiversion.Registry, deflt string, next http.Handler) http.Handler {
	return versionMiddlewarePin(log, reg, deflt, nil, next)
}

// versionMiddlewarePin adds the key-pin stage of the resolution order
// (spec 08/10): with no Testorama-Version header, a key-pinned version —
// resolved by pinFn from the request's API key — outranks the project
// default. pinFn may be nil (pre-auth / unauthenticated paths). Pin
// flooring follows the removed-version policy (floored header, never a
// silent brick); only explicit revocation disables a key.
func versionMiddlewarePin(log *slog.Logger, reg *apiversion.Registry, deflt string,
	pinFn func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isAPIPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		var res apiversion.Resolution
		var err error
		if h := strings.TrimSpace(r.Header.Get(apiversion.HeaderVersion)); h != "" {
			res, err = reg.Resolve(h, "") // header is explicit: it wins, unknown → 400
		} else if pinFn != nil {
			if pin := pinFn(r); pin != "" {
				res, err = reg.ResolvePin(pin) // key pin: removed → floor + floored header
			} else {
				res, err = reg.Resolve("", deflt)
			}
		} else {
			res, err = reg.Resolve("", deflt)
		}
		var uns *apiversion.UnsupportedError
		if errors.As(err, &uns) {
			h := w.Header()
			h.Set("Content-Type", "application/json; charset=utf-8")
			h.Set(apiversion.HeaderSupported, strings.Join(uns.Supported, ", "))
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(&ingest.APIError{
				Status:  http.StatusBadRequest,
				Code:    "unsupported-version",
				Message: fmt.Sprintf("unsupported API version %q", uns.Requested),
				Guidance: "send Testorama-Version: <code> with one of: " +
					strings.Join(uns.Supported, ", "),
			})
			return
		}
		if err != nil {
			// Unreachable: Resolve only fails with UnsupportedError; kept as
			// defense-in-depth with the standard opaque-500 shape.
			log.Error("apiversion: resolve", "err", err.Error())
			writeVersionErr(w, err)
			return
		}

		// Always-on headers (spec 10): echo the effective version, mark
		// floored pins, signal deprecation windows.
		apiversion.SetVersionHeaders(w.Header(), res)
		apiversion.SetDeprecationHeaders(w.Header(), res.Version)

		ctx := apiversion.WithVersion(r.Context(), res.Version)

		// Request upgraders (none registered for v1): translate a dated
		// wire shape to canonical before handlers see it.
		if u := reg.UpgraderFor(res.Version); u != nil && isJSONRequest(r) {
			if uerr := upgradeRequestBody(r, u); uerr != nil {
				writeVersionErr(w, uerr)
				return
			}
		}

		// Response shapers (none registered for v1): shape canonical JSON
		// into the dated view at the edge. Without a shaper the writer is
		// untouched — zero overhead for the v1-only world.
		if sp := reg.ShaperFor(res.Version); sp != nil {
			sw := &shapingWriter{ResponseWriter: w, shaper: sp}
			next.ServeHTTP(sw, r.WithContext(ctx))
			sw.apply(log)
			return
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isAPIPath(p string) bool { return p == "/api/v1" || strings.HasPrefix(p, "/api/v1/") }

func isJSONRequest(r *http.Request) bool {
	ct := r.Header.Get("Content-Type")
	return strings.HasPrefix(ct, "application/json") || ct == ""
}

// upgradeRequestBody rewrites the request body through the version's
// upgrader (JSON bodies only; binary upload transports never upgrade).
func upgradeRequestBody(r *http.Request, u apiversion.Upgrader) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxUpgradeBody))
	if err != nil {
		return &ingest.APIError{Status: 400, Code: "bad-body", Message: err.Error()}
	}
	if int64(len(body)) >= maxUpgradeBody {
		return &ingest.APIError{Status: 413, Code: "body-too-large",
			Message: "upgradeable JSON bodies are capped"}
	}
	upgraded, err := u(body)
	if err != nil {
		return &ingest.APIError{Status: 400, Code: "bad-versioned-body", Message: err.Error()}
	}
	r.Body = io.NopCloser(bytes.NewReader(upgraded))
	r.ContentLength = int64(len(upgraded))
	return nil
}

const maxUpgradeBody = 16 << 20

func writeVersionErr(w http.ResponseWriter, err error) {
	var apiErr *ingest.APIError
	if !errors.As(err, &apiErr) {
		apiErr = &ingest.APIError{Status: 500, Code: "internal", Message: "internal error"}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(apiErr.Status)
	_ = json.NewEncoder(w).Encode(apiErr)
}

// shapingWriter buffers JSON responses when a shaper is registered so the
// shaper can rewrite the canonical body after the handler ran. Non-JSON
// responses (SSE, CSV, downloads) stream straight through.
type shapingWriter struct {
	http.ResponseWriter
	shaper   apiversion.Shaper
	buffered bool
	status   int
	buf      bytes.Buffer
}

// Unwrap exposes the wrapped writer (net/http ResponseController
// requirement): the tus plane (tusd v2) controls read/write deadlines
// through http.NewResponseController, which unwraps EVERY wrapper until it
// reaches a writer implementing the deadline hooks — without Unwrap here
// tusd degrades to NetworkControlError warnings and drops stalled uploads
// only on transport close, not on deadline (docs/_advanced-topics/
// usage-package.md, tusd #1100/#1107).
func (sw *shapingWriter) Unwrap() http.ResponseWriter { return sw.ResponseWriter }

func (sw *shapingWriter) WriteHeader(code int) {
	if sw.shaper != nil && strings.HasPrefix(sw.Header().Get("Content-Type"), "application/json") {
		sw.buffered = true
		sw.status = code
		return
	}
	sw.ResponseWriter.WriteHeader(code)
}

func (sw *shapingWriter) Write(p []byte) (int, error) {
	if sw.buffered {
		return sw.buf.Write(p)
	}
	return sw.ResponseWriter.Write(p)
}

// Flush keeps streaming handlers working (SSE) — buffered bodies flush on
// apply, after shaping.
func (sw *shapingWriter) Flush() {
	if !sw.buffered {
		if f, ok := sw.ResponseWriter.(http.Flusher); ok {
			f.Flush()
		}
	}
}

// apply runs the shaper over the buffered body and writes it through. A
// shaper failure serves the canonical body rather than failing the request.
func (sw *shapingWriter) apply(log *slog.Logger) {
	if !sw.buffered {
		return
	}
	shaped, err := sw.shaper(sw.buf.Bytes())
	if err != nil {
		log.Error("apiversion: shape response failed; serving canonical", "err", err.Error())
		shaped = sw.buf.Bytes()
	}
	sw.Header().Del("Content-Length")
	sw.ResponseWriter.WriteHeader(sw.status)
	_, _ = sw.ResponseWriter.Write(shaped)
}
