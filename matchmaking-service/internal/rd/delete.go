package rd

import (
	"context"

	"github.com/pkg/errors"
)

func (storage *RDstorage) TakeFromQueue(ctx context.Context, playerID uint64) (bool, error) {
	removed, err := storage.db.ZRem(ctx, queueKey, toMember(playerID)).Result()
	if err != nil {
		return false, errors.Wrap(err, "удаление из очереди")
	}
	return removed == 1, nil
}

func (storage *RDstorage) DeleteTicket(ctx context.Context, playerID uint64) error {
	err := storage.db.Del(ctx, ticketKey(playerID)).Err()
	return errors.Wrap(err, "удаление тикета")
}
