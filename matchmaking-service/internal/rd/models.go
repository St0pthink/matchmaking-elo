package rd

import (
	"fmt"
	"strconv"
	"time"
)

const (
	queueKey   = "mm:queue"
	matchIDKey = "mm:match_id"

	ticketTTL = 24 * time.Hour
)

func ticketKey(playerID uint64) string {
	return fmt.Sprintf("mm:ticket:%d", playerID)
}

func toMember(playerID uint64) string {
	return strconv.FormatUint(playerID, 10)
}
