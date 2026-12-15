package bootstrap

import (
	"github.com/St0pthink/matchmaking-elo/match-service/internal/match_service"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/pg"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/producer"
)

func InitMatchService(matchStorage *pg.PGstorage, endMatchProducer *producer.EndMatchProducer) *match_service.MatchService {
	return match_service.NewMatchService(matchStorage, endMatchProducer)
}
