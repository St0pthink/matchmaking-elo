package consumer

import (
	"context"
	"time"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
)

type makeMatchProcessor interface {
	Handle(ctx context.Context, matches []*models.NewMatch) error
}

type MakeMatchConsumer struct {
	makeMatchProcessor makeMatchProcessor
	brokers            []string
	topicName          string
	batchSize          int
	batchTimeout       time.Duration
}

func NewMakeMatchConsumer(makeMatchProcessor makeMatchProcessor, brokers []string, topicName string, batchSize int, batchTimeout time.Duration) *MakeMatchConsumer {
	return &MakeMatchConsumer{
		makeMatchProcessor: makeMatchProcessor,
		brokers:            brokers,
		topicName:          topicName,
		batchSize:          batchSize,
		batchTimeout:       batchTimeout,
	}
}
