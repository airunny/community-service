package server

import (
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
)

type options struct {
	network         string
	address         string
	timeout         time.Duration
	name            string
	swaggerServices []string
	middlewares     []middleware.Middleware
	httpFilters     []http.FilterFunc
}

type Option func(*options)

func WithNetwork(network string) Option {
	return func(o *options) {
		o.network = network
	}
}

func WithAddress(addr string) Option {
	return func(o *options) {
		o.address = addr
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(o *options) {
		o.timeout = timeout
	}
}

func WithServiceName(name string) Option {
	return func(o *options) {
		o.name = name
	}
}

func WithSwaggerServices(services ...string) Option {
	return func(o *options) {
		o.swaggerServices = services
	}
}

func WithMiddlewares(in ...middleware.Middleware) Option {
	return func(o *options) {
		o.middlewares = in
	}
}

func WithHTTPFilters(in ...http.FilterFunc) Option {
	return func(o *options) {
		o.httpFilters = in
	}
}
