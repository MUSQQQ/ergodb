package main

import (
	"ergodb/cmd/ergo/config"
	"ergodb/src/api"
	"ergodb/src/server"
)

func main() {

	config := config.Parse()

	api := api.NewAPI(config)
	server := server.NewServer(config, api)

	server.Run()

}
