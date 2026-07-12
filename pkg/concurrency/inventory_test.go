package concurrency

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestNewManagerRollback(t *testing.T) {
	var (
		redisClient = redis.NewClient(&redis.Options{
			Addr:        "127.0.0.1:6379",
			PoolSize:    100,
			PoolTimeout: 30 * time.Second,
		})
		key       = "coupon:10000"
		inventory = int64(100000)
		send      = int64(0)
	)
	m, err := NewManager(redisClient)
	assert.Nil(t, err)

	redisClient.HMSet(context.Background(), key, "inventory", inventory, "send", 0)

	for i := 0; i < 100000; i++ {
		var success bool
		success, err = m.Detect(context.Background(), key, 1)
		assert.Nil(t, err)
		assert.True(t, success)

		m.Rollback(context.Background(), key, 1)

		var inv int64
		inv, err = redisClient.HGet(context.Background(), key, "inventory").Int64()
		assert.Nil(t, err)
		assert.Equal(t, inventory, inv)

		var sen int64
		sen, err = redisClient.HGet(context.Background(), key, "send").Int64()
		assert.Nil(t, err)
		assert.Equal(t, send, sen)
	}
}

func TestNewManagerRollbackConcurrency(t *testing.T) {
	var (
		redisClient = redis.NewClient(&redis.Options{
			Addr:        "127.0.0.1:6379",
			PoolSize:    100,
			PoolTimeout: 30 * time.Second,
		})
		key       = "coupon:10000"
		inventory = int64(100000)
		send      = int64(0)
		sg        = sync.WaitGroup{}
	)
	m, err := NewManager(redisClient)
	assert.Nil(t, err)

	redisClient.HMSet(context.Background(), key, "inventory", inventory, "send", 0)
	for i := 0; i < 100000; i++ {
		sg.Add(1)
		go func() {
			defer sg.Done()
			var success bool
			success, err = m.Detect(context.Background(), key, 1)
			assert.Nil(t, err)
			assert.True(t, success)
			m.Rollback(context.Background(), key, 1)
		}()
	}
	sg.Wait()

	inv, err := redisClient.HGet(context.Background(), key, "inventory").Int64()
	assert.Nil(t, err)
	assert.Equal(t, inventory, inv)

	sen, err := redisClient.HGet(context.Background(), key, "send").Int64()
	assert.Nil(t, err)
	assert.Equal(t, send, sen)
}

func TestNewManagerDetect(t *testing.T) {
	var (
		redisClient = redis.NewClient(&redis.Options{
			Addr:        "127.0.0.1:6379",
			PoolSize:    100,
			PoolTimeout: 30 * time.Second,
		})
		key       = "coupon:10000"
		inventory = int64(100000)
		send      = int64(0)
	)
	m, err := NewManager(redisClient)
	assert.Nil(t, err)

	redisClient.HMSet(context.Background(), key, "inventory", inventory, "send", 0)
	for i := 0; i < 100000; i++ {
		var success bool
		success, err = m.Detect(context.Background(), key, 1)
		assert.Nil(t, err)
		assert.True(t, success)

		inventory--
		send++

		var inv int64
		inv, err = redisClient.HGet(context.Background(), key, "inventory").Int64()
		assert.Nil(t, err)
		assert.Equal(t, inventory, inv)

		var sen int64
		sen, err = redisClient.HGet(context.Background(), key, "send").Int64()
		assert.Nil(t, err)
		assert.Equal(t, send, sen)
	}
}

func TestNewManagerDetectConcurrency(t *testing.T) {
	var (
		redisClient = redis.NewClient(&redis.Options{
			Addr:        "127.0.0.1:6379",
			PoolSize:    100,
			PoolTimeout: 30 * time.Second,
		})
		total     int64
		key       = "coupon:10000"
		inventory = int64(100000)
		send      = int64(0)
		sg        = sync.WaitGroup{}
	)
	m, err := NewManager(redisClient)
	assert.Nil(t, err)

	redisClient.HMSet(context.Background(), key, "inventory", inventory, "send", 0)
	for i := 0; i <= 1000000; i++ {
		sg.Add(1)
		go func() {
			defer sg.Done()
			var success bool
			success, err = m.Detect(context.Background(), key, 1)
			assert.Nil(t, err)
			if success {
				atomic.AddInt64(&total, 1)
				atomic.AddInt64(&send, 1)
			}
		}()
	}
	sg.Wait()
	assert.Equal(t, inventory, total)

	inv, err := redisClient.HGet(context.Background(), key, "inventory").Int64()
	assert.Nil(t, err)
	assert.Equal(t, int64(0), inv)

	sen, err := redisClient.HGet(context.Background(), key, "send").Int64()
	assert.Nil(t, err)
	assert.Equal(t, send, sen)
}
