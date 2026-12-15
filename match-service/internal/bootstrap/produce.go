package bootstrap

import (
	"fmt"

	"github.com/St0pthink/matchmaking-elo/match-service/config"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/producer"
)

func InitEndMatchProducer(cfg *config.Config) *producer.EndMatchProducer {
	brokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return producer.NewEndMatchProducer(brokers, cfg.Kafka.MatchFinishedTopicName, cfg.Kafka.BatchSize, cfg.Kafka.ProduceBatchTimeout)
}
