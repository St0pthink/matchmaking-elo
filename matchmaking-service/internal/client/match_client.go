package client

import (
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/match_api"
)

const callTimeout = 3 * time.Second

type MatchClient struct {
	matchAPI match_api.MatchServiceClient
}

func NewMatchClient(matchAPI match_api.MatchServiceClient) *MatchClient {
	return &MatchClient{
		matchAPI: matchAPI,
	}
}
