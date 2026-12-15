package processor

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
)

func (p *MakeMatchProcessor) Handle(ctx context.Context, matches []*models.NewMatch) error {
	return p.matchService.MakeMatches(ctx, matches)
}
