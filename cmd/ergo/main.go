package main

import (
	"ergodb/cmd/ergo/config"
	"ergodb/src"
	"fmt"
	"log"
	"os"
)

func main() {

	config := config.Parse()

	mainDB, err := src.LoadDB()
	if err != nil {
		log.Panic(err)
	}
	path, err := os.Getwd()
	if err != nil {
		log.Println(err)
	}
	fmt.Println(path)
	api := src.NewAPI(config, mainDB)
	server := src.NewServer(config, api)

	server.Run()

}
