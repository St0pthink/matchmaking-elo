package rating_service

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

func (s *RatingService) GetPlayersRating(ctx context.Context, ids []uint64) ([]*models.Player, error) {
	return s.playerStorage.GetPlayersByIDs(ctx, ids)
}
