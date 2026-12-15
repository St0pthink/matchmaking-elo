package rd

import (
	"context"
	"encoding/json"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

func (storage *RDstorage) AddToQueue(ctx context.Context, ticket *models.Ticket) error {
	value, err := json.Marshal(ticket)
	if err != nil {
		return errors.Wrap(err, "marshal")
	}
	_, err = storage.db.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.Set(ctx, ticketKey(ticket.PlayerID), value, ticketTTL)
		pipe.ZAdd(ctx, queueKey, redis.Z{Score: float64(ticket.Rating), Member: toMember(ticket.PlayerID)})
		return nil
	})
	return errors.Wrap(err, "запись в очередь")
}

func (storage *RDstorage) SaveTickets(ctx context.Context, tickets []*models.Ticket) error {
	_, err := storage.db.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, ticket := range tickets {
			value, err := json.Marshal(ticket)
			if err != nil {
				return err
			}
			pipe.Set(ctx, ticketKey(ticket.PlayerID), value, ticketTTL)
		}
		return nil
	})
	return errors.Wrap(err, "запись тикетов")
}

func (storage *RDstorage) NextMatchID(ctx context.Context) (uint64, error) {
	id, err := storage.db.Incr(ctx, matchIDKey).Uint64()
	return id, errors.Wrap(err, "номер матча")
}
