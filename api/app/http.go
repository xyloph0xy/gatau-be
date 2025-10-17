package app

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/swagger"

	"github.com/xyloph0xy/gatau-be/api/middleware"
	"github.com/xyloph0xy/gatau-be/internal/config"
)

func startHttpServer(config *config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})
	app.Use(logger.New())
	middleware.CorsMiddleware(app)
	middleware.RecoverMiddleware(app)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "API Go AMS is Running",
		})
	})

	if config.Swagger.IsEnabled {
		app.Get("/docs/*", swagger.HandlerDefault)
	}

	return app
}
