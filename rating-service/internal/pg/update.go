package pg

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"
)

func (storage *PGstorage) ApplyChanges(ctx context.Context, changes []*models.RatingChange) error {
	changesByBucket := lo.GroupBy(changes, func(change *models.RatingChange) int {
		return storage.bucketFor(change.PlayerID)
	})

	g, ctx := errgroup.WithContext(ctx)
	for bucket, bucketChanges := range changesByBucket {
		g.Go(func() error {
			return storage.applyInBucket(ctx, bucket, bucketChanges)
		})
	}
	return g.Wait()
}

func (storage *PGstorage) applyInBucket(ctx context.Context, bucket int, changes []*models.RatingChange) error {
	tx, err := storage.buckets[bucket].Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "begin")
	}
	defer tx.Rollback(ctx)

	for _, change := range changes {
		added, err := execQuery(ctx, tx, storage.historyQuery(bucket, change))
		if err != nil {
			return err
		}
		if added == 0 {
			continue
		}
		if _, err := execQuery(ctx, tx, storage.updateQuery(bucket, change)); err != nil {
			return err
		}
	}
	return errors.Wrap(tx.Commit(ctx), "commit")
}

func execQuery(ctx context.Context, tx pgx.Tx, query squirrel.Sqlizer) (int64, error) {
	queryText, args, err := query.ToSql()
	if err != nil {
		return 0, errors.Wrap(err, "generate query error")
	}
	result, err := tx.Exec(ctx, queryText, args...)
	if err != nil {
		return 0, errors.Wrap(err, "exec query")
	}
	return result.RowsAffected(), nil
}

func (storage *PGstorage) historyQuery(bucket int, change *models.RatingChange) squirrel.Sqlizer {
	return squirrel.Insert(tableIn(bucket, ratingHistoryTable)).
		Columns(PlayerIDColumnName, MatchIDColumnName, DeltaColumnName).
		Values(change.PlayerID, change.MatchID, change.Delta).
		Suffix("ON CONFLICT DO NOTHING").
		PlaceholderFormat(squirrel.Dollar)
}

func (storage *PGstorage) updateQuery(bucket int, change *models.RatingChange) squirrel.Sqlizer {
	query := squirrel.Update(tableIn(bucket, playersTable)).
		Set(RatingColumnName, squirrel.Expr(RatingColumnName+" + ?", change.Delta)).
		Set(GamesColumnName, squirrel.Expr(GamesColumnName+" + 1")).
		Where(squirrel.Eq{IDColumnName: change.PlayerID}).
		PlaceholderFormat(squirrel.Dollar)
	if change.Won {
		query = query.Set(WinsColumnName, squirrel.Expr(WinsColumnName+" + 1"))
	}
	return query
}
