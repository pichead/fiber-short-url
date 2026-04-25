package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/pichead/short-core-api/internel/config"
	"github.com/pichead/short-core-api/internel/handler"
	"github.com/pichead/short-core-api/internel/middleware"
	jwtutil "github.com/pichead/short-core-api/internel/utils/jwt"
	"github.com/pichead/short-core-api/internel/utils/res"
)

func Setup(
	app *fiber.App,
	cfg *config.Config,
	jwtUtil jwtutil.Jwt,
	r res.Res,
	userHandler *handler.UserHandler,
	urlHandler *handler.URLHandler,
	apiKeyHandler *handler.APIKeyHandler,
) {
	auth := middleware.JWTAuth(jwtUtil, cfg, r)

	// Public
	SetupAuthRoutes(app, userHandler)
	app.Get("/:key", urlHandler.Redirect)

	// Protected
	api := app.Group("/api", auth)
	api.Get("/me", userHandler.Me)

	SetupURLRoutes(api, urlHandler)
	SetupAPIKeyRoutes(api, apiKeyHandler)
}
