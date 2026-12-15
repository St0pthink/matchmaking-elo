package matchmaking_service

import (
	"context"
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
)

func (s *MatchmakingService) StartQueue(ctx context.Context, playerID uint64) (*models.Ticket, error) {
	inQueue, err := s.queueStorage.IsInQueue(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if inQueue {
		return nil, models.ErrAlreadyInQueue
	}
	hasActiveMatch, err := s.matchClient.HasActiveMatch(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if hasActiveMatch {
		return nil, models.ErrHasActiveMatch
	}
	rating, err := s.ratingClient.GetPlayerRating(ctx, playerID)
	if err != nil {
		return nil, err
	}

	ticket := &models.Ticket{
		PlayerID: playerID,
		Rating:   rating,
		Status:   models.StatusSearching,
		JoinedAt: time.Now(),
	}
	if err := s.queueStorage.AddToQueue(ctx, ticket); err != nil {
		return nil, err
	}
	return ticket, nil
}
