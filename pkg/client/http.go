package client

import (
	"context"
	stdJson "encoding/json"
	"io"
	"net/http"
	"os"
	"strings"

	mmd "git.kuainiujinke.com/ma/channel-service/pkg/middleware/metadata"
	"git.kuainiujinke.com/ma/channel-service/pkg/middleware/registry"
	"github.com/go-kratos/kratos/v2/encoding"
	"github.com/go-kratos/kratos/v2/encoding/json"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	kratosHttp "github.com/go-kratos/kratos/v2/transport/http"
)

func DialHTTPInsecure(ctx context.Context, endpoint string, opts ...Option) *kratosHttp.Client {
	if endpoint == "" {
		panic("DialHTTPInsecure endpoint can not be empty")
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
		panic(`DialHTTPInsecure REGISTRY_ETCD_ENDPOINTS is empty. 
Example: 
	WithRegistryEndpoints 
	export REGISTRY_ETCD_ENDPOINTS=ep1,ep2`)
	}

	httpOpts := []kratosHttp.ClientOption{
		kratosHttp.WithEndpoint(endpoint),
		kratosHttp.WithTimeout(o.timeout),
		kratosHttp.WithMiddleware(
			tracing.Client(),
			recovery.Recovery(),
			mmd.Client(),
		),
		kratosHttp.WithResponseDecoder(decodeResponse),
	}

	if discovery {
		reg, err := registry.New(o.logger, registry.WithRegistryEndpoints(o.registryEndpoints))
		if err != nil {
			panic(err)
		}
		httpOpts = append(httpOpts, kratosHttp.WithDiscovery(reg))
	}

	client, err := kratosHttp.NewClient(ctx, httpOpts...)
	if err != nil {
		panic(err)
	}
	return client
}

func decodeResponse(_ context.Context, res *http.Response, out any) error {
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var (
		bizResp bizResponse
		code    = encoding.GetCodec(json.Name)
	)

	if err = code.Unmarshal(body, &bizResp); err != nil {
		return errors.FromError(err)
	}

	if bizResp.Code != 200 { // nolint
		return errors.New(int(bizResp.Code), bizResp.Reason, bizResp.Message)
	}

	if out == nil || len(bizResp.Data) == 0 || string(bizResp.Data) == "null" {
		return nil
	}

	if err = code.Unmarshal(bizResp.Data, out); err != nil {
		return err
	}
	return nil
}

type bizResponse struct {
	Code    int32              `json:"code"`
	Reason  string             `json:"reason,omitempty"`
	Message string             `json:"message,omitempty"`
	Time    int64              `json:"time,omitempty"`
	Data    stdJson.RawMessage `json:"data,omitempty"`
}
