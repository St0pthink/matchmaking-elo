package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/pb/rating_api"
)

func (s *RatingServiceAPI) GetPlayerInfo(ctx context.Context, req *rating_api.GetPlayerInfoRequest) (*rating_api.GetPlayerInfoResponse, error) {
	player, err := s.ratingService.GetPlayerInfo(ctx, req.Id)
	if err != nil {
		return nil, mapError(err)
	}
	return &rating_api.GetPlayerInfoResponse{Player: mapPlayer(player)}, nil
}

func mapPlayer(player *models.Player) *rating_api.PlayerModel {
	return &rating_api.PlayerModel{
		Id:       player.ID,
		Nickname: player.Nickname,
		Rating:   int32(player.Rating),
		Games:    int32(player.Games),
		Wins:     int32(player.Wins),
	}
}
