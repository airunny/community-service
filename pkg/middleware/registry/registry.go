package registry

import (
	"errors"
	"os"

	"git.kuainiujinke.com/ma/channel-service/pkg/middleware/registry/k8s"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/registry"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type DiscoverAndRegistry interface {
	registry.Registrar
	registry.Discovery
}

func New(logger log.Logger, opts ...Option) (DiscoverAndRegistry, error) {
	o := newOption()
	for _, opt := range opts {
		opt(o)
	}

	var out DiscoverAndRegistry
	if len(o.registryEndpoints) <= 0 {
		_, ok := os.LookupEnv("KUBERNETES_SERVICE_HOST")
		if !ok {
			return nil, errors.New(`REGISTRY_ETCD_ENDPOINTS is empty. 
Example: 
	WithRegistryEndpoints 
	export REGISTRY_ETCD_ENDPOINTS=ep1,ep2`)
		}

		// in k8s
		clientSet, err := k8s.NewInClusterClient()
		if err != nil {
			return nil, err
		}
		out = k8s.NewRegistry(clientSet, "", logger)
	} else {
		client, err := clientv3.New(clientv3.Config{
			Endpoints: o.registryEndpoints,
		})
		if err != nil {
			return nil, err
		}
		out = etcd.New(client)
	}
	return out, nil
}
