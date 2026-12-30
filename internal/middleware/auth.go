package middleware

import (
	"finalProject/internal/responses"
	"finalProject/internal/services"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func JWTProtected(authSvc services.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" {
			return responses.Error(c, fiber.StatusUnauthorized, "missing authorization header")
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return responses.Error(c, fiber.StatusUnauthorized, "invalid authorization header")
		}

		claims, err := authSvc.ParseToken(parts[1])
		if err != nil || claims.Type != "access" {
			return responses.Error(c, fiber.StatusUnauthorized, "invalid or expired token")
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("email", claims.Email)
		return c.Next()
	}
}
