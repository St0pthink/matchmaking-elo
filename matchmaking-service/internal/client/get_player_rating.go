package client

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/rating_api"
	"github.com/pkg/errors"
)

func (c *RatingClient) GetPlayerRating(ctx context.Context, playerID uint64) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.ratingAPI.GetPlayersRating(ctx, &rating_api.GetPlayersRatingRequest{Ids: []uint64{playerID}})
	if err != nil {
		return 0, errors.Wrap(err, "вызов rating-service")
	}
	if len(resp.Players) == 0 {
		return 0, errors.Wrapf(models.ErrNotFound, "игрок %d", playerID)
	}
	return int(resp.Players[0].Rating), nil
}
