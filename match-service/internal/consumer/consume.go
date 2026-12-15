package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/St0pthink/matchmaking-elo/match-service/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *MakeMatchConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.brokers,
		GroupID:           "MatchService_group",
		Topic:             c.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	for {
		messages := c.readBatch(ctx, r)
		if len(messages) == 0 {
			continue
		}
		matches := parse(messages)
		for {
			err := c.makeMatchProcessor.Handle(ctx, matches)
			if err == nil {
				break
			}
			slog.Error("пачка не обработана, повторяем", "error", err.Error())
			time.Sleep(time.Second)
		}
		if err := r.CommitMessages(ctx, messages...); err != nil {
			slog.Error("commit", "error", err.Error())
		}
		slog.Info("обработана пачка матчей", "count", len(matches))
	}
}

func (c *MakeMatchConsumer) readBatch(ctx context.Context, r *kafka.Reader) []kafka.Message {
	ctx, cancel := context.WithTimeout(ctx, c.batchTimeout)
	defer cancel()

	var messages []kafka.Message
	for len(messages) < c.batchSize {
		msg, err := r.FetchMessage(ctx)
		if errors.Is(err, context.DeadlineExceeded) {
			break
		}
		if err != nil {
			slog.Error("чтение из топика", "error", err.Error())
			break
		}
		messages = append(messages, msg)
	}
	return messages
}

func parse(messages []kafka.Message) []*models.NewMatch {
	var matches []*models.NewMatch
	for _, msg := range messages {
		var match models.NewMatch
		if err := json.Unmarshal(msg.Value, &match); err != nil || match.MatchID == 0 {
			slog.Error("сообщение пропущено", "value", string(msg.Value), "error", err.Error())
			continue
		}
		matches = append(matches, &match)
	}
	return matches
}
