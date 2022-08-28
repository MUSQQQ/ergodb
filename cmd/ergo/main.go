package main

import (
	"ergodb/cmd/ergo/config"
	"ergodb/src"
	"fmt"
	"log"
	"os"
)

func main() {
	//reads app config
	config := config.Parse()

	//reads db (+db config +groups data)
	mainDB, err := src.LoadDB()
	if err != nil {
		log.Panic(err)
	}
	path, err := os.Getwd()
	if err != nil {
		log.Println(err)
	}
	fmt.Println(path)
	//create api and server
	api := src.NewAPI(config, mainDB)
	server := src.NewServer(config, api)

	//boom
	server.Run()

}
