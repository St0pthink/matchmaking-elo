package bootstrap

import (
	server "github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/api"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/matchmaking_service"
)

func InitMatchmakingServiceAPI(matchmakingService *matchmaking_service.MatchmakingService) *server.MatchmakingServiceAPI {
	return server.NewMatchmakingServiceAPI(matchmakingService)
}
