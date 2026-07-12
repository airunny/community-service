package cache

import (
	"context"
	"log"

	"git.kuainiujinke.com/ma/channel-service/pkg/cache/errors"
)

func fetch(
	ctx context.Context,
	cache Cache,
	key string,
	fetcher Fetcher,
	e encoder,
	d Decoder) (interface{}, error) { // nolint

	do := func() (interface{}, error) {
		return single.Do(key, func() (interface{}, error) {
			value, expires, err := fetcher()
			if err != nil {
				return nil, err
			}

			cacheData, err := e(value)
			if err != nil {
				return nil, err
			}

			err = cache.Set(ctx, key, cacheData, expires)
			if err != nil {
				log.Printf("set bridger <%v,%v> Err:%v", key, value, err)
			}
			return value, nil
		})
	}

	if noUseCache(ctx) {
		return do()
	}

	cacheData, err := cache.Get(ctx, key)
	if err != nil && err != errors.ErrEmptyCache {
		return nil, err
	}

	if err == errors.ErrEmptyCache {
		return do()
	}
	return d(cacheData)
}
