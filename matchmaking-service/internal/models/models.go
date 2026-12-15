package models

import (
	"errors"
	"time"
)

var (
	ErrNotFound       = errors.New("не найдено")
	ErrAlreadyInQueue = errors.New("игрок уже ищет матч")
	ErrHasActiveMatch = errors.New("у игрока есть незаконченный матч")
)

const (
	StatusSearching = "searching"
	StatusFound     = "found"
	StatusNotFound  = "not_found"
)

type Ticket struct {
	PlayerID uint64    `json:"player_id"`
	Rating   int       `json:"rating"`
	Status   string    `json:"status"`
	JoinedAt time.Time `json:"joined_at"`
	MatchID  uint64    `json:"match_id"`
}

type NewMatch struct {
	MatchID       uint64 `json:"match_id"`
	Player1ID     uint64 `json:"player1_id"`
	Player1Rating int    `json:"player1_rating"`
	Player2ID     uint64 `json:"player2_id"`
	Player2Rating int    `json:"player2_rating"`
}
