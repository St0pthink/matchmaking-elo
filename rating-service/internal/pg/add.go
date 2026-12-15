package pg

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/pkg/errors"
)

func (storage *PGstorage) AddPlayer(ctx context.Context, player *models.Player) (uint64, error) {
	bucket := storage.nextBucket()
	query := storage.insertQuery(bucket, player)
	queryText, args, err := query.ToSql()
	if err != nil {
		return 0, errors.Wrap(err, "generate query error")
	}
	var id uint64
	err = storage.buckets[bucket].QueryRow(ctx, queryText, args...).Scan(&id)
	if err != nil {
		return 0, errors.Wrap(err, "exec query")
	}
	return id, nil
}

func (storage *PGstorage) insertQuery(bucket int, player *models.Player) squirrel.Sqlizer {
	return squirrel.Insert(tableIn(bucket, playersTable)).
		Columns(NicknameColumnName, RatingColumnName).
		Values(player.Nickname, player.Rating).
		Suffix("RETURNING " + IDColumnName).
		PlaceholderFormat(squirrel.Dollar)
}
