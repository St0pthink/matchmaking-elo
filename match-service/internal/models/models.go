package models

import (
	"errors"
	"time"
)

var (
	ErrValidation      = errors.New("ошибка валидации")
	ErrNotFound        = errors.New("не найдено")
	ErrAlreadyFinished = errors.New("матч уже завершён")
)

const (
	StatusNew      = "new"
	StatusFinished = "finished"

	ResultWin  = "win"
	ResultLose = "lose"
)

type Match struct {
	ID         uint64
	Status     string
	CreatedAt  time.Time
	FinishedAt *time.Time
	Players    []*MatchPlayer
}

type MatchPlayer struct {
	PlayerID     uint64
	RatingBefore int
	Result       string
}

type NewMatch struct {
	MatchID       uint64 `json:"match_id"`
	Player1ID     uint64 `json:"player1_id"`
	Player1Rating int    `json:"player1_rating"`
	Player2ID     uint64 `json:"player2_id"`
	Player2Rating int    `json:"player2_rating"`
}

type MatchResult struct {
	MatchID      uint64 `json:"match_id"`
	WinnerID     uint64 `json:"winner_id"`
	WinnerRating int    `json:"winner_rating"`
	LoserID      uint64 `json:"loser_id"`
	LoserRating  int    `json:"loser_rating"`
}
