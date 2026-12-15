package rd

import (
	"context"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/pkg/errors"
)

func (storage *RDstorage) GetTopPlayers(ctx context.Context, limit int) ([]*models.Player, error) {
	rows, err := storage.db.ZRevRangeWithScores(ctx, leaderboardKey, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, errors.Wrap(err, "чтение лидерборда")
	}
	var players []*models.Player
	for _, row := range rows {
		id, nickname, err := GetName(row.Member.(string))
		if err != nil {
			return nil, err
		}
		players = append(players, &models.Player{
			ID:       id,
			Nickname: nickname,
			Rating:   int(row.Score),
		})
	}
	return players, nil
}
