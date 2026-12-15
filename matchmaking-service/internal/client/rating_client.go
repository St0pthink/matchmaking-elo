package client

import "github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/rating_api"

type RatingClient struct {
	ratingAPI rating_api.RatingServiceClient
}

func NewRatingClient(ratingAPI rating_api.RatingServiceClient) *RatingClient {
	return &RatingClient{
		ratingAPI: ratingAPI,
	}
}
