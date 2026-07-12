package ikafka

import (
	"crypto/tls"
	"fmt"
	"sync"
	"time"

	"github.com/IBM/sarama"
	"github.com/go-kratos/kratos/v2/log"
)

type Producer struct {
	transactionIDGenerator int32
	producersLock          sync.Mutex
	producers              []sarama.SyncProducer
	producerProvider       func() sarama.SyncProducer
}

func NewProducer(cfg *ProducerConfig) (*Producer, error) {
	if len(cfg.Brokers) == 0 {
		return nil, fmt.Errorf("empty brokers %v", cfg.Brokers)
	}

	version, err := sarama.ParseKafkaVersion(cfg.Version)
	if err != nil {
		return nil, err
	}

	conFunc := newProducerConfig(cfg, version)

	p := &Producer{}
	p.producerProvider = func() sarama.SyncProducer {
		config := conFunc()
		suffix := p.transactionIDGenerator
		if config.Producer.Transaction.ID != "" {
			p.transactionIDGenerator++
			config.Producer.Transaction.ID = config.Producer.Transaction.ID + "-" + fmt.Sprint(suffix)
		}

		var producer sarama.SyncProducer
		producer, err = sarama.NewSyncProducer(cfg.Brokers, config)
		if err != nil {
			panic(err)
		}
		return producer
	}
	return p, nil
}

func newProducerConfig(cfg *ProducerConfig, version sarama.KafkaVersion) func() *sarama.Config {
	return func() *sarama.Config {
		conf := sarama.NewConfig()
		conf.Version = version
		conf.Producer.Retry.Max = 3
		conf.Producer.RequiredAcks = sarama.RequiredAcks(cfg.RequiredAcks) // 保证消息不丢失
		conf.Producer.Return.Successes = true
		// conf.Producer.Idempotent = true                             // 保证幂等
		// conf.Producer.Return.Errors = true                          // 发生错误时需要记录
		conf.Producer.Partitioner = sarama.NewRoundRobinPartitioner // 轮训的方式
		// conf.Producer.Transaction.Retry.Backoff = 10                // 事务失败尝试时间间隔
		// conf.Producer.Transaction.ID = "producer"                   // 生产者ID
		// conf.Net.MaxOpenRequests = 1
		conf.Net.SASL.Enable = cfg.EnableSASL
		conf.Net.TLS.Enable = cfg.EnableTLS
		conf.Producer.Compression = sarama.CompressionGZIP
		if cfg.Username != "" && cfg.Password != "" {
			conf.Net.SASL.User = cfg.Username
			conf.Net.SASL.Password = cfg.Password
			conf.Net.TLS.Config = &tls.Config{
				InsecureSkipVerify: true,
			}
		}

		switch cfg.Algorithm {
		case "sha512":
			conf.Net.SASL.SCRAMClientGeneratorFunc = func() sarama.SCRAMClient { return &XDGSCRAMClient{HashGeneratorFcn: SHA512} }
			conf.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA512
		case "sha256":
			conf.Net.SASL.SCRAMClientGeneratorFunc = func() sarama.SCRAMClient { return &XDGSCRAMClient{HashGeneratorFcn: SHA256} }
			conf.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA256
		}
		return conf
	}
}

func (p *Producer) SendMessage(topic string, value sarama.Encoder, opts ...MessageOption) (int32, int64, error) {
	o := defaultMessageOption()
	for _, opt := range opts {
		opt(o)
	}

	producer := p.Borrow()
	defer p.Release(producer)
	return producer.SendMessage(&sarama.ProducerMessage{
		Topic:     topic,
		Key:       o.Key,
		Value:     value,
		Headers:   o.Headers,
		Metadata:  o.Metadata,
		Offset:    o.Offset,
		Partition: o.Partition,
		Timestamp: time.Now(),
	})
}

func (p *Producer) Borrow() (producer sarama.SyncProducer) {
	p.producersLock.Lock()
	defer p.producersLock.Unlock()

	if len(p.producers) == 0 {
		for {
			producer = p.producerProvider()
			if producer != nil {
				return
			}
		}
	}

	index := len(p.producers) - 1
	producer = p.producers[index]
	p.producers = p.producers[:index]
	return
}

func (p *Producer) Release(producer sarama.SyncProducer) {
	p.producersLock.Lock()
	defer p.producersLock.Unlock()

	if producer.TxnStatus()&sarama.ProducerTxnFlagInError != 0 {
		_ = producer.Close()
		return
	}
	p.producers = append(p.producers, producer)
}

func (p *Producer) Close() {
	p.producersLock.Lock()
	defer p.producersLock.Unlock()

	for _, producer := range p.producers {
		err := producer.Close()
		if err != nil {
			log.Errorf("close producer err:%v", err)
		}
	}
	p.producers = p.producers[:0]
}
