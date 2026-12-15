package producer

import (
	"time"

	"github.com/segmentio/kafka-go"
)

type MakeMatchProducer struct {
	writer *kafka.Writer
}

func NewMakeMatchProducer(brokers []string, topicName string, batchSize int, batchTimeout time.Duration) *MakeMatchProducer {
	return &MakeMatchProducer{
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
