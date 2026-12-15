package rd

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
	"github.com/samber/lo"
)

func (storage *RDstorage) SetRatings(ctx context.Context, players []*models.Player) error {
	if len(players) == 0 {
		return nil
	}
	members := lo.Map(players, func(player *models.Player, _ int) redis.Z {
		return redis.Z{Score: float64(player.Rating), Member: MakeName(player)}
	})
	err := storage.db.ZAdd(ctx, leaderboardKey, members...).Err()
	return errors.Wrap(err, "запись в лидерборд")
}
