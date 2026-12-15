package match_service

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
)

func (s *MatchService) GetMatchInfo(ctx context.Context, id uint64) (*models.Match, error) {
	return s.matchStorage.GetMatchByID(ctx, id)
}
