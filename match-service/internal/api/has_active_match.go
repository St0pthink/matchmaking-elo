package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/pb/match_api"
)

func (s *MatchServiceAPI) HasActiveMatch(ctx context.Context, req *match_api.HasActiveMatchRequest) (*match_api.HasActiveMatchResponse, error) {
	hasActiveMatch, err := s.matchService.HasActiveMatch(ctx, req.PlayerId)
	if err != nil {
		return nil, mapError(err)
	}
	return &match_api.HasActiveMatchResponse{HasActiveMatch: hasActiveMatch}, nil
}
