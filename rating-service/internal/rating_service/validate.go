package rating_service

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
)

func (s *RatingService) validateNickname(nickname string) error {
	length := utf8.RuneCountInString(nickname)
	if length < s.minNicknameLen || length > s.maxNicknameLen {
		return fmt.Errorf("ник должен быть от %d до %d символов: %w", s.minNicknameLen, s.maxNicknameLen, models.ErrValidation)
	}
	for i, char := range nickname {
		if i == 0 && !isLatinLetter(char) {
			return fmt.Errorf("ник должен начинаться с латинской буквы: %w", models.ErrValidation)
		}
		if !isLatinLetter(char) && !isDigit(char) && char != '_' {
			return fmt.Errorf("в нике можно только латинские буквы, цифры и _: %w", models.ErrValidation)
		}
	}
	if strings.Contains(nickname, "__") {
		return fmt.Errorf("в нике нельзя два _ подряд: %w", models.ErrValidation)
	}
	return nil
}

func isLatinLetter(char rune) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
}

func isDigit(char rune) bool {
	return char >= '0' && char <= '9'
}
