package matchmaking_service

import (
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"github.com/stretchr/testify/mock"
	"gotest.tools/v3/assert"
)

func readyPair() []*models.Ticket {
	joined := time.Now().Add(-time.Second)
	return []*models.Ticket{
		{PlayerID: 5, Rating: 1000, Status: models.StatusSearching, JoinedAt: joined},
		{PlayerID: 6, Rating: 1016, Status: models.StatusSearching, JoinedAt: joined},
	}
}

func (s *MatchmakingServiceSuite) TestFindMatchesCreatesMatch() {
	tickets := readyPair()

	s.queueStorage.EXPECT().GetQueue(s.ctx).Return(tickets, nil)
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(true, nil)
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(6)).Return(true, nil)
	s.queueStorage.EXPECT().NextMatchID(s.ctx).Return(17, nil)
	s.makeMatchProducer.EXPECT().SendMatchesCreated(s.ctx, []*models.NewMatch{
		{MatchID: 17, Player1ID: 5, Player1Rating: 1000, Player2ID: 6, Player2Rating: 1016},
	}).Return(nil)
	s.queueStorage.EXPECT().SaveTickets(s.ctx, tickets).Return(nil)

	err := s.matchmakingService.FindMatches(s.ctx)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), tickets[0].Status, models.StatusFound)
	assert.Equal(s.T(), tickets[1].MatchID, uint64(17))
}

func (s *MatchmakingServiceSuite) TestFindMatchesFirstLeft() {
	s.queueStorage.EXPECT().GetQueue(s.ctx).Return(readyPair(), nil)
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(false, nil)

	err := s.matchmakingService.FindMatches(s.ctx)

	assert.NilError(s.T(), err)
}

func (s *MatchmakingServiceSuite) TestFindMatchesSecondLeftFirstReturns() {
	s.queueStorage.EXPECT().GetQueue(s.ctx).Return(readyPair(), nil)
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(true, nil)
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(6)).Return(false, nil)
	s.queueStorage.EXPECT().AddToQueue(s.ctx, mock.MatchedBy(func(t *models.Ticket) bool {
		return t.PlayerID == 5 && t.Status == models.StatusSearching
	})).Return(nil)

	err := s.matchmakingService.FindMatches(s.ctx)

	assert.NilError(s.T(), err)
}

func (s *MatchmakingServiceSuite) TestFindMatchesKafkaDownReturnsPlayers() {
	tickets := readyPair()

	s.queueStorage.EXPECT().GetQueue(s.ctx).Return(tickets, nil)
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(true, nil)
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(6)).Return(true, nil)
	s.queueStorage.EXPECT().NextMatchID(s.ctx).Return(17, nil)
	s.makeMatchProducer.EXPECT().SendMatchesCreated(s.ctx, mock.Anything).Return(errStorage)
	s.queueStorage.EXPECT().AddToQueue(s.ctx, mock.MatchedBy(func(t *models.Ticket) bool {
		return t.Status == models.StatusSearching && t.MatchID == 0
	})).Return(nil).Times(2)

	err := s.matchmakingService.FindMatches(s.ctx)

	assert.ErrorIs(s.T(), err, errStorage)
}

func (s *MatchmakingServiceSuite) TestFindMatchesExpired() {
	ticket := &models.Ticket{PlayerID: 5, Rating: 1000, Status: models.StatusSearching, JoinedAt: time.Now().Add(-7 * time.Minute)}

	s.queueStorage.EXPECT().GetQueue(s.ctx).Return([]*models.Ticket{ticket}, nil)
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(true, nil)
	s.queueStorage.EXPECT().SaveTickets(s.ctx, []*models.Ticket{ticket}).Return(nil)

	err := s.matchmakingService.FindMatches(s.ctx)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), ticket.Status, models.StatusNotFound)
}

func (s *MatchmakingServiceSuite) TestFindMatchesExpiredAlreadyLeft() {
	ticket := &models.Ticket{PlayerID: 5, JoinedAt: time.Now().Add(-7 * time.Minute)}

	s.queueStorage.EXPECT().GetQueue(s.ctx).Return([]*models.Ticket{ticket}, nil)
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(false, nil)

	err := s.matchmakingService.FindMatches(s.ctx)

	assert.NilError(s.T(), err)
}

func (s *MatchmakingServiceSuite) TestFindMatchesStorageErrors() {
	s.queueStorage.EXPECT().GetQueue(s.ctx).Return(nil, errStorage).Once()
	assert.ErrorIs(s.T(), s.matchmakingService.FindMatches(s.ctx), errStorage)

	expired := &models.Ticket{PlayerID: 5, JoinedAt: time.Now().Add(-7 * time.Minute)}
	s.queueStorage.EXPECT().GetQueue(s.ctx).Return([]*models.Ticket{expired}, nil).Once()
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(false, errStorage).Once()
	assert.ErrorIs(s.T(), s.matchmakingService.FindMatches(s.ctx), errStorage)

	expired = &models.Ticket{PlayerID: 5, JoinedAt: time.Now().Add(-7 * time.Minute)}
	s.queueStorage.EXPECT().GetQueue(s.ctx).Return([]*models.Ticket{expired}, nil).Once()
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(true, nil).Once()
	s.queueStorage.EXPECT().SaveTickets(s.ctx, mock.Anything).Return(errStorage).Once()
	assert.ErrorIs(s.T(), s.matchmakingService.FindMatches(s.ctx), errStorage)

	s.queueStorage.EXPECT().GetQueue(s.ctx).Return(readyPair(), nil).Once()
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(5)).Return(true, nil).Once()
	s.queueStorage.EXPECT().TakeFromQueue(s.ctx, uint64(6)).Return(true, nil).Once()
	s.queueStorage.EXPECT().NextMatchID(s.ctx).Return(0, errStorage).Once()
	s.queueStorage.EXPECT().AddToQueue(s.ctx, mock.Anything).Return(nil).Times(2)
	assert.NilError(s.T(), s.matchmakingService.FindMatches(s.ctx))
}

func (s *MatchmakingServiceSuite) TestReturnToQueueError() {
	tickets := readyPair()

	s.queueStorage.EXPECT().AddToQueue(s.ctx, mock.Anything).Return(errStorage).Times(2)

	s.matchmakingService.returnToQueue(s.ctx, tickets)
}
