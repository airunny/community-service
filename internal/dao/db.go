package dao

import (
	"context"
	"errors"
	"os"
	"time"

	"git.kuainiujinke.com/ma/channel-service/internal/conf"
	goCache "git.kuainiujinke.com/ma/channel-service/pkg/cache"
	redisCache "git.kuainiujinke.com/ma/channel-service/pkg/cache/cacher/redis"
	"git.kuainiujinke.com/ma/channel-service/pkg/env"
	"git.kuainiujinke.com/ma/channel-service/pkg/igorm"
	"git.kuainiujinke.com/ma/channel-service/pkg/iredis"
	"git.kuainiujinke.com/ma/channel-service/pkg/middleware/tracing"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func NewMySQL(c *conf.Data, logger log.Logger) (*gorm.DB, func(), error) {
	mysqlDB := c.Mysql
	if mysqlDB == nil {
		return nil, nil, errors.New("empty mysql config")
	}

	mysqlClient, closer, err := igorm.NewGORM(&igorm.Config{
		LogLevel:    int(mysqlDB.Level),
		MaxOpen:     int(mysqlDB.MaxOpen),
		MaxIdle:     int(mysqlDB.MaxIdle),
		MaxLifeTime: time.Duration(mysqlDB.MaxLifeTime) * time.Second,
		Source:      mysqlDB.Source,
		Trace:       os.Getenv(tracing.OpenTelemetryEndpoint) != "",
	}, logger)
	if err != nil {
		return nil, nil, err
	}

	return mysqlClient, func() {
		closer.Close()
	}, nil
}

func NewRedis(c *conf.Data, logger log.Logger) (redis.Cmdable, error) {
	redisClient, err := iredis.NewClient(&iredis.Config{
		MasterName:      c.Redis.MasterName,
		SentinelAddress: c.Redis.SentinelAddress,
		ClusterAddress:  c.Redis.ClusterAddress,
		Address:         c.Redis.Address,
		Username:        c.Redis.Username,
		Password:        c.Redis.Password,
		DB:              int(c.Redis.DB),
		PoolSize:        int(c.Redis.MaxIdle),
		Debug:           c.Redis.Debug,
		Trace:           os.Getenv(tracing.OpenTelemetryEndpoint) != "",
	}, logger)
	if err != nil {
		return nil, err
	}
	return redisClient, nil
}

func NewRedisCache(redisClient redis.Cmdable) (goCache.Cache, error) {
	cache := redisCache.NewRedisCache(redisClient)
	cache.SetNamespace(env.GetServiceName())
	return cache, nil
}

type DBModel struct {
	db *gorm.DB
}

func NewDBModel(db *gorm.DB) *DBModel {
	return &DBModel{
		db: db,
	}
}

func (s *DBModel) session(ctx context.Context, opts ...igorm.Option) *gorm.DB {
	return igorm.NewOptions(s.db, opts...).Session().WithContext(ctx)
}

func (s *DBModel) Begin(ctx context.Context) *gorm.DB {
	return s.db.WithContext(ctx).Begin()
}
