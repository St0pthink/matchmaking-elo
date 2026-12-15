package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/pb/rating_api"
)

type ratingService interface {
	CreatePlayer(ctx context.Context, nickname string) (*models.Player, error)
	GetLeaderboard(ctx context.Context) ([]*models.Player, error)
	GetPlayerInfo(ctx context.Context, id uint64) (*models.Player, error)
	GetPlayersRating(ctx context.Context, ids []uint64) ([]*models.Player, error)
}

type RatingServiceAPI struct {
	rating_api.UnimplementedRatingServiceServer
	ratingService ratingService
}

func NewRatingServiceAPI(ratingService ratingService) *RatingServiceAPI {
	return &RatingServiceAPI{
		ratingService: ratingService,
	}
}
