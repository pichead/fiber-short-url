package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/pichead/short-core-api/internel/handler"
)

func SetupURLRoutes(api fiber.Router, urlHandler *handler.URLHandler) {
	api.Post("/urls", urlHandler.Shorten)
	api.Get("/urls", urlHandler.GetMyURLs)
	api.Delete("/urls/:id", urlHandler.Delete)
}
