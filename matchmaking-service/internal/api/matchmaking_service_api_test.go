package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/api/mocks"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/matchmaking_api"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gotest.tools/v3/assert"
)

var ticket = &models.Ticket{PlayerID: 5, Rating: 1016, Status: models.StatusFound, MatchID: 17,
	JoinedAt: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}

type MatchmakingServiceAPISuite struct {
	suite.Suite
	ctx                context.Context
	matchmakingService *mocks.MatchmakingService
	api                *MatchmakingServiceAPI
}

func (s *MatchmakingServiceAPISuite) SetupTest() {
	s.ctx = context.Background()
	s.matchmakingService = mocks.NewMatchmakingService(s.T())
	s.api = NewMatchmakingServiceAPI(s.matchmakingService)
}

func (s *MatchmakingServiceAPISuite) TestStartQueueSuccess() {
	s.matchmakingService.EXPECT().StartQueue(s.ctx, uint64(5)).Return(ticket, nil)

	resp, err := s.api.StartQueue(s.ctx, &matchmaking_api.StartQueueRequest{PlayerId: 5})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), resp.Ticket.PlayerId, uint64(5))
	assert.Equal(s.T(), resp.Ticket.Rating, int32(1016))
	assert.Equal(s.T(), resp.Ticket.Status, "found")
	assert.Equal(s.T(), resp.Ticket.MatchId, uint64(17))
	assert.Equal(s.T(), resp.Ticket.JoinedAt, "2026-12-15T12:00:00Z")
}

func (s *MatchmakingServiceAPISuite) TestStartQueueAlreadyInQueue() {
	s.matchmakingService.EXPECT().StartQueue(s.ctx, uint64(5)).Return(nil, models.ErrAlreadyInQueue)

	_, err := s.api.StartQueue(s.ctx, &matchmaking_api.StartQueueRequest{PlayerId: 5})

	assert.Equal(s.T(), status.Code(err), codes.AlreadyExists)
}

func (s *MatchmakingServiceAPISuite) TestStartQueueHasActiveMatch() {
	s.matchmakingService.EXPECT().StartQueue(s.ctx, uint64(5)).Return(nil, models.ErrHasActiveMatch)

	_, err := s.api.StartQueue(s.ctx, &matchmaking_api.StartQueueRequest{PlayerId: 5})

	assert.Equal(s.T(), status.Code(err), codes.AlreadyExists)
}

func (s *MatchmakingServiceAPISuite) TestGetPlayerQueueSuccess() {
	s.matchmakingService.EXPECT().GetPlayerQueue(s.ctx, uint64(5)).Return(ticket, nil)

	resp, err := s.api.GetPlayerQueue(s.ctx, &matchmaking_api.GetPlayerQueueRequest{PlayerId: 5})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), resp.Ticket.MatchId, uint64(17))
}

func (s *MatchmakingServiceAPISuite) TestGetPlayerQueueNotFound() {
	s.matchmakingService.EXPECT().GetPlayerQueue(s.ctx, uint64(5)).Return(nil, models.ErrNotFound)

	_, err := s.api.GetPlayerQueue(s.ctx, &matchmaking_api.GetPlayerQueueRequest{PlayerId: 5})

	assert.Equal(s.T(), status.Code(err), codes.NotFound)
}

func (s *MatchmakingServiceAPISuite) TestDeletePlayerQueueSuccess() {
	s.matchmakingService.EXPECT().DeletePlayerQueue(s.ctx, uint64(5)).Return(nil)

	_, err := s.api.DeletePlayerQueue(s.ctx, &matchmaking_api.DeletePlayerQueueRequest{PlayerId: 5})

	assert.NilError(s.T(), err)
}

func (s *MatchmakingServiceAPISuite) TestDeletePlayerQueueError() {
	wantErr := errors.New("error")

	s.matchmakingService.EXPECT().DeletePlayerQueue(s.ctx, uint64(5)).Return(wantErr)

	_, err := s.api.DeletePlayerQueue(s.ctx, &matchmaking_api.DeletePlayerQueueRequest{PlayerId: 5})

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestMatchmakingServiceAPISuite(t *testing.T) {
	suite.Run(t, new(MatchmakingServiceAPISuite))
}
