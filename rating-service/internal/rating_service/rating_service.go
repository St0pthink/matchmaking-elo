package rating_service

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

type PlayerStorage interface {
	AddPlayer(ctx context.Context, player *models.Player) (uint64, error)
	GetPlayersByIDs(ctx context.Context, ids []uint64) ([]*models.Player, error)
	GetAllPlayers(ctx context.Context) ([]*models.Player, error)
	ApplyChanges(ctx context.Context, changes []*models.RatingChange) error
}

type LeaderboardStorage interface {
	SetRatings(ctx context.Context, players []*models.Player) error
	GetTopPlayers(ctx context.Context, limit int) ([]*models.Player, error)
}

type RatingService struct {
	playerStorage      PlayerStorage
	leaderboardStorage LeaderboardStorage
	minNicknameLen     int
	maxNicknameLen     int
	startRating        int
	leaderboardSize    int
	kFactor            int
}

func NewRatingService(playerStorage PlayerStorage, leaderboardStorage LeaderboardStorage, minNicknameLen, maxNicknameLen, startRating, leaderboardSize, kFactor int) *RatingService {
	return &RatingService{
		playerStorage:      playerStorage,
		leaderboardStorage: leaderboardStorage,
		minNicknameLen:     minNicknameLen,
		maxNicknameLen:     maxNicknameLen,
		startRating:        startRating,
		leaderboardSize:    leaderboardSize,
		kFactor:            kFactor,
	}
}
