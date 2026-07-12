package service

import (
	"context"

	v1 "git.kuainiujinke.com/ma/channel-service/api/v1"
	"git.kuainiujinke.com/ma/channel-service/internal/conf"
	"git.kuainiujinke.com/ma/channel-service/pkg/locker"
	"git.kuainiujinke.com/ma/channel-service/pkg/upstream"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

var ProviderSet = wire.NewSet(NewService)

type Service struct {
	v1.UnimplementedServiceServer
	v1.UnimplementedManagerServer
	*conf.Business
	redisClient redis.Cmdable
	locker      locker.Locker
	upstream    *upstream.Upstream
}

func NewService(
	server *conf.Server, // nolint
	business *conf.Business,
	redisClient redis.Cmdable,
) (*Service, func(), error) { // nolint
	lk, err := locker.NewLockerWithRedis(redisClient)
	if err != nil {
		panic(err)
	}

	upstreamClient, err := upstream.NewUpstream(business.Upstream)
	if err != nil {
		panic(err)
	}

	s := &Service{
		Business:    business,
		locker:      lk,
		upstream:    upstreamClient,
		redisClient: redisClient,
	}

	return s, func() {
	}, nil
}

func (s *Service) Healthy(_ context.Context, _ *v1.EmptyRequest) (*v1.HealthyReply, error) {
	return &v1.HealthyReply{
		Status: v1.HealthyStatus_SERVING,
	}, nil
}
