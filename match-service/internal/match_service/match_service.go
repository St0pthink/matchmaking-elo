package match_service

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
)

type MatchStorage interface {
	AddMatches(ctx context.Context, matches []*models.NewMatch) error
	GetMatchesByStatus(ctx context.Context, status string) ([]*models.Match, error)
	GetMatchByID(ctx context.Context, id uint64) (*models.Match, error)
	HasActiveMatch(ctx context.Context, playerID uint64) (bool, error)
	FinishMatch(ctx context.Context, id, winnerID uint64) (bool, error)
}

type EndMatchProducer interface {
	SendMatchFinished(ctx context.Context, result *models.MatchResult) error
}

type MatchService struct {
	matchStorage     MatchStorage
	endMatchProducer EndMatchProducer
}

func NewMatchService(matchStorage MatchStorage, endMatchProducer EndMatchProducer) *MatchService {
	return &MatchService{
		matchStorage:     matchStorage,
		endMatchProducer: endMatchProducer,
	}
}
