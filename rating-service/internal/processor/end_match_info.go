package processor

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

func (p *EndMatchProcessor) Handle(ctx context.Context, results []*models.MatchResult) error {
	return p.ratingService.ChangeRatings(ctx, results)
}
