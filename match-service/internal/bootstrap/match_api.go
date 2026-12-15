package bootstrap

import (
	server "github.com/St0pthink/matchmaking-elo/match-service/internal/api"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/match_service"
)

func InitMatchServiceAPI(matchService *match_service.MatchService) *server.MatchServiceAPI {
	return server.NewMatchServiceAPI(matchService)
}
