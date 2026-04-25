package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/pichead/short-core-api/internel/config"
	jwtutil "github.com/pichead/short-core-api/internel/utils/jwt"
	"github.com/pichead/short-core-api/internel/utils/res"
)

func JWTAuth(jwtUtil jwtutil.Jwt, cfg *config.Config, r res.Res) fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(r.Error("unauthorized", fiber.StatusUnauthorized))
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwtUtil.DecodeToken(token, cfg.AppName)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(r.Error("invalid token", fiber.StatusUnauthorized))
		}

		c.Locals("userID", claims["id"])
		return c.Next()
	}
}
