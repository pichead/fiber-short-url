package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/pichead/short-core-api/internel/handler"
)

func SetupAPIKeyRoutes(api fiber.Router, apiKeyHandler *handler.APIKeyHandler) {
	api.Post("/apikeys", apiKeyHandler.Generate)
	api.Get("/apikeys", apiKeyHandler.GetMyKeys)
	api.Delete("/apikeys/:id", apiKeyHandler.Revoke)
}
