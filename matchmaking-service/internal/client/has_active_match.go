package client

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/match_api"
	"github.com/pkg/errors"
)

func (c *MatchClient) HasActiveMatch(ctx context.Context, playerID uint64) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.matchAPI.HasActiveMatch(ctx, &match_api.HasActiveMatchRequest{PlayerId: playerID})
	if err != nil {
		return false, errors.Wrap(err, "вызов match-service")
	}
	return resp.HasActiveMatch, nil
}
