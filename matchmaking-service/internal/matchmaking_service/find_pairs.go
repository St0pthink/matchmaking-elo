package matchmaking_service

import (
	"sort"
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
)

type pair struct {
	first  *models.Ticket
	second *models.Ticket
}

func (s *MatchmakingService) findPairs(tickets []*models.Ticket, now time.Time) ([]pair, []*models.Ticket) {
	var waiting, expired []*models.Ticket
	for _, ticket := range tickets {
		if now.Sub(ticket.JoinedAt) >= s.settings.MaxWait {
			expired = append(expired, ticket)
		} else {
			waiting = append(waiting, ticket)
		}
	}
	sort.Slice(waiting, func(i, j int) bool {
		return waiting[i].JoinedAt.Before(waiting[j].JoinedAt)
	})

	var pairs []pair
	taken := make(map[uint64]bool)
	for i, player := range waiting {
		if taken[player.PlayerID] {
			continue
		}
		opponent := nearest(player, waiting[i+1:], taken)
		if opponent == nil || ratingDifff(player, opponent) > s.allowedDiff(now.Sub(player.JoinedAt)) {
			continue
		}
		taken[player.PlayerID], taken[opponent.PlayerID] = true, true
		pairs = append(pairs, pair{first: player, second: opponent})
	}
	return pairs, expired
}

func (s *MatchmakingService) allowedDiff(waited time.Duration) int {
	steps := int(waited / s.settings.StepTime)
	return s.settings.BaseDiff + steps*s.settings.DiffStep
}

func nearest(player *models.Ticket, others []*models.Ticket, taken map[uint64]bool) *models.Ticket {
	var best *models.Ticket
	for _, other := range others {
		if taken[other.PlayerID] {
			continue
		}
		if best == nil || ratingDifff(player, other) < ratingDifff(player, best) {
			best = other
		}
	}
	return best
}

func ratingDifff(a, b *models.Ticket) int {
	if a.Rating > b.Rating {
		return a.Rating - b.Rating
	}
	return b.Rating - a.Rating
}
