package config

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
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
	Address  string `json:"address"`
	Password string `json:"password"`
	DB       int32  `json:"db"`
	MaxIdle  int32  `json:"max_idle"`
}

type Data struct {
	Mysql *Database `json:"mysql"`
	Mongo *Database `json:"mongo"`
	Redis *Redis    `json:"redis"`
}

type Business struct {
	// 这里存放业务配置
}

func TestLoad_WithEtcd(t *testing.T) {
	var bc Bootstrap
	_, err := Load(&bc,
		WithEtcdEndpoints([]string{"http://127.0.0.1:2379", "http://127.0.0.1:22379", "http://127.0.0.1:32379"}),
		WithEtcdPath("/microservice/config/"),
		WithEtcdAppID("go-layout.yaml"),
	)
	assert.Nil(t, err)

	str, _ := json.Marshal(bc)
	fmt.Println(string(str))
}

func TestLoad_WithFile(t *testing.T) {
	var bc Bootstrap
	_, err := Load(&bc,
		WithFilePath("../../go-layout/configs"),
	)
	assert.Nil(t, err)

	str, _ := json.Marshal(bc)
	fmt.Println(string(str))
}
