package main

import (
	"ergodb/cmd/ergo/config"
	"ergodb/src/api"
	"ergodb/src/engine"
	"ergodb/src/server"
	"fmt"
	"log"
	"os"
)

func main() {

	config := config.Parse()

	mainDB, err := engine.InitialSubDB()
	if err != nil {
		log.Panic(err)
	}
	path, err := os.Getwd()
	if err != nil {
		log.Println(err)
	}
	fmt.Println(path)
	api := api.NewAPI(config, mainDB)
	server := server.NewServer(config, api)

	server.Run()

}
