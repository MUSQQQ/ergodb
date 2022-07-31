package api

import (
	"bufio"
	"ergodb/cmd/ergo/config"
	"io"
	"log"
	"net"
	"strings"
)

type ergoAPI interface {
	SessionHandler(con net.Conn)
}

func NewAPI(config *config.Config) *API {
	return &API{
		config: config,
	}
}

type API struct {
	config *config.Config
}

func (api *API) SessionHandler(con net.Conn) {
	defer con.Close()

	clientReader := bufio.NewReader(con)

	for {
		clientRequest, err := clientReader.ReadString('\n')

		switch err {
		case nil:
			clientRequest = strings.TrimSpace(clientRequest)
			if clientRequest == "exit" {
				log.Println("client requested server to close the connection so closing")
				return
			} else {
				log.Println(clientRequest)
			}
		case io.EOF:
			log.Println("client closed the connection by terminating the process")
			return
		default:
			log.Printf("error: %v\n", err)
			return
		}

		if _, err = con.Write([]byte("GOT IT!\n")); err != nil {
			log.Printf("failed to respond to client: %v\n", err)
		}
	}
}
