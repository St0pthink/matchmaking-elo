package match_service

import (
	"context"
	"fmt"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
)

func (s *MatchService) PutMatchResult(ctx context.Context, id, winnerID uint64) (*models.Match, error) {
	match, err := s.matchStorage.GetMatchByID(ctx, id)
	if err != nil {
		return nil, err
	}
	var winner, loser *models.MatchPlayer
	for _, player := range match.Players {
		if player.PlayerID == winnerID {
			winner = player
		} else {
			loser = player
		}
	}
	if winner == nil || loser == nil {
		return nil, fmt.Errorf("игрок %d не участвует в матче: %w", winnerID, models.ErrValidation)
	}

	finished, err := s.matchStorage.FinishMatch(ctx, id, winnerID)
	if err != nil {
		return nil, err
	}
	if !finished && winner.Result != models.ResultWin {
		return nil, models.ErrAlreadyFinished
	}
	err = s.endMatchProducer.SendMatchFinished(ctx, &models.MatchResult{
		MatchID:      id,
		WinnerID:     winner.PlayerID,
		WinnerRating: winner.RatingBefore,
		LoserID:      loser.PlayerID,
		LoserRating:  loser.RatingBefore,
	})
	if err != nil {
		return nil, err
	}
	return s.matchStorage.GetMatchByID(ctx, id)
}
