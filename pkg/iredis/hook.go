package iredis

import (
	"context"
	"errors"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/opentracing/opentracing-go"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

var redisCommandAttributeKey = attribute.Key("db.statement")

const spanName = "redis"

type _traceKey struct{}

var _ = newHook(newLogger(log.DefaultLogger, false))

func newHook(l *logger) *hook {
	return &hook{
		tracer: otel.GetTracerProvider().Tracer("Redis"),
		log:    l,
	}
}

type hook struct {
	tracer trace.Tracer
	log    *logger
}

func (h hook) startSpan(ctx context.Context, cmds ...redis.Cmder) context.Context {
	ctx, span := h.tracer.Start(ctx,
		spanName,
		trace.WithSpanKind(trace.SpanKindClient),
	)

	cmdStrs := make([]string, 0, len(cmds))
	for _, cmd := range cmds {
		cmdStrs = append(cmdStrs, cmd.String())
	}
	span.SetAttributes(redisCommandAttributeKey.StringSlice(cmdStrs))
	span.SetAttributes()
	return ctx
}

func (h hook) endSpan(ctx context.Context, err error) {
	span := trace.SpanFromContext(ctx)
	defer span.End()

	if err == nil || errors.Is(err, redis.Nil) {
		span.SetStatus(codes.Ok, "")
		return
	}

	span.SetStatus(codes.Error, err.Error())
	span.RecordError(err)
}

func (h hook) DialHook(next redis.DialHook) redis.DialHook {
	return next
}

func (h hook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		ctx = h.startSpan(ctx, cmd)
		defer h.endSpan(ctx, cmd.Err())
		return next(ctx, cmd)
	}
}

func (h hook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		ctx = h.startSpan(ctx, cmds...)
		defer func() {
			batchErrors := make([]error, 0, len(cmds))
			for _, cmd := range cmds {
				err := cmd.Err()
				if err == nil {
					continue
				}
				batchErrors = append(batchErrors, err)
			}
			h.endSpan(ctx, errors.Join(batchErrors...))
		}()
		return next(ctx, cmds)
	}
}

func (h hook) AfterProcess(ctx context.Context, cmd redis.Cmder) error {
	err := cmd.Err()
	h.endSpan(ctx, err)
	h.log.Printf(ctx, "RedisCommand:%s", cmd.String())
	return nil
}

func (h hook) BeforeProcess(ctx context.Context, cmd redis.Cmder) (context.Context, error) {
	return h.startSpan(context.WithValue(ctx, _traceKey{}, time.Now()), cmd), nil
}

func (h hook) BeforeProcessPipeline(ctx context.Context, cmds []redis.Cmder) (context.Context, error) {
	if len(cmds) == 0 {
		return ctx, nil
	}

	return h.startSpan(context.WithValue(ctx, _traceKey{}, time.Now()), cmds...), nil
}

func (h hook) AfterProcessPipeline(ctx context.Context, cmds []redis.Cmder) error {
	if len(cmds) == 0 {
		return nil
	}

	batchErrors := make([]error, 0, len(cmds))
	for _, cmd := range cmds {
		err := cmd.Err()
		if err == nil {
			continue
		}
		batchErrors = append(batchErrors, err)
	}
	h.endSpan(ctx, errors.Join(batchErrors...))

	start, ok := ctx.Value(_traceKey{}).(time.Time)
	if !ok {
		return nil
	}
	parentSpan := opentracing.SpanFromContext(ctx)
	if parentSpan == nil {
		return nil
	}
	opentracing.StartSpan("redis_pipeline", opentracing.StartTime(start),
		opentracing.Tags{
			"component":    "github.com/redis/go-redis/v9",
			"db.type":      "redis",
			"db.statement": cmds,
		},
		opentracing.ChildOf(parentSpan.Context())).Finish()
	return nil
}
