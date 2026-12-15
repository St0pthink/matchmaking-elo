package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/matchmaking_api"
)

type matchmakingService interface {
	StartQueue(ctx context.Context, playerID uint64) (*models.Ticket, error)
	GetPlayerQueue(ctx context.Context, playerID uint64) (*models.Ticket, error)
	DeletePlayerQueue(ctx context.Context, playerID uint64) error
}

type MatchmakingServiceAPI struct {
	matchmaking_api.UnimplementedMatchmakingServiceServer
	matchmakingService matchmakingService
}

func NewMatchmakingServiceAPI(matchmakingService matchmakingService) *MatchmakingServiceAPI {
	return &MatchmakingServiceAPI{
		matchmakingService: matchmakingService,
	}
}
