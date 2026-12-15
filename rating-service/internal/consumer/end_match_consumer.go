package consumer

import (
	"context"
	"time"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

type endMatchProcessor interface {
	Handle(ctx context.Context, results []*models.MatchResult) error
}

type EndMatchConsumer struct {
	endMatchProcessor endMatchProcessor
	brokers           []string
	topicName         string
	batchSize         int
	batchTimeout      time.Duration
}

func NewEndMatchConsumer(endMatchProcessor endMatchProcessor, brokers []string, topicName string, batchSize int, batchTimeout time.Duration) *EndMatchConsumer {
	return &EndMatchConsumer{
		endMatchProcessor: endMatchProcessor,
		brokers:           brokers,
		topicName:         topicName,
		batchSize:         batchSize,
		batchTimeout:      batchTimeout,
	}
}
