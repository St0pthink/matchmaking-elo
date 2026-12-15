package matchmaking_service

import (
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"gotest.tools/v3/assert"
)

var now = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func waited(playerID uint64, rating int, d time.Duration) *models.Ticket {
	return &models.Ticket{PlayerID: playerID, Rating: rating, Status: models.StatusSearching, JoinedAt: now.Add(-d)}
}

func ids(pairs []pair) [][2]uint64 {
	var out [][2]uint64
	for _, p := range pairs {
		out = append(out, [2]uint64{p.first.PlayerID, p.second.PlayerID})
	}
	return out
}

func (s *MatchmakingServiceSuite) TestAllowedDiffGrowsEveryTwoMinutes() {
	assert.Equal(s.T(), s.matchmakingService.allowedDiff(0), 200)
	assert.Equal(s.T(), s.matchmakingService.allowedDiff(119*time.Second), 200)
	assert.Equal(s.T(), s.matchmakingService.allowedDiff(2*time.Minute), 300)
	assert.Equal(s.T(), s.matchmakingService.allowedDiff(5*time.Minute), 400)
}

func (s *MatchmakingServiceSuite) TestFindPairsNearestRating() {
	tickets := []*models.Ticket{
		waited(1, 1000, 3*time.Second),
		waited(2, 1150, 2*time.Second),
		waited(3, 1020, time.Second),
	}

	pairs, expired := s.matchmakingService.findPairs(tickets, now)

	assert.DeepEqual(s.T(), ids(pairs), [][2]uint64{{1, 3}})
	assert.Equal(s.T(), len(expired), 0)
}

func (s *MatchmakingServiceSuite) TestFindPairsTooFar() {
	tickets := []*models.Ticket{
		waited(1, 1000, 10*time.Second),
		waited(2, 1350, time.Second),
	}

	pairs, _ := s.matchmakingService.findPairs(tickets, now)

	assert.Equal(s.T(), len(pairs), 0)
}

func (s *MatchmakingServiceSuite) TestFindPairsLongerWaitWidensWindow() {
	tickets := []*models.Ticket{
		waited(2, 1350, time.Second),
		waited(1, 1000, 5*time.Minute),
	}

	pairs, _ := s.matchmakingService.findPairs(tickets, now)

	assert.DeepEqual(s.T(), ids(pairs), [][2]uint64{{1, 2}})
}

func (s *MatchmakingServiceSuite) TestFindPairsExpired() {
	tickets := []*models.Ticket{
		waited(1, 1000, 6*time.Minute),
		waited(2, 1000, time.Second),
	}

	pairs, expired := s.matchmakingService.findPairs(tickets, now)

	assert.Equal(s.T(), len(pairs), 0)
	assert.Equal(s.T(), len(expired), 1)
	assert.Equal(s.T(), expired[0].PlayerID, uint64(1))
}

func (s *MatchmakingServiceSuite) TestFindPairsEveryoneOnce() {
	tickets := []*models.Ticket{
		waited(1, 1000, 4*time.Second),
		waited(2, 1010, 3*time.Second),
		waited(3, 1005, 2*time.Second),
		waited(4, 1015, time.Second),
		waited(5, 1500, time.Second),
	}

	pairs, _ := s.matchmakingService.findPairs(tickets, now)

	assert.DeepEqual(s.T(), ids(pairs), [][2]uint64{{1, 3}, {2, 4}})
}

func (s *MatchmakingServiceSuite) TestFindPairsStrongerWaitsLonger() {
	tickets := []*models.Ticket{
		waited(1, 1150, 10*time.Second),
		waited(2, 1000, time.Second),
	}

	pairs, _ := s.matchmakingService.findPairs(tickets, now)

	assert.DeepEqual(s.T(), ids(pairs), [][2]uint64{{1, 2}})
}
