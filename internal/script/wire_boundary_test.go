package script

// wire_boundary_test.go — THE HOST-HASH BOUNDARY ON THE WIRE (openspec
// add-js-detector-runtime, task 12's substrate regression; the spec's
// "every answer walks ValidProducerKey → HostHashKey — readable Keys in,
// host-side hashes stored — the sandbox never sees a hash input").
//
// THE TWO DIRECTIONS, read off the bytes the parent actually writes and
// the child actually answers:
//   - parent → child: ONE job frame (the code, the limits, the budget)
//     followed by N raw records — each record IS an input, byte for byte
//     (the triage adapter's rendering of a failure's raw text). Nothing
//     else rides the request, and nothing on it has the shape of a hash
//     (a sha256 hex run): the host never hashes before the sandbox.
//   - child → parent: the result frames carry READABLE keys; a hash on
//     this wire would mean the sandbox did the host's hashing.
//
// The host-side half (the hash is computed from the readable key AFTER
// the run, and never appears in any input) is pinned where the hash
// lives: internal/triage/jshash_boundary_test.go.

import (
	"bytes"
	"errors"
	"io"
	"regexp"
	"testing"
)

// hex64Run finds a sha256-shaped run anywhere in a string.
var hex64Run = regexp.MustCompile(`[0-9a-f]{64}`)

// capturingWriter records every byte the parent writes to the worker.
type capturingWriter struct {
	w   io.Writer
	buf bytes.Buffer
}

func (c *capturingWriter) Write(p []byte) (int, error) {
	c.buf.Write(p)
	return c.w.Write(p)
}

func TestTheJobWireCarriesInputsNotHashes(t *testing.T) {
	s := serveOn(t)
	cap := &capturingWriter{w: s.in}
	// the inputs in the triage adapter's shape: the failure's raw text
	// fields as compact JSON (internal/triage/jsdetector.go JSResultInput)
	inputs := []string{
		`{"status":"failed","message":"expected 4 to be 5","trace":"Error: expected 4 to be 5\n    at foo (a.test:3:1)"}`,
		`{"status":"failed","message":"boom second","trace":"at bar (b.test:1:1)","stable_key":"sk-2"}`,
		`{"status":"failed","message":"third","truncated":true}`,
	}
	const code = `function key(r) { var o = JSON.parse(r); return o.status + '|' + o.message; }`
	sendJob(cap, 21, code, Limits{}, inputs...)
	s.waitFor(opDone)
	out := parseFrames(t, s.mustBytes(s.finish()))

	// (1) THE REQUEST WIRE, parsed exactly the way the child reads it
	fr := newFrameReader(bytes.NewReader(cap.buf.Bytes()))
	hdr, err := fr.frame()
	if err != nil {
		t.Fatalf("the job header: %v", err)
	}
	if hdr.Op != opJob || hdr.ID != 21 || hdr.Code != code || hdr.N != len(inputs) || hdr.Limits == nil {
		t.Fatalf("the job header: %+v", hdr)
	}
	got := make([]string, len(inputs))
	for i := range got {
		rec, err := fr.record()
		if err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
		got[i] = string(rec)
	}
	// nothing follows the N records: the request is header + inputs, whole
	if _, err := fr.frame(); !errors.Is(err, io.EOF) {
		t.Fatalf("something rides the job beyond its %d records: %v", len(inputs), err)
	}
	for i := range inputs {
		if got[i] != inputs[i] {
			t.Fatalf("record %d is not the input, byte for byte:\n got %q\nwant %q", i, got[i], inputs[i])
		}
	}
	// (2) NO HASH on the request wire — not in the header, not in a record
	if runs := hex64Run.FindAllString(cap.buf.String(), -1); len(runs) != 0 {
		t.Fatalf("a sha256-shaped run rides the request wire (the host hashed before the sandbox?): %v", runs)
	}
	if hex64Run.MatchString(hdr.Code) {
		t.Fatal("the code carries a hash-shaped run")
	}

	// (3) THE ANSWER WIRE: readable keys, in order; none is a hash
	res := framesOf(out, opResult)
	want := []string{"failed|expected 4 to be 5", "failed|boom second", "failed|third"}
	if len(res) != len(want) {
		t.Fatalf("want %d result frames, got %d", len(want), len(res))
	}
	for i, f := range res {
		if r := f.resultOf(); r.Err != nil || r.Key != want[i] {
			t.Errorf("result %d: want the readable key %q, got %+v", i, want[i], r)
			continue
		}
		if hex64Run.MatchString(f.Key) {
			t.Errorf("result %d: a hash-shaped key on the answer wire: %q", i, f.Key)
		}
	}
}
