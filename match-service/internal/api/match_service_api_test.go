package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/api/mocks"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/pb/match_api"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gotest.tools/v3/assert"
)

var (
	startedAt = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	endedAt   = startedAt.Add(10 * time.Minute)
	match     = &models.Match{ID: 17, Status: models.StatusFinished, CreatedAt: startedAt, FinishedAt: &endedAt, Players: []*models.MatchPlayer{
		{PlayerID: 5, RatingBefore: 1000, Result: models.ResultWin},
		{PlayerID: 6, RatingBefore: 1016, Result: models.ResultLose},
	}}
)

type MatchServiceAPISuite struct {
	suite.Suite
	ctx          context.Context
	matchService *mocks.MatchService
	api          *MatchServiceAPI
}

func (s *MatchServiceAPISuite) SetupTest() {
	s.ctx = context.Background()
	s.matchService = mocks.NewMatchService(s.T())
	s.api = NewMatchServiceAPI(s.matchService)
}

func (s *MatchServiceAPISuite) TestGetMatchInfoSuccess() {
	s.matchService.EXPECT().GetMatchInfo(s.ctx, uint64(17)).Return(match, nil)

	resp, err := s.api.GetMatchInfo(s.ctx, &match_api.GetMatchInfoRequest{Id: 17})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), resp.Match.Id, uint64(17))
	assert.Equal(s.T(), resp.Match.Status, "finished")
	assert.Equal(s.T(), resp.Match.CreatedAt, "2026-12-15T12:00:00Z")
	assert.Equal(s.T(), resp.Match.FinishedAt, "2026-12-15T12:10:00Z")
	assert.Equal(s.T(), len(resp.Match.Players), 2)
	assert.Equal(s.T(), resp.Match.Players[1].PlayerId, uint64(6))
	assert.Equal(s.T(), resp.Match.Players[1].RatingBefore, int32(1016))
	assert.Equal(s.T(), resp.Match.Players[1].Result, "lose")
}

func (s *MatchServiceAPISuite) TestGetMatchInfoNotFound() {
	s.matchService.EXPECT().GetMatchInfo(s.ctx, uint64(17)).Return(nil, models.ErrNotFound)

	_, err := s.api.GetMatchInfo(s.ctx, &match_api.GetMatchInfoRequest{Id: 17})

	assert.Equal(s.T(), status.Code(err), codes.NotFound)
}

func (s *MatchServiceAPISuite) TestGetMatchesByStatusSuccess() {
	s.matchService.EXPECT().GetMatchesByStatus(s.ctx, "finished").Return([]*models.Match{match}, nil)

	resp, err := s.api.GetMatchesByStatus(s.ctx, &match_api.GetMatchesByStatusRequest{Status: "finished"})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), len(resp.Matches), 1)
	assert.Equal(s.T(), resp.Matches[0].Id, uint64(17))
}

func (s *MatchServiceAPISuite) TestGetMatchesByStatusValidationError() {
	s.matchService.EXPECT().GetMatchesByStatus(s.ctx, "abc").Return(nil, models.ErrValidation)

	_, err := s.api.GetMatchesByStatus(s.ctx, &match_api.GetMatchesByStatusRequest{Status: "abc"})

	assert.Equal(s.T(), status.Code(err), codes.InvalidArgument)
}

func (s *MatchServiceAPISuite) TestPutMatchResultSuccess() {
	s.matchService.EXPECT().PutMatchResult(s.ctx, uint64(17), uint64(5)).Return(match, nil)

	resp, err := s.api.PutMatchResult(s.ctx, &match_api.PutMatchResultRequest{Id: 17, WinnerId: 5})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), resp.Match.Status, "finished")
	assert.Equal(s.T(), resp.Match.Players[0].Result, "win")
}

func (s *MatchServiceAPISuite) TestPutMatchResultAlreadyFinished() {
	s.matchService.EXPECT().PutMatchResult(s.ctx, uint64(17), uint64(6)).Return(nil, models.ErrAlreadyFinished)

	_, err := s.api.PutMatchResult(s.ctx, &match_api.PutMatchResultRequest{Id: 17, WinnerId: 6})

	assert.Equal(s.T(), status.Code(err), codes.AlreadyExists)
}

func (s *MatchServiceAPISuite) TestHasActiveMatchSuccess() {
	s.matchService.EXPECT().HasActiveMatch(s.ctx, uint64(5)).Return(true, nil)

	resp, err := s.api.HasActiveMatch(s.ctx, &match_api.HasActiveMatchRequest{PlayerId: 5})

	assert.NilError(s.T(), err)
	assert.Check(s.T(), resp.HasActiveMatch)
}

func (s *MatchServiceAPISuite) TestHasActiveMatchError() {
	wantErr := errors.New("error")

	s.matchService.EXPECT().HasActiveMatch(s.ctx, uint64(5)).Return(false, wantErr)

	_, err := s.api.HasActiveMatch(s.ctx, &match_api.HasActiveMatchRequest{PlayerId: 5})

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestMatchServiceAPISuite(t *testing.T) {
	suite.Run(t, new(MatchServiceAPISuite))
}
