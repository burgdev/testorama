// Package fakes3 is THE FAKE S3 (openspec add-storage-backpressure, design
// section 8, task 1.0): the oracle of every deterministic storage leg.
// Garage has no latency injection and tc netem is not portable, so the legs
// run against an httptest.Server speaking the subset the module uses — PUT,
// HEAD, GET (whole and by Range: the pack's ranged reads,
// add-ingest-batch-packs), DELETE, ListObjectsV2 and the multipart's POSTs
// (create, complete) and part PUT — driving the REAL SDK client, gate,
// retryer and budgets, with a per-request delay hook, a failure script (the
// status for the nth attempt of a request; 0 = 200) and in-flight counters
// (current and high-water per method, and per class: writes and reads).
//
// ONE fake and ONE ledger for the module: fix-storage-trust-registered-
// blobs' P1 endpoint fake folded into it at this change's rebase, and the
// P16 counting proxy (internal/storage's Garage legs) reads its response
// plane off the same Ledger. A test-support package: no production code
// imports it.
package fakes3

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Ledger records every request's method and key, in order; behind a
// counting proxy it also records each RESPONSE's method, status and Range
// header (add-ingest-batch-packs: the pack leg reads a ranged GET's 206
// off the same log — one ledger, both readings). Safe for concurrent use.
type Ledger struct {
	mu        sync.Mutex
	requests  []string // "METHOD path"
	responses []string // "METHOD status [Range]" (the proxy alone)
}

// Record logs one request: its method and path.
func (l *Ledger) Record(method, key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.requests = append(l.requests, method+" "+key)
}

// Count answers how many requests of a method the ledger holds.
func (l *Ledger) Count(method string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, r := range l.requests {
		if strings.HasPrefix(r, method+" ") {
			n++
		}
	}
	return n
}

// Requests answers the request log, in order ("METHOD path").
func (l *Ledger) Requests() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.requests...)
}

// RecordResponse logs one proxied response: its method, status and, on a
// GET, the Range header the request carried.
func (l *Ledger) RecordResponse(method string, status int, rng string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry := method + " " + strconv.Itoa(status)
	if rng != "" {
		entry += " " + rng
	}
	l.responses = append(l.responses, entry)
}

// LastResponse answers the last proxied response, "" when none.
func (l *Ledger) LastResponse() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.responses) == 0 {
		return ""
	}
	return l.responses[len(l.responses)-1]
}

// Responses answers the response log, in order.
func (l *Ledger) Responses() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.responses...)
}

// ResponsesOf counts the proxied responses of a method answered a status.
func (l *Ledger) ResponsesOf(method string, status int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, r := range l.responses {
		if strings.HasPrefix(r, method+" "+strconv.Itoa(status)) {
			n++
		}
	}
	return n
}

// SawRange reports whether a request carrying exactly that Range header
// was answered the status.
func (l *Ledger) SawRange(rng string, status int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	want := " " + strconv.Itoa(status) + " " + rng
	for _, r := range l.responses {
		if strings.HasSuffix(r, want) {
			return true
		}
	}
	return false
}

// PutAfterHead reports whether any PUT came right after a HEAD: the
// write-path law stated per write — no write path probes presence before
// its PUT (an explicit Exists elsewhere in the suite is no write path).
func (l *Ledger) PutAfterHead() (int, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, r := range l.requests {
		if strings.HasPrefix(r, "PUT ") && i > 0 && strings.HasPrefix(l.requests[i-1], "HEAD ") {
			return i, true
		}
	}
	return -1, false
}

// Fake is the deterministic S3 endpoint: an in-memory object map behind
// every method the module issues, every request recorded, with the hooks
// the legs stage a slow, failing or saturated backend with. The zero value
// serves too (its maps open at the first request); New is the spelling
// that reads. Set the hooks before the first request.
type Fake struct {
	// Delay answers how long the backend holds a request before it
	// answers (nil: none). A request cancelled by its client ends its
	// hold at once.
	Delay func(r *http.Request) time.Duration
	// Fail answers the status for a request's nth attempt (1-based, counted
	// per method and target: path and query); 0 = success. code is the S3
	// error code of the failure ("" = InternalError).
	Fail func(r *http.Request, attempt int) (status int, code string)

	srv    *httptest.Server // the server Start bound (nil for a bare Fake)
	ledger Ledger

	mu                    sync.Mutex
	bodies                map[string][]byte         // object key → content
	arrivals              map[string][]time.Time    // "METHOD path?query" → arrival times
	uploads               map[string]map[int][]byte // upload id → part number → content
	nextUpload            int
	inflight              map[string]int // method → requests being held now
	high                  map[string]int // method → the most held at once
	writesNow, writesHigh int            // PUT + POST + DELETE
	readsNow              int            // GET + HEAD
}

// New answers a ready Fake.
func New() *Fake {
	return &Fake{
		bodies:   map[string][]byte{},
		arrivals: map[string][]time.Time{},
		uploads:  map[string]map[int][]byte{},
		inflight: map[string]int{},
		high:     map[string]int{},
	}
}

// Start serves a New Fake on an httptest.Server bound for the test's life
// (closed at cleanup).
func Start(t testing.TB) *Fake {
	t.Helper()
	f := New()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	f.srv = srv
	return f
}

// URL answers the served endpoint ("" for a bare Fake).
func (f *Fake) URL() string {
	if f.srv == nil {
		return ""
	}
	return f.srv.URL
}

// target names a request's attempt class: its method, path and query (a
// multipart upload's parts are distinct targets; a retried request is the
// same target). The SDK's own x-id marker (the operation's name) is not
// part of a target: it would tell a retried attempt from its predecessor.
func target(r *http.Request) string {
	q := r.URL.Query()
	q.Del("x-id")
	if enc := q.Encode(); enc != "" {
		return r.Method + " " + r.URL.Path + "?" + enc
	}
	return r.Method + " " + r.URL.Path
}

// keyOf answers the object key of a path-style request: the path minus
// its leading slash and its first segment (the bucket).
func (f *Fake) keyOf(r *http.Request) string {
	rest := strings.TrimPrefix(r.URL.Path, "/")
	_, key, _ := strings.Cut(rest, "/")
	return key
}

// enter counts the request in flight and returns its attempt number.
func (f *Fake) enter(r *http.Request) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.bodies == nil {
		f.bodies = map[string][]byte{}
		f.arrivals = map[string][]time.Time{}
		f.uploads = map[string]map[int][]byte{}
		f.inflight = map[string]int{}
		f.high = map[string]int{}
	}
	t := target(r)
	f.arrivals[t] = append(f.arrivals[t], time.Now())
	f.inflight[r.Method]++
	if f.inflight[r.Method] > f.high[r.Method] {
		f.high[r.Method] = f.inflight[r.Method]
	}
	if IsWriteMethod(r.Method) {
		f.writesNow++
		if f.writesNow > f.writesHigh {
			f.writesHigh = f.writesNow
		}
	} else {
		f.readsNow++
	}
	return len(f.arrivals[t])
}

func (f *Fake) leave(r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inflight[r.Method]--
	if IsWriteMethod(r.Method) {
		f.writesNow--
	} else {
		f.readsNow--
	}
}

// IsWriteMethod reports whether a request method mutates: the write gate's
// class (PUT, POST, DELETE).
func IsWriteMethod(method string) bool {
	return method == http.MethodPut || method == http.MethodPost || method == http.MethodDelete
}

// ServeHTTP is the endpoint. Auth is not checked (the SDK signs; the fake
// ignores).
func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.ledger.Record(r.Method, r.URL.Path)
	attempt := f.enter(r)
	defer f.leave(r)

	body := []byte{}
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	if f.Delay != nil {
		if d := f.Delay(r); d > 0 {
			select {
			case <-time.After(d):
			case <-r.Context().Done():
				return
			}
		}
	}
	if f.Fail != nil {
		if status, code := f.Fail(r, attempt); status != 0 {
			writeError(w, status, code)
			return
		}
	}

	q := r.URL.Query()
	key := f.keyOf(r)
	switch {
	case r.Method == http.MethodPost && q.Has("uploads"):
		f.mu.Lock()
		f.nextUpload++
		id := fmt.Sprintf("upload-%d", f.nextUpload)
		f.uploads[id] = map[int][]byte{}
		f.mu.Unlock()
		writeXML(w, http.StatusOK, struct {
			XMLName  xml.Name `xml:"InitiateMultipartUploadResult"`
			XMLNS    string   `xml:"xmlns,attr"`
			Bucket   string   `xml:"Bucket"`
			Key      string   `xml:"Key"`
			UploadID string   `xml:"UploadId"`
		}{XMLNS: xmlNamespace, Bucket: "testorama", Key: key, UploadID: id})
	case r.Method == http.MethodPut && q.Has("partNumber") && q.Has("uploadId"):
		part, _ := strconv.Atoi(q.Get("partNumber"))
		f.mu.Lock()
		parts, ok := f.uploads[q.Get("uploadId")]
		if ok {
			parts[part] = body
		}
		f.mu.Unlock()
		if !ok {
			writeError(w, http.StatusNotFound, "NoSuchUpload")
			return
		}
		sum := sha256.Sum256(body)
		w.Header().Set("ETag", fmt.Sprintf(`"%d-%s"`, part, hex.EncodeToString(sum[:8])))
		w.WriteHeader(http.StatusOK)
	case r.Method == http.MethodPost && q.Has("uploadId"):
		var complete struct {
			Parts []struct {
				PartNumber int    `xml:"PartNumber"`
				ETag       string `xml:"ETag"`
			} `xml:"Part"`
		}
		if err := xml.Unmarshal(body, &complete); err != nil {
			writeError(w, http.StatusBadRequest, "MalformedXML")
			return
		}
		f.mu.Lock()
		parts := f.uploads[q.Get("uploadId")]
		var assembled []byte
		for _, p := range complete.Parts {
			assembled = append(assembled, parts[p.PartNumber]...)
		}
		delete(f.uploads, q.Get("uploadId"))
		f.bodies[key] = assembled
		f.mu.Unlock()
		sum := sha256.Sum256(assembled)
		writeXML(w, http.StatusOK, struct {
			XMLName  xml.Name `xml:"CompleteMultipartUploadResult"`
			XMLNS    string   `xml:"xmlns,attr"`
			Location string   `xml:"Location"`
			Bucket   string   `xml:"Bucket"`
			Key      string   `xml:"Key"`
			ETag     string   `xml:"ETag"`
		}{XMLNS: xmlNamespace, Location: "http://testorama/" + key, Bucket: "testorama", Key: key, ETag: fmt.Sprintf(`"%s"`, hex.EncodeToString(sum[:16]))})
	case r.Method == http.MethodDelete && q.Has("uploadId"):
		f.mu.Lock()
		delete(f.uploads, q.Get("uploadId"))
		f.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPut:
		f.mu.Lock()
		f.bodies[key] = body
		f.mu.Unlock()
		sum := sha256.Sum256(body)
		w.Header().Set("ETag", fmt.Sprintf(`"%s"`, hex.EncodeToString(sum[:16])))
		w.WriteHeader(http.StatusOK)
	case r.Method == http.MethodGet && q.Get("list-type") == "2":
		type obj struct {
			Key          string `xml:"Key"`
			Size         int    `xml:"Size"`
			LastModified string `xml:"LastModified"`
			ETag         string `xml:"ETag"`
		}
		var contents []obj
		prefix := q.Get("prefix")
		f.mu.Lock()
		for k, b := range f.bodies {
			if strings.HasPrefix(k, prefix) {
				contents = append(contents, obj{Key: k, Size: len(b), LastModified: "2026-12-22T00:00:00.000Z", ETag: `"x"`})
			}
		}
		f.mu.Unlock()
		sort.Slice(contents, func(i, j int) bool { return contents[i].Key < contents[j].Key })
		writeXML(w, http.StatusOK, struct {
			XMLName     xml.Name `xml:"ListBucketResult"`
			XMLNS       string   `xml:"xmlns,attr"`
			Name        string   `xml:"Name"`
			Prefix      string   `xml:"Prefix"`
			KeyCount    int      `xml:"KeyCount"`
			MaxKeys     int      `xml:"MaxKeys"`
			IsTruncated bool     `xml:"IsTruncated"`
			Contents    []obj    `xml:"Contents"`
		}{XMLNS: xmlNamespace, Name: "testorama", Prefix: prefix, KeyCount: len(contents), MaxKeys: 1000, IsTruncated: false, Contents: contents})
	case r.Method == http.MethodGet:
		f.mu.Lock()
		body, ok := f.bodies[key]
		f.mu.Unlock()
		if !ok {
			writeError(w, http.StatusNotFound, "NoSuchKey")
			return
		}
		w.Header().Set("ETag", `"x"`)
		// A ranged read (the pack's GetRange): 206 with exactly the
		// satisfiable bytes, the end clamped to the object's size as S3
		// does; a start at or past the size is 416.
		if rng := r.Header.Get("Range"); rng != "" {
			start, end, ok := parseByteRange(rng)
			if !ok || start >= int64(len(body)) || start > end {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(body)))
				writeError(w, http.StatusRequestedRangeNotSatisfiable, "InvalidRange")
				return
			}
			if end >= int64(len(body)) {
				end = int64(len(body)) - 1
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(body)))
			w.Header().Set("Content-Length", strconv.FormatInt(end-start+1, 10))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(body[start : end+1])
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = w.Write(body)
	case r.Method == http.MethodHead:
		f.mu.Lock()
		body, ok := f.bodies[key]
		f.mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(http.StatusOK)
	case r.Method == http.MethodDelete:
		f.mu.Lock()
		delete(f.bodies, key)
		f.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusNotImplemented, "NotImplemented")
	}
}

const xmlNamespace = "http://s3.amazonaws.com/doc/2006-03-01/"

// Body answers the stored object key holds (nil when none): a test reads
// what landed.
func (f *Fake) Body(key string) []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bodies[key]
}

// Count answers how many requests of a method the backend saw.
func (f *Fake) Count(method string) int { return f.ledger.Count(method) }

// Requests answers the request log, in order ("METHOD path").
func (f *Fake) Requests() []string { return f.ledger.Requests() }

// WritesHighWater is the most concurrent write requests (PUT + POST +
// DELETE) the backend held at once.
func (f *Fake) WritesHighWater() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.writesHigh
}

// MethodHighWater is the most concurrent requests of one method.
func (f *Fake) MethodHighWater(method string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.high[method]
}

// Held is the count of requests being held now (every method).
func (f *Fake) Held() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, v := range f.inflight {
		n += v
	}
	return n
}

// Attempts is how many times a target was requested.
func (f *Fake) Attempts(method, pathAndQuery string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.arrivals[method+" "+pathAndQuery])
}

// ArrivalsOf answers a target's arrival times, in order.
func (f *Fake) ArrivalsOf(method, pathAndQuery string) []time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]time.Time(nil), f.arrivals[method+" "+pathAndQuery]...)
}

// Gaps answers the waits between a target's consecutive attempts.
func (f *Fake) Gaps(method, pathAndQuery string) []time.Duration {
	ts := f.ArrivalsOf(method, pathAndQuery)
	var out []time.Duration
	for i := 1; i < len(ts); i++ {
		out = append(out, ts[i].Sub(ts[i-1]))
	}
	return out
}

// parseByteRange reads an HTTP `Range: bytes=start-end` header (the one
// form GetRange issues); end may be empty (an open range to the object's
// end).
func parseByteRange(rng string) (start, end int64, ok bool) {
	rest, ok := strings.CutPrefix(rng, "bytes=")
	if !ok {
		return 0, 0, false
	}
	a, b, _ := strings.Cut(rest, "-")
	start, err := strconv.ParseInt(a, 10, 64)
	if err != nil || start < 0 {
		return 0, 0, false
	}
	end = math.MaxInt64
	if b != "" {
		end, err = strconv.ParseInt(b, 10, 64)
		if err != nil {
			return 0, 0, false
		}
	}
	return start, end, true
}

func writeError(w http.ResponseWriter, status int, code string) {
	if code == "" {
		code = "InternalError"
	}
	writeXML(w, status, struct {
		XMLName xml.Name `xml:"Error"`
		Code    string   `xml:"Code"`
		Message string   `xml:"Message"`
	}{Code: code, Message: "the fake answers " + code})
}

func writeXML(w http.ResponseWriter, status int, v any) {
	out, err := xml.Marshal(v)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	_, _ = w.Write(out)
}
