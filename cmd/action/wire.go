//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"git.kuainiujinke.com/ma/channel-service/internal/conf"
	"git.kuainiujinke.com/ma/channel-service/internal/dao"
	"git.kuainiujinke.com/ma/channel-service/internal/server"
	"git.kuainiujinke.com/ma/channel-service/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(*conf.Server, *conf.Data, *conf.Business, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, dao.ProviderSet, service.ProviderSet, newApp))
}
