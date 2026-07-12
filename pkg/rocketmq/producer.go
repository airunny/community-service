package rocketmq

import (
	"context"

	client "github.com/apache/rocketmq-clients/golang/v5"
	"github.com/apache/rocketmq-clients/golang/v5/credentials"
)

type Producer struct {
	producer client.Producer
}

func NewProducer(c *Config) (*Producer, error) {
	producer, err := client.NewProducer(&client.Config{
		Endpoint:  c.Endpoint,
		NameSpace: c.Namespace,
		Credentials: &credentials.SessionCredentials{
			AccessKey:    c.AccessKey,
			AccessSecret: c.AccessSecret,
		},
	},
		client.WithMaxAttempts(3),
		client.WithTopics(c.Topic),
	)
	if err != nil {
		return nil, err
	}

	err = producer.Start()
	if err != nil {
		return nil, err
	}

	return &Producer{
		producer: producer,
	}, nil
}

func (p *Producer) Send(ctx context.Context, msg *client.Message) ([]*client.SendReceipt, error) {
	return p.producer.Send(ctx, msg)
}

func (p *Producer) SendAsync(ctx context.Context, msg *client.Message, callback func(context.Context, []*client.SendReceipt, error)) {
	p.producer.SendAsync(ctx, msg, callback)
}

func (p *Producer) Close() error {
	return p.producer.GracefulStop()
}
