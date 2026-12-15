package bootstrap

import (
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/processor"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/rating_service"
)

func InitEndMatchProcessor(ratingService *rating_service.RatingService) *processor.EndMatchProcessor {
	return processor.NewEndMatchProcessor(ratingService)
}
