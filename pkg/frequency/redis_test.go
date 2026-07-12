package frequency

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestWithRedis(t *testing.T) {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     "127.0.0.1:6379",
		PoolSize: 10,
	})

	_, err := WithRedis(context.Background(), &Params{
		Client:    redisClient,
		Key:       "coupon",
		Increment: 10,
		Limit:     100,
		Expire:    time.Hour,
	})
	assert.Nil(t, err)
}

func TestWithRedisConcurrency(t *testing.T) {
	var (
		redisClient = redis.NewClient(&redis.Options{
			Addr:     "127.0.0.1:6379",
			PoolSize: 10,
		})
		ctx         = context.Background()
		key         = "test_key"
		limit       = int64(100000)
		increment   = int64(10)
		concurrency = 10000
	)

	wg := sync.WaitGroup{}
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			_, err := WithRedis(ctx, &Params{
				Client:    redisClient,
				Key:       key,
				Increment: increment,
				Limit:     limit,
				Expire:    time.Hour,
			})
			assert.Nil(t, err)
			wg.Done()
		}()
	}
	wg.Wait()

	ret, err := redisClient.Get(ctx, key).Int64()
	assert.Nil(t, err)
	assert.Equal(t, limit, ret)

	err = redisClient.Del(ctx, key).Err()
	assert.Nil(t, err)
}
