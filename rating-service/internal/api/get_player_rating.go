package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/pb/rating_api"
	"github.com/samber/lo"
)

func (s *RatingServiceAPI) GetPlayersRating(ctx context.Context, req *rating_api.GetPlayersRatingRequest) (*rating_api.GetPlayersRatingResponse, error) {
	players, err := s.ratingService.GetPlayersRating(ctx, req.Ids)
	if err != nil {
		return nil, mapError(err)
	}
	return &rating_api.GetPlayersRatingResponse{Players: mapPlayers(players)}, nil
}

func mapPlayers(players []*models.Player) []*rating_api.PlayerModel {
	return lo.Map(players, func(player *models.Player, _ int) *rating_api.PlayerModel {
		return mapPlayer(player)
	})
}
