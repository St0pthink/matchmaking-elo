package bootstrap

import (
	"fmt"

	"github.com/St0pthink/matchmaking-elo/rating-service/config"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/pg"
)

func InitPGStorage(cfg *config.Config) *pg.PGstorage {
	var shards []pg.Shard
	for _, shard := range cfg.Database.Shards {
		shards = append(shards, pg.Shard{
			ConnString: fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
				cfg.Database.Username, cfg.Database.Password, shard.Host, shard.Port, cfg.Database.DBName),
			Buckets: shard.Buckets,
		})
	}

	storage, err := pg.NewPGStorage(shards)
	if err != nil {
		panic(fmt.Sprintf("ошибка инициализации БД, %v", err))
	}
	return storage
}
