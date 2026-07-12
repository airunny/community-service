package config

import (
	"os"
	"strings"

	"github.com/go-kratos/kratos/v2/config"
)

type options struct {
	filePath        string
	apolloAppID     string
	apolloCluster   string
	apolloEndpoint  string
	apolloNamespace string
	apolloSecret    string
	watchers        map[string]config.Observer
	etcdEndpoints   []string
	etcdPath        string
	etcdAppID       string
}

type Option func(*options)

func WithWatchers(watchers map[string]config.Observer) Option {
	return func(o *options) {
		o.watchers = watchers
	}
}

func WithFilePath(in string) Option {
	return func(o *options) {
		o.filePath = in
	}
}

func WithApolloAppID(in string) Option {
	return func(o *options) {
		o.apolloAppID = in
	}
}

func WithApolloCluster(in string) Option {
	return func(o *options) {
		o.apolloCluster = in
	}
}

func WithApolloEndpoint(in string) Option {
	return func(o *options) {
		o.apolloEndpoint = in
	}
}

func WithApolloNamespace(in string) Option {
	return func(o *options) {
		o.apolloNamespace = in
	}
}

func WithApolloSecret(in string) Option {
	return func(o *options) {
		o.apolloSecret = in
	}
}

func WithEtcdEndpoints(endpoints []string) Option {
	return func(o *options) {
		o.etcdEndpoints = endpoints
	}
}

func WithEtcdPath(in string) Option {
	return func(o *options) {
		o.etcdPath = in
	}
}

func WithEtcdAppID(in string) Option {
	return func(o *options) {
		o.etcdAppID = in
	}
}

func defaultOptions() *options {
	var (
		cluster    = "default"
		envCluster = os.Getenv("APOLLO_CLUSTER")
	)

	if envCluster != "" {
		cluster = envCluster
	}

	var (
		etcdEndpointsStr = strings.TrimSpace(os.Getenv("CONFIG_ETCD_ENDPOINTS"))
		etcdEndpoints    []string
	)

	if etcdEndpointsStr != "" {
		etcdEndpoints = strings.Split(etcdEndpointsStr, ",")
	}

	return &options{
		filePath:        os.Getenv("CONFIG_FILE"),
		apolloAppID:     os.Getenv("APOLLO_APP_ID"),
		apolloCluster:   cluster,
		apolloEndpoint:  os.Getenv("APOLLO_ENDPOINT"),
		apolloNamespace: os.Getenv("APOLLO_NAMESPACE"),
		apolloSecret:    os.Getenv("APOLLO_SECRET"),
		etcdEndpoints:   etcdEndpoints,
		etcdPath:        os.Getenv("CONFIG_ETCD_PATH"),
		etcdAppID:       os.Getenv("CONFIG_ETCD_APP_ID"),
	}
}
