package server

import (
	"ergodb/cmd/ergo/config"
	"ergodb/src/api"
	"fmt"
	"log"
	"net"
)

type Server struct {
	config *config.Config
	api    *api.API
}

func NewServer(config *config.Config, api *api.API) *Server {
	return &Server{
		config: config,
		api:    api,
	}
}

func (s *Server) Run() {
	listener, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%s", s.config.Port))
	if err != nil {
		log.Fatalln(err)
	}
	defer listener.Close()

	for {
		con, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		go s.api.SessionHandler(con)
	}
}
