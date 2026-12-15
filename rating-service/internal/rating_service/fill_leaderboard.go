package rating_service

import "context"

func (s *RatingService) FillLeaderboard(ctx context.Context) error {
	players, err := s.playerStorage.GetAllPlayers(ctx)
	if err != nil {
		return err
	}
	return s.leaderboardStorage.SetRatings(ctx, players)
}
