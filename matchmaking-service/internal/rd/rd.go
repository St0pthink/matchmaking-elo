package rd

import (
	"context"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

type RDstorage struct {
	db *redis.Client
}

func NewRDStorage(addr string) (*RDstorage, error) {
	db := redis.NewClient(&redis.Options{Addr: addr})
	if err := db.Ping(context.Background()).Err(); err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}
	return &RDstorage{
		db: db,
	}, nil
}
