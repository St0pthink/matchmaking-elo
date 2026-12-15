package processor

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
)

type matchService interface {
	MakeMatches(ctx context.Context, matches []*models.NewMatch) error
}

type MakeMatchProcessor struct {
	matchService matchService
}

func NewMakeMatchProcessor(matchService matchService) *MakeMatchProcessor {
	return &MakeMatchProcessor{
		matchService: matchService,
	}
}
