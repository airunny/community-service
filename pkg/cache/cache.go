package cache

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"git.kuainiujinke.com/ma/channel-service/pkg/cache/errors"
	"git.kuainiujinke.com/ma/channel-service/pkg/cache/tools"
	"github.com/golang/groupcache/singleflight"
	jsonIter "github.com/json-iterator/go"
	"google.golang.org/protobuf/proto"
)

var (
	single = &singleflight.Group{}
	json   = jsonIter.ConfigCompatibleWithStandardLibrary
)

type Fetcher func() (value interface{}, expiration time.Duration, err error)

type EmptyCache func(outerKey string)

type ValueOutput func(value interface{}) error

type Cache interface {
	SetNamespace(namespace string)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string) (interface{}, error)
	MGet(ctx context.Context, keys ...string) ([]interface{}, error)
	Remove(ctx context.Context, key ...string) error
}

func FetchWithJSON(ctx context.Context, cache Cache, key string, fetcher Fetcher, model interface{}) (interface{}, error) {
	return fetch(ctx, cache, key, fetcher, JSONEncode, JSONDecode(model))
}

func FetchWithString(ctx context.Context, cache Cache, key string, fetcher Fetcher) (string, error) {
	value, err := fetch(ctx, cache, key, fetcher, func(input interface{}) ([]byte, error) {
		var data []byte
		switch value := input.(type) {
		case string:
			data = []byte(value)
		case []byte:
			data = value
		}
		return data, nil
	}, func(value interface{}) (interface{}, error) {
		return tools.ToString(value)
	})
	if err != nil {
		return "", err
	}
	return value.(string), nil
}

func FetchWithProtobuf(ctx context.Context, cache Cache, key string, fetcher Fetcher, model interface{}) (proto.Message, error) {
	value, err := fetch(ctx, cache, key, fetcher, protoEncode, ProtoDecode(model))
	if err != nil {
		return nil, err
	}
	return value.(proto.Message), nil
}

func FetchWithNumber(ctx context.Context, cache Cache, key string, fetcher Fetcher) (float64, error) {
	value, err := fetch(ctx, cache, key, fetcher, func(i interface{}) ([]byte, error) {
		if !tools.CanConvertToNumber(i) {
			return nil, errors.ErrInvalidValue
		}
		return []byte(fmt.Sprintf("%v", i)), nil
	}, func(value interface{}) (interface{}, error) {
		return value, nil
	})
	if err != nil {
		return 0, err
	}
	return tools.ToFloat(value)
}

func FetchWithArray(ctx context.Context, cache Cache, key string, fetcher Fetcher, model interface{}) (interface{}, error) {
	return fetch(ctx, cache, key, fetcher, func(i interface{}) ([]byte, error) {
		kind := reflect.TypeOf(i).Kind()
		if kind != reflect.Slice && kind != reflect.Array {
			return nil, errors.ErrInvalidValue
		}
		return JSONEncode(i)
	}, func(value interface{}) (interface{}, error) {
		dataValue, ok := value.([]byte)
		if !ok {
			return nil, errors.ErrInvalidCacheValue
		}

		ret := reflect.New(reflect.MakeSlice(typeFromModel(model), 0, 0).Type())
		err := json.Unmarshal(dataValue, ret.Interface())
		if err != nil {
			return nil, err
		}
		return ret.Elem().Interface(), nil
	})
}

// 批量获取otherKeys的缓存数据，如果缓存中不存在则会通过fetcher获取不存在缓存中的数据，通过fetcher获取到的数据不会加入缓存
func FetchWithIncludeKeys(ctx context.Context, cache Cache, output ValueOutput, empty EmptyCache, dec Decoder, otherKeys ...string) error {
	for _, key := range otherKeys {
		cachedValue, err := cache.Get(ctx, key)
		if err == errors.ErrEmptyCache {
			empty(key)
			continue
		}
		if err != nil {
			return err
		}

		value, err := dec(cachedValue)
		if err != nil {
			return err
		}

		err = output(value)
		if err != nil {
			return err
		}
	}
	return nil
}

func FetchWithKeys(ctx context.Context, cache Cache, keys ...string) ([]interface{}, error) {
	return cache.MGet(ctx, keys...)
}
