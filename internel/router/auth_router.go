package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/pichead/short-core-api/internel/handler"
)

func SetupAuthRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	app.Post("/auth/register", userHandler.Register)
	app.Post("/auth/login", userHandler.Login)
}
