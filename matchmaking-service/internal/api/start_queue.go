package api

import (
	"context"
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/matchmaking_api"
)

func (s *MatchmakingServiceAPI) StartQueue(ctx context.Context, req *matchmaking_api.StartQueueRequest) (*matchmaking_api.StartQueueResponse, error) {
	ticket, err := s.matchmakingService.StartQueue(ctx, req.PlayerId)
	if err != nil {
		return nil, mapError(err)
	}
	return &matchmaking_api.StartQueueResponse{Ticket: mapTicket(ticket)}, nil
}

func mapTicket(ticket *models.Ticket) *matchmaking_api.TicketModel {
	return &matchmaking_api.TicketModel{
		PlayerId: ticket.PlayerID,
		Rating:   int32(ticket.Rating),
		Status:   ticket.Status,
		JoinedAt: ticket.JoinedAt.Format(time.RFC3339),
		MatchId:  ticket.MatchID,
	}
}
