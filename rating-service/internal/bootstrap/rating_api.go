package bootstrap

import (
	server "github.com/St0pthink/matchmaking-elo/rating-service/internal/api"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/rating_service"
)

func InitRatingServiceAPI(ratingService *rating_service.RatingService) *server.RatingServiceAPI {
	return server.NewRatingServiceAPI(ratingService)
}
