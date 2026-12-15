package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/pb/match_api"
	"github.com/samber/lo"
)

func (s *MatchServiceAPI) GetMatchesByStatus(ctx context.Context, req *match_api.GetMatchesByStatusRequest) (*match_api.GetMatchesByStatusResponse, error) {
	matches, err := s.matchService.GetMatchesByStatus(ctx, req.Status)
	if err != nil {
		return nil, mapError(err)
	}
	return &match_api.GetMatchesByStatusResponse{Matches: mapMatches(matches)}, nil
}

func mapMatches(matches []*models.Match) []*match_api.MatchModel {
	return lo.Map(matches, func(match *models.Match, _ int) *match_api.MatchModel {
		return mapMatch(match)
	})
}
