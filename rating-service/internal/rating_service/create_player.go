package rating_service

import (
	"context"
	"log/slog"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

func (s *RatingService) CreatePlayer(ctx context.Context, nickname string) (*models.Player, error) {
	if err := s.validateNickname(nickname); err != nil {
		return nil, err
	}
	player := &models.Player{
		Nickname: nickname,
		Rating:   s.startRating,
	}
	id, err := s.playerStorage.AddPlayer(ctx, player)
	if err != nil {
		return nil, err
	}
	player.ID = id
	if err := s.leaderboardStorage.SetRatings(ctx, []*models.Player{player}); err != nil {
		slog.Error("игрок не попал в лидерборд", "id", player.ID, "error", err.Error())
	}
	return player, nil
}
