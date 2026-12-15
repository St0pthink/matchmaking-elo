package match_service

import (
	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *MatchServiceSuite) TestGetMatchesByStatusSuccess() {
	want := []*models.Match{{ID: 17, Status: models.StatusNew}}

	s.matchStorage.EXPECT().GetMatchesByStatus(s.ctx, models.StatusNew).Return(want, nil)

	matches, err := s.matchService.GetMatchesByStatus(s.ctx, "new")

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), matches, want)
}

func (s *MatchServiceSuite) TestGetMatchesByStatusUnknown() {
	_, err := s.matchService.GetMatchesByStatus(s.ctx, "abc")

	assert.ErrorIs(s.T(), err, models.ErrValidation)
}
