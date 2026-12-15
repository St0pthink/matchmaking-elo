package rd

import (
	"context"
	"encoding/json"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

func (storage *RDstorage) IsInQueue(ctx context.Context, playerID uint64) (bool, error) {
	err := storage.db.ZScore(ctx, queueKey, toMember(playerID)).Err()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, errors.Wrap(err, "чтение очереди")
	}
	return true, nil
}

func (storage *RDstorage) GetTicket(ctx context.Context, playerID uint64) (*models.Ticket, error) {
	value, err := storage.db.Get(ctx, ticketKey(playerID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, errors.Wrapf(models.ErrNotFound, "тикет игрока %d", playerID)
	}
	if err != nil {
		return nil, errors.Wrap(err, "чтение тикета")
	}
	var ticket models.Ticket
	if err := json.Unmarshal(value, &ticket); err != nil {
		return nil, errors.Wrap(err, "unmarshal")
	}
	return &ticket, nil
}

func (storage *RDstorage) GetQueue(ctx context.Context) ([]*models.Ticket, error) {
	members, err := storage.db.ZRange(ctx, queueKey, 0, -1).Result()
	if err != nil {
		return nil, errors.Wrap(err, "чтение очереди")
	}
	if len(members) == 0 {
		return nil, nil
	}
	keys := make([]string, 0, len(members))
	for _, member := range members {
		keys = append(keys, "mm:ticket:"+member)
	}
	values, err := storage.db.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, errors.Wrap(err, "чтение тикетов")
	}

	var tickets []*models.Ticket
	for _, value := range values {
		text, ok := value.(string)
		if !ok {
			continue
		}
		var ticket models.Ticket
		if err := json.Unmarshal([]byte(text), &ticket); err != nil {
			return nil, errors.Wrap(err, "unmarshal")
		}
		tickets = append(tickets, &ticket)
	}
	return tickets, nil
}
