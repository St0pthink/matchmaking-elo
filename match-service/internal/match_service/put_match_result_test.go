package match_service

import (
	"errors"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"gotest.tools/v3/assert"
)

var matchResult = &models.MatchResult{MatchID: 17, WinnerID: 5, WinnerRating: 1000, LoserID: 6, LoserRating: 1016}

func newMatch() *models.Match {
	return &models.Match{ID: 17, Status: models.StatusNew, Players: []*models.MatchPlayer{
		{PlayerID: 5, RatingBefore: 1000},
		{PlayerID: 6, RatingBefore: 1016},
	}}
}

func finishedMatch() *models.Match {
	return &models.Match{ID: 17, Status: models.StatusFinished, Players: []*models.MatchPlayer{
		{PlayerID: 5, RatingBefore: 1000, Result: models.ResultWin},
		{PlayerID: 6, RatingBefore: 1016, Result: models.ResultLose},
	}}
}

func (s *MatchServiceSuite) TestPutMatchResultSuccess() {
	s.matchStorage.EXPECT().GetMatchByID(s.ctx, uint64(17)).Return(newMatch(), nil).Once()
	s.matchStorage.EXPECT().FinishMatch(s.ctx, uint64(17), uint64(5)).Return(true, nil)
	s.endMatchProducer.EXPECT().SendMatchFinished(s.ctx, matchResult).Return(nil)
	s.matchStorage.EXPECT().GetMatchByID(s.ctx, uint64(17)).Return(finishedMatch(), nil).Once()

	match, err := s.matchService.PutMatchResult(s.ctx, 17, 5)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), match, finishedMatch())
}

func (s *MatchServiceSuite) TestPutMatchResultSendError() {
	errSend := errors.New("отправка не удалась")

	s.matchStorage.EXPECT().GetMatchByID(s.ctx, uint64(17)).Return(newMatch(), nil)
	s.matchStorage.EXPECT().FinishMatch(s.ctx, uint64(17), uint64(5)).Return(true, nil)
	s.endMatchProducer.EXPECT().SendMatchFinished(s.ctx, matchResult).Return(errSend)

	_, err := s.matchService.PutMatchResult(s.ctx, 17, 5)

	assert.ErrorIs(s.T(), err, errSend)
}

func (s *MatchServiceSuite) TestPutMatchResultSameWinnerSendsAgain() {
	s.matchStorage.EXPECT().GetMatchByID(s.ctx, uint64(17)).Return(finishedMatch(), nil)
	s.matchStorage.EXPECT().FinishMatch(s.ctx, uint64(17), uint64(5)).Return(false, nil)
	s.endMatchProducer.EXPECT().SendMatchFinished(s.ctx, matchResult).Return(nil)

	_, err := s.matchService.PutMatchResult(s.ctx, 17, 5)

	assert.NilError(s.T(), err)
}

func (s *MatchServiceSuite) TestPutMatchResultOtherWinner() {
	s.matchStorage.EXPECT().GetMatchByID(s.ctx, uint64(17)).Return(finishedMatch(), nil)
	s.matchStorage.EXPECT().FinishMatch(s.ctx, uint64(17), uint64(6)).Return(false, nil)

	_, err := s.matchService.PutMatchResult(s.ctx, 17, 6)

	assert.ErrorIs(s.T(), err, models.ErrAlreadyFinished)
}

func (s *MatchServiceSuite) TestPutMatchResultStranger() {
	s.matchStorage.EXPECT().GetMatchByID(s.ctx, uint64(17)).Return(newMatch(), nil)

	_, err := s.matchService.PutMatchResult(s.ctx, 17, 55)

	assert.ErrorIs(s.T(), err, models.ErrValidation)
}

func (s *MatchServiceSuite) TestPutMatchResultNotFound() {
	s.matchStorage.EXPECT().GetMatchByID(s.ctx, uint64(17)).Return(nil, models.ErrNotFound)

	_, err := s.matchService.PutMatchResult(s.ctx, 17, 5)

	assert.ErrorIs(s.T(), err, models.ErrNotFound)
}

func (s *MatchServiceSuite) TestPutMatchResultStorageError() {
	s.matchStorage.EXPECT().GetMatchByID(s.ctx, uint64(17)).Return(newMatch(), nil)
	s.matchStorage.EXPECT().FinishMatch(s.ctx, uint64(17), uint64(5)).Return(false, errStorage)

	_, err := s.matchService.PutMatchResult(s.ctx, 17, 5)

	assert.ErrorIs(s.T(), err, errStorage)
}
