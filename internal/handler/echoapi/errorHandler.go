package echoapi

import (
	"errors"
	"log/slog"
	"net/http"
	"shizonotes-be/internal/apperrors"

	"github.com/labstack/echo/v5"
)

func customHTTPErrorHandler(c *echo.Context, err error) {

	// act 1: check if reponse was a success -- skip if so
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil && resp.Committed {
		return
	}

	// act 2: internal errors. technical
	if he, isEchoError := errors.AsType[*echo.HTTPError](err); isEchoError {
		msg := he.Message
		if msg == "" {
			msg = http.StatusText(he.Code) // thanks cap! important to do it here so its easier in flutter
		}
		c.JSON(he.Code, dtoErrorResponse{Error: msg})
		return
	}

	// act 3. business logic unwrapping! for both http client AND into CLI
	switch {
	case errors.Is(err, apperrors.ErrInvalidExpectedWord),
		errors.Is(err, apperrors.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, dtoErrorResponse{Error: err.Error()})

	// DEFAULT REACTION
	default:
		slog.Error("unhandled error", "err", err, "path", c.Request().URL.Path)
		c.JSON(http.StatusInternalServerError, dtoErrorResponse{Error: "internal server error"})
	}

}
