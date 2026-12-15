package producer

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

func (p *EndMatchProducer) SendMatchFinished(ctx context.Context, result *models.MatchResult) error {
	value, err := json.Marshal(result)
	if err != nil {
		return errors.Wrap(err, "marshal")
	}
	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatUint(result.MatchID, 10)),
		Value: value,
	})
	return errors.Wrap(err, "отправка результата матча")
}
