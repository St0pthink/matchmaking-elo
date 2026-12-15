package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/pb/match_api"
)

func (s *MatchServiceAPI) PutMatchResult(ctx context.Context, req *match_api.PutMatchResultRequest) (*match_api.PutMatchResultResponse, error) {
	match, err := s.matchService.PutMatchResult(ctx, req.Id, req.WinnerId)
	if err != nil {
		return nil, mapError(err)
	}
	return &match_api.PutMatchResultResponse{Match: mapMatch(match)}, nil
}
