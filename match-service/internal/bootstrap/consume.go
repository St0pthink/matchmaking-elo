package bootstrap

import (
	"fmt"

	"github.com/St0pthink/matchmaking-elo/match-service/config"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/consumer"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/processor"
)

func InitMakeMatchConsumer(cfg *config.Config, makeMatchProcessor *processor.MakeMatchProcessor) *consumer.MakeMatchConsumer {
	brokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return consumer.NewMakeMatchConsumer(makeMatchProcessor, brokers, cfg.Kafka.MatchCreatedTopicName, cfg.Kafka.BatchSize, cfg.Kafka.ConsumeBatchTimeout)
}
