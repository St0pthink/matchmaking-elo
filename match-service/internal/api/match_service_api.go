package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/pb/match_api"
)

type matchService interface {
	GetMatchesByStatus(ctx context.Context, status string) ([]*models.Match, error)
	GetMatchInfo(ctx context.Context, id uint64) (*models.Match, error)
	PutMatchResult(ctx context.Context, id, winnerID uint64) (*models.Match, error)
	HasActiveMatch(ctx context.Context, playerID uint64) (bool, error)
}

type MatchServiceAPI struct {
	match_api.UnimplementedMatchServiceServer
	matchService matchService
}

func NewMatchServiceAPI(matchService matchService) *MatchServiceAPI {
	return &MatchServiceAPI{
		matchService: matchService,
	}
}
