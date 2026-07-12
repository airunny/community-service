package ilog

import (
	"bytes"
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/log"                  // nolint
	"github.com/go-kratos/kratos/v2/middleware"           // nolint
	"github.com/go-kratos/kratos/v2/transport"            // nolint
	khttp "github.com/go-kratos/kratos/v2/transport/http" // nolint
	jsoniter "github.com/json-iterator/go"
)

func LoggingGRPC() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			if tr, ok := transport.FromServerContext(ctx); ok {
				defer func(start time.Time) {
					reqStr, _ := jsoniter.Marshal(req)
					replyStr, _ := jsoniter.Marshal(reply)
					log.Context(ctx).Infow(
						log.DefaultMessageKey, tr.Operation(),
						"duration", time.Since(start),
						"request", string(reqStr),
						"reply", string(replyStr))
				}(time.Now())
			}
			return handler(ctx, req)
		}
	}
}

func LoggingHTTP() khttp.FilterFunc {
	return func(h http.Handler) http.Handler {
		return &handler{
			handler: h,
			logBufPool: sync.Pool{
				New: func() interface{} {
					return bytes.NewBuffer(make([]byte, 0, logBufMax))
				},
			},
			bodyBufPool: sync.Pool{
				New: func() interface{} {
					return bytes.NewBuffer(make([]byte, 0, bodyBufMax))
				},
			},
		}
	}
}
