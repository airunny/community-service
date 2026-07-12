package tracing

import (
	"os"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
)

type options struct {
	name            string
	namespace       string
	version         string
	instance        string
	attributes      []attribute.KeyValue
	fraction        float64
	endpoint        string
	grpc            bool
	otlpHTTPOptions []otlptracehttp.Option
	otlpGRPCOptions []otlptracegrpc.Option
}

func newDefaultOptions() *options {
	return &options{
		name:      os.Getenv("SERVICE_NAME"),
		namespace: os.Getenv("SERVICE_NAMESPACE"),
		version:   os.Getenv("SERVICE_VERSION"),
		instance:  os.Getenv("SERVICE_INSTANCE"),
		fraction:  1.0,
		grpc:      strings.ToLower(os.Getenv(OpelTelemetryProtocol)) == "grpc",
	}
}

type Option func(*options)

func WithName(name string) Option {
	return func(o *options) {
		o.name = name
	}
}

func WithNamespace(namespace string) Option {
	return func(o *options) {
		o.namespace = namespace
	}
}

func WithVersion(version string) Option {
	return func(o *options) {
		o.version = version
	}
}

func WithInstance(instance string) Option {
	return func(o *options) {
		o.instance = instance
	}
}

func WithAttributes(attrs []attribute.KeyValue) Option {
	return func(o *options) {
		o.attributes = attrs
	}
}

func WithFraction(fraction float64) Option {
	return func(o *options) {
		o.fraction = fraction
	}
}

func WithEndpoint(ep string) Option {
	return func(o *options) {
		o.endpoint = ep
	}
}

func WithOTLPGRPC() Option {
	return func(o *options) {
		o.grpc = true
	}
}

func WithOTLPHTTPOptions(opts ...otlptracehttp.Option) Option {
	return func(o *options) {
		o.otlpHTTPOptions = opts
	}
}

func WithOTLPGRPCOptions(opts ...otlptracegrpc.Option) Option {
	return func(o *options) {
		o.otlpGRPCOptions = opts
	}
}
