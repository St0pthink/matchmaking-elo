package rating_service

import (
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *RatingServiceSuite) TestCreatePlayerSuccess() {
	saved := &models.Player{ID: 5, Nickname: "vasya", Rating: 1000}

	s.playerStorage.EXPECT().AddPlayer(s.ctx, &models.Player{Nickname: "vasya", Rating: 1000}).Return(5, nil)
	s.leaderboardStorage.EXPECT().SetRatings(s.ctx, []*models.Player{saved}).Return(nil)

	player, err := s.ratingService.CreatePlayer(s.ctx, "vasya")

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), player, saved)
}

func (s *RatingServiceSuite) TestCreatePlayerStorageError() {
	s.playerStorage.EXPECT().AddPlayer(s.ctx, &models.Player{Nickname: "vasya", Rating: 1000}).Return(0, errStorage)

	_, err := s.ratingService.CreatePlayer(s.ctx, "vasya")

	assert.ErrorIs(s.T(), err, errStorage)
}

func (s *RatingServiceSuite) TestCreatePlayerLeaderboardError() {
	saved := &models.Player{ID: 5, Nickname: "vasya", Rating: 1000}

	s.playerStorage.EXPECT().AddPlayer(s.ctx, &models.Player{Nickname: "vasya", Rating: 1000}).Return(5, nil)
	s.leaderboardStorage.EXPECT().SetRatings(s.ctx, []*models.Player{saved}).Return(errStorage)

	player, err := s.ratingService.CreatePlayer(s.ctx, "vasya")

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), player.ID, uint64(5))
}

func (s *RatingServiceSuite) TestCreatePlayerBadNickname() {
	for _, nickname := range []string{"", "ab", "abcdefghijk", "9vasya", "_vasya", "вася", "va sya", "va__sya"} {
		_, err := s.ratingService.CreatePlayer(s.ctx, nickname)

		assert.ErrorIs(s.T(), err, models.ErrValidation, nickname)
	}
}
