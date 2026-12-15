package match_service

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
)

func (s *MatchService) MakeMatches(ctx context.Context, matches []*models.NewMatch) error {
	return s.matchStorage.AddMatches(ctx, matches)
}
