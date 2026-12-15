package rating_service

import (
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"gotest.tools/v3/assert"
)

var (
	matchResults = []*models.MatchResult{
		{MatchID: 17, WinnerID: 5, WinnerRating: 1000, LoserID: 6, LoserRating: 1400},
	}
	ratingChanges = []*models.RatingChange{
		{PlayerID: 5, MatchID: 17, Delta: 29, Won: true},
		{PlayerID: 6, MatchID: 17, Delta: -29, Won: false},
	}
	changedPlayers = []*models.Player{{ID: 5, Rating: 1029}, {ID: 6, Rating: 1371}}
)

func (s *RatingServiceSuite) TestChangeRatingsSuccess() {
	s.playerStorage.EXPECT().ApplyChanges(s.ctx, ratingChanges).Return(nil)
	s.playerStorage.EXPECT().GetPlayersByIDs(s.ctx, []uint64{5, 6}).Return(changedPlayers, nil)
	s.leaderboardStorage.EXPECT().SetRatings(s.ctx, changedPlayers).Return(nil)

	err := s.ratingService.ChangeRatings(s.ctx, matchResults)

	assert.NilError(s.T(), err)
}

func (s *RatingServiceSuite) TestChangeRatingsApplyError() {
	s.playerStorage.EXPECT().ApplyChanges(s.ctx, ratingChanges).Return(errStorage)

	err := s.ratingService.ChangeRatings(s.ctx, matchResults)

	assert.ErrorIs(s.T(), err, errStorage)
}

func (s *RatingServiceSuite) TestChangeRatingsReadError() {
	s.playerStorage.EXPECT().ApplyChanges(s.ctx, ratingChanges).Return(nil)
	s.playerStorage.EXPECT().GetPlayersByIDs(s.ctx, []uint64{5, 6}).Return(nil, errStorage)

	err := s.ratingService.ChangeRatings(s.ctx, matchResults)

	assert.ErrorIs(s.T(), err, errStorage)
}

func (s *RatingServiceSuite) TestChangeRatingsLeaderboardError() {
	s.playerStorage.EXPECT().ApplyChanges(s.ctx, ratingChanges).Return(nil)
	s.playerStorage.EXPECT().GetPlayersByIDs(s.ctx, []uint64{5, 6}).Return(changedPlayers, nil)
	s.leaderboardStorage.EXPECT().SetRatings(s.ctx, changedPlayers).Return(errStorage)

	err := s.ratingService.ChangeRatings(s.ctx, matchResults)

	assert.NilError(s.T(), err)
}
