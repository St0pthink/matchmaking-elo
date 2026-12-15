package models

import "errors"

var (
	ErrValidation = errors.New("ошибка валидации")
	ErrNotFound   = errors.New("не найдено")
)

type Player struct {
	ID       uint64
	Nickname string
	Rating   int
	Games    int
	Wins     int
}

type MatchResult struct {
	MatchID      uint64 `json:"match_id"`
	WinnerID     uint64 `json:"winner_id"`
	WinnerRating int    `json:"winner_rating"`
	LoserID      uint64 `json:"loser_id"`
	LoserRating  int    `json:"loser_rating"`
}

type RatingChange struct {
	PlayerID uint64
	MatchID  uint64
	Delta    int
	Won      bool
}
