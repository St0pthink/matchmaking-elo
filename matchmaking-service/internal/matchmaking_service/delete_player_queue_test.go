package matchmaking_service

import (
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *MatchmakingServiceSuite) TestDeletePlayerQueueSuccess() {
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(true, nil)
	s.queueStorage.EXPECT().DeleteTicket(s.ctx, uint64(5)).Return(nil)

	err := s.matchmakingService.DeletePlayerQueue(s.ctx, 5)

	assert.NilError(s.T(), err)
}

func (s *MatchmakingServiceSuite) TestDeletePlayerQueueNotInQueue() {
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(false, nil)

	err := s.matchmakingService.DeletePlayerQueue(s.ctx, 5)

	assert.ErrorIs(s.T(), err, models.ErrNotFound)
}

func (s *MatchmakingServiceSuite) TestDeletePlayerQueueStorageError() {
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(false, errStorage)

	err := s.matchmakingService.DeletePlayerQueue(s.ctx, 5)

	assert.ErrorIs(s.T(), err, errStorage)
}
