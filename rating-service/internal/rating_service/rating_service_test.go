package rating_service

import (
	"context"
	"errors"
	"testing"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/rating_service/mocks"
	"github.com/stretchr/testify/suite"
)

var errStorage = errors.New("хранилище недоступно")

type RatingServiceSuite struct {
	suite.Suite
	ctx                context.Context
	playerStorage      *mocks.PlayerStorage
	leaderboardStorage *mocks.LeaderboardStorage
	ratingService      *RatingService
}

func (s *RatingServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.playerStorage = mocks.NewPlayerStorage(s.T())
	s.leaderboardStorage = mocks.NewLeaderboardStorage(s.T())
	s.ratingService = NewRatingService(s.playerStorage, s.leaderboardStorage, 3, 10, 1000, 10, 32)
}

func TestRatingServiceSuite(t *testing.T) {
	suite.Run(t, new(RatingServiceSuite))
}
