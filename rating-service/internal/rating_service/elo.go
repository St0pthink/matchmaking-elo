package rating_service

import "math"

func elo(rating, opponentRating, kFactor int, won bool) int {
	expected := 1 / (1 + math.Pow(10, float64(opponentRating-rating)/400))
	result := 0.0
	if won {
		result = 1
	}
	return int(math.Round(float64(kFactor) * (result - expected)))
}
