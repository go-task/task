package telemetry

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const (
	// flushTimeout caps the delay a down or slow collector adds to Task's exit.
	flushTimeout = 2 * time.Second
	// defaultServiceName replaces the SDK's "unknown_service:task" when
	// OTEL_SERVICE_NAME is unset.
	defaultServiceName = "task"
)

var (
	providerMu sync.Mutex
	provider   *trace.TracerProvider
)

// enabled reports whether the environment asks for OTLP trace export. Only
// OTLP/HTTP is supported, to keep Task's dependencies small.
func enabled() bool {
	if strings.EqualFold(os.Getenv("OTEL_SDK_DISABLED"), "true") {
		return false
	}
	switch os.Getenv("OTEL_TRACES_EXPORTER") {
	case "otlp":
		return true
	case "":
		return os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" || os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") != ""
	}
	return false
}

func protocol() string {
	if p := os.Getenv("OTEL_EXPORTER_OTLP_TRACES_PROTOCOL"); p != "" {
		return p
	}
	if p := os.Getenv("OTEL_EXPORTER_OTLP_PROTOCOL"); p != "" {
		return p
	}
	return "http/protobuf"
}

// Initialize sets the global TracerProvider and propagator when enabled.
// Export errors go to onError. The returned func flushes the spans.
func Initialize(ctx context.Context, onError func(error)) (func(context.Context) error, error) {
	noop := func(context.Context) error { return nil }
	if !enabled() {
		return noop, nil
	}
	// The exporter ignores the protocol: it would send OTLP/HTTP to what is
	// likely a gRPC port.
	if p := protocol(); p != "http/protobuf" {
		return noop, fmt.Errorf("unsupported OTLP protocol %q: only http/protobuf is supported", p)
	}
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		if onError != nil {
			onError(err)
		}
	}))

	spanExporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return noop, fmt.Errorf("creating span exporter: %w", err)
	}

	res, err := resource.Merge(
		resource.NewSchemaless(attribute.String("service.name", defaultServiceName)),
		resource.Environment(),
	)
	if err != nil {
		return noop, fmt.Errorf("creating resource: %w", err)
	}

	tracerProvider := trace.NewTracerProvider(
		trace.WithBatcher(spanExporter, trace.WithExportTimeout(flushTimeout)),
		trace.WithResource(res),
	)
	otel.SetTracerProvider(tracerProvider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	providerMu.Lock()
	provider = tracerProvider
	providerMu.Unlock()

	return func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), flushTimeout)
		defer cancel()
		return tracerProvider.Shutdown(ctx)
	}, nil
}

// Flush sends the spans ended so far, for paths that call os.Exit and skip
// the shutdown func.
func Flush() {
	providerMu.Lock()
	p := provider
	providerMu.Unlock()
	if p == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
	defer cancel()
	_ = p.ForceFlush(ctx)
}

// envCarrier carries the W3C trace context in environment variables, whose
// names are upper case.
type envCarrier map[string]string

func (c envCarrier) Get(key string) string { return c[strings.ToUpper(key)] }
func (c envCarrier) Set(key, value string) { c[strings.ToUpper(key)] = value }
func (c envCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	return keys
}

// ParentFromEnv returns ctx with the span from TRACEPARENT as parent, so Task
// joins the trace of the process that started it.
func ParentFromEnv(ctx context.Context) context.Context {
	traceparent := os.Getenv("TRACEPARENT")
	if traceparent == "" {
		return ctx
	}
	carrier := envCarrier{"TRACEPARENT": traceparent, "TRACESTATE": os.Getenv("TRACESTATE")}
	return propagation.TraceContext{}.Extract(ctx, carrier)
}

// Environ returns environ (nil means os.Environ) with TRACEPARENT set to the
// span of ctx, so the programs Task runs can join its trace.
func Environ(ctx context.Context, environ []string) []string {
	if !oteltrace.SpanContextFromContext(ctx).IsValid() {
		return environ
	}
	if environ == nil {
		environ = os.Environ()
	}
	carrier := envCarrier{}
	propagation.TraceContext{}.Inject(ctx, carrier)
	out := make([]string, 0, len(environ)+len(carrier))
	for _, kv := range environ {
		// Windows' environment keys are case-insensitive.
		if key, _, _ := strings.Cut(kv, "="); !strings.EqualFold(key, "TRACEPARENT") && !strings.EqualFold(key, "TRACESTATE") {
			out = append(out, kv)
		}
	}
	for k, v := range carrier {
		out = append(out, k+"="+v)
	}
	return out
}
