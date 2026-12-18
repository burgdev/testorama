package server

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// The ONE error writer's opaque answer (openspec
// fix-alpha3-key-and-error-contract, item 7 — P11's first leg): an
// error that is not an APIError answers 500 `internal` with the shared
// sentence — `internal error; quote correlation id <id> when reporting
// this` — and the cause's own text never reaches the reader.
func TestWriteErrOpaqueAnswerCarriesTheSharedSentence(t *testing.T) {
	t.Parallel()
	s := &Server{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	rec := httptest.NewRecorder()
	s.writeErr(rec, errors.New("pq: the driver's own text, never for the reader"))
	if rec.Code != 500 {
		t.Fatalf("opaque error answered %d, want 500", rec.Code)
	}
	var body struct {
		Status  int    `json:"status"`
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode the answer: %v (%s)", err, rec.Body.String())
	}
	sentence := regexp.MustCompile(`^internal error; quote correlation id ([0-9A-Za-z]{8,64}) when reporting this$`)
	if body.Status != 500 || body.Error != "internal" || !sentence.MatchString(body.Message) {
		t.Fatalf("the opaque answer is not the shared sentence: %+v", body)
	}
	if id := sentence.FindStringSubmatch(body.Message)[1]; id == "" {
		t.Fatal("the sentence carries no id")
	}
	if strings.Contains(rec.Body.String(), "driver") {
		t.Fatalf("the cause's text leaked into the answer: %s", rec.Body.String())
	}
}
