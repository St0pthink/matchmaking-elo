package rating_service

import (
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *RatingServiceSuite) TestGetPlayersRating() {
	want := []*models.Player{{ID: 5, Rating: 1016}, {ID: 6, Rating: 984}}

	s.playerStorage.EXPECT().GetPlayersByIDs(s.ctx, []uint64{5, 6}).Return(want, nil)

	players, err := s.ratingService.GetPlayersRating(s.ctx, []uint64{5, 6})

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), players, want)
}
