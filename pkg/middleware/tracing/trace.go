package tracing

import (
	"context"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/jaeger" // nolint
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	OpenTelemetryEndpoint = "OPEN_TELEMETRY_ENDPOINT"
	OpelTelemetryProtocol = "OPEN_TELEMETRY_PROTOCOL"
)

func init() {
	traceEndpoint := os.Getenv(OpenTelemetryEndpoint)
	if traceEndpoint != "" {
		_, err := NewOTLP(WithEndpoint(traceEndpoint))
		if err != nil {
			panic(err)
		}
	}
}

func NewOTLP(opts ...Option) (trace.TracerProvider, error) {
	o := newDefaultOptions()
	for _, opt := range opts {
		opt(o)
	}

	var (
		exporter *otlptrace.Exporter
		err      error
	)

	if o.endpoint != "" {
		o.otlpGRPCOptions = append(o.otlpGRPCOptions,
			otlptracegrpc.WithEndpoint(o.endpoint),
			otlptracegrpc.WithInsecure(),
		)
		o.otlpHTTPOptions = append(o.otlpHTTPOptions,
			otlptracehttp.WithEndpoint(o.endpoint),
			otlptracehttp.WithInsecure())
	}

	if !o.grpc {
		exporter, err = otlptracehttp.New(context.Background(), o.otlpHTTPOptions...)
	} else {
		exporter, err = otlptracegrpc.New(context.Background(), o.otlpGRPCOptions...)
	}
	if err != nil {
		return nil, err
	}
	return newTrace(exporter, o)
}

func NewJaeger(opts ...Option) (trace.TracerProvider, error) {
	o := newDefaultOptions()
	for _, opt := range opts {
		opt(o)
	}

	exporter, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(o.endpoint)))
	if err != nil {
		return nil, err
	}
	return newTrace(exporter, o)
}

func newTrace(exporter tracesdk.SpanExporter, o *options) (trace.TracerProvider, error) {
	var attrs []attribute.KeyValue
	if o.name != "" {
		attrs = append(attrs, semconv.ServiceNameKey.String(o.name))
	}

	if o.namespace != "" {
		attrs = append(attrs, semconv.ServiceNamespaceKey.String(o.namespace))
	}

	if o.version != "" {
		attrs = append(attrs, semconv.ServiceVersionKey.String(o.version))
	}

	if o.instance != "" {
		attrs = append(attrs, semconv.ServiceInstanceIDKey.String(o.instance))
	}

	if len(o.attributes) > 0 {
		attrs = append(attrs, o.attributes...)
	}

	providerOptions := []tracesdk.TracerProviderOption{
		tracesdk.WithBatcher(exporter),
		tracesdk.WithSampler(tracesdk.ParentBased(tracesdk.TraceIDRatioBased(o.fraction))),
	}

	if len(attrs) > 0 {
		providerOptions = append(providerOptions, tracesdk.WithResource(resource.NewSchemaless(
			attrs...,
		)))
	}

	tp := tracesdk.NewTracerProvider(providerOptions...)
	otel.SetTracerProvider(tp)
	return tp, nil
}
