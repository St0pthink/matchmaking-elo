package match_service

import "context"

func (s *MatchService) HasActiveMatch(ctx context.Context, playerID uint64) (bool, error) {
	return s.matchStorage.HasActiveMatch(ctx, playerID)
}
