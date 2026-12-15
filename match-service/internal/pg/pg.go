package pg

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type Shard struct {
	ConnString string
	Buckets    []int
}

type PGstorage struct {
	buckets []*pgxpool.Pool
}

func NewPGStorage(shards []Shard) (*PGstorage, error) {
	bucketCount := 0
	for _, shard := range shards {
		bucketCount += len(shard.Buckets)
	}

	storage := &PGstorage{
		buckets: make([]*pgxpool.Pool, bucketCount),
	}
	for _, shard := range shards {
		config, err := pgxpool.ParseConfig(shard.ConnString)
		if err != nil {
			return nil, errors.Wrap(err, "ошибка парсинга конфига")
		}

		db, err := pgxpool.NewWithConfig(context.Background(), config)
		if err != nil {
			return nil, errors.Wrap(err, "ошибка подключения")
		}
		for _, bucket := range shard.Buckets {
			storage.buckets[bucket] = db
		}
	}

	err := storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (storage *PGstorage) initTables() error {
	for bucket, db := range storage.buckets {
		matches, matchPlayers := tableIn(bucket, matchesTable), tableIn(bucket, matchPlayersTable)
		sql := fmt.Sprintf(`
    CREATE SCHEMA IF NOT EXISTS %v;
    CREATE TABLE IF NOT EXISTS %v (
        %v BIGINT PRIMARY KEY,
        %v TEXT NOT NULL,
        %v TIMESTAMPTZ NOT NULL DEFAULT now(),
        %v TIMESTAMPTZ
    );
    CREATE TABLE IF NOT EXISTS %v (
        %v BIGINT NOT NULL REFERENCES %v,
        %v BIGINT NOT NULL,
        %v INT NOT NULL,
        %v TEXT NOT NULL DEFAULT '',
        PRIMARY KEY (%v, %v)
    );
    CREATE INDEX IF NOT EXISTS match_players_player_id ON %v (%v)`, schemaName(bucket),
			matches, IDColumnName, StatusColumnName, CreatedAtColumnName, FinishedAtColumnName,
			matchPlayers, MatchIDColumnName, matches, PlayerIDColumnName, RatingBeforeColumnName, ResultColumnName, MatchIDColumnName, PlayerIDColumnName,
			matchPlayers, PlayerIDColumnName)
		_, err := db.Exec(context.Background(), sql)
		if err != nil {
			return errors.Wrapf(err, "создание таблиц, бакет %d", bucket)
		}
	}
	return nil
}
