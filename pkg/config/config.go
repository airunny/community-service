package config

import (
	"errors"
	"path"
	"time"

	etcdConf "github.com/go-kratos/kratos/contrib/config/etcd/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	clientv3 "go.etcd.io/etcd/client/v3"
)

const emptyConfig = `config file/apollo/etcd all empty
examples:
	file:
		export CONFIG_FILE=/conf/config.yaml
	etcd:
		export ETCD_ENDPOINTS=http://127.0.0.1:2379,http://127.0.0.2:2379
		export ETCD_PATH=/microservice/config/
		export ETCD_APP_ID=go-layout.yml
	apollo:
		export APOLLO_APP_ID=go-layout.yml
		export APOLLO_ENDPOINT=http://127.0.0.1:4000
		export APOLLO_NAMESPACE=prod
		export APOLLO_SECRET=xxxxx
`

func Load(v interface{}, opts ...Option) (config.Config, error) {
	o := defaultOptions()
	for _, opt := range opts {
		opt(o)
	}

	configOpts, err := configOptions(o)
	if err != nil {
		return nil, err
	}

	c := config.New(configOpts...)
	if err = c.Load(); err != nil {
		return nil, err
	}

	if o.watchers != nil {
		for key, observer := range o.watchers {
			err = c.Watch(key, observer)
			if err != nil {
				return nil, err
			}
		}
	}
	return c, c.Scan(v)
}

func configOptions(o *options) ([]config.Option, error) {
	if o.filePath == "" && o.apolloEndpoint == "" && len(o.etcdEndpoints) <= 0 {
		return nil, errors.New(emptyConfig) // nolint
	}

	var configOpts []config.Option

	// 1、etcd
	if len(o.etcdEndpoints) > 0 {
		client, err := clientv3.New(clientv3.Config{
			Endpoints:   o.etcdEndpoints,
			DialTimeout: time.Second * 10,
			// DialOptions: []grpc.DialOption{grpc.WithBlock()},
		})
		if err != nil {
			return nil, err
		}

		source, err := etcdConf.New(client,
			etcdConf.WithPath(path.Join(o.etcdPath, o.etcdAppID)),
			etcdConf.WithPrefix(true))
		if err != nil {
			return nil, err
		}

		configOpts = append(configOpts, config.WithSource(
			source,
		))
		return configOpts, nil
	}

	// 2、apollo
	// if o.apolloEndpoint != "" {
	//	configOpts = append(configOpts, config.WithSource(
	//		apollo.NewSource(
	//			apollo.WithAppID(o.apolloAppID),
	//			apollo.WithCluster(o.apolloCluster),
	//			apollo.WithEndpoint(o.apolloEndpoint),
	//			apollo.WithNamespace(o.apolloNamespace),
	//			apollo.WithSecret(o.apolloSecret),
	//		),
	//	),
	//		config.WithDecoder(apolloDecoder))
	//	return configOpts, nil
	// }
	// 1、default is file
	if o.filePath != "" {
		configOpts = append(configOpts, config.WithSource(file.NewSource(o.filePath)))
	}
	return configOpts, nil
}

// func apolloDecoder(value *config.KeyValue, m map[string]interface{}) error {
//	var tmp map[string]interface{}
//	err := encoding.GetCodec(yaml.Name).Unmarshal(value.Value, &tmp)
//	if err != nil {
//		return err
//	}
//
//	for k, v := range tmp {
//		vm, ok := v.(map[string]interface{})
//		if ok {
//			for vk, vv := range vm {
//				m[vk] = vv
//			}
//			continue
//		}
//		m[k] = v
//	}
//	return nil
// }
