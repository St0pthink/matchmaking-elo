package rating_service

import (
	"context"
	"fmt"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

func (s *RatingService) GetPlayerInfo(ctx context.Context, id uint64) (*models.Player, error) {
	players, err := s.playerStorage.GetPlayersByIDs(ctx, []uint64{id})
	if err != nil {
		return nil, err
	}
	if len(players) == 0 {
		return nil, fmt.Errorf("игрок %d: %w", id, models.ErrNotFound)
	}
	return players[0], nil
}
