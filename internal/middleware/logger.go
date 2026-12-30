package middleware

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

func Logger(log *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		log.Info("request", "method", c.Method(), "path", c.Path())
		return c.Next()
	}
}
