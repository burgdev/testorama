package obs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	otelbridge "go.opentelemetry.io/contrib/bridges/prometheus"
	"go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdkresource "go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"

	"github.com/burgdev/testorama/internal/config/cfgfile"
	"github.com/burgdev/testorama/internal/version"
)

// OTel endpoint knob values: TESTORAMA_OTEL=off (default — the SDK is
// never initialized, no collector connection attempted) or
// TESTORAMA_OTEL=otel://collector:4317 (OTLP gRPC). The token lives in
// config/cfgfile (add-thin-client: file validation needs it without
// importing this package's OTLP SDK); aliased here for the callers
// that spell it obs.OTelOff.
const (
	OTelOff = cfgfile.OTelOff
)

// OTelEnabled reports whether an endpoint string activates the SDK.
func OTelEnabled(endpoint string) bool {
	return endpoint != "" && endpoint != OTelOff
}

// NormalizeOTelEndpoint validates and resolves the env value:
// "off"/"" → "", "otel://host:port" → "host:port". The check lives in
// config/cfgfile (one code path for env, file and config-dir
// validation — see OTelOff above); this is the same-function
// delegation.
func NormalizeOTelEndpoint(raw string) (string, error) {
	return cfgfile.NormalizeOTelEndpoint(raw)
}

// InitOTel wires the self plane (spec 11): OTLP gRPC trace + metric
// exporters, the product-plane Prometheus registry bridged in as a metric
// producer (the /metrics set ships via OTLP too) and Go runtime metrics.
// Exporters buffer in bounded queues and drop on collector failure —
// observability must never hurt uptime. The returned shutdown flushes
// best-effort; call it on process exit.
func InitOTel(ctx context.Context, endpoint string, m *Metrics, log *slog.Logger) (func(context.Context) error, error) {
	if log == nil {
		log = slog.Default()
	}
	if !OTelEnabled(endpoint) {
		return func(context.Context) error { return nil }, nil
	}
	res, err := sdkresource.New(ctx,
		sdkresource.WithAttributes(
			semconv.ServiceName("testorama"),
			semconv.ServiceVersion(version.String()),
		))
	if err != nil {
		return nil, fmt.Errorf("otel: resource: %w", err)
	}

	traceExp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(endpoint),
		// Plaintext gRPC: the endpoint is a LAN collector (docker network);
		// TLS config is a deployment decision left to the collector sidecar.
		otlptracegrpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("otel: trace exporter: %w", err)
	}
	tracer := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExp), // bounded queue; drops, never blocks
		sdktrace.WithResource(res),
	)

	metricExp, err := otlpmetricgrpc.New(ctx,
		otlpmetricgrpc.WithEndpoint(endpoint),
		otlpmetricgrpc.WithInsecure())
	if err != nil {
		_ = tracer.Shutdown(ctx)
		return nil, fmt.Errorf("otel: metric exporter: %w", err)
	}
	readerOpts := []sdkmetric.PeriodicReaderOption{
		sdkmetric.WithInterval(30 * time.Second),
	}
	if m != nil {
		// Product plane → self plane bridge: the Prometheus registry's
		// series become OTLP metrics on the same collector.
		readerOpts = append(readerOpts, sdkmetric.WithProducer(
			otelbridge.NewMetricProducer(otelbridge.WithGatherer(m.Registry()))))
	}
	reader := sdkmetric.NewPeriodicReader(metricExp, readerOpts...)
	meter := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(reader),
		sdkmetric.WithResource(res),
	)
	if rerr := runtime.Start(runtime.WithMeterProvider(meter)); rerr != nil {
		log.Warn("otel: runtime metrics unavailable", "err", rerr.Error())
	}

	otel.SetTracerProvider(tracer)
	otel.SetMeterProvider(meter)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{}))

	shutdown := func(ctx context.Context) error {
		var first error
		if err := tracer.Shutdown(ctx); err != nil {
			first = err
		}
		if err := meter.Shutdown(ctx); err != nil && first == nil {
			first = err
		}
		return first
	}
	return shutdown, nil
}
