package main

import (
	"fmt"

	"github.com/pichead/short-core-api/internel/config"
	"github.com/pichead/short-core-api/internel/infrastructure/server"
)

func main() {
	app := config.GetConfig().AppName
	port := config.GetConfig().AppPort

	server := server.Server(server.ServerConfig{
		AppName: app,
	})

	server.Listen(":" + port)

	fmt.Println(app)

}
