package main

import (
	"fmt"
	"os"

	"github.com/St0pthink/matchmaking-elo/match-service/config"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/bootstrap"
)

func main() {

	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	matchStorage := bootstrap.InitPGStorage(cfg)
	endMatchProducer := bootstrap.InitEndMatchProducer(cfg)
	matchService := bootstrap.InitMatchService(matchStorage, endMatchProducer)
	makeMatchProcessor := bootstrap.InitMakeMatchProcessor(matchService)
	makeMatchConsumer := bootstrap.InitMakeMatchConsumer(cfg, makeMatchProcessor)
	matchApi := bootstrap.InitMatchServiceAPI(matchService)

	bootstrap.AppRun(cfg, matchApi, makeMatchConsumer)
}
