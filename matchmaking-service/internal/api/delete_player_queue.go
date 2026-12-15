package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/matchmaking_api"
)

func (s *MatchmakingServiceAPI) DeletePlayerQueue(ctx context.Context, req *matchmaking_api.DeletePlayerQueueRequest) (*matchmaking_api.DeletePlayerQueueResponse, error) {
	err := s.matchmakingService.DeletePlayerQueue(ctx, req.PlayerId)
	if err != nil {
		return nil, mapError(err)
	}
	return &matchmaking_api.DeletePlayerQueueResponse{}, nil
}
