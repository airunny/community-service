package ikafka

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/segmentio/kafka-go"
)

type SegmentConsumer struct {
	reader *kafka.Reader
	ctx    context.Context
	cancel context.CancelFunc
}

type SegmentConsumerDo func(message kafka.Message) error

func NewSegmentConsumer(cfg *ConsumerConfig) (*SegmentConsumer, error) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     cfg.Brokers,
		GroupID:     cfg.GroupID,
		GroupTopics: cfg.Topics,
		ErrorLogger: &logger{level: log.LevelError},
	})

	ctx, cancel := context.WithCancel(context.Background())
	return &SegmentConsumer{
		reader: r,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

func (s *SegmentConsumer) Start(do SegmentConsumerDo) error {
	go func() {
		for {
			m, err := s.reader.FetchMessage(s.ctx)
			if err != nil {
				if errors.Is(err, context.Canceled) {
					return
				}
				_ = log.GetLogger().Log(log.LevelError, "kafka", fmt.Sprintf("kafka consumer error: %v", err))

				if isRecoverableError(err) {
					time.Sleep(time.Second)
					continue
				}
				return
			}
			err = do(m)
			if err != nil {
				_ = log.GetLogger().Log(log.LevelError, "kafka", fmt.Sprintf("do message error: %v", err))
				continue
			}

			if err = s.reader.CommitMessages(s.ctx, m); err != nil {
				_ = log.GetLogger().Log(log.LevelError, "kafka", fmt.Sprintf("commit message error: %v", err))
			}

			if s.ctx.Err() != nil {
				return
			}
		}
	}()
	return nil
}

func (s *SegmentConsumer) Close() error {
	s.cancel()
	return s.reader.Close()
}

func isRecoverableError(err error) bool {
	return !errors.Is(err, context.Canceled) &&
		!errors.Is(err, kafka.ErrGroupClosed)
}

type logger struct {
	level log.Level
}

func (l *logger) Printf(msg string, args ...interface{}) {
	_ = log.GetLogger().Log(l.level, "kafka", fmt.Sprintf(msg, args...))
}
