package producer

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

func (p *MakeMatchProducer) SendMatchesCreated(ctx context.Context, matches []*models.NewMatch) error {
	messages := make([]kafka.Message, 0, len(matches))
	for _, match := range matches {
		value, err := json.Marshal(match)
		if err != nil {
			return errors.Wrap(err, "marshal")
		}
		messages = append(messages, kafka.Message{
			Key:   []byte(strconv.FormatUint(match.MatchID, 10)),
			Value: value,
		})
	}
	return errors.Wrap(p.writer.WriteMessages(ctx, messages...), "отправка новых матчей")
}
