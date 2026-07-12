package iredis

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"os"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	MasterName      string        `json:"master_name"`
	SentinelAddress []string      `json:"sentinel_address"`
	ClusterAddress  []string      `json:"cluster_address"`
	Address         string        `json:"address"`
	Username        string        `json:"username"`
	Password        string        `json:"password"`
	MaxRetries      int           `json:"max_retries"`
	ReadTimeout     time.Duration `json:"read_timeout_seconds"`
	WriteTimeout    time.Duration `json:"write_timeout_seconds"`
	DB              int           `json:"db"`
	PoolSize        int           `json:"pool_size"`
	PoolTimeout     time.Duration `json:"pool_timeout"`
	IdleTimeout     time.Duration `json:"idle_timeout"`
	MinIdleConns    int           `json:"min_idle_conns"`
	MaxConnAge      time.Duration `json:"max_conn_age"`
	CaPath          string        `json:"ca_path"`
	TLSConfig       *tls.Config   `json:"tls_config"`
	Debug           bool          `json:"debug"`
	Trace           bool          `json:"trace"`
}

func NewClient(cfg *Config, l log.Logger) (redis.Cmdable, error) {
	if cfg.PoolSize <= 0 {
		cfg.PoolSize = 100
	}

	if cfg.ReadTimeout <= 0 {
		cfg.ReadTimeout = 3 * time.Second
	}

	if cfg.WriteTimeout <= 0 {
		cfg.WriteTimeout = 3 * time.Second
	}

	if cfg.PoolTimeout <= 0 {
		cfg.PoolTimeout = 4 * time.Second
	}

	if cfg.IdleTimeout <= 0 {
		cfg.IdleTimeout = 5 * time.Minute
	}

	if cfg.MinIdleConns <= 0 {
		cfg.MinIdleConns = 10
	}

	if cfg.MaxConnAge <= 0 {
		cfg.MaxConnAge = 10 * time.Minute
	}

	if len(cfg.CaPath) > 0 {
		sslCfg, err := GenTLSConfig(cfg.CaPath)
		if err != nil {
			return nil, err
		}
		cfg.TLSConfig = sslCfg
	}

	ll := newLogger(l, cfg.Debug)
	redis.SetLogger(ll)

	var redisClient redis.Cmdable
	if len(cfg.SentinelAddress) != 0 {
		cli := redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:    cfg.MasterName,
			SentinelAddrs: cfg.SentinelAddress,
			Username:      cfg.Username,
			Password:      cfg.Password,
			DB:            cfg.DB,
			MaxRetries:    cfg.MaxRetries,
			ReadTimeout:   cfg.ReadTimeout,
			WriteTimeout:  cfg.WriteTimeout,
			PoolSize:      cfg.PoolSize,
			MinIdleConns:  cfg.MinIdleConns,
			PoolTimeout:   cfg.PoolTimeout,
			TLSConfig:     cfg.TLSConfig,
		})
		if cfg.Trace {
			cli.AddHook(newHook(ll))
		}
		redisClient = cli
	} else if len(cfg.ClusterAddress) > 0 {
		cli := redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:        cfg.ClusterAddress,
			Username:     cfg.Username,
			Password:     cfg.Password,
			MaxRetries:   cfg.MaxRetries,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			PoolSize:     cfg.PoolSize,
			MinIdleConns: cfg.MinIdleConns,
			PoolTimeout:  cfg.PoolTimeout,
			TLSConfig:    cfg.TLSConfig,
		})
		if cfg.Trace {
			cli.AddHook(newHook(ll))
		}
		redisClient = cli
	} else {
		cli := redis.NewClient(&redis.Options{
			Addr:         cfg.Address,
			Username:     cfg.Username,
			Password:     cfg.Password,
			DB:           cfg.DB,
			MaxRetries:   cfg.MaxRetries,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			PoolSize:     cfg.PoolSize,
			MinIdleConns: cfg.MinIdleConns,
			PoolTimeout:  cfg.PoolTimeout,
			TLSConfig:    cfg.TLSConfig,
		})
		if cfg.Trace {
			cli.AddHook(newHook(ll))
		}
		redisClient = cli
	}

	err := redisClient.Ping(context.Background()).Err()
	if err != nil {
		return nil, err
	}
	return redisClient, nil
}

func GenTLSConfig(caCertFile string) (*tls.Config, error) {
	caCert, err := os.ReadFile(caCertFile)
	if err != nil {
		return nil, err
	}

	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(caCert)
	return &tls.Config{
		RootCAs:            pool,
		InsecureSkipVerify: true,
	}, nil
}
