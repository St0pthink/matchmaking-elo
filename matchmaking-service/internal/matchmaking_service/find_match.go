package matchmaking_service

import (
	"context"
	"log/slog"
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
)

func (s *MatchmakingService) RunFindMatches(ctx context.Context) {
	ticker := time.NewTicker(s.settings.FindInterval)
	defer ticker.Stop()

	for range ticker.C {
		if err := s.FindMatches(ctx); err != nil {
			slog.Error("подбор", "error", err.Error())
		}
	}
}

func (s *MatchmakingService) FindMatches(ctx context.Context) error {
	tickets, err := s.queueStorage.GetQueue(ctx)
	if err != nil {
		return err
	}
	pairs, expired := s.findPairs(tickets, time.Now())
	if err := s.removeExpired(ctx, expired); err != nil {
		return err
	}
	return s.makeMatches(ctx, pairs)
}

func (s *MatchmakingService) removeExpired(ctx context.Context, expired []*models.Ticket) error {
	for _, ticket := range expired {
		taken, err := s.queueStorage.TakeFromQueue(ctx, ticket.PlayerID)
		if err != nil {
			return err
		}
		if !taken {
			continue
		}
		ticket.Status = models.StatusNotFound
		if err := s.queueStorage.SaveTickets(ctx, []*models.Ticket{ticket}); err != nil {
			return err
		}
	}
	return nil
}

func (s *MatchmakingService) makeMatches(ctx context.Context, pairs []pair) error {
	var matches []*models.NewMatch
	var players []*models.Ticket
	for _, p := range pairs {
		matchID, err := s.takePair(ctx, p)
		if err != nil {
			slog.Error("пара не собрана", "error", err.Error())
			break
		}
		if matchID == 0 {
			continue
		}
		p.first.MatchID, p.second.MatchID = matchID, matchID
		players = append(players, p.first, p.second)
		matches = append(matches, &models.NewMatch{
			MatchID:       matchID,
			Player1ID:     p.first.PlayerID,
			Player1Rating: p.first.Rating,
			Player2ID:     p.second.PlayerID,
			Player2Rating: p.second.Rating,
		})
	}
	if len(matches) == 0 {
		return nil
	}

	if err := s.makeMatchProducer.SendMatchesCreated(ctx, matches); err != nil {
		s.returnToQueue(ctx, players)
		return err
	}
	slog.Info("созданы матчи", "count", len(matches))
	for _, player := range players {
		player.Status = models.StatusFound
	}
	return s.queueStorage.SaveTickets(ctx, players)
}

func (s *MatchmakingService) takePair(ctx context.Context, p pair) (uint64, error) {
	firstTaken, err := s.queueStorage.TakeFromQueue(ctx, p.first.PlayerID)
	if err != nil || !firstTaken {
		return 0, err
	}
	secondTaken, err := s.queueStorage.TakeFromQueue(ctx, p.second.PlayerID)
	if err != nil || !secondTaken {
		s.returnToQueue(ctx, []*models.Ticket{p.first})
		return 0, err
	}
	matchID, err := s.queueStorage.NextMatchID(ctx)
	if err != nil {
		s.returnToQueue(ctx, []*models.Ticket{p.first, p.second})
		return 0, err
	}
	return matchID, nil
}

func (s *MatchmakingService) returnToQueue(ctx context.Context, players []*models.Ticket) {
	for _, player := range players {
		player.MatchID = 0
		if err := s.queueStorage.AddToQueue(ctx, player); err != nil {
			slog.Error("игрок не вернулся в очередь", "id", player.PlayerID, "error", err.Error())
		}
	}
}
