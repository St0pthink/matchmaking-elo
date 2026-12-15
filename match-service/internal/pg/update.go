package pg

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/pkg/errors"
)

func (storage *PGstorage) FinishMatch(ctx context.Context, id, winnerID uint64) (bool, error) {
	bucket := storage.bucketFor(id)
	tx, err := storage.buckets[bucket].Begin(ctx)
	if err != nil {
		return false, errors.Wrap(err, "begin")
	}
	defer tx.Rollback(ctx)

	finished, err := execQuery(ctx, tx, storage.finishQuery(bucket, id))
	if err != nil {
		return false, err
	}
	if finished == 0 {
		return false, nil
	}
	if _, err := execQuery(ctx, tx, storage.resultQuery(bucket, id, winnerID)); err != nil {
		return false, err
	}
	return true, errors.Wrap(tx.Commit(ctx), "commit")
}

func (storage *PGstorage) finishQuery(bucket int, id uint64) squirrel.Sqlizer {
	return squirrel.Update(tableIn(bucket, matchesTable)).
		Set(StatusColumnName, models.StatusFinished).
		Set(FinishedAtColumnName, squirrel.Expr("now()")).
		Where(squirrel.Eq{IDColumnName: id, StatusColumnName: models.StatusNew}).
		PlaceholderFormat(squirrel.Dollar)
}

func (storage *PGstorage) resultQuery(bucket int, id, winnerID uint64) squirrel.Sqlizer {
	return squirrel.Update(tableIn(bucket, matchPlayersTable)).
		Set(ResultColumnName, squirrel.Case().
			When(squirrel.Eq{PlayerIDColumnName: winnerID}, squirrel.Expr("?", models.ResultWin)).
			Else(squirrel.Expr("?", models.ResultLose))).
		Where(squirrel.Eq{MatchIDColumnName: id}).
		PlaceholderFormat(squirrel.Dollar)
}
