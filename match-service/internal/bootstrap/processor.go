package bootstrap

import (
	"github.com/St0pthink/matchmaking-elo/match-service/internal/match_service"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/processor"
)

func InitMakeMatchProcessor(matchService *match_service.MatchService) *processor.MakeMatchProcessor {
	return processor.NewMakeMatchProcessor(matchService)
}
