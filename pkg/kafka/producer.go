package kafka

import (
	"context"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// Producer is a thin wrapper around kafka-go's Writer.
// It publishes messages to a single Kafka topic.
//
// Usage:
//
//	p := kafka.NewProducer([]string{"localhost:9092"}, "bet.placed", logger)
//	defer p.Close()
//	p.Publish(ctx, []byte("user-123"), jsonPayload)
type Producer struct {
	writer *kafka.Writer
	log    *zap.Logger
}

// NewProducer creates a Kafka producer that sends messages to the given topic.
// It uses the key for partitioning. Messages with the same key always go to
// the same partition, guaranteeing ordering per key.
func NewProducer(brokers []string, topic string, log *zap.Logger) *Producer {
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.Hash{}, // key-based partitioning
		RequiredAcks: kafka.RequireAll,
		Async:        false, // synchronous writes → we know immediately if publish failed
	}

	return &Producer{writer: w, log: log}
}

// Publish sends a single message to Kafka.
//   - key: used for partitioning (e.g. user_id or event_id).
//   - value: the JSON payload.
func (p *Producer) Publish(ctx context.Context, key, value []byte) error {
	msg := kafka.Message{
		Key:   key,
		Value: value,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		p.log.Error("failed to publish kafka message",
			zap.String("topic", p.writer.Topic),
			zap.Error(err),
		)
		return err
	}

	p.log.Debug("kafka message published",
		zap.String("topic", p.writer.Topic),
		zap.String("key", string(key)),
	)
	return nil
}

// Close flushes pending messages and releases resources.
func (p *Producer) Close() error {
	return p.writer.Close()
}
