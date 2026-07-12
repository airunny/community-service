package server

import (
	"bytes"
	"fmt"
	"io"

	"git.kuainiujinke.com/ma/channel-service/pkg/env"
	"git.kuainiujinke.com/ma/channel-service/pkg/ilog"
	md "git.kuainiujinke.com/ma/channel-service/pkg/middleware"
	mmd "git.kuainiujinke.com/ma/channel-service/pkg/middleware/metadata"
	"git.kuainiujinke.com/ma/channel-service/pkg/middleware/metrics"
	"git.kuainiujinke.com/ma/channel-service/pkg/middleware/response"
	"git.kuainiujinke.com/ma/channel-service/pkg/swagger-api/openapiv2"
	"github.com/go-kratos/aegis/ratelimit/bbr"
	"github.com/go-kratos/grpc-gateway/v2/protoc-gen-openapiv2/generator"
	"github.com/go-kratos/kratos/contrib/middleware/validate/v2"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/ratelimit"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewHTTPServer(opts ...Option) *http.Server {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}

	var (
		filters = []http.FilterFunc{
			ilog.LoggingHTTP(),
		}
		middlewares = []middleware.Middleware{
			recovery.Recovery(),
			mmd.Server(),
			tracing.Server(),
			metrics.Server(),
			metrics.ServerWithPush(),
			md.TraceIDWithHeader(),
			md.TryParseHeader(),
			validate.ProtoValidate(),
			ratelimit.Server(ratelimit.WithLimiter(bbr.NewLimiter())),
		}
	)

	if len(o.httpFilters) > 0 {
		filters = append(filters, o.httpFilters...)
	}

	if len(o.middlewares) > 0 {
		middlewares = append(middlewares, o.middlewares...)
	}

	httpOpts := []http.ServerOption{
		http.Filter(filters...),
		http.Middleware(middlewares...),
		http.RequestDecoder(CustomRequestDecoder),
		http.ErrorEncoder(response.ErrorEncoder),
		http.ResponseEncoder(response.ResponseEncoder),
	}
	if o.network != "" {
		httpOpts = append(httpOpts, http.Network(o.network))
	}
	if o.address != "" {
		httpOpts = append(httpOpts, http.Address(o.address))
	}
	if o.timeout > 0 {
		httpOpts = append(httpOpts, http.Timeout(o.timeout))
	}
	srv := http.NewServer(httpOpts...)

	if env.Mode() != env.ProdMode {
		openAPIHandler := openapiv2.NewHandler(openapiv2.WithGeneratorOptions(
			generator.UseJSONNamesForFields(false),
			generator.EnumsAsInts(false),
		),
			openapiv2.WithServices(o.swaggerServices...),
		)
		srv.HandlePrefix("/q/", openAPIHandler)
	}
	srv.Handle("/metrics", promhttp.Handler())
	return srv
}

func CustomRequestDecoder(r *http.Request, v any) error {
	codec, ok := http.CodecForRequest(r, "Content-Type")
	if !ok {
		return errors.BadRequest("CODEC", fmt.Sprintf("unregister Content-Type: %s", r.Header.Get("Content-Type")))
	}
	data, err := io.ReadAll(r.Body)

	// reset body.
	r.Body = io.NopCloser(bytes.NewBuffer(data))

	if err != nil {
		return errors.BadRequest("CODEC", err.Error())
	}
	if len(data) == 0 {
		return nil
	}

	if req, ok := v.(CustomRequest); ok {
		req.SetBody(data)
		return nil
	}

	if err = codec.Unmarshal(data, v); err != nil {
		return errors.BadRequest("CODEC", fmt.Sprintf("body unmarshal %s", err.Error()))
	}
	return nil
}

type CustomRequest interface {
	SetBody([]byte)
}
