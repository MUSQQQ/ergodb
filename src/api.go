package src

import (
	"bufio"
	"ergodb/cmd/ergo/config"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

type ergoAPI interface {
	SessionHandler(con net.Conn)
}

func NewAPI(config *config.Config, db *DB) *API {
	return &API{
		config: config,
		db:     db,
	}
}

type API struct {
	config *config.Config
	db     *DB
}

func (api *API) SessionHandler(con net.Conn) {
	defer con.Close()

	clientReader := bufio.NewReader(con)

	session := NewSession(api.db)

	if _, err := con.Write([]byte(">>")); err != nil {
		log.Printf("initial write error")
		return
	}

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
			err = session.EndConnection()
			if err != nil {
				log.Printf("EndConnection error: %v\n", err)
			}
			return
		default:
			log.Printf("error: %v\n", err)
			err = session.EndConnection()
			if err != nil {
				log.Printf("EndConnection error: %v\n", err)
			}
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
