package pg

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type Shard struct {
	ConnString string
	Buckets    []int
}

type PGstorage struct {
	buckets []*pgxpool.Pool
	created atomic.Uint64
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
	bucketCount := len(storage.buckets)
	for bucket, db := range storage.buckets {
		firstID := bucket
		if bucket == 0 {
			firstID = bucketCount
		}
		schema := schemaName(bucket)
		sql := fmt.Sprintf(`
    CREATE SCHEMA IF NOT EXISTS %v;
    CREATE SEQUENCE IF NOT EXISTS %v.players_id_seq START WITH %d INCREMENT BY %d;
    CREATE TABLE IF NOT EXISTS %v (
        %v BIGINT PRIMARY KEY DEFAULT nextval('%v.players_id_seq'),
        %v TEXT NOT NULL,
        %v INT NOT NULL,
        %v INT NOT NULL DEFAULT 0,
        %v INT NOT NULL DEFAULT 0
    );
    CREATE TABLE IF NOT EXISTS %v (
        %v BIGINT NOT NULL,
        %v BIGINT NOT NULL,
        %v INT NOT NULL,
        PRIMARY KEY (%v, %v)
    )`, schema, schema, firstID, bucketCount,
			tableIn(bucket, playersTable), IDColumnName, schema, NicknameColumnName, RatingColumnName, GamesColumnName, WinsColumnName,
			tableIn(bucket, ratingHistoryTable), PlayerIDColumnName, MatchIDColumnName, DeltaColumnName, PlayerIDColumnName, MatchIDColumnName)
		_, err := db.Exec(context.Background(), sql)
		if err != nil {
			return errors.Wrapf(err, "создание таблиц, бакет %d", bucket)
		}
	}
	return nil
}
