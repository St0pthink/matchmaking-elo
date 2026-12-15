package matchmaking_service

import (
	"context"
	"time"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
)

type QueueStorage interface {
	AddToQueue(ctx context.Context, ticket *models.Ticket) error
	IsInQueue(ctx context.Context, playerID uint64) (bool, error)
	GetQueue(ctx context.Context) ([]*models.Ticket, error)
	TakeFromQueue(ctx context.Context, playerID uint64) (bool, error)
	GetTicket(ctx context.Context, playerID uint64) (*models.Ticket, error)
	SaveTickets(ctx context.Context, tickets []*models.Ticket) error
	DeleteTicket(ctx context.Context, playerID uint64) error
	NextMatchID(ctx context.Context) (uint64, error)
}

type MatchClient interface {
	HasActiveMatch(ctx context.Context, playerID uint64) (bool, error)
}

type RatingClient interface {
	GetPlayerRating(ctx context.Context, playerID uint64) (int, error)
}

type MakeMatchProducer interface {
	SendMatchesCreated(ctx context.Context, matches []*models.NewMatch) error
}

type Settings struct {
	FindInterval time.Duration
	BaseDiff     int
	DiffStep     int
	StepTime     time.Duration
	MaxWait      time.Duration
}

type MatchmakingService struct {
	queueStorage      QueueStorage
	matchClient       MatchClient
	ratingClient      RatingClient
	makeMatchProducer MakeMatchProducer
	settings          Settings
}

func NewMatchmakingService(queueStorage QueueStorage, matchClient MatchClient, ratingClient RatingClient, makeMatchProducer MakeMatchProducer, settings Settings) *MatchmakingService {
	return &MatchmakingService{
		queueStorage:      queueStorage,
		matchClient:       matchClient,
		ratingClient:      ratingClient,
		makeMatchProducer: makeMatchProducer,
		settings:          settings,
	}
}
