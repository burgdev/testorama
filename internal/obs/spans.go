package obs

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Span names (spec 11 self plane). The ingest pipeline is
// ingest.batch → parse | transform:<id> | store | emit | attachments (emit
// = the standalone event/outbox emission; the attachment blob pass is its
// own stage); SSE sessions and plugin hook calls carry their own shapes.
// All helpers route through the global TracerProvider — a no-op when
// TESTORAMA_OTEL=off (zero cost, no exporter, no connection).
const (
	SpanIngestBatch       = "testorama.ingest.batch"
	SpanIngestParse       = "testorama.ingest.parse"
	SpanIngestStore       = "testorama.ingest.store"
	SpanIngestEmit        = "testorama.ingest.emit"
	SpanIngestAttachments = "testorama.ingest.attachments"
	SpanSSESession        = "testorama.sse.session"
	SpanPluginCall        = "testorama.plugin.call"
)

// tracer is the shared instrumentation scope.
func tracer() trace.Tracer { return otel.Tracer("testorama") }

// attribute discipline (spec 11 failure table): span attributes are a
// bounded allowlist — project/stage/outcome/count style scalars only.
// Never URLs, attachment contents, tokens or free-form ids.

// StartSpan is the generic entry point.
func StartSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return tracer().Start(ctx, name, trace.WithAttributes(attrs...))
}

// StartIngestBatch opens the ingest.batch parent span.
func StartIngestBatch(ctx context.Context, project string, files int) (context.Context, trace.Span) {
	return StartSpan(ctx, SpanIngestBatch,
		attribute.String("project", project),
		attribute.Int("files", files))
}

// StartIngestStage opens one pipeline child span (parse / store / emit /
// attachments).
func StartIngestStage(ctx context.Context, stage string) (context.Context, trace.Span) {
	return StartSpan(ctx, "testorama.ingest."+stage)
}

// StartIngestTransform opens the transform:<id> child span (spec 11: an
// inline child here; the async-worker variant links its span instead —
// the 07 worker is not wired yet).
func StartIngestTransform(ctx context.Context, transformID string) (context.Context, trace.Span) {
	return StartSpan(ctx, "testorama.ingest.transform:"+transformID)
}

// EndOK/EndErr set the conventional status before End.
func EndOK(span trace.Span) {
	if span != nil {
		span.SetStatus(codes.Ok, "")
		span.End()
	}
}

func EndErr(span trace.Span, err error) {
	if span == nil {
		return
	}
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

// SSESessionSpan tracks one SSE stream session: topics, resume state and
// how it ended (client_gone | overflow | manager_stop) plus the frames
// delivered. The span spans the whole stream lifetime.
type SSESessionSpan struct {
	span   trace.Span
	frames int
}

// StartSSESession opens the session span.
func StartSSESession(ctx context.Context, topics []string, resumed bool) (context.Context, *SSESessionSpan) {
	ctx, span := StartSpan(ctx, SpanSSESession,
		attribute.StringSlice("topics", topics),
		attribute.Bool("resumed", resumed))
	return ctx, &SSESessionSpan{span: span}
}

// Frame records one delivered event frame.
func (s *SSESessionSpan) Frame() {
	if s == nil {
		return
	}
	s.frames++
}

// End closes the session span with its outcome.
func (s *SSESessionSpan) End(outcome string) {
	if s == nil {
		return
	}
	s.span.SetAttributes(
		attribute.String("outcome", outcome),
		attribute.Int("frames", s.frames),
	)
	if outcome == "client_gone" {
		s.span.SetStatus(codes.Ok, "")
	} else {
		s.span.SetStatus(codes.Error, outcome)
	}
	s.span.End()
}

// PluginCallSpan is the plugin hook accountability shape (spec 11, after
// 07): plugin.call{plugin, hook, lane, outcome, duration}. The plugin
// registry is not wired yet — the span shape ships now so hook sites get
// one blessed constructor instead of hand-rolled attributes.
type PluginCallSpan struct {
	span  trace.Span
	start time.Time
}

// StartPluginCall opens the hook-call span.
func StartPluginCall(ctx context.Context, plugin, hook, lane string) (context.Context, *PluginCallSpan) {
	ctx, span := StartSpan(ctx, SpanPluginCall,
		attribute.String("plugin", plugin),
		attribute.String("hook", hook),
		attribute.String("lane", lane))
	return ctx, &PluginCallSpan{span: span, start: time.Now()}
}

// End records outcome and duration, then closes the span.
func (p *PluginCallSpan) End(outcome string, err error) {
	if p == nil {
		return
	}
	p.span.SetAttributes(
		attribute.String("outcome", outcome),
		attribute.Float64("duration_seconds", time.Since(p.start).Seconds()),
	)
	if err != nil {
		p.span.RecordError(err)
		p.span.SetStatus(codes.Error, err.Error())
	} else {
		p.span.SetStatus(codes.Ok, "")
	}
	p.span.End()
}
