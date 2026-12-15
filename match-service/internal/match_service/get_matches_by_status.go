package match_service

import (
	"context"
	"fmt"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
)

func (s *MatchService) GetMatchesByStatus(ctx context.Context, status string) ([]*models.Match, error) {
	if status != models.StatusNew && status != models.StatusFinished {
		return nil, fmt.Errorf("статус должен быть %s или %s: %w", models.StatusNew, models.StatusFinished, models.ErrValidation)
	}
	return s.matchStorage.GetMatchesByStatus(ctx, status)
}
