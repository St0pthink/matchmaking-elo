package producer

import (
	"time"

	"github.com/segmentio/kafka-go"
)

type EndMatchProducer struct {
	writer *kafka.Writer
}

func NewEndMatchProducer(brokers []string, topicName string, batchSize int, batchTimeout time.Duration) *EndMatchProducer {
	return &EndMatchProducer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topicName,
			Balancer:     &kafka.Hash{},
			BatchSize:    batchSize,
			BatchTimeout: batchTimeout,
			RequiredAcks: kafka.RequireAll,
		},
	}
}
