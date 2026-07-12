package conf

import (
	"git.kuainiujinke.com/ma/channel-service/pkg/upstream"
)

type Bootstrap struct {
	Server   *Server   `json:"server"`
	Data     *Data     `json:"data"`
	Business *Business `json:"business"`
}

type Trace struct {
	Kind     string  `json:"kind"`     // jaeger, zipkin
	Endpoint string  `json:"endpoint"` // address
	Fraction float64 `json:"fraction"` // default 1.0
}

type ServerEndpoint struct {
	Network        string `json:"network"`
	Addr           string `json:"addr"`
	TimeoutSeconds int64  `json:"timeout_seconds"`
}

type Registry struct {
	Kind      string   `json:"kind"`      // etcd、default etcd
	Endpoints []string `json:"endpoints"` // endpoints
}

type Server struct {
	HTTP     ServerEndpoint `json:"http"`
	GRPC     ServerEndpoint `json:"grpc"`
	Trace    Trace          `json:"trace"`
	Registry Registry       `json:"registry"`
}

type Database struct {
	Driver      string `json:"driver"`
	Source      string `json:"source"`
	Level       int32  `json:"level"`
	MaxOpen     int32  `json:"max_open"`
	MaxIdle     int32  `json:"max_idle"`
	MaxLifeTime int64  `json:"max_life_time_seconds"`
}

type Redis struct {
	MasterName      string   `json:"master_name"`
	SentinelAddress []string `json:"sentinel_address"`
	ClusterAddress  []string `json:"cluster_address"`
	Address         string   `json:"address"`
	Password        string   `json:"password"`
	Username        string   `json:"username"`
	DB              int32    `json:"db"`
	MaxIdle         int32    `json:"max_idle"`
	Debug           bool     `json:"debug"`
}

type Data struct {
	Mysql *Database `json:"mysql"`
	Redis *Redis    `json:"redis"`
}

type Business struct {
	Upstream *upstream.Config `json:"upstream"`
}
