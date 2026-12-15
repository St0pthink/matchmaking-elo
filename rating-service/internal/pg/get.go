package pg

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"
)

func (storage *PGstorage) GetPlayersByIDs(ctx context.Context, ids []uint64) ([]*models.Player, error) {
	idsByBucket := lo.GroupBy(ids, storage.bucketFor)
	found := make([][]*models.Player, len(storage.buckets))

	g, ctx := errgroup.WithContext(ctx)
	for bucket, bucketIDs := range idsByBucket {
		g.Go(func() error {
			players, err := storage.getFromBucket(ctx, bucket, storage.getQuery(bucket, bucketIDs))
			found[bucket] = players
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return lo.Flatten(found), nil
}

func (storage *PGstorage) GetAllPlayers(ctx context.Context) ([]*models.Player, error) {
	found := make([][]*models.Player, len(storage.buckets))

	g, ctx := errgroup.WithContext(ctx)
	for bucket := range storage.buckets {
		g.Go(func() error {
			players, err := storage.getFromBucket(ctx, bucket, storage.getAllQuery(bucket))
			found[bucket] = players
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return lo.Flatten(found), nil
}

func (storage *PGstorage) getFromBucket(ctx context.Context, bucket int, query squirrel.Sqlizer) ([]*models.Player, error) {
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := storage.buckets[bucket].Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "quering error")
	}
	defer rows.Close()

	var players []*models.Player
	for rows.Next() {
		var p models.Player
		if err := rows.Scan(&p.ID, &p.Nickname, &p.Rating, &p.Games, &p.Wins); err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}
		players = append(players, &p)
	}
	return players, errors.Wrap(rows.Err(), "failed to read rows")
}

func (storage *PGstorage) getAllQuery(bucket int) squirrel.SelectBuilder {
	return squirrel.Select(IDColumnName, NicknameColumnName, RatingColumnName, GamesColumnName, WinsColumnName).
		From(tableIn(bucket, playersTable))
}

func (storage *PGstorage) getQuery(bucket int, ids []uint64) squirrel.Sqlizer {
	return storage.getAllQuery(bucket).
		Where(squirrel.Eq{IDColumnName: ids}).
		PlaceholderFormat(squirrel.Dollar)
}
