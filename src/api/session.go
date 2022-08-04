package api

import (
	"context"
	"ergodb/src/engine"
	"ergodb/src/user"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Session struct {
	CurrentSubDB *engine.SubDB
	User         *user.User
	Context      context.Context
}

type CommandData struct {
	JsonData    string
	ParamsArray []string
}

var navigationMap = map[string]map[string]func(*Session, CommandData) (string, error){
	"go": {
		"back": (*Session).GoBack,
	},
	"goto": {
		"subdb": (*Session).GoToSubDB,
		"group": nil,
	},
	"delete": {
		"subdb": nil,
		"group": nil,
	},
}

var (
	invalidParamsError = errors.New("invalid params")
	invalidSyntaxError = errors.New("invalid syntax")
)

func NewSession(mainDB *engine.SubDB) *Session {
	return &Session{
		CurrentSubDB: mainDB,
		User:         nil,
		Context:      context.Background(),
	}
}

func (s *Session) RequestHandler(clientRequest string) (string, error) {
	fmt.Println(clientRequest)
	requestElements := strings.Split(clientRequest, "`")
	if len(requestElements) < 1 && len(requestElements) > 2 {
		return "", invalidSyntaxError
	}
	/*
		var dataObject string
		if len(requestElements) == 2 {
			dataObject = requestElements[1]
		}
	*/
	requestCommands := strings.Split(requestElements[0], " ")
	if len(requestCommands) < 2 {
		return "", invalidSyntaxError
	}

	// navigation check
	if navFunc, exists := navigationMap[requestCommands[0]][requestCommands[1]]; exists {
		commandData := CommandData{
			ParamsArray: requestCommands[2:],
		}

		fmt.Println(requestCommands[2:])
		response, err := navFunc(s, commandData)
		if err != nil {
			return "failed to process request", err
		}
		return response, nil
	}
	return "placeholder", nil
}

func (s *Session) GoBack(data CommandData) (string, error) {
	var repeatFor = 1
	if len(data.ParamsArray) > 1 {
		return "", invalidParamsError
	}
	if len(data.ParamsArray) == 1 {
		var err error
		repeatFor, err = strconv.Atoi(data.ParamsArray[0])
		if err != nil {
			return "", invalidParamsError
		}
	}

	for i := 0; i < repeatFor; i++ {
		if s.CurrentSubDB.Parent == nil {
			return "returned to mainDB", nil
		}
		s.CurrentSubDB = s.CurrentSubDB.Parent

	}
	if s.CurrentSubDB.Parent == nil {
		return "returned to mainDB", nil
	}

	return fmt.Sprintf("went back to %s", s.CurrentSubDB.Name), nil
}

func (s *Session) GoToSubDB(data CommandData) (string, error) {
	if len(data.ParamsArray) > 1 {
		return "", invalidParamsError
	}
	if len(data.ParamsArray) == 0 {
		return "", invalidParamsError
	}
	subDBNames := strings.Split(data.ParamsArray[0], "/")
	for _, name := range subDBNames {
		childSubDB, err := s.CurrentSubDB.LoadSubDB(name)
		if err != nil {
			return "", err
		}
		s.CurrentSubDB = childSubDB
	}

	return fmt.Sprintf("switched to %s", s.CurrentSubDB.Name), nil
}
