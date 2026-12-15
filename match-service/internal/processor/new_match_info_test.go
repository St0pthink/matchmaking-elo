package processor

import (
	"context"
	"errors"
	"testing"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/processor/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type MakeMatchProcessorSuite struct {
	suite.Suite
	ctx          context.Context
	matchService *mocks.MatchService
	processor    *MakeMatchProcessor
}

func (s *MakeMatchProcessorSuite) SetupTest() {
	s.ctx = context.Background()
	s.matchService = mocks.NewMatchService(s.T())
	s.processor = NewMakeMatchProcessor(s.matchService)
}

func (s *MakeMatchProcessorSuite) TestHandleSuccess() {
	matches := []*models.NewMatch{{MatchID: 17, Player1ID: 5, Player2ID: 6}}

	s.matchService.EXPECT().MakeMatches(s.ctx, matches).Return(nil)

	err := s.processor.Handle(s.ctx, matches)

	assert.NilError(s.T(), err)
}

func (s *MakeMatchProcessorSuite) TestHandleError() {
	matches := []*models.NewMatch{{MatchID: 17, Player1ID: 5, Player2ID: 6}}
	wantErr := errors.New("error")

	s.matchService.EXPECT().MakeMatches(s.ctx, matches).Return(wantErr)

	err := s.processor.Handle(s.ctx, matches)

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestMakeMatchProcessorSuite(t *testing.T) {
	suite.Run(t, new(MakeMatchProcessorSuite))
}
