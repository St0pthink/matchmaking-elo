package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/pb/rating_api"
	"github.com/samber/lo"
)

func (s *RatingServiceAPI) GetLeaderboard(ctx context.Context, req *rating_api.GetLeaderboardRequest) (*rating_api.GetLeaderboardResponse, error) {
	players, err := s.ratingService.GetLeaderboard(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &rating_api.GetLeaderboardResponse{Players: mapLeaderboard(players)}, nil
}

func mapLeaderboard(players []*models.Player) []*rating_api.LeaderboardModel {
	return lo.Map(players, func(player *models.Player, _ int) *rating_api.LeaderboardModel {
		return &rating_api.LeaderboardModel{
			Id:       player.ID,
			Nickname: player.Nickname,
			Rating:   int32(player.Rating),
		}
	})
}
