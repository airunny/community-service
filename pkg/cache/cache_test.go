package cache

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	redisCache "git.kuainiujinke.com/ma/channel-service/pkg/cache/cacher/redis"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

var cache Cache

func TestMain(m *testing.M) {
	// redis
	redisCli := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
		DB:   0,
	})
	cache = redisCache.NewRedisCache(redisCli)
	cache.SetNamespace("test")

	// memory
	// bridger = memory.NewMemoryCache(10)
	os.Exit(m.Run())
}

func TestFetchWithJSON(t *testing.T) {
	ast := assert.New(t)
	ctx := context.Background()

	cnt := int32(0)
	fetchFunc := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return &TempModel{
			Name: "peter",
			Age:  23,
			ID:   123123,
		}, time.Millisecond * 100, nil
	}

	ret, err := FetchWithJSON(ctx, cache, "json-key", fetchFunc, TempModel{})
	ast.Nil(err)
	ast.Equal("peter", ret.(*TempModel).Name)
	ast.EqualValues(23, ret.(*TempModel).Age)
	ast.EqualValues(123123, ret.(*TempModel).ID)
	ast.EqualValues(1, atomic.LoadInt32(&cnt))

	for i := 0; i < 10; i++ {
		// from bridger
		ret, err = FetchWithJSON(ctx, cache, "json-key", fetchFunc, TempModel{})
		ast.Nil(err)
		ast.Equal("peter", ret.(*TempModel).Name)
		ast.EqualValues(23, ret.(*TempModel).Age)
		ast.EqualValues(123123, ret.(*TempModel).ID)
		ast.EqualValues(1, atomic.LoadInt32(&cnt))
	}

	time.Sleep(100 * time.Millisecond)
	ret, err = FetchWithJSON(ctx, cache, "json-key", fetchFunc, TempModel{})
	ast.Nil(err)
	ast.Equal("peter", ret.(*TempModel).Name)
	ast.EqualValues(23, ret.(*TempModel).Age)
	ast.EqualValues(123123, ret.(*TempModel).ID)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))

	// WithNoUseCache
	fetchFunc2 := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return &TempModel{
			Name: "mary",
			Age:  24,
			ID:   123,
		}, time.Millisecond * 100, nil
	}
	_, err = FetchWithJSON(ctx, cache, "json-key", fetchFunc2, TempModel{})
	ast.Nil(err)
	ast.Equal("peter", ret.(*TempModel).Name)
	ast.EqualValues(23, ret.(*TempModel).Age)
	ast.EqualValues(123123, ret.(*TempModel).ID)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))

	ctx2 := WithNoUseCache(ctx)
	ret, err = FetchWithJSON(ctx2, cache, "json-key", fetchFunc2, TempModel{})
	ast.Nil(err)
	ast.Equal("mary", ret.(*TempModel).Name)
	ast.EqualValues(24, ret.(*TempModel).Age)
	ast.EqualValues(123, ret.(*TempModel).ID)
	ast.EqualValues(3, atomic.LoadInt32(&cnt))

	ret, err = FetchWithJSON(ctx, cache, "json-key", fetchFunc2, TempModel{})
	ast.Nil(err)
	ast.Equal("mary", ret.(*TempModel).Name)
	ast.EqualValues(24, ret.(*TempModel).Age)
	ast.EqualValues(123, ret.(*TempModel).ID)
	ast.EqualValues(3, atomic.LoadInt32(&cnt))
}

func TestFetchWithJSON2(t *testing.T) {
	ast := assert.New(t)
	ctx := context.Background()

	type tmp struct {
		A []*TempModel `json:"a"`
	}

	cnt := int32(0)
	fetchFunc := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return &tmp{
			A: []*TempModel{
				{
					Name: "peter",
					Age:  23,
					ID:   123123,
				},
				{
					Name: "tome",
					Age:  33,
					ID:   123,
				},
			},
		}, time.Millisecond * 100, nil
	}

	ret2, err := FetchWithJSON(ctx, cache, "json-key1", fetchFunc, tmp{})
	ast.Nil(err)
	ret := ret2.(*tmp)
	ast.Equal(2, len(ret.A))
	ast.Equal("peter", ret.A[0].Name)
	ast.EqualValues(23, ret.A[0].Age)
	ast.EqualValues(123123, ret.A[0].ID)
	ast.Equal("tome", ret.A[1].Name)
	ast.EqualValues(33, ret.A[1].Age)
	ast.EqualValues(123, ret.A[1].ID)
	ast.EqualValues(1, atomic.LoadInt32(&cnt))

	for i := 0; i < 10; i++ {
		// from bridger
		ret2, err = FetchWithJSON(ctx, cache, "json-key1", fetchFunc, tmp{})
		ast.Nil(err)
		ret = ret2.(*tmp)
		ast.Equal(2, len(ret.A))
		ast.Equal("peter", ret.A[0].Name)
		ast.EqualValues(23, ret.A[0].Age)
		ast.EqualValues(123123, ret.A[0].ID)
		ast.Equal("tome", ret.A[1].Name)
		ast.EqualValues(33, ret.A[1].Age)
		ast.EqualValues(123, ret.A[1].ID)
		ast.EqualValues(1, atomic.LoadInt32(&cnt))
	}

	time.Sleep(100 * time.Millisecond)
	ret2, err = FetchWithJSON(ctx, cache, "json-key1", fetchFunc, tmp{})
	ast.Nil(err)
	ret = ret2.(*tmp)
	ast.Equal(2, len(ret.A))
	ast.Equal("peter", ret.A[0].Name)
	ast.EqualValues(23, ret.A[0].Age)
	ast.EqualValues(123123, ret.A[0].ID)
	ast.Equal("tome", ret.A[1].Name)
	ast.EqualValues(33, ret.A[1].Age)
	ast.EqualValues(123, ret.A[1].ID)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))
}

func TestFetchWithString(t *testing.T) {
	ast := assert.New(t)
	ctx := context.Background()

	cnt := int32(0)
	fetchFunc := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return "abc", time.Millisecond * 100, nil
	}

	ret, err := FetchWithString(ctx, cache, "string-key", fetchFunc)
	ast.Nil(err)
	ast.Equal("abc", ret)
	ast.EqualValues(1, atomic.LoadInt32(&cnt))

	for i := 0; i < 10; i++ {
		// from bridger
		ret, err = FetchWithString(ctx, cache, "string-key", fetchFunc)
		ast.Nil(err)
		ast.Equal("abc", ret)
		ast.EqualValues(1, atomic.LoadInt32(&cnt))
	}

	time.Sleep(100 * time.Millisecond)
	ret, err = FetchWithString(ctx, cache, "string-key", fetchFunc)
	ast.Nil(err)
	ast.Equal("abc", ret)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))

	// WithNoUseCache
	fetchFunc2 := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return "cba", time.Millisecond * 100, nil
	}
	_, err = FetchWithString(ctx, cache, "string-key", fetchFunc2)
	ast.Nil(err)
	ast.Equal("abc", ret)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))

	ctx2 := WithNoUseCache(ctx)
	ret, err = FetchWithString(ctx2, cache, "string-key", fetchFunc2)
	ast.Nil(err)
	ast.Equal("cba", ret)
	ast.EqualValues(3, atomic.LoadInt32(&cnt))

	ret, err = FetchWithString(ctx, cache, "string-key", fetchFunc2)
	ast.Nil(err)
	ast.Equal("cba", ret)
	ast.EqualValues(3, atomic.LoadInt32(&cnt))
}

func TestFetchWithProtobuf(t *testing.T) {
	ast := assert.New(t)
	ctx := context.Background()

	cnt := int32(0)
	fetchFunc := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return &TempModelPb{
			IsMember: true,
			ExpireAt: 101,
		}, time.Millisecond * 100, nil
	}

	ret, err := FetchWithProtobuf(ctx, cache, "proto-key", fetchFunc, TempModelPb{})
	ast.Nil(err)
	ast.True(ret.(*TempModelPb).IsMember)
	ast.EqualValues(101, ret.(*TempModelPb).ExpireAt)
	ast.EqualValues(1, atomic.LoadInt32(&cnt))

	for i := 0; i < 10; i++ {
		// from bridger
		ret, err = FetchWithProtobuf(ctx, cache, "proto-key", fetchFunc, TempModelPb{})
		ast.Nil(err)
		ast.True(ret.(*TempModelPb).IsMember)
		ast.EqualValues(101, ret.(*TempModelPb).ExpireAt)
		ast.EqualValues(1, atomic.LoadInt32(&cnt))
	}

	time.Sleep(100 * time.Millisecond)
	ret, err = FetchWithProtobuf(ctx, cache, "proto-key", fetchFunc, TempModelPb{})
	ast.Nil(err)
	ast.True(ret.(*TempModelPb).IsMember)
	ast.EqualValues(101, ret.(*TempModelPb).ExpireAt)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))
}

func TestFetchWithNumber(t *testing.T) {
	ast := assert.New(t)
	ctx := context.Background()

	cnt := int32(0)
	fetchFunc := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return int64(9887), time.Millisecond * 100, nil
	}

	ret, err := FetchWithNumber(ctx, cache, "number-key", fetchFunc)
	ast.Nil(err)
	ast.EqualValues(float64(9887), ret)
	ast.EqualValues(1, atomic.LoadInt32(&cnt))

	for i := 0; i < 10; i++ {
		// from bridger
		ret, err = FetchWithNumber(ctx, cache, "number-key", fetchFunc)
		ast.Nil(err)
		ast.EqualValues(float64(9887), ret)
		ast.EqualValues(1, atomic.LoadInt32(&cnt))
	}

	time.Sleep(100 * time.Millisecond)
	ret, err = FetchWithNumber(ctx, cache, "number-key", fetchFunc)
	ast.Nil(err)
	ast.EqualValues(float64(9887), ret)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))

	fetchFunc2 := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return 1024, time.Millisecond * 100, nil
	}
	_, err = FetchWithNumber(ctx, cache, "number-key", fetchFunc2)
	ast.Nil(err)
	ast.EqualValues(float64(9887), ret)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))

	// WithNoUseCache
	ctx2 := WithNoUseCache(ctx)
	ret, err = FetchWithNumber(ctx2, cache, "number-key", fetchFunc2)
	ast.Nil(err)
	ast.EqualValues(float64(1024), ret)
	ast.EqualValues(3, atomic.LoadInt32(&cnt))

	ret, err = FetchWithNumber(ctx, cache, "number-key", fetchFunc2)
	ast.Nil(err)
	ast.EqualValues(float64(1024), ret)
	ast.EqualValues(3, atomic.LoadInt32(&cnt))
}

func TestFetchWithArray(t *testing.T) {
	ast := assert.New(t)
	ctx := context.Background()

	cnt := int32(0)
	fetchFunc := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return []*TempModel{
			{
				Name: "peter",
				Age:  23,
				ID:   123123,
			},
			{
				Name: "tome",
				Age:  33,
				ID:   123,
			},
		}, time.Millisecond * 100, nil
	}

	ret, err := FetchWithArray(ctx, cache, "array-key", fetchFunc, []*TempModel{})
	ast.Nil(err)
	value, ok := ret.([]*TempModel)
	for _, v := range value {
		ast.Condition(func() (success bool) {
			success = (v.Name == "peter" && v.Age == 23 && v.ID == 123123) ||
				(v.Name == "tome" && v.Age == 33 && v.ID == 123)
			return
		})
	}
	ast.Equal(2, len(value))
	ast.True(ok)

	// from bridger
	for i := 0; i < 10; i++ {
		ret, err = FetchWithArray(ctx, cache, "array-key", fetchFunc, []*TempModel{})
		ast.Nil(err)
		value, ok = ret.([]*TempModel)
		for _, v := range value {
			ast.Condition(func() (success bool) {
				success = (v.Name == "peter" && v.Age == 23 && v.ID == 123123) ||
					(v.Name == "tome" && v.Age == 33 && v.ID == 123)
				return
			})
		}
		ast.Equal(2, len(value))
		ast.True(ok)
	}

	time.Sleep(100 * time.Millisecond)
	ret, err = FetchWithArray(ctx, cache, "array-key", fetchFunc, []*TempModel{})
	ast.Nil(err)
	value, ok = ret.([]*TempModel)
	for _, v := range value {
		ast.Condition(func() (success bool) {
			success = (v.Name == "peter" && v.Age == 23 && v.ID == 123123) ||
				(v.Name == "tome" && v.Age == 33 && v.ID == 123)
			return
		})
	}
	ast.Equal(2, len(value))
	ast.True(ok)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))

	fetchFunc2 := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return []*TempModel{
			{
				Name: "peter1",
				Age:  233,
				ID:   1231233,
			},
			{
				Name: "tome1",
				Age:  333,
				ID:   1233,
			},
		}, time.Millisecond * 100, nil
	}
	_, err = FetchWithArray(ctx, cache, "array-key", fetchFunc2, []*TempModel{})
	ast.Nil(err)
	value, ok = ret.([]*TempModel)
	for _, v := range value {
		ast.Condition(func() (success bool) {
			success = (v.Name == "peter" && v.Age == 23 && v.ID == 123123) ||
				(v.Name == "tome" && v.Age == 33 && v.ID == 123)
			return
		})
	}
	ast.Equal(2, len(value))
	ast.True(ok)
	ast.EqualValues(2, atomic.LoadInt32(&cnt))

	// WithNoUseCache
	ctx2 := WithNoUseCache(ctx)
	ret, err = FetchWithArray(ctx2, cache, "array-key", fetchFunc2, []*TempModel{})
	ast.Nil(err)
	value, ok = ret.([]*TempModel)
	for _, v := range value {
		ast.Condition(func() (success bool) {
			success = (v.Name == "peter1" && v.Age == 233 && v.ID == 1231233) ||
				(v.Name == "tome1" && v.Age == 333 && v.ID == 1233)
			return
		})
	}
	ast.Equal(2, len(value))
	ast.True(ok)
	ast.EqualValues(3, atomic.LoadInt32(&cnt))

	ret, err = FetchWithArray(ctx, cache, "array-key", fetchFunc2, []*TempModel{})
	ast.Nil(err)
	value, ok = ret.([]*TempModel)
	for _, v := range value {
		ast.Condition(func() (success bool) {
			success = (v.Name == "peter1" && v.Age == 233 && v.ID == 1231233) ||
				(v.Name == "tome1" && v.Age == 333 && v.ID == 1233)
			return
		})
	}
	ast.Equal(2, len(value))
	ast.True(ok)
	ast.EqualValues(3, atomic.LoadInt32(&cnt))
}

func TestFetchWithArray2(t *testing.T) {
	ast := assert.New(t)
	ctx := context.Background()

	cnt := int32(0)
	fetchFunc := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return []string{
			"1",
			"2",
			"3",
			"4",
			"5",
		}, time.Millisecond * 100, nil
	}

	ret, err := FetchWithArray(ctx, cache, "array-key1", fetchFunc, []string{})
	ast.Nil(err)
	value, ok := ret.([]string)
	ast.Equal(strings.Join(value, ","), "1,2,3,4,5")
	ast.Equal(5, len(value))
	ast.True(ok)

	// from bridger
	for i := 0; i < 10; i++ {
		ret, err = FetchWithArray(ctx, cache, "array-key1", fetchFunc, []string{})
		ast.Nil(err)
		value, ok = ret.([]string)
		ast.Equal(strings.Join(value, ","), "1,2,3,4,5")
		ast.Equal(5, len(value))
		ast.True(ok)
	}

	time.Sleep(100 * time.Millisecond)
	ret, err = FetchWithArray(ctx, cache, "array-key1", fetchFunc, []string{})
	ast.Nil(err)
	value, ok = ret.([]string)
	ast.Equal(strings.Join(value, ","), "1,2,3,4,5")
	ast.Equal(5, len(value))
	ast.True(ok)

	fetchFunc2 := func() (interface{}, time.Duration, error) {
		atomic.AddInt32(&cnt, 1)
		return []string{
			"11",
			"22",
			"33",
			"44",
			"55",
		}, time.Millisecond * 100, nil
	}
	_, err = FetchWithArray(ctx, cache, "array-key1", fetchFunc2, []string{})
	ast.Nil(err)
	value, ok = ret.([]string)
	ast.Equal(strings.Join(value, ","), "1,2,3,4,5")
	ast.Equal(5, len(value))
	ast.True(ok)

	// WithNoUseCache
	ctx2 := WithNoUseCache(ctx)
	ret, err = FetchWithArray(ctx2, cache, "array-key1", fetchFunc2, []string{})
	ast.Nil(err)
	value, ok = ret.([]string)
	ast.Equal(strings.Join(value, ","), "11,22,33,44,55")
	ast.Equal(5, len(value))
	ast.True(ok)

	ret, err = FetchWithArray(ctx, cache, "array-key1", fetchFunc2, []string{})
	ast.Nil(err)
	value, ok = ret.([]string)
	ast.Equal(strings.Join(value, ","), "11,22,33,44,55")
	ast.Equal(5, len(value))
	ast.True(ok)
}

func TestFetchIncludeKeys(t *testing.T) {
	ctx := context.Background()
	fetchFunc := func() (interface{}, time.Duration, error) {
		return &TempModel{
			Name: "peter",
			Age:  23,
			ID:   123123,
		}, time.Millisecond * 100, nil
	}

	count := 10
	keys := make([]string, 0, count)
	for i := 0; i < count; i++ {
		key := fmt.Sprintf("json-key-%v", i)
		keys = append(keys, key)
		ret, err := FetchWithJSON(ctx, cache, key, fetchFunc, TempModel{})
		assert.Nil(t, err)
		assert.Equal(t, "peter", ret.(*TempModel).Name)
		assert.EqualValues(t, 23, ret.(*TempModel).Age)
		assert.EqualValues(t, 123123, ret.(*TempModel).ID)
	}

	keys = append(keys, "1", "2", "3")

	rets := make([]*TempModel, 0, count)
	var excludeKeys []interface{}
	err := FetchWithIncludeKeys(ctx, cache, func(value interface{}) error {
		ret, ok := value.(*TempModel)
		if !ok {
			return errors.New("invalid value")
		}
		rets = append(rets, ret)
		return nil
	}, func(outerKey string) {
		excludeKeys = append(excludeKeys, outerKey)
	}, JSONDecode(TempModel{}), keys...)

	assert.Nil(t, err)
	assert.Equal(t, count, len(rets))
	assert.Equal(t, 3, len(excludeKeys))
}

type TempModel struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	ID   uint64 `json:"id"`
}
