package locker

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	delCommand = `if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
else
    return 0
end`
)

func NewLockerWithRedis(client redis.Cmdable) (Locker, error) {
	if client == nil {
		return nil, errors.New("empty redis cli")
	}

	return &redisLocker{
		client: client,
	}, nil
}

type redisLocker struct {
	client redis.Cmdable
}

func (s *redisLocker) Lock(ctx context.Context, key string, expires, timeout time.Duration) (Release, error) {
	value := time.Now().UnixNano()
	ok, err := s.client.SetNX(ctx, key, value, expires).Result()
	if err != nil {
		return nil, err
	}

	if ok {
		return s.Release(ctx, key, value), nil
	}

	timer := time.After(timeout)
	for {
		select {
		case <-time.After(time.Millisecond * 10):
		case <-timer:
			return nil, ErrLockTimeout
		case <-ctx.Done():
			return nil, ctx.Err()
		}

		value = time.Now().UnixNano()
		ok, err = s.client.SetNX(ctx, key, value, expires).Result()
		if err != nil {
			return nil, err
		}

		if ok {
			return s.Release(ctx, key, value), nil
		}
	}
}

func (s *redisLocker) TryLock(ctx context.Context, key string, expires time.Duration) (Release, error) {
	value := time.Now().UnixNano()
	ok, err := s.client.SetNX(ctx, key, value, expires).Result()
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, ErrAlreadyLocked
	}

	return s.Release(ctx, key, value), nil
}

func (s *redisLocker) Release(ctx context.Context, key string, value int64) Release {
	return func() error {
		val, err := s.client.Eval(ctx, delCommand, []string{key}, value).Int64()
		if err != nil {
			return err
		}
		if val == 0 {
			return errors.New("release lock failed")
		}
		return nil
	}
}
