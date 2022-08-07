package api

import (
	"bufio"
	"ergodb/cmd/ergo/config"
	"ergodb/src/engine"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

type ergoAPI interface {
	SessionHandler(con net.Conn)
}

func NewAPI(config *config.Config, db *engine.SubDB) *API {
	return &API{
		config:    config,
		mainSubDB: db,
	}
}

type API struct {
	config    *config.Config
	mainSubDB *engine.SubDB
}

func (api *API) SessionHandler(con net.Conn) {
	defer con.Close()

	clientReader := bufio.NewReader(con)

	session := NewSession(api.mainSubDB)

	for {
		clientRequest, err := clientReader.ReadString('\n')

		switch err {
		case nil:
			clientRequest = strings.TrimSpace(clientRequest)

			response, err := session.RequestHandler(clientRequest)
			if err != nil {
				log.Printf("RequestHandler error: %v\n", err)
				response = fmt.Sprintf("%v", err)
			}

			err = writeResponse(con, response)
			if err != nil {
				log.Printf("writeResponse error: %v\n", err)
				return
			}
		case io.EOF:
			log.Println("client closed the connection by terminating the process")
			return
		default:
			log.Printf("error: %v\n", err)
			return
		}
	}
}

func writeResponse(con net.Conn, response string) error {

	if _, err := con.Write([]byte(fmt.Sprintf("%s\n", response))); err != nil {
		return err
	}

	if _, err := con.Write([]byte(">>")); err != nil {
		return err
	}

	return nil
}
