package api

import (
	"errors"

	"github.com/St0pthink/matchmaking-elo/matchmaking-service/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func mapError(err error) error {
	if errors.Is(err, models.ErrNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	if errors.Is(err, models.ErrAlreadyInQueue) || errors.Is(err, models.ErrHasActiveMatch) {
		return status.Error(codes.AlreadyExists, err.Error())
	}
	return err
}
