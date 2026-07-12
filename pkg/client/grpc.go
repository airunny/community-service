package client

import (
	"context"
	"os"
	"strings"

	mmd "git.kuainiujinke.com/ma/channel-service/pkg/middleware/metadata"
	"git.kuainiujinke.com/ma/channel-service/pkg/middleware/registry"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	kratosGrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	"google.golang.org/grpc"
)

func DialGRPCInsecure(ctx context.Context, endpoint string, opts ...Option) *grpc.ClientConn {
	if endpoint == "" {
		panic("DialGRPCInsecure endpoint can not be empty")
	}

	o := newOption()
	for _, opt := range opts {
		opt(o)
	}

	var (
		ink8s     = false // is it in k8s
		discovery = false // need service discovery
	)

	if strings.HasPrefix(endpoint, "discovery") {
		discovery = true
	}

	_, ok := os.LookupEnv("KUBERNETES_SERVICE_HOST")
	if ok {
		ink8s = true
	}

	// not in k8s,and no endpoints
	if discovery && !ink8s && len(o.registryEndpoints) <= 0 {
		panic(`DialGRPCInsecure REGISTRY_ETCD_ENDPOINTS is empty. 
Example: 
	WithRegistryEndpoints 
	export REGISTRY_ETCD_ENDPOINTS=ep1,ep2`)
	}

	grpcOpts := []kratosGrpc.ClientOption{
		kratosGrpc.WithEndpoint(endpoint),
		kratosGrpc.WithTimeout(o.timeout),
		kratosGrpc.WithMiddleware(
			tracing.Client(),
			recovery.Recovery(),
			mmd.Client(),
		),
	}

	if discovery {
		discover, err := registry.New(o.logger, registry.WithRegistryEndpoints(o.registryEndpoints))
		if err != nil {
			panic(err)
		}
		grpcOpts = append(grpcOpts, kratosGrpc.WithDiscovery(discover))
	}

	conn, err := kratosGrpc.DialInsecure(ctx, grpcOpts...)
	if err != nil {
		panic(err)
	}
	return conn
}
