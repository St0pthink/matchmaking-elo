package main

import (
	"fmt"
	"os"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/config"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/bootstrap"
)

func main() {

	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	queueStorage := bootstrap.InitRDStorage(cfg)
	matchClient := bootstrap.InitMatchClient(cfg)
	ratingClient := bootstrap.InitRatingClient(cfg)
	makeMatchProducer := bootstrap.InitMakeMatchProducer(cfg)
	matchmakingService := bootstrap.InitMatchmakingService(queueStorage, matchClient, ratingClient, makeMatchProducer, cfg)
	matchmakingApi := bootstrap.InitMatchmakingServiceAPI(matchmakingService)

	bootstrap.AppRun(cfg, matchmakingApi, matchmakingService)
}
