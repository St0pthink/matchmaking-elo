package rd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"github.com/pkg/errors"
)

const leaderboardKey = "leaderboard"

func MakeName(player *models.Player) string {
	return fmt.Sprintf("%d:%s", player.ID, player.Nickname)
}

func GetName(member string) (uint64, string, error) {
	idText, nickname, _ := strings.Cut(member, ":")
	id, err := strconv.ParseUint(idText, 10, 64)
	if err != nil {
		return 0, "", errors.Wrap(err, "запись лидерборда")
	}
	return id, nickname, nil
}
