package api

import (
	"context"
	"time"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/pb/match_api"
	"github.com/samber/lo"
)

func (s *MatchServiceAPI) GetMatchInfo(ctx context.Context, req *match_api.GetMatchInfoRequest) (*match_api.GetMatchInfoResponse, error) {
	match, err := s.matchService.GetMatchInfo(ctx, req.Id)
	if err != nil {
		return nil, mapError(err)
	}
	return &match_api.GetMatchInfoResponse{Match: mapMatch(match)}, nil
}

func mapMatch(match *models.Match) *match_api.MatchModel {
	finishedAt := ""
	if match.FinishedAt != nil {
		finishedAt = match.FinishedAt.Format(time.RFC3339)
	}
	return &match_api.MatchModel{
		Id:         match.ID,
		Status:     match.Status,
		CreatedAt:  match.CreatedAt.Format(time.RFC3339),
		FinishedAt: finishedAt,
		Players: lo.Map(match.Players, func(player *models.MatchPlayer, _ int) *match_api.MatchPlayerModel {
			return &match_api.MatchPlayerModel{
				PlayerId:     player.PlayerID,
				RatingBefore: int32(player.RatingBefore),
				Result:       player.Result,
			}
		}),
	}
}
