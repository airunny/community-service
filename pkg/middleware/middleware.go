package middleware

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"

	"git.kuainiujinke.com/ma/channel-service/pkg/env"
	innErr "git.kuainiujinke.com/ma/channel-service/pkg/errors"
	"git.kuainiujinke.com/ma/channel-service/pkg/icontext" // nolint
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"go.opentelemetry.io/otel/trace"
)

const (
	TraceIDName      = "X-Trace-Id"      // trace_id
	RealIPName       = "X-Real-Ip"       // real ip
	ForwardedForName = "X-Forwarded-For" // forwarded for
	PlatformKey      = "X-Platform"      // platform
	TokenName        = "X-Token"         // token
	AdminAuthName    = "Authorization"   // auth
	AdminRegionName  = "X-Region"        // 所在国家
	AdminSessionName = "X-User-Session"  // 用户 session
	AdminAuthPrefix  = "Bearer"
)

func TraceIDWithHeader() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return handler(ctx, req)
			}

			var traceID string
			if span := trace.SpanContextFromContext(ctx); span.HasTraceID() {
				traceID = span.TraceID().String()
			}

			if traceID != "" {
				tr.ReplyHeader().Set(TraceIDName, traceID)
			}
			return handler(ctx, req)
		}
	}
}

func TryParseHeader(opts ...Option) middleware.Middleware {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return handler(ctx, req)
			}

			header := tr.RequestHeader()
			realIP := header.Get(RealIPName)
			if realIP == "" {
				forwardedFor := header.Get(ForwardedForName)
				splits := strings.Split(forwardedFor, ",")
				if len(splits) > 0 {
					realIP = splits[0]
				}
			}

			ctx = icontext.WithClientIP(ctx, realIP)

			// parse token in last, need to carry context info
			if o.parseToken != nil {
				token := strings.TrimSpace(header.Get(TokenName))
				if token != "" {
					parseRes, err := o.parseToken.Parse(ctx, token)
					if err != nil {
						return nil, err
					}
					ctx = icontext.WithUserID(ctx, parseRes.UserID)
				}
			}
			return handler(ctx, req)
		}
	}
}

type Session struct {
	ID       int    `json:"id"`
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func AdminAuth(prefix string) middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return next(ctx, req)
			}

			if env.Mode() == env.DevMode {
				return next(ctx, req)
			}

			if !strings.HasPrefix(tr.Operation(), prefix) {
				return next(ctx, req)
			}

			var (
				header      = tr.RequestHeader()
				auth        = header.Get(AdminAuthName)
				region      = tr.RequestHeader().Get(AdminRegionName)
				userSession = tr.RequestHeader().Get(AdminSessionName)
				token       = strings.TrimSpace(strings.TrimPrefix(auth, AdminAuthPrefix))
			)

			if token == "" {
				return nil, innErr.ErrUnauthorized
			}

			userSessionValue, err := base64.StdEncoding.DecodeString(userSession)
			if err != nil {
				return nil, innErr.ErrUnauthorized
			}

			var user Session
			err = json.Unmarshal(userSessionValue, &user)
			if err != nil {
				return nil, innErr.ErrUnauthorized
			}

			// region
			ctx = icontext.WithAdminRegin(ctx, region)
			// userId
			ctx = icontext.WithAdminUserID(ctx, strconv.Itoa(user.ID))
			// en name
			ctx = icontext.WithAdminEnglishUserName(ctx, user.UserID)
			// cn name
			ctx = icontext.WithAdminChineseUserName(ctx, user.Username)
			return next(ctx, req)
		}
	}
}
