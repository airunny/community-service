package registry

import (
	"os"
	"strings"
)

type options struct {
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
		registryEndpoints: endpoints,
	}
}

type Option func(*options)

func WithRegistryEndpoints(endpoints []string) Option {
	return func(o *options) {
		o.registryEndpoints = endpoints
	}
}
