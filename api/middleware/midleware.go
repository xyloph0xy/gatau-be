package middleware

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/golang-jwt/jwt/v4"
	"github.com/xyloph0xy/gatau-be/internal/env"
)

func JWTProtected() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:     []byte("jwt_secret"),
		ErrorHandler:   jwtError,
		SuccessHandler: jwtSuccess,
		TokenLookup:    "cookie:" + env.GetString("COOKIES_TOKEN_KEY", "token") + ",header:Authorization",
	})
}

func jwtSuccess(c *fiber.Ctx) error {
	userToken := c.Locals("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)

	user_id := fmt.Sprintf("%v", claims["user_id"])
	email := fmt.Sprintf("%v", claims["email"])

	c.Locals("user_id", user_id)
	c.Locals("user_email", email)

	return c.Next()
}

func jwtError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error":   true,
		"message": err.Error(),
	})
}
