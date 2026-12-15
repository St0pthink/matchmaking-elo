package bootstrap

import (
	"fmt"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/config"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/client"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/match_api"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/pb/rating_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitMatchClient(cfg *config.Config) *client.MatchClient {
	return client.NewMatchClient(match_api.NewMatchServiceClient(connect(cfg.Clients.MatchAddr)))
}

func InitRatingClient(cfg *config.Config) *client.RatingClient {
	return client.NewRatingClient(rating_api.NewRatingServiceClient(connect(cfg.Clients.RatingAddr)))
}

func connect(addr string) *grpc.ClientConn {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDisableServiceConfig(), // DNS ложил работу
	)
	if err != nil {
		panic(fmt.Sprintf("ошибка подключения к %s, %v", addr, err))
	}
	return conn
}
