package match_service

import (
	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *MatchServiceSuite) TestMakeMatches() {
	matches := []*models.NewMatch{{MatchID: 17, Player1ID: 5, Player1Rating: 1000, Player2ID: 6, Player2Rating: 1016}}

	s.matchStorage.EXPECT().AddMatches(s.ctx, matches).Return(nil)

	err := s.matchService.MakeMatches(s.ctx, matches)

	assert.NilError(s.T(), err)
}
