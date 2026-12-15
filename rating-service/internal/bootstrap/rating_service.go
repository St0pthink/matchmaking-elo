package bootstrap

import (
	"context"
	"fmt"

	"github.com/St0pthink/matchmaking-elo/rating-service/config"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/pg"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/rating_service"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/rd"
)

func InitRatingService(playerStorage *pg.PGstorage, leaderboardStorage *rd.RDstorage, cfg *config.Config) *rating_service.RatingService {
	settings := cfg.RatingServiceSettings
	ratingService := rating_service.NewRatingService(playerStorage, leaderboardStorage,
		settings.MinNicknameLen, settings.MaxNicknameLen, settings.StartRating, settings.LeaderboardSize, settings.KFactor)

	if err := ratingService.FillLeaderboard(context.Background()); err != nil {
		panic(fmt.Sprintf("ошибка заполнения лидерборда, %v", err))
	}
	return ratingService
}
