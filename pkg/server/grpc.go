package server

import (
	"git.kuainiujinke.com/ma/channel-service/pkg/ilog"
	mmd "git.kuainiujinke.com/ma/channel-service/pkg/middleware/metadata"
	"git.kuainiujinke.com/ma/channel-service/pkg/middleware/metrics"
	"github.com/go-kratos/aegis/ratelimit/bbr"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/ratelimit"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

func NewGRPCServer(opts ...Option) *grpc.Server {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}

	middlewares := []middleware.Middleware{
		recovery.Recovery(),
		mmd.Server(),
		tracing.Server(),
		metrics.Server(),
		metrics.ServerWithPush(),
		ilog.LoggingGRPC(),
		ratelimit.Server(),
		ratelimit.Server(ratelimit.WithLimiter(bbr.NewLimiter())),
	}

	if len(o.middlewares) > 0 {
		middlewares = append(middlewares, o.middlewares...)
	}

	grpcOpts := []grpc.ServerOption{
		grpc.Middleware(middlewares...),
	}
	if o.network != "" {
		grpcOpts = append(grpcOpts, grpc.Network(o.network))
	}
	if o.address != "" {
		grpcOpts = append(grpcOpts, grpc.Address(o.address))
	}
	if o.timeout > 0 {
		grpcOpts = append(grpcOpts, grpc.Timeout(o.timeout))
	}
	srv := grpc.NewServer(grpcOpts...)
	return srv
}
