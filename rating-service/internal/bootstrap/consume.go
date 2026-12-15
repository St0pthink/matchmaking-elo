package bootstrap

import (
	"fmt"

	"github.com/St0pthink/matchmaking-elo/rating-service/config"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/consumer"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/processor"
)

func InitEndMatchConsumer(cfg *config.Config, endMatchProcessor *processor.EndMatchProcessor) *consumer.EndMatchConsumer {
	brokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return consumer.NewEndMatchConsumer(endMatchProcessor, brokers, cfg.Kafka.MatchFinishedTopicName, cfg.Kafka.BatchSize, cfg.Kafka.BatchTimeout)
}
