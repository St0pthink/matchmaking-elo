package match_service

import (
	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *MatchServiceSuite) TestGetMatchInfo() {
	want := &models.Match{ID: 17, Status: models.StatusNew}

	s.matchStorage.EXPECT().GetMatchByID(s.ctx, uint64(17)).Return(want, nil)

	match, err := s.matchService.GetMatchInfo(s.ctx, 17)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), match, want)
}
