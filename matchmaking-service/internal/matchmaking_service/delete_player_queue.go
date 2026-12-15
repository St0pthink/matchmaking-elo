package matchmaking_service

import (
	"context"
	"fmt"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
)

func (s *MatchmakingService) DeletePlayerQueue(ctx context.Context, playerID uint64) error {
	taken, err := s.queueStorage.TakeFromQueue(ctx, playerID)
	if err != nil {
		return err
	}
	if !taken {
		return fmt.Errorf("игрок %d не в очереди: %w", playerID, models.ErrNotFound)
	}
	return s.queueStorage.DeleteTicket(ctx, playerID)
}
