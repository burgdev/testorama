package live

// alarm_id_test.go — the outbox id law at the ops-alarm writer
// (fix-outbox-random-id-strand, P4): an alarm's outbox id is TIME-ORDERED,
// so the live tail — which waters at the greatest id and never returns
// below it — streams the alarm and still streams the event written after
// it. Before the fix the alarm carried a random id: it became the watermark
// in 990 / 1 000 trials and no later event was ever streamed past it.

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"
)

// msPrefixOf decodes the 48-bit millisecond prefix of a 32-hex time-ordered
// id (the ids package's event-id format); -1 when the prefix is not hex.
func msPrefixOf(id string) int64 {
	ms, err := strconv.ParseInt(id[:12], 16, 64)
	if err != nil {
		return -1
	}
	return ms
}

func TestEmitAlarmIdTimeOrderedAndTailable(t *testing.T) {
	d := bootTailDB(t)
	ctx := context.Background()

	m := New(d, Options{PollInterval: time.Hour}) // polls driven by hand
	sub := m.Subscribe([]string{"*"}, "")
	defer m.Unsubscribe(sub)
	m.initCursor(ctx) // production boot: the cursor at the current max (empty outbox)

	// The alarm's id: 32 lower-case hex, its prefix the write's millisecond,
	// and an id minted one millisecond after the write (the wall clock, not
	// the alarm's own prefix) sorts above it — the no-silencing clause.
	before := time.Now().Add(-time.Minute).UnixMilli()
	EmitAlarm(ctx, d, nil, "plugins.on", map[string]any{"k": "v"})
	after := time.Now().Add(time.Minute).UnixMilli()
	var id string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT id FROM event_outbox WHERE event_type = 'plugins.on'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if len(id) != 32 || strings.ToLower(id) != id {
		t.Fatalf("alarm id %q is not 32 lower-case hex chars", id)
	}
	if ms := msPrefixOf(id); ms < before || ms > after {
		t.Fatalf("alarm id %q: prefix is not the write's millisecond (ms=%d, want [%d, %d])", id, ms, before, after)
	}
	if later := fmt.Sprintf("%012x%020x", uint64(time.Now().UnixMilli())+1, 1); later <= id {
		t.Fatalf("an id minted one millisecond after the alarm sorts at or below it: %q vs %q — the alarm would silence the tail", later, id)
	}

	drain := func() []Frame {
		var out []Frame
		for {
			select {
			case f := <-sub.Frames():
				out = append(out, f)
			default:
				return out
			}
		}
	}

	// The live tail: the alarm streams exactly once.
	if err := m.pollOnce(ctx); err != nil {
		t.Fatalf("poll over the alarm: %v", err)
	}
	var alarmFrames int
	for _, f := range drain() {
		if f.Event == "plugins.on" {
			alarmFrames++
		}
	}
	if alarmFrames != 1 {
		t.Fatalf("the alarm streamed %d times, want exactly 1", alarmFrames)
	}

	// … and a later event still streams exactly once (before the fix the
	// alarm's random id was the watermark: every later event sorted below it).
	later := fmt.Sprintf("%012x%020x", uint64(time.Now().UnixMilli())+2, 1)
	insTailRow(t, d, later, "testrun.finished")
	if err := m.pollOnce(ctx); err != nil {
		t.Fatalf("poll past the alarm: %v", err)
	}
	var laterFrames int
	for _, f := range drain() {
		if f.ID == later {
			laterFrames++
		}
	}
	if laterFrames != 1 {
		t.Fatalf("the event minted after the alarm streamed %d times, want exactly 1 (cursor %q) — the alarm silenced the tail", laterFrames, m.highWater())
	}
}
