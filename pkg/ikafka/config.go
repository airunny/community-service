package ikafka

import "time"

type ConsumerConfig struct {
	Brokers           []string      `json:"brokers" yaml:"brokers"`
	Topics            []string      `json:"topics" yaml:"topics"`
	GroupID           string        `json:"group_id" yaml:"group_id"`
	Username          string        `json:"username" yaml:"username"`
	Password          string        `json:"password" yaml:"password"`
	OffsetOldest      bool          `json:"offset_oldest" yaml:"offset_oldest"`
	EnableSASL        bool          `json:"enable_sasl" yaml:"enable_sasl"`
	EnableTLS         bool          `json:"enable_tls" yaml:"enable_tls"`
	Version           string        `json:"version" yaml:"version"`
	AutoCommit        bool          `json:"auto_commit" yaml:"auto_commit"`
	MaxProcessingTime time.Duration `json:"max_processing_time" yaml:"max_processing_time"`
}

type ProducerConfig struct {
	Brokers      []string `json:"brokers" yaml:"brokers"`
	Username     string   `json:"username" yaml:"username"`
	Password     string   `json:"password" yaml:"password"`
	EnableSASL   bool     `json:"enable_sasl" yaml:"enableSASL"`
	EnableTLS    bool     `json:"enable_tls" yaml:"enableTLS"`
	Version      string   `json:"version" yaml:"version"`
	Topic        string   `json:"topic" yaml:"topic"`
	EventName    string   `json:"event_name" yaml:"event_name"`
	Algorithm    string   `json:"algorithm"`
	RequiredAcks int      `json:"required_acks"`
}
