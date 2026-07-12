package upstream

import (
	"context"
	"net/http"

	"github.com/go-resty/resty/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.opentelemetry.io/otel/trace"
)

type (
	routeKey struct{}
	spanKey  struct{}
)

type Tracer struct {
	tracer     trace.Tracer
	propagator propagation.TextMapPropagator
}

func NewTracer() *Tracer {
	var (
		propagator    = propagation.NewCompositeTextMapPropagator(propagation.Baggage{}, propagation.TraceContext{})
		traceProvider = otel.GetTracerProvider()
	)
	return &Tracer{tracer: traceProvider.Tracer("MA"), propagator: propagator}
}

func (t *Tracer) Start(ctx context.Context, operation string, carrier propagation.TextMapCarrier) (context.Context, trace.Span) {
	ctx = t.propagator.Extract(ctx, carrier)
	ctx, span := t.tracer.Start(ctx,
		operation,
		trace.WithSpanKind(trace.SpanKindClient),
	)
	t.propagator.Inject(ctx, carrier)
	return ctx, span
}

func (t *Tracer) End(_ context.Context, span trace.Span, code int, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(
			semconv.HTTPStatusCodeKey.Int64(int64(code)),
		)
		span.SetStatus(codes.Error, err.Error())
	} else {
		span.SetStatus(codes.Ok, "OK")
	}
	span.End()
}

func setClientSpan(ctx context.Context, span trace.Span, req *resty.Request) {
	var (
		attrs  []attribute.KeyValue
		method = req.Method
	)
	attrs = append(attrs, semconv.HTTPMethodKey.String(method))
	route, ok := ctx.Value(routeKey{}).(string)
	if ok {
		attrs = append(attrs, semconv.HTTPRouteKey.String(route))
	}
	span.SetAttributes(attrs...)
}

func WithRoute(ctx context.Context, in string) context.Context {
	return context.WithValue(ctx, routeKey{}, in)
}

type headerCarrier http.Header

// Get returns the value associated with the passed key.
func (hc headerCarrier) Get(key string) string {
	return http.Header(hc).Get(key)
}

// Set stores the key-value pair.
func (hc headerCarrier) Set(key string, value string) {
	http.Header(hc).Set(key, value)
}

// Add append value to key-values pair.
func (hc headerCarrier) Add(key string, value string) {
	http.Header(hc).Add(key, value)
}

// Keys lists the keys stored in this carrier.
func (hc headerCarrier) Keys() []string {
	keys := make([]string, 0, len(hc))
	for k := range http.Header(hc) {
		keys = append(keys, k)
	}
	return keys
}
