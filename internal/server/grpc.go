package server

import (
	"time"

	"git.kuainiujinke.com/ma/channel-service/api/v1"
	"git.kuainiujinke.com/ma/channel-service/internal/conf"
	"git.kuainiujinke.com/ma/channel-service/internal/service"
	"git.kuainiujinke.com/ma/channel-service/pkg/server"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

func NewGRPCServer(c *conf.Server, svc *service.Service) *grpc.Server {
	srv := server.NewGRPCServer(
		server.WithNetwork(c.GRPC.Network),
		server.WithAddress(c.GRPC.Addr),
		server.WithTimeout(time.Duration(c.GRPC.TimeoutSeconds)*time.Second),
	)
	v1.RegisterAppServer(srv, svc)
	v1.RegisterAdminServer(srv, svc)
	return srv
}
