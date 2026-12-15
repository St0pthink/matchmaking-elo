package matchmaking_service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/matchmaking_service/mocks"
	"github.com/stretchr/testify/suite"
)

var errStorage = errors.New("хранилище недоступно")

var settings = Settings{
	FindInterval: time.Second,
	BaseDiff:     200,
	DiffStep:     100,
	StepTime:     2 * time.Minute,
	MaxWait:      6 * time.Minute,
}

type MatchmakingServiceSuite struct {
	suite.Suite
	ctx                context.Context
	queueStorage       *mocks.QueueStorage
	matchClient        *mocks.MatchClient
	ratingClient       *mocks.RatingClient
	makeMatchProducer  *mocks.MakeMatchProducer
	matchmakingService *MatchmakingService
}

func (s *MatchmakingServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.queueStorage = mocks.NewQueueStorage(s.T())
	s.matchClient = mocks.NewMatchClient(s.T())
	s.ratingClient = mocks.NewRatingClient(s.T())
	s.makeMatchProducer = mocks.NewMakeMatchProducer(s.T())
	s.matchmakingService = NewMatchmakingService(s.queueStorage, s.matchClient, s.ratingClient, s.makeMatchProducer, settings)
}

func TestMatchmakingServiceSuite(t *testing.T) {
	suite.Run(t, new(MatchmakingServiceSuite))
}
