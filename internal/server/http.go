package server

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"time"

	v1 "git.kuainiujinke.com/ma/channel-service/api/v1"
	"git.kuainiujinke.com/ma/channel-service/internal/conf"
	"git.kuainiujinke.com/ma/channel-service/internal/service"
	innErr "git.kuainiujinke.com/ma/channel-service/pkg/errors"

	md "git.kuainiujinke.com/ma/channel-service/pkg/middleware"
	"git.kuainiujinke.com/ma/channel-service/pkg/server"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"
)

func NewHTTPServer(c *conf.Server, svc *service.Service) *http.Server {
	srv := server.NewHTTPServer(
		server.WithNetwork(c.HTTP.Network),
		server.WithAddress(c.HTTP.Addr),
		server.WithTimeout(time.Duration(c.HTTP.TimeoutSeconds)*time.Second),
		server.WithSwaggerServices("v1.Service", "v1.Manager"),
		server.WithMiddlewares(
			md.AdminAuth("/v1.Manager"),
		),
	)
	v1.RegisterServiceHTTPServer(srv, svc)
	v1.RegisterManagerHTTPServer(srv, svc)
	return srv
}

const (
	turboAuthKey    = "Authorization"
	turboBearPrefix = "Bearer"
)

func TurboTokenCallbackAuth(prefix string, tokens []string) middleware.Middleware {
	tokenMapping := make(map[string]struct{}, len(tokens))
	for _, token := range tokens {
		tokenMapping[fmt.Sprintf("Token %s", token)] = struct{}{}
	}

	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return next(ctx, req)
			}

			if !strings.HasPrefix(tr.Operation(), prefix) {
				return next(ctx, req)
			}

			var (
				header = tr.RequestHeader()
				auth   = header.Get(turboAuthKey)
			)

			if _, ok = tokenMapping[auth]; !ok {
				return nil, innErr.ErrUnauthorized
			}
			return next(ctx, req)
		}
	}
}

func TurboBearCallbackAuth(prefix string, tokens []string) middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return next(ctx, req)
			}

			if !strings.HasPrefix(tr.Operation(), prefix) {
				return next(ctx, req)
			}

			var (
				header = tr.RequestHeader()
				auth   = strings.TrimSpace(strings.TrimPrefix(header.Get(turboAuthKey), turboBearPrefix))
			)

			if auth == "" {
				return nil, innErr.ErrUnauthorized
			}

			httpTr, ok := tr.(*http.Transport)
			if !ok {
				return next(ctx, req)
			}

			r := httpTr.Request()
			body, err := io.ReadAll(r.Body)
			if err != nil {
				return nil, err
			}
			r.Body = io.NopCloser(bytes.NewBuffer(body))

			var (
				bodyMd5 = md5.Sum(body)
				bodyHex = hex.EncodeToString(bodyMd5[:])
				match   = false
			)

			for _, token := range tokens {
				authValue := md5.Sum([]byte(fmt.Sprintf("%s %s", token, bodyHex)))
				if auth == hex.EncodeToString(authValue[:]) {
					match = true
					break
				}
			}

			if !match {
				return nil, innErr.ErrUnauthorized
			}

			return next(ctx, req)
		}
	}
}
