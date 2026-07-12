package ikafka

import "testing"

func TestNewSegmentTopicProducerRequiresTopic(t *testing.T) {
	t.Parallel()

	_, err := NewSegmentTopicProducer(&ProducerConfig{
		Brokers: []string{"127.0.0.1:9092"},
	})
	if err == nil {
		t.Fatal("NewSegmentTopicProducer() error = nil, want topic required error")
	}
}

func TestNewSegmentTopicProducerBindsWriterTopic(t *testing.T) {
	t.Parallel()

	producer, err := NewSegmentTopicProducer(&ProducerConfig{
		Brokers: []string{"127.0.0.1:9092"},
		Topic:   "configured-topic",
	})
	if err != nil {
		t.Fatalf("NewSegmentTopicProducer() error = %v", err)
	}

	if producer.writer.Topic != "configured-topic" {
		t.Fatalf("writer topic = %q, want configured-topic", producer.writer.Topic)
	}
}
