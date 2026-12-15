package matchmaking_service

import (
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *MatchmakingServiceSuite) TestGetPlayerQueue() {
	want := &models.Ticket{PlayerID: 5, Status: models.StatusFound, MatchID: 17}

	s.queueStorage.EXPECT().GetTicket(s.ctx, uint64(5)).Return(want, nil)

	ticket, err := s.matchmakingService.GetPlayerQueue(s.ctx, 5)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), ticket, want)
}
