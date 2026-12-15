package match_service

import (
	"context"
	"errors"
	"testing"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/match_service/mocks"
	"github.com/stretchr/testify/suite"
)

var errStorage = errors.New("хранилище недоступно")

type MatchServiceSuite struct {
	suite.Suite
	ctx              context.Context
	matchStorage     *mocks.MatchStorage
	endMatchProducer *mocks.EndMatchProducer
	matchService     *MatchService
}

func (s *MatchServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.matchStorage = mocks.NewMatchStorage(s.T())
	s.endMatchProducer = mocks.NewEndMatchProducer(s.T())
	s.matchService = NewMatchService(s.matchStorage, s.endMatchProducer)
}

func TestMatchServiceSuite(t *testing.T) {
	suite.Run(t, new(MatchServiceSuite))
}
