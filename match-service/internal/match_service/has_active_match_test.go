package match_service

import "gotest.tools/v3/assert"

func (s *MatchServiceSuite) TestHasActiveMatch() {
	s.matchStorage.EXPECT().HasActiveMatch(s.ctx, uint64(5)).Return(true, nil)

	hasActiveMatch, err := s.matchService.HasActiveMatch(s.ctx, 5)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), hasActiveMatch)
}
