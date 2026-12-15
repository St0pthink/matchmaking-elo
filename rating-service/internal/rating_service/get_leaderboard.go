package rating_service

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

func (s *RatingService) GetLeaderboard(ctx context.Context) ([]*models.Player, error) {
	return s.leaderboardStorage.GetTopPlayers(ctx, s.leaderboardSize)
}
