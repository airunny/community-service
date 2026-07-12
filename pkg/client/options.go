package client

import (
	"os"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type options struct {
	timeout           time.Duration
	logger            log.Logger
	registryEndpoints []string
}

func newOption() *options {
	var (
		registryEndpoints = strings.TrimSpace(os.Getenv("REGISTRY_ETCD_ENDPOINTS"))
		endpoints         []string
	)

	if registryEndpoints != "" {
		endpoints = strings.Split(registryEndpoints, ",")
	}

	return &options{
		timeout:           time.Second * 5,
		logger:            log.GetLogger(),
		registryEndpoints: endpoints,
	}
}

type Option func(o *options)

func WithTimeout(timeout time.Duration) Option {
	return func(o *options) {
		o.timeout = timeout
	}
}

func WithLogger(logger log.Logger) Option {
	return func(o *options) {
		o.logger = logger
	}
}

func WithRegistryEndpoints(endpoints []string) Option {
	return func(o *options) {
		o.registryEndpoints = endpoints
	}
}
