package processor

import (
	"context"
	"errors"
	"testing"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/processor/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type EndMatchProcessorSuite struct {
	suite.Suite
	ctx           context.Context
	ratingService *mocks.RatingService
	processor     *EndMatchProcessor
}

func (s *EndMatchProcessorSuite) SetupTest() {
	s.ctx = context.Background()
	s.ratingService = mocks.NewRatingService(s.T())
	s.processor = NewEndMatchProcessor(s.ratingService)
}

func (s *EndMatchProcessorSuite) TestHandleSuccess() {
	results := []*models.MatchResult{{MatchID: 17, WinnerID: 5, LoserID: 6}}

	s.ratingService.EXPECT().ChangeRatings(s.ctx, results).Return(nil)

	err := s.processor.Handle(s.ctx, results)

	assert.NilError(s.T(), err)
}

func (s *EndMatchProcessorSuite) TestHandleError() {
	results := []*models.MatchResult{{MatchID: 17, WinnerID: 5, LoserID: 6}}
	wantErr := errors.New("error")

	s.ratingService.EXPECT().ChangeRatings(s.ctx, results).Return(wantErr)

	err := s.processor.Handle(s.ctx, results)

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestEndMatchProcessorSuite(t *testing.T) {
	suite.Run(t, new(EndMatchProcessorSuite))
}
