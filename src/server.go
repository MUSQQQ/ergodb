package src

import (
	"fmt"
	"log"
	"net"

	"ergodb/cmd/ergo/config"
)

type Server struct {
	config *config.Config
	api    *API
}

func NewServer(config *config.Config, api *API) *Server {
	return &Server{
		config: config,
		api:    api,
	}
}

// basic tcp server with no additional config tweaks in socket files
// that's why the maximum tcp 'packet' size is only 4096 bytes
// solution can be seen in api.go: now max size is around 35MB
func (s *Server) Run() {
	listener, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%s", s.config.Port))
	if err != nil {
		log.Fatalln(err)
	}
	defer listener.Close()

	fmt.Println("listening")
	fmt.Printf("0.0.0.0:%s\n", s.config.Port)
	for {
		con, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		go s.api.SessionHandler(con)
	}
}
