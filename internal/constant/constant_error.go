package constant

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

var (
	ErrFailedParseRequest = fiber.NewError(http.StatusBadRequest, "failed to parse request")

	ErrHeaderTokenNotFound = fiber.NewError(http.StatusUnauthorized, "header authorization not found")
	ErrHeaderTokenInvalid  = fiber.NewError(http.StatusUnauthorized, "invalid header token")
	ErrTokenInvalid        = fiber.NewError(http.StatusUnauthorized, "invalid token")
	ErrTokenMissing        = fiber.NewError(http.StatusUnauthorized, "missing token")
	ErrTokenExpired        = fiber.NewError(http.StatusUnauthorized, "expired token")
	ErrTokenUnauthorized   = fiber.NewError(http.StatusUnauthorized, "unauthorized token")

	ErrDataNotFound = fiber.NewError(http.StatusNotFound, "data not found")

	ErrUnknownSource = fiber.NewError(http.StatusInternalServerError, "an error occurred, please try again later")

	ErrConfig = errors.New("DB_ADDR is required but missing. Please set it in your .env file")
)

// error message.
const (
	ErrMsgValidate      = "There are some errors in your request"
	ErrMsgUnknownSource = "an error occurred, please try again later"
)