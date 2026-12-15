package rating_service

import (
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *RatingServiceSuite) TestGetLeaderboard() {
	want := []*models.Player{{ID: 5, Nickname: "vasya", Rating: 1016}, {ID: 6, Nickname: "petya", Rating: 984}}

	s.leaderboardStorage.EXPECT().GetTopPlayers(s.ctx, 10).Return(want, nil)

	players, err := s.ratingService.GetLeaderboard(s.ctx)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), players, want)
}
