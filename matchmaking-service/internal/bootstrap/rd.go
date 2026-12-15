package bootstrap

import (
	"fmt"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/config"
	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/rd"
)

func InitRDStorage(cfg *config.Config) *rd.RDstorage {
	storage, err := rd.NewRDStorage(fmt.Sprintf("%v:%v", cfg.Redis.Host, cfg.Redis.Port))
	if err != nil {
		panic(fmt.Sprintf("ошибка инициализации redis, %v", err))
	}
	return storage
}
