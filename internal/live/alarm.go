// Ops alarms on the event stream (spec 09 rejected-reload alarm): an
// operator-visible alarm must not live only in the audit log (which nobody
// watches at 3am) — it also lands in the event_outbox, so the SSE stream
// and webhook replay surface it. Hand SQL per the core-plane convention
// (the sqlc pilot covers only the auth/config-ops tables).
package live

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
)

// EmitAlarm writes one ops alarm event into the event_outbox. Best-effort:
// a failure logs loudly but does not fail the caller (the audit row is the
// durable record; the alarm is the surfacing). The outbox id is TIME-ORDERED
// (ids.NewEvent): the live tail waters at the greatest id and never returns
// below it, so a random id would silence every later event on the SSE
// stream (fix-outbox-random-id-strand).
func EmitAlarm(ctx context.Context, d *db.DB, log *slog.Logger, eventType string, payload map[string]any) {
	if d == nil {
		return
	}
	if log == nil {
		log = slog.Default()
	}
	body, err := json.Marshal(payload)
	if err != nil {
		log.Error("live: alarm payload unserializable", "event", eventType, "err", err.Error())
		return
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, ?, '', '', 'system', ?, ?)`),
		ids.NewEvent(), eventType, body, time.Now().UTC().UnixMilli()); err != nil {
		log.Error("live: alarm outbox write failed", "event", eventType, "err", err.Error())
	}
}
