package bootstrap

import (
	"fmt"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/config"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/producer"
)

func InitMakeMatchProducer(cfg *config.Config) *producer.MakeMatchProducer {
	brokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return producer.NewMakeMatchProducer(brokers, cfg.Kafka.MatchCreatedTopicName, cfg.Kafka.BatchSize, cfg.Kafka.BatchTimeout)
}
