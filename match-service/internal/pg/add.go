package pg

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"
)

func (storage *PGstorage) AddMatches(ctx context.Context, matches []*models.NewMatch) error {
	matchesByBucket := lo.GroupBy(matches, func(match *models.NewMatch) int {
		return storage.bucketFor(match.MatchID)
	})

	g, ctx := errgroup.WithContext(ctx)
	for bucket, bucketMatches := range matchesByBucket {
		g.Go(func() error {
			return storage.addToBucket(ctx, bucket, bucketMatches)
		})
	}
	return g.Wait()
}

func (storage *PGstorage) addToBucket(ctx context.Context, bucket int, matches []*models.NewMatch) error {
	tx, err := storage.buckets[bucket].Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "begin")
	}
	defer tx.Rollback(ctx)

	if _, err := execQuery(ctx, tx, storage.matchesQuery(bucket, matches)); err != nil {
		return err
	}
	if _, err := execQuery(ctx, tx, storage.matchPlayersQuery(bucket, matches)); err != nil {
		return err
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

func (storage *PGstorage) matchesQuery(bucket int, matches []*models.NewMatch) squirrel.Sqlizer {
	q := squirrel.Insert(tableIn(bucket, matchesTable)).
		Columns(IDColumnName, StatusColumnName).
		Suffix("ON CONFLICT DO NOTHING").
		PlaceholderFormat(squirrel.Dollar)
	for _, match := range matches {
		q = q.Values(match.MatchID, models.StatusNew)
	}
	return q
}

func (storage *PGstorage) matchPlayersQuery(bucket int, matches []*models.NewMatch) squirrel.Sqlizer {
	q := squirrel.Insert(tableIn(bucket, matchPlayersTable)).
		Columns(MatchIDColumnName, PlayerIDColumnName, RatingBeforeColumnName).
		Suffix("ON CONFLICT DO NOTHING").
		PlaceholderFormat(squirrel.Dollar)
	for _, match := range matches {
		q = q.Values(match.MatchID, match.Player1ID, match.Player1Rating).
			Values(match.MatchID, match.Player2ID, match.Player2Rating)
	}
	return q
}
