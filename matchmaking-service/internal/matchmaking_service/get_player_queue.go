package matchmaking_service

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
)

func (s *MatchmakingService) GetPlayerQueue(ctx context.Context, playerID uint64) (*models.Ticket, error) {
	return s.queueStorage.GetTicket(ctx, playerID)
}
