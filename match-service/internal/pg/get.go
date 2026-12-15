package pg

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"
)

func (storage *PGstorage) GetMatchByID(ctx context.Context, id uint64) (*models.Match, error) {
	bucket := storage.bucketFor(id)
	matches, err := storage.getFromBucket(ctx, bucket, squirrel.Eq{"m." + IDColumnName: id})
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, errors.Wrapf(models.ErrNotFound, "матч %d", id)
	}
	return matches[0], nil
}

func (storage *PGstorage) GetMatchesByStatus(ctx context.Context, status string) ([]*models.Match, error) {
	found := make([][]*models.Match, len(storage.buckets))

	g, ctx := errgroup.WithContext(ctx)
	for bucket := range storage.buckets {
		g.Go(func() error {
			matches, err := storage.getFromBucket(ctx, bucket, squirrel.Eq{"m." + StatusColumnName: status})
			found[bucket] = matches
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return lo.Flatten(found), nil
}

func (storage *PGstorage) HasActiveMatch(ctx context.Context, playerID uint64) (bool, error) {
	found := make([][]*models.Match, len(storage.buckets))

	g, ctx := errgroup.WithContext(ctx)
	for bucket := range storage.buckets {
		g.Go(func() error {
			matches, err := storage.getFromBucket(ctx, bucket, squirrel.Eq{
				"m." + StatusColumnName:   models.StatusNew,
				"p." + PlayerIDColumnName: playerID,
			})
			found[bucket] = matches
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return false, err
	}
	return len(lo.Flatten(found)) > 0, nil
}

func (storage *PGstorage) getFromBucket(ctx context.Context, bucket int, where squirrel.Eq) ([]*models.Match, error) {
	query := storage.getQuery(bucket, where)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := storage.buckets[bucket].Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "quering error")
	}
	defer rows.Close()

	var matches []*models.Match
	for rows.Next() {
		var m models.Match
		var p models.MatchPlayer
		if err := rows.Scan(&m.ID, &m.Status, &m.CreatedAt, &m.FinishedAt, &p.PlayerID, &p.RatingBefore, &p.Result); err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}
		if len(matches) == 0 || matches[len(matches)-1].ID != m.ID {
			matches = append(matches, &m)
		}
		last := matches[len(matches)-1]
		last.Players = append(last.Players, &p)
	}
	return matches, errors.Wrap(rows.Err(), "failed to read rows")
}

func (storage *PGstorage) getQuery(bucket int, where squirrel.Eq) squirrel.Sqlizer {
	return squirrel.Select("m."+IDColumnName, "m."+StatusColumnName, "m."+CreatedAtColumnName, "m."+FinishedAtColumnName,
		"p."+PlayerIDColumnName, "p."+RatingBeforeColumnName, "p."+ResultColumnName).
		From(tableIn(bucket, matchesTable)+" m").
		Join(tableIn(bucket, matchPlayersTable)+" p ON p."+MatchIDColumnName+" = m."+IDColumnName).
		Where(where).
		OrderBy("m."+IDColumnName, "p."+PlayerIDColumnName).
		PlaceholderFormat(squirrel.Dollar)
}
