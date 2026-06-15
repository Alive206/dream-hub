package logic

import (
	"context"
	"errors"
	"net/http"

	"men/backend/internal/middleware"
	"men/backend/internal/store"
)

type AppError struct {
	HTTPStatus int
	Code       string
	Message    string
}

func (e *AppError) Error() string {
	return e.Message
}

func badRequest(message string) error {
	return &AppError{
		HTTPStatus: http.StatusBadRequest,
		Code:       "DREAM_400_BAD_REQUEST",
		Message:    message,
	}
}

func mapStoreError(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return &AppError{
			HTTPStatus: http.StatusNotFound,
			Code:       "DREAM_404_NOT_FOUND",
			Message:    err.Error(),
		}
	case errors.Is(err, store.ErrForbidden):
		return &AppError{
			HTTPStatus: http.StatusForbidden,
			Code:       "AUTH_403_FORBIDDEN",
			Message:    err.Error(),
		}
	default:
		return badRequest(err.Error())
	}
}

func requireUserID(ctx context.Context) (string, error) {
	userID := middleware.UserIDFromContext(ctx)
	if userID == "" {
		return "", badRequest("missing user id")
	}
	return userID, nil
}
