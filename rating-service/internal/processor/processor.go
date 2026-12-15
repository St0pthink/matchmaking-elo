package processor

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

type ratingService interface {
	ChangeRatings(ctx context.Context, results []*models.MatchResult) error
}

type EndMatchProcessor struct {
	ratingService ratingService
}

func NewEndMatchProcessor(ratingService ratingService) *EndMatchProcessor {
	return &EndMatchProcessor{
		ratingService: ratingService,
	}
}
