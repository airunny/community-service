package metrics

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.25.0"
)

const (
	OpenTelemetryEndpoint = "OPEN_TELEMETRY_ENDPOINT"
	OpelTelemetryProtocol = "OPEN_TELEMETRY_PROTOCOL"
)

var (
	MetricRequests metric.Int64Counter
	MetricSeconds  metric.Float64Histogram
)

func init() {
	var (
		serviceName  = os.Getenv("SERVICE_NAME")
		pushEndpoint = os.Getenv("METRICS_PUSH_ENDPOINT")
		pushUser     = os.Getenv("METRICS_PUSH_USERNAME")
		pushPassword = os.Getenv("METRICS_PUSH_PASSWORD")
	)

	if serviceName != "" {
		if pushEndpoint != "" {
			err := NewWithPrometheus(serviceName)
			if err != nil {
				panic(err)
			}

			pusher := NewPusher(pushEndpoint, pushUser, pushPassword, serviceName)
			pusher.Start()
		} else {
			err := NewWithOTLP(serviceName)
			if err != nil {
				panic(err)
			}
		}
	}
}

func NewWithOTLP(name string) error {
	endpoint := os.Getenv(OpenTelemetryEndpoint)
	if endpoint == "" {
		return nil
	}

	var (
		ctx      = context.Background()
		exporter sdkmetric.Exporter
		err      error
		grpc     = strings.ToLower(os.Getenv(OpelTelemetryProtocol)) == "grpc"
	)

	if !grpc {
		exporter, err = otlpmetrichttp.New(ctx,
			otlpmetrichttp.WithEndpoint(endpoint),
			otlpmetrichttp.WithInsecure())
	} else {
		exporter, err = otlpmetricgrpc.New(ctx,
			otlpmetricgrpc.WithEndpoint(endpoint),
			otlpmetricgrpc.WithInsecure(),
		)
	}
	if err != nil {
		return err
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(name),
		),
	)
	if err != nil {
		return err
	}

	provider := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter, sdkmetric.WithInterval(5*time.Second))),
	)

	meter := provider.Meter(name)
	MetricRequests, err = metrics.DefaultRequestsCounter(meter, metrics.DefaultServerRequestsCounterName)
	if err != nil {
		return err
	}

	MetricSeconds, err = metrics.DefaultSecondsHistogram(meter, metrics.DefaultServerSecondsHistogramName)
	if err != nil {
		return err
	}
	return nil
}

func NewWithPrometheus(name string) error {
	exporter, err := prometheus.New()
	if err != nil {
		return err
	}
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(exporter))
	meter := provider.Meter(name)

	MetricRequests, err = metrics.DefaultRequestsCounter(meter, metrics.DefaultServerRequestsCounterName)
	if err != nil {
		return err
	}

	MetricSeconds, err = metrics.DefaultSecondsHistogram(meter, metrics.DefaultServerSecondsHistogramName)
	if err != nil {
		return err
	}
	return nil
}

func Server() middleware.Middleware {
	return metrics.Server(
		metrics.WithRequests(MetricRequests),
		metrics.WithSeconds(MetricSeconds),
	)
}

func Client() middleware.Middleware {
	return metrics.Client(
		metrics.WithRequests(MetricRequests),
		metrics.WithSeconds(MetricSeconds),
	)
}
