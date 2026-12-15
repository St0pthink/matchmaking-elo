package rating_service

import (
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *RatingServiceSuite) TestGetPlayerInfoSuccess() {
	want := &models.Player{ID: 5, Nickname: "vasya", Rating: 1016, Games: 1, Wins: 1}

	s.playerStorage.EXPECT().GetPlayersByIDs(s.ctx, []uint64{5}).Return([]*models.Player{want}, nil)

	player, err := s.ratingService.GetPlayerInfo(s.ctx, 5)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), player, want)
}

func (s *RatingServiceSuite) TestGetPlayerInfoNotFound() {
	s.playerStorage.EXPECT().GetPlayersByIDs(s.ctx, []uint64{5}).Return(nil, nil)

	_, err := s.ratingService.GetPlayerInfo(s.ctx, 5)

	assert.ErrorIs(s.T(), err, models.ErrNotFound)
}

func (s *RatingServiceSuite) TestGetPlayerInfoStorageError() {
	s.playerStorage.EXPECT().GetPlayersByIDs(s.ctx, []uint64{5}).Return(nil, errStorage)

	_, err := s.ratingService.GetPlayerInfo(s.ctx, 5)

	assert.ErrorIs(s.T(), err, errStorage)
}
