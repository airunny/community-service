package igorm

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/opentracing/opentracing-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

const (
	traceOperationName = "GORM"
)

type dbDurationKey struct{}

var (
	dbStatement = attribute.Key("db.statement")
	dbType      = attribute.Key("dbType")
	dbComponent = attribute.Key("component")
)

func Before(db *gorm.DB) {
	db.Statement.Context = context.WithValue(db.Statement.Context, dbDurationKey{}, time.Now())
}

func After(db *gorm.DB) {
	ctx := db.Statement.Context
	startTime, ok := ctx.Value(dbDurationKey{}).(time.Time)
	if !ok {
		startTime = time.Now()
	}
	parentSpan := opentracing.SpanFromContext(ctx)
	if parentSpan == nil {
		tracer := otel.GetTracerProvider().Tracer("GORM")
		_, span := tracer.Start(ctx,
			traceOperationName+"_"+db.Statement.Table,
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithTimestamp(startTime),
		)
		span.SetAttributes(dbStatement.String(db.Statement.SQL.String()),
			dbType.String("sql"),
			dbComponent.String("gorm.io/gorm"),
		)
		defer span.End()

		if db.Error == nil || errors.Is(db.Error, sql.ErrNoRows) || errors.Is(db.Error, gorm.ErrRecordNotFound) {
			span.SetStatus(codes.Ok, "")
			return
		}
		span.SetStatus(codes.Error, db.Error.Error())
		span.RecordError(db.Error)
		return
	}
	opentracing.StartSpan(traceOperationName, opentracing.StartTime(startTime),
		// https://github.com/opentracing-contrib/opentracing-specification-zh/blob/master/semantic_conventions.md
		opentracing.Tags{
			"db.statement": db.Statement.SQL.String(),
			"db.type":      "sql",
			"component":    "gorm.io/gorm",
		},
		opentracing.ChildOf(parentSpan.Context())).Finish()
}
