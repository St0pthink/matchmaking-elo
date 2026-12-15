package bootstrap

import (
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/config"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/client"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/matchmaking_service"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/producer"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/rd"
)

func InitMatchmakingService(queueStorage *rd.RDstorage, matchClient *client.MatchClient, ratingClient *client.RatingClient, makeMatchProducer *producer.MakeMatchProducer, cfg *config.Config) *matchmaking_service.MatchmakingService {
	settings := matchmaking_service.Settings(cfg.MatchmakingSettings)
	return matchmaking_service.NewMatchmakingService(queueStorage, matchClient, ratingClient, makeMatchProducer, settings)
}
