package rocketmq

import (
	"context"
	"fmt"
	"time"

	client "github.com/apache/rocketmq-clients/golang/v5"
	"github.com/apache/rocketmq-clients/golang/v5/credentials"
	"github.com/go-kratos/kratos/v2/log"
)

var (
	awaitDuration           = time.Second * 5
	maxMessageNum     int32 = 16
	invisibleDuration       = time.Second * 20
)

type Config struct {
	Endpoint      string `json:"endpoint"`
	AccessKey     string `json:"access_key"`
	AccessSecret  string `json:"access_secret"`
	Namespace     string `json:"namespace"`
	ConsumerGroup string `json:"consumer_group"`
	Topic         string `json:"topic"`
}

type SimpleConsumer struct {
	consumer client.SimpleConsumer
	ctx      context.Context
	cancel   context.CancelFunc
}

type DoFunc func(mv *client.MessageView) error

func NewSimpleConsumer(c *Config) (*SimpleConsumer, error) {
	filters := map[string]*client.FilterExpression{
		c.Topic: client.SUB_ALL,
	}

	simpleConsumer, err := client.NewSimpleConsumer(&client.Config{
		Endpoint:      c.Endpoint,
		NameSpace:     c.Namespace,
		ConsumerGroup: c.ConsumerGroup,
		Credentials: &credentials.SessionCredentials{
			AccessKey:    c.AccessKey,
			AccessSecret: c.AccessSecret,
		},
	},
		client.WithSimpleAwaitDuration(awaitDuration),
		client.WithSimpleSubscriptionExpressions(filters),
	)
	if err != nil {
		return nil, err
	}

	err = simpleConsumer.Start()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	return &SimpleConsumer{
		consumer: simpleConsumer,
		ctx:      ctx,
		cancel:   cancel,
	}, nil
}

func (c *SimpleConsumer) Start(do DoFunc) {
	go func() {
		for {
			select {
			case <-c.ctx.Done():
				return
			default:
				mvs, err := c.consumer.Receive(c.ctx, maxMessageNum, invisibleDuration)
				if err != nil {
					_ = log.GetLogger().Log(log.LevelError, "msg", "rocketmq consumer receive error", err)
					continue
				}

				if len(mvs) == 0 {
					time.Sleep(time.Millisecond * 100)
					continue
				}

				for _, mv := range mvs {
					if doErr := do(mv); doErr != nil {
						_ = log.GetLogger().Log(log.LevelError, "msg", fmt.Sprintf("rocketmq consumer handle %v error %v, skip ack for retry", mv, doErr))
						continue
					}
					err = c.consumer.Ack(c.ctx, mv)
					if err != nil {
						_ = log.GetLogger().Log(log.LevelError, "msg", fmt.Sprintf("rocketmq consumer ack %v error %v", mv, err))
					}
				}
			}
		}
	}()
}

func (c *SimpleConsumer) Close() error {
	c.cancel()
	return c.consumer.GracefulStop()
}
