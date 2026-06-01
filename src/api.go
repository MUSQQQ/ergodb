package src

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"

	"ergodb/cmd/ergo/config"
)

type ergoAPI interface {
	SessionHandler(con net.Conn)
}

var _ ergoAPI = (*API)(nil)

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

// handles all communication between the 'client' and the app
func (api *API) SessionHandler(con net.Conn) {
	defer con.Close()

	clientReader := bufio.NewReaderSize(con, 4*1024)

	session := NewSession(api.db)

	// these variables are used when the client wants to send moderately big amount of data (4KB - 35MB)
	// because buffer size for net.Con is set to 4096 bytes it will trim bigger strings
	// if the first message sent to the server is very small, then the app treats it as an information about
	// the number of chunks which will together present whole message sent from the client
	chunksNumber := 0
	chunkNumber := 0
	combinedClientRequest := ""
	for {
		clientRequest, err := clientReader.ReadString(byte('\n'))

		log.Print(clientRequest)

		switch err {
		case nil:
			if chunksNumber == 0 {
				if len(clientRequest) < 5 {
					num, err := strconv.Atoi(strings.TrimSpace(clientRequest))
					if err != nil {
						err = writeResponse(con, "{\"ergoError\":\"invalid command\"}")

						if err != nil {
							log.Printf("writeResponse error: %v\n", err)
							return
						}
					}
					chunksNumber = num
				} else {
					clientRequest = strings.TrimSpace(clientRequest)

					response, err := session.RequestHandler(clientRequest)
					if err != nil {
						log.Printf("RequestHandler error: %v\n", err)

						response = fmt.Sprintf("{\"ergoError\":\"%s\"}", err.Error())
					}

					err = writeResponse(con, response)
					if err != nil {
						log.Printf("writeResponse error: %v\n", err)
						return
					}
				}
			} else {
				chunkNumber++
				combinedClientRequest += strings.TrimSpace(clientRequest)
				if chunkNumber == chunksNumber {
					response, err := session.RequestHandler(combinedClientRequest)
					if err != nil {
						log.Printf("RequestHandler error: %v\n", err)
						response = fmt.Sprintf("{\"ergoError\":\"%s\"}", err.Error())
					}

					err = writeResponse(con, response)
					if err != nil {
						log.Printf("writeResponse error: %v\n", err)
						return
					}
					combinedClientRequest = ""
					chunkNumber = 0
					chunksNumber = 0
				}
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

	return nil
}
