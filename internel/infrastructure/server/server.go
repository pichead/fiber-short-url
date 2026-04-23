package server

import "github.com/gofiber/fiber/v3"

type ServerConfig struct {
	AppName string
}

func Server(serverConfig ServerConfig) *fiber.App {
	app := fiber.New(fiber.Config{
		CaseSensitive: true,
		StrictRouting: true,
		ServerHeader:  "Fiber",
		AppName:       serverConfig.AppName,
	})
	return app
}
