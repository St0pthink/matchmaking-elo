package rating_service

import (
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *RatingServiceSuite) TestFillLeaderboardSuccess() {
	players := []*models.Player{{ID: 5, Nickname: "vasya", Rating: 1016}}

	s.playerStorage.EXPECT().GetAllPlayers(s.ctx).Return(players, nil)
	s.leaderboardStorage.EXPECT().SetRatings(s.ctx, players).Return(nil)

	err := s.ratingService.FillLeaderboard(s.ctx)

	assert.NilError(s.T(), err)
}

func (s *RatingServiceSuite) TestFillLeaderboardStorageError() {
	s.playerStorage.EXPECT().GetAllPlayers(s.ctx).Return(nil, errStorage)

	err := s.ratingService.FillLeaderboard(s.ctx)

	assert.ErrorIs(s.T(), err, errStorage)
}
