package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/pb/rating_api"
)

func (s *RatingServiceAPI) CreatePlayer(ctx context.Context, req *rating_api.CreatePlayerRequest) (*rating_api.CreatePlayerResponse, error) {
	player, err := s.ratingService.CreatePlayer(ctx, req.Nickname)
	if err != nil {
		return nil, mapError(err)
	}
	return &rating_api.CreatePlayerResponse{
		Id:       player.ID,
		Nickname: player.Nickname,
		Rating:   int32(player.Rating),
	}, nil
}
