package main

import (
	"fmt"
	"os"

	"github.com/St0pthink/matchmaking-elo/rating-service/config"
	"github.com/St0pthink/matchmaking-elo/rating-service/internal/bootstrap"
)

func main() {

	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	playerStorage := bootstrap.InitPGStorage(cfg)
	leaderboardStorage := bootstrap.InitRDStorage(cfg)
	ratingService := bootstrap.InitRatingService(playerStorage, leaderboardStorage, cfg)
	endMatchProcessor := bootstrap.InitEndMatchProcessor(ratingService)
	endMatchConsumer := bootstrap.InitEndMatchConsumer(cfg, endMatchProcessor)
	ratingApi := bootstrap.InitRatingServiceAPI(ratingService)

	bootstrap.AppRun(cfg, ratingApi, endMatchConsumer)
}
