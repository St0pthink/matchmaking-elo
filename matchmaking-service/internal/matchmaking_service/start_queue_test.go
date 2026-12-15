package matchmaking_service

import (
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"github.com/stretchr/testify/mock"
	"gotest.tools/v3/assert"
)

func (s *MatchmakingServiceSuite) TestStartQueueSuccess() {
	s.queueStorage.EXPECT().IsInQueue(s.ctx, uint64(5)).Return(false, nil)
	s.matchClient.EXPECT().HasActiveMatch(s.ctx, uint64(5)).Return(false, nil)
	s.ratingClient.EXPECT().GetPlayerRating(s.ctx, uint64(5)).Return(1016, nil)
	s.queueStorage.EXPECT().AddToQueue(s.ctx, mock.MatchedBy(func(t *models.Ticket) bool {
		return t.PlayerID == 5 && t.Rating == 1016 && t.Status == models.StatusSearching && !t.JoinedAt.IsZero()
	})).Return(nil)

	ticket, err := s.matchmakingService.StartQueue(s.ctx, 5)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), ticket.Rating, 1016)
}

func (s *MatchmakingServiceSuite) TestStartQueueAlreadyInQueue() {
	s.queueStorage.EXPECT().IsInQueue(s.ctx, uint64(5)).Return(true, nil)

	_, err := s.matchmakingService.StartQueue(s.ctx, 5)

	assert.ErrorIs(s.T(), err, models.ErrAlreadyInQueue)
}

func (s *MatchmakingServiceSuite) TestStartQueueHasActiveMatch() {
	s.queueStorage.EXPECT().IsInQueue(s.ctx, uint64(5)).Return(false, nil)
	s.matchClient.EXPECT().HasActiveMatch(s.ctx, uint64(5)).Return(true, nil)

	_, err := s.matchmakingService.StartQueue(s.ctx, 5)

	assert.ErrorIs(s.T(), err, models.ErrHasActiveMatch)
}

func (s *MatchmakingServiceSuite) TestStartQueueUnknownPlayer() {
	s.queueStorage.EXPECT().IsInQueue(s.ctx, uint64(5)).Return(false, nil)
	s.matchClient.EXPECT().HasActiveMatch(s.ctx, uint64(5)).Return(false, nil)
	s.ratingClient.EXPECT().GetPlayerRating(s.ctx, uint64(5)).Return(0, models.ErrNotFound)

	_, err := s.matchmakingService.StartQueue(s.ctx, 5)

	assert.ErrorIs(s.T(), err, models.ErrNotFound)
}

func (s *MatchmakingServiceSuite) TestStartQueueErrors() {
	s.queueStorage.EXPECT().IsInQueue(s.ctx, uint64(5)).Return(false, errStorage).Once()
	_, err := s.matchmakingService.StartQueue(s.ctx, 5)
	assert.ErrorIs(s.T(), err, errStorage)

	s.queueStorage.EXPECT().IsInQueue(s.ctx, uint64(6)).Return(false, nil)
	s.matchClient.EXPECT().HasActiveMatch(s.ctx, uint64(6)).Return(false, errStorage)
	_, err = s.matchmakingService.StartQueue(s.ctx, 6)
	assert.ErrorIs(s.T(), err, errStorage)

	s.queueStorage.EXPECT().IsInQueue(s.ctx, uint64(7)).Return(false, nil)
	s.matchClient.EXPECT().HasActiveMatch(s.ctx, uint64(7)).Return(false, nil)
	s.ratingClient.EXPECT().GetPlayerRating(s.ctx, uint64(7)).Return(1000, nil)
	s.queueStorage.EXPECT().AddToQueue(s.ctx, mock.Anything).Return(errStorage)
	_, err = s.matchmakingService.StartQueue(s.ctx, 7)
	assert.ErrorIs(s.T(), err, errStorage)
}
