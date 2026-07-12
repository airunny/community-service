package frequency

import (
	"context"
	"net/http"
	"time"

	innErr "git.kuainiujinke.com/ma/channel-service/pkg/errors"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/redis/go-redis/v9"
)

/**
 * KEYS[1]: key
 * ARGV[1]: increment
 * ARGV[2]: limit
 * ARGV[3]: expire seconds
 */
const (
	incrCommand = `
local current = redis.call('GET', KEYS[1])
if not current then
    current = 0
else
    current = tonumber(current)
end

local increment = tonumber(ARGV[1])
local limit = tonumber(ARGV[2])
local expireSeconds = tonumber(ARGV[3])
local newValue = current + increment

if newValue > limit then
    return {0, current}
else
    redis.call('SETEX', KEYS[1], expireSeconds, newValue)
    return {1, newValue}
end
`
)

var (
	ErrInvalidResult = errors.New(http.StatusInternalServerError, innErr.InternalServerReason, innErr.InternalServerReason)
	ErrExceedsLimit  = errors.New(http.StatusTooManyRequests, innErr.TooManyRequestsReason, "exceeds the limit")
)

type Rollback func() error

type Params struct {
	Client    redis.Cmdable
	Key       string
	Increment int64
	Limit     int64
	Expire    time.Duration
}

type Result struct {
	Value    int64
	Rollback Rollback
}

func WithRedis(ctx context.Context, in *Params) (*Result, error) {
	// 1、check in memory
	value, err := in.Client.Get(ctx, in.Key).Int64()
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, err
	}

	if value+in.Increment > in.Limit {
		return nil, ErrExceedsLimit
	}

	// 2、atomic operate in redis
	ret, err := in.Client.Eval(ctx, incrCommand, []string{in.Key}, in.Increment, in.Limit, in.Expire.Seconds()).Result()
	if err != nil {
		return nil, err
	}

	retArr, ok := ret.([]interface{})
	if !ok {
		return nil, ErrInvalidResult
	}

	if len(retArr) < 2 { // nolint
		return nil, ErrInvalidResult
	}

	successInt, ok := retArr[0].(int64)
	if !ok {
		return nil, ErrInvalidResult
	}

	newValue, ok := retArr[1].(int64)
	if !ok {
		return nil, ErrInvalidResult
	}

	if successInt != 1 {
		return nil, ErrExceedsLimit
	}

	return &Result{
		Value: newValue,
		Rollback: func() error {
			if successInt == 1 {
				return in.Client.IncrBy(ctx, in.Key, -in.Increment).Err()
			}
			return nil
		},
	}, nil
}
