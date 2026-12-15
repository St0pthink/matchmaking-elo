package api

import (
	"context"
	"errors"
	"testing"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/api/mocks"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/pb/rating_api"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gotest.tools/v3/assert"
)

var vasya = &models.Player{ID: 5, Nickname: "vasya", Rating: 1016, Games: 3, Wins: 2}

type RatingServiceAPISuite struct {
	suite.Suite
	ctx           context.Context
	ratingService *mocks.RatingService
	api           *RatingServiceAPI
}

func (s *RatingServiceAPISuite) SetupTest() {
	s.ctx = context.Background()
	s.ratingService = mocks.NewRatingService(s.T())
	s.api = NewRatingServiceAPI(s.ratingService)
}

func (s *RatingServiceAPISuite) TestCreatePlayerSuccess() {
	s.ratingService.EXPECT().CreatePlayer(s.ctx, "vasya").Return(vasya, nil)

	resp, err := s.api.CreatePlayer(s.ctx, &rating_api.CreatePlayerRequest{Nickname: "vasya"})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), resp.Id, uint64(5))
	assert.Equal(s.T(), resp.Nickname, "vasya")
	assert.Equal(s.T(), resp.Rating, int32(1016))
}

func (s *RatingServiceAPISuite) TestCreatePlayerValidationError() {
	s.ratingService.EXPECT().CreatePlayer(s.ctx, "_").Return(nil, models.ErrValidation)

	_, err := s.api.CreatePlayer(s.ctx, &rating_api.CreatePlayerRequest{Nickname: "_"})

	assert.Equal(s.T(), status.Code(err), codes.InvalidArgument)
}

func (s *RatingServiceAPISuite) TestGetPlayerInfoSuccess() {
	s.ratingService.EXPECT().GetPlayerInfo(s.ctx, uint64(5)).Return(vasya, nil)

	resp, err := s.api.GetPlayerInfo(s.ctx, &rating_api.GetPlayerInfoRequest{Id: 5})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), resp.Player.Id, uint64(5))
	assert.Equal(s.T(), resp.Player.Nickname, "vasya")
	assert.Equal(s.T(), resp.Player.Rating, int32(1016))
	assert.Equal(s.T(), resp.Player.Games, int32(3))
	assert.Equal(s.T(), resp.Player.Wins, int32(2))
}

func (s *RatingServiceAPISuite) TestGetPlayerInfoNotFound() {
	s.ratingService.EXPECT().GetPlayerInfo(s.ctx, uint64(5)).Return(nil, models.ErrNotFound)

	_, err := s.api.GetPlayerInfo(s.ctx, &rating_api.GetPlayerInfoRequest{Id: 5})

	assert.Equal(s.T(), status.Code(err), codes.NotFound)
}

func (s *RatingServiceAPISuite) TestGetLeaderboardSuccess() {
	s.ratingService.EXPECT().GetLeaderboard(s.ctx).Return([]*models.Player{vasya}, nil)

	resp, err := s.api.GetLeaderboard(s.ctx, &rating_api.GetLeaderboardRequest{})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), len(resp.Players), 1)
	assert.Equal(s.T(), resp.Players[0].Nickname, "vasya")
	assert.Equal(s.T(), resp.Players[0].Rating, int32(1016))
}

func (s *RatingServiceAPISuite) TestGetLeaderboardError() {
	wantErr := errors.New("error")

	s.ratingService.EXPECT().GetLeaderboard(s.ctx).Return(nil, wantErr)

	_, err := s.api.GetLeaderboard(s.ctx, &rating_api.GetLeaderboardRequest{})

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *RatingServiceAPISuite) TestGetPlayersRatingSuccess() {
	s.ratingService.EXPECT().GetPlayersRating(s.ctx, []uint64{5}).Return([]*models.Player{vasya}, nil)

	resp, err := s.api.GetPlayersRating(s.ctx, &rating_api.GetPlayersRatingRequest{Ids: []uint64{5}})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), len(resp.Players), 1)
	assert.Equal(s.T(), resp.Players[0].Games, int32(3))
}

func (s *RatingServiceAPISuite) TestGetPlayersRatingError() {
	wantErr := errors.New("error")

	s.ratingService.EXPECT().GetPlayersRating(s.ctx, []uint64{5}).Return(nil, wantErr)

	_, err := s.api.GetPlayersRating(s.ctx, &rating_api.GetPlayersRatingRequest{Ids: []uint64{5}})

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestRatingServiceAPISuite(t *testing.T) {
	suite.Run(t, new(RatingServiceAPISuite))
}
