package api

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/matchmaking_api"
)

func (s *MatchmakingServiceAPI) GetPlayerQueue(ctx context.Context, req *matchmaking_api.GetPlayerQueueRequest) (*matchmaking_api.GetPlayerQueueResponse, error) {
	ticket, err := s.matchmakingService.GetPlayerQueue(ctx, req.PlayerId)
	if err != nil {
		return nil, mapError(err)
	}
	return &matchmaking_api.GetPlayerQueueResponse{Ticket: mapTicket(ticket)}, nil
}
