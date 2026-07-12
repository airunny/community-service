package ikafka

import (
	"context"
	"crypto/tls"
	"errors"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	"github.com/segmentio/kafka-go/sasl/scram"
)

type SegmentTopicProducerMessage struct {
	Key     []byte
	Value   []byte
	Headers []kafka.Header
}

type SegmentTopicProducer struct {
	writer *kafka.Writer
}

func NewSegmentTopicProducer(cfg *ProducerConfig) (*SegmentTopicProducer, error) {
	if cfg == nil || strings.TrimSpace(cfg.Topic) == "" {
		return nil, errors.New("topic is empty")
	}

	transport := &kafka.Transport{
		DialTimeout: time.Second * 10,
	}

	if cfg.EnableTLS || cfg.EnableSASL {
		tlsCfg := &tls.Config{
			InsecureSkipVerify: true, // nolint:gosec
		}
		transport.TLS = tlsCfg
	}

	if cfg.EnableSASL && cfg.Username != "" && cfg.Password != "" {
		switch cfg.Algorithm {
		case "sha512":
			mechanism, err := scram.Mechanism(scram.SHA512, cfg.Username, cfg.Password)
			if err != nil {
				return nil, err
			}
			transport.SASL = mechanism
		case "sha256":
			mechanism, err := scram.Mechanism(scram.SHA256, cfg.Username, cfg.Password)
			if err != nil {
				return nil, err
			}
			transport.SASL = mechanism
		default:
			transport.SASL = plain.Mechanism{
				Username: cfg.Username,
				Password: cfg.Password,
			}
		}
	}

	w := &kafka.Writer{
		Addr:                   kafka.TCP(cfg.Brokers...),
		Topic:                  cfg.Topic,
		Balancer:               &kafka.RoundRobin{},
		Transport:              transport,
		RequiredAcks:           kafka.RequiredAcks(cfg.RequiredAcks),
		MaxAttempts:            3,
		WriteTimeout:           time.Second * 10,
		ReadTimeout:            time.Second * 10,
		BatchTimeout:           time.Millisecond * 5,
		AllowAutoTopicCreation: false,
		Compression:            kafka.Gzip,
		Logger:                 &logger{level: log.LevelInfo},
		ErrorLogger:            &logger{level: log.LevelError},
	}

	return &SegmentTopicProducer{writer: w}, nil
}

func (p *SegmentTopicProducer) SendMessage(ctx context.Context, msg SegmentTopicProducerMessage) error {
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:     msg.Key,
		Value:   msg.Value,
		Headers: msg.Headers,
		Time:    time.Now(),
	})
}

func (p *SegmentTopicProducer) Close() error {
	return p.writer.Close()
}
