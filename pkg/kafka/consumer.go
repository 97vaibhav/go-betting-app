package kafka

import (
	"context"
	"errors"
	"io"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// MessageHandler is the callback invoked for each Kafka message.
// If the handler returns nil, the message offset is committed.
// If it returns an error, the message will be retried (not committed).
type MessageHandler func(ctx context.Context, key, value []byte) error

// Consumer is a thin wrapper around kafka-go's Reader (consumer-group mode).
// It reads messages from a single topic and calls a handler for each one.
//
// Usage:
//
//	c := kafka.NewConsumer([]string{"localhost:9092"}, "match.event", "betting-service", logger)
//	defer c.Close()
//	c.Consume(ctx, func(ctx context.Context, key, value []byte) error {
//	    // process message
//	    return nil
//	})
type Consumer struct {
	reader *kafka.Reader
	log    *zap.Logger
}

// NewConsumer creates a Kafka consumer that joins the given consumer group.
// All instances with the same groupID share the partitions (load balancing).
func NewConsumer(brokers []string, topic, groupID string, log *zap.Logger) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1,    // fetch as soon as 1 byte is available
		MaxBytes: 10e6, // 10 MB max per fetch
	})

	return &Consumer{reader: r, log: log}
}

// Consume starts a blocking loop that reads messages one at a time.
// For each message, it calls handler. If handler returns nil, the offset
// is committed. The loop exits when ctx is cancelled or an unrecoverable error occurs.
func (c *Consumer) Consume(ctx context.Context, handler MessageHandler) {
	c.log.Info("kafka consumer started",
		zap.String("topic", c.reader.Config().Topic),
		zap.String("group", c.reader.Config().GroupID),
	)

	for {
		// FetchMessage does NOT auto-commit. We commit after successful processing.
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, io.EOF) {
				c.log.Info("kafka consumer shutting down")
				return
			}
			c.log.Error("kafka fetch error", zap.Error(err))
			continue
		}

		c.log.Debug("kafka message received",
			zap.String("topic", msg.Topic),
			zap.Int("partition", msg.Partition),
			zap.Int64("offset", msg.Offset),
			zap.String("key", string(msg.Key)),
		)

		// Process the message
		if err := handler(ctx, msg.Key, msg.Value); err != nil {
			c.log.Error("failed to handle kafka message",
				zap.String("topic", msg.Topic),
				zap.Int64("offset", msg.Offset),
				zap.Error(err),
			)
			// Don't commit — the message will be re-delivered on next fetch.
			continue
		}

		// Commit the offset after successful processing
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			c.log.Error("failed to commit kafka offset", zap.Error(err))
		}
	}
}

// Close releases the consumer resources.
func (c *Consumer) Close() error {
	return c.reader.Close()
}
