package rating_service

import (
	"context"
	"log/slog"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

func (s *RatingService) ChangeRatings(ctx context.Context, results []*models.MatchResult) error {
	var changes []*models.RatingChange
	var ids []uint64
	for _, result := range results {
		changes = append(changes,
			&models.RatingChange{
				PlayerID: result.WinnerID,
				MatchID:  result.MatchID,
				Delta:    elo(result.WinnerRating, result.LoserRating, s.kFactor, true),
				Won:      true,
			},
			&models.RatingChange{
				PlayerID: result.LoserID,
				MatchID:  result.MatchID,
				Delta:    elo(result.LoserRating, result.WinnerRating, s.kFactor, false),
			},
		)
		ids = append(ids, result.WinnerID, result.LoserID)
	}

	if err := s.playerStorage.ApplyChanges(ctx, changes); err != nil {
		return err
	}
	players, err := s.playerStorage.GetPlayersByIDs(ctx, ids)
	if err != nil {
		return err
	}
	if err := s.leaderboardStorage.SetRatings(ctx, players); err != nil {
		slog.Error("лидерборд не обновлён", "error", err.Error())
	}
	return nil
}
