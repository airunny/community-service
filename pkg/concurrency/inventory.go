package concurrency

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"git.kuainiujinke.com/ma/channel-service/pkg/ormhelper"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang/groupcache/singleflight"
	"github.com/redis/go-redis/v9"
)

const (
	FieldInventory = "inventory"
	FieldSend      = "send"
)

const (
	deductScript = `
local inv = redis.call("HGET", KEYS[1], "inventory")
if not inv then return 0 end
inv = tonumber(inv)
local delta = tonumber(ARGV[1])
if delta <= 0 or inv < delta then return 0 end
redis.call("HINCRBY", KEYS[1], "inventory", -delta)
redis.call("HINCRBY", KEYS[1], "send", delta)
return 1
`
	rollbackScript = `
local send = redis.call("HGET", KEYS[1], "send")
if not send or tonumber(send) < tonumber(ARGV[1]) then
    return 0
end
redis.call("HINCRBY", KEYS[1], "send", -ARGV[1])
redis.call("HINCRBY", KEYS[1], "inventory", ARGV[1])
return 1
`
)

var (
	ErrNotExists = errors.New("key not exists")
	DefaultTTL   = time.Minute * 5
	channelName  = "inventory_change"
)

type Manager struct {
	sync.RWMutex
	redisClient *redis.Client
	items       map[string]*call
	ttl         time.Duration
	single      *singleflight.Group
	stop        chan struct{}
}

func NewManager(redisClient *redis.Client) (*Manager, error) {
	m := &Manager{
		redisClient: redisClient,
		items:       make(map[string]*call),
		ttl:         DefaultTTL,
		single:      &singleflight.Group{},
		stop:        make(chan struct{}),
	}
	err := m.startSubscribe(context.Background())
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) Add(ctx context.Context, key string, inventory int32) error {
	return m.redisClient.HMSet(ctx, key, FieldInventory, inventory, FieldSend, 0).Err()
}

func (m *Manager) Delete(ctx context.Context, key string) error {
	return m.redisClient.Del(ctx, key).Err()
}

func (m *Manager) Detect(ctx context.Context, key string, quantity int64) (success bool, err error) {
	// 1、in memory
	success, err = m.detectInMemory(ctx, key, quantity)
	if err != nil {
		return false, err
	}

	if !success {
		return false, nil
	}

	defer func() {
		if !success {
			m.incrInMemory(key, quantity)
		}
	}()

	// 2、in redis
	var ret interface{}
	ret, err = m.redisClient.Eval(ctx, deductScript, []string{key}, quantity).Result()
	if err != nil {
		return false, err
	}

	var (
		ok       bool
		redisRet int64
	)
	redisRet, ok = ret.(int64)
	if !ok {
		return false, nil
	}
	success = redisRet == 1
	return success, nil
}

func (m *Manager) Rollback(ctx context.Context, key string, quantity int64) {
	m.incrInMemory(key, quantity)
	m.redisClient.Eval(ctx, rollbackScript, []string{key}, quantity)
}

func (m *Manager) IncrInventory(ctx context.Context, key string, quantity int32) error {
	return m.redisClient.HIncrBy(ctx, key, FieldInventory, int64(quantity)).Err()
}

func (m *Manager) IncrSend(ctx context.Context, key string, quantity int32) error {
	return m.redisClient.HIncrBy(ctx, key, FieldSend, int64(quantity)).Err()
}

func (m *Manager) GetInventory(ctx context.Context, key string) (inventory int64, send int64, err error) {
	ret := m.redisClient.HGetAll(ctx, key)
	val := ret.Val()
	err = ret.Err()
	if err != nil && !errors.Is(err, redis.Nil) {
		return 0, 0, ormhelper.WrapErr(err)
	}

	if err != nil {
		return 0, 0, nil
	}

	inv, ok := val[FieldInventory]
	if ok {
		inventory, _ = strconv.ParseInt(inv, 10, 64)
	}

	sen, ok := val[FieldSend]
	if ok {
		send, _ = strconv.ParseInt(sen, 10, 64)
	}
	return inventory, send, nil
}

func (m *Manager) GetLocalInventory(key string) (int64, error) {
	m.RLock()
	item, ok := m.items[key]
	if ok && !item.isExpired() {
		m.RUnlock()
		return item.getInventory(), nil
	}
	m.RUnlock()
	return 0, ErrNotExists
}

func (m *Manager) Publish(ctx context.Context, key string) error {
	return m.redisClient.Publish(ctx, channelName, key).Err()
}

func (m *Manager) Stop() {
	close(m.stop)
}

func (m *Manager) startSubscribe(ctx context.Context) error {
	ps := m.redisClient.Subscribe(ctx, channelName)
	_, err := ps.Receive(ctx)
	if err != nil {
		return err
	}

	log.Infof("Subscribed to channel: %s", channelName)

	ch := ps.Channel()
	go func() {
		for {
			select {
			case <-m.stop:
				log.Infof("Subscribed channel %s closed", channelName)
				return
			case msg := <-ch:
				log.Infof("Received message: %s", msg.Payload)
				m.deleteLocal(msg.Payload)
			}
		}
	}()
	return nil
}

func (m *Manager) deleteLocal(key string) {
	m.Lock()
	defer m.Unlock()
	delete(m.items, key)
}

func (m *Manager) detectInMemory(ctx context.Context, key string, quantity int64) (bool, error) {
	m.RLock()
	item, ok := m.items[key]
	if ok && !item.isExpired() {
		m.RUnlock()
		return item.deduct(quantity), nil
	}
	m.RUnlock()

	var err error
	item, err = m.fetch(ctx, key)
	if err != nil {
		return false, err
	}
	return item.deduct(quantity), nil
}

func (m *Manager) incrInMemory(key string, quantity int64) {
	m.RLock()
	item, ok := m.items[key]
	if ok && !item.isExpired() {
		m.RUnlock()
		item.incr(quantity)
		return
	}
	m.RUnlock()
}

func (m *Manager) fetch(ctx context.Context, key string) (*call, error) {
	m.RLock()
	item, ok := m.items[key]
	if ok && !item.isExpired() {
		m.RUnlock()
		return item, nil
	}
	m.RUnlock()

	// 使用single.Do确保只有一个goroutine执行回调
	newItem, err := m.single.Do(key, func() (interface{}, error) {
		m.Lock()
		defer m.Unlock()
		if item, ok = m.items[key]; ok && !item.isExpired() {
			return item, nil
		}

		inventory, _, err := m.GetInventory(ctx, key)
		if err != nil {
			return nil, err
		}

		newItem := newCall(inventory, time.Now().Add(m.ttl).Unix())
		m.items[key] = newItem
		return newItem, nil
	})
	if err != nil {
		return nil, err
	}
	return newItem.(*call), nil
}

type call struct {
	inventory int64 // 库存
	expireAt  int64
}

func newCall(inventory, expireAt int64) *call {
	return &call{
		inventory: inventory,
		expireAt:  expireAt,
	}
}

func (i *call) isExpired() bool {
	return time.Now().Unix() > i.expireAt
}

func (i *call) getInventory() int64 {
	return atomic.LoadInt64(&i.inventory)
}

func (i *call) deduct(quantity int64) bool {
	if quantity <= 0 {
		return false
	}

	for {
		old := atomic.LoadInt64(&i.inventory) // 原子读取当前值
		if old < quantity {
			return false // 库存不足直接返回
		}
		if atomic.CompareAndSwapInt64(&i.inventory, old, old-quantity) {
			return true // 扣减成功
		}
	}
}

func (i *call) incr(quantity int64) {
	if quantity <= 0 {
		return
	}
	atomic.AddInt64(&i.inventory, quantity)
}
