package metrics

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http/status"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc/codes"
)

var (
	metricSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "server",
		Subsystem: "requests",
		Name:      "seconds",
		Help:      "server requests duration(sec).",
		Buckets:   []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.250, 0.5, 1, 2, 3, 4, 5},
	}, []string{"service", "namespace", "kind", "operation"})
	metricRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "server",
		Subsystem: "requests",
		Name:      "code_total",
		Help:      "The total number of processed requests",
	}, []string{"service", "namespace", "kind", "operation", "code", "reason"})
)

type options struct {
	requests *prometheus.CounterVec
	seconds  *prometheus.HistogramVec
	name     string
}

func newOptions() *options {
	return &options{
		requests: metricRequests,
		seconds:  metricSeconds,
		name:     os.Getenv("SERVICE_NAME"),
	}
}

type Option func(*options)

func WithRequests(c *prometheus.CounterVec) Option {
	return func(o *options) {
		o.requests = c
	}
}

func WithSeconds(c *prometheus.HistogramVec) Option {
	return func(o *options) {
		o.seconds = c
	}
}

func WithServiceName(in string) Option {
	return func(o *options) {
		o.name = in
	}
}

func ServerWithPush(opts ...Option) middleware.Middleware {
	var (
		o         = newOptions()
		namespace = "server"
	)

	for _, opt := range opts {
		opt(o)
	}

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			var (
				reason    string
				kind      string
				operation string
				code      = status.FromGRPCCode(codes.OK)
				startTime = time.Now()
			)

			if info, ok := transport.FromServerContext(ctx); ok {
				kind = info.Kind().String()
				operation = info.Operation()
			}
			reply, err := handler(ctx, req)
			if se := errors.FromError(err); se != nil {
				code = int(se.Code)
				reason = se.Reason
			}
			if o.requests != nil {
				o.requests.WithLabelValues(o.name, namespace, kind, operation, strconv.Itoa(code), reason).Inc()
			}
			if o.seconds != nil {
				o.seconds.WithLabelValues(o.name, namespace, kind, operation).Observe(time.Since(startTime).Seconds())
			}
			return reply, err
		}
	}
}

func ClientWithPush(opts ...Option) middleware.Middleware {
	var (
		o         = newOptions()
		namespace = "client"
	)

	for _, opt := range opts {
		opt(o)
	}

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			var (
				reason    string
				kind      string
				operation string
				code      = status.FromGRPCCode(codes.OK)
				startTime = time.Now()
			)

			if info, ok := transport.FromClientContext(ctx); ok {
				kind = info.Kind().String()
				operation = info.Operation()
			}
			reply, err := handler(ctx, req)
			if se := errors.FromError(err); se != nil {
				code = int(se.Code)
				reason = se.Reason
			}
			if o.requests != nil {
				o.requests.WithLabelValues(o.name, namespace, kind, operation, strconv.Itoa(code), reason).Inc()
			}
			if o.seconds != nil {
				o.seconds.WithLabelValues(o.name, namespace, kind, operation).Observe(time.Since(startTime).Seconds())
			}
			return reply, err
		}
	}
}
