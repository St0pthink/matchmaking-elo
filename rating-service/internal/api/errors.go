package api

import (
	"errors"

	"github.com/St0pthink/matchmaking-elo/rating-service/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func mapError(err error) error {
	if errors.Is(err, models.ErrValidation) {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	if errors.Is(err, models.ErrNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	return err
}
