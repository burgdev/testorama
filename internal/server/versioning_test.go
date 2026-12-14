package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/apiversion"
)

func testVersions() *apiversion.Registry {
	return apiversion.New(
		[]apiversion.Version{
			{Code: "2024-03-01"},
			{Code: "2024-09-01", Deprecated: true, Sunset: "2025-09-01"},
		},
		[]apiversion.Version{{Code: "2023-06-01"}},
	)
}

func doMW(t *testing.T, reg *apiversion.Registry, deflt string, next http.Handler, method, path string, body []byte, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	h := versionMiddleware(slog.Default(), reg, deflt, next)
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestMiddlewareEchoAndContext(t *testing.T) {
	var ctxVersion string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctxVersion = apiversion.FromContext(r.Context()).Code
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	rec := doMW(t, testVersions(), "2024-03-01", next, "GET", "/api/v1/health", nil, nil)
	if rec.Code != 200 || rec.Header().Get(apiversion.HeaderVersion) != "2024-03-01" {
		t.Fatalf("code=%d echo=%q", rec.Code, rec.Header().Get(apiversion.HeaderVersion))
	}
	if ctxVersion != "2024-03-01" {
		t.Fatalf("context version = %q", ctxVersion)
	}
	// Deprecated effective version signals deprecation + sunset.
	if rec.Header().Get(apiversion.HeaderDeprecated) != "" {
		t.Fatal("non-deprecated default must not signal deprecation")
	}
	rec = doMW(t, testVersions(), "2024-09-01", next, "GET", "/api/v1/health", nil, nil)
	if rec.Header().Get(apiversion.HeaderDeprecated) != "2024-09-01" ||
		rec.Header().Get(apiversion.HeaderSunset) != "2025-09-01" {
		t.Fatalf("deprecation headers missing: %v", rec.Header())
	}
}

func TestMiddlewareFlooredDefault(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	rec := doMW(t, testVersions(), "2023-06-01", next, "GET", "/api/v1/health", nil, nil)
	if rec.Header().Get(apiversion.HeaderVersion) != "2024-03-01" ||
		rec.Header().Get(apiversion.HeaderFloored) != "2023-06-01" {
		t.Fatalf("floor headers = %v", rec.Header())
	}
}

func TestMiddlewareUnknownHeader400(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler must not run for an unsupported version")
	})
	rec := doMW(t, testVersions(), "", next, "GET", "/api/v1/health", nil,
		map[string]string{apiversion.HeaderVersion: "1999-01-01"})
	if rec.Code != 400 {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Header().Get(apiversion.HeaderSupported); got != "2024-03-01, 2024-09-01, latest" {
		t.Fatalf("Supported-Versions = %q", got)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "unsupported-version" || body["status"] != float64(400) {
		t.Fatalf("error body = %v", body)
	}
	if g, ok := body["guidance"].(string); !ok || !strings.Contains(g, "2024-09-01") {
		t.Fatalf("guidance must list supported versions: %v", body)
	}
	// A header naming a removed version is likewise rejected (explicit,
	// no floor) — removal headers on that path are the auth change's job.
	rec = doMW(t, testVersions(), "", next, "GET", "/api/v1/health", nil,
		map[string]string{apiversion.HeaderVersion: "2023-06-01"})
	if rec.Code != 400 {
		t.Fatalf("removed-version header: status = %d", rec.Code)
	}
}

func TestMiddlewareNonAPIPathPassthrough(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) })
	rec := doMW(t, testVersions(), "2024-03-01", next, "GET", "/files/p/l/whatever", nil, nil)
	if rec.Header().Get(apiversion.HeaderVersion) != "" {
		t.Fatal("/files is not versioned — no echo header")
	}
	if rec.Code != 404 {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestMiddlewareRequestUpgraderWiring(t *testing.T) {
	reg := testVersions()
	reg.RegisterUpgrader("2024-03-01", func(b []byte) ([]byte, error) {
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, err
		}
		m["upgraded"] = true // old field name → canonical spelling
		return json.Marshal(m)
	})
	var seen []byte
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = io.ReadAll(r.Body)
		w.WriteHeader(200)
	})
	body := `{"oldField":1}`
	doMW(t, reg, "2024-03-01", next, "POST", "/api/v1/projects/p/testruns", []byte(body), nil)
	var got map[string]any
	if err := json.Unmarshal(seen, &got); err != nil {
		t.Fatal(err)
	}
	if got["upgraded"] != true || got["oldField"] != float64(1) {
		t.Fatalf("handler saw %s, want upgraded body", seen)
	}
}

func TestShapingWriterShapesJSONAndStreamsRest(t *testing.T) {
	reg := testVersions()
	reg.RegisterShaper("2024-03-01", func(b []byte) ([]byte, error) {
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, err
		}
		m["shapedView"] = "2024-03-01" // canonical → dated view
		out, _ := json.Marshal(m)
		return out, nil
	})
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"canonical":true}`))
	})
	rec := doMW(t, reg, "2024-03-01", next, "GET", "/api/v1/projects", nil, nil)
	if rec.Code != 201 || rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("status/content-type must survive shaping: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var shaped map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &shaped); err != nil {
		t.Fatal(err)
	}
	if shaped["canonical"] != true || shaped["shapedView"] != "2024-03-01" {
		t.Fatalf("shaped body = %s", rec.Body.String())
	}

	// Non-JSON (SSE) responses stream untouched even with a shaper live.
	next = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("data: raw\n\n"))
	})
	rec = doMW(t, reg, "2024-03-01", next, "GET", "/api/v1/events", nil, nil)
	if rec.Body.String() != "data: raw\n\n" {
		t.Fatalf("SSE body must pass through: %q", rec.Body.String())
	}
}

func TestShaperFailureServesCanonical(t *testing.T) {
	reg := testVersions()
	reg.RegisterShaper("2024-03-01", func(b []byte) ([]byte, error) { return nil, io.ErrUnexpectedEOF })
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"canonical":1}`))
	})
	rec := doMW(t, reg, "2024-03-01", next, "GET", "/api/v1/projects", nil, nil)
	if rec.Code != 200 || rec.Body.String() != `{"canonical":1}` {
		t.Fatalf("fallback to canonical: %d %q", rec.Code, rec.Body.String())
	}
}
