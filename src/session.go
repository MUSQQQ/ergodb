package src

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Session struct {
	MainDB  *DB
	User    *User
	Context context.Context
}

type CommandData struct {
	JsonData    string
	ParamsArray []string
}

var commandMap = map[string]map[string]func(*Session, CommandData) (string, error){
	"delete": {
		"group": nil,
		"entry": nil,
		"user":  (*Session).DeleteUser,
	},
	"login": {
		"user": (*Session).Login,
	},
	"create": {
		"user": (*Session).CreateUser,
	},
	"get": {
		"users": (*Session).GetUsers,
	},
}

var (
	invalidParamsError = errors.New("invalid params")
	invalidSyntaxError = errors.New("invalid syntax")
)

func NewSession(mainDB *DB) *Session {
	return &Session{
		MainDB:  mainDB,
		User:    mainDB.Config.Users[GuestUserLogin],
		Context: context.Background(),
	}
}

func (s *Session) RequestHandler(clientRequest string) (string, error) {
	requestElements := strings.Split(clientRequest, "`")
	if len(requestElements) < 1 && len(requestElements) > 2 {
		return "", invalidSyntaxError
	}
	if len(requestElements) == 1 {
		requestElements = append(requestElements, "")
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

	// command check
	if commandFunc, exists := commandMap[requestCommands[0]][requestCommands[1]]; exists {
		commandData := CommandData{
			ParamsArray: requestCommands[2:],
			JsonData:    requestElements[1],
		}

		response, err := commandFunc(s, commandData)
		if err != nil {
			return "failed to process request", err
		}
		return response, nil
	}
	return "placeholder", nil
}

/*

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
*/

func (s *Session) Login(data CommandData) (string, error) {
	if s.User.Login != GuestUserLogin {
		return "", errors.New("you are already logged in")
	}
	userLoginData := &User{}
	err := json.Unmarshal([]byte(data.JsonData), userLoginData)
	if err != nil {
		return "", err
	}
	if userLoginData.Login == GuestUserLogin {
		return "", errors.New("this user cannot be used for loging in")
	}
	userFromConfig, exists := s.MainDB.Config.Users[userLoginData.Login]
	if !exists {
		return "", errors.New("user does not exist")
	}

	// verify password
	err = bcrypt.CompareHashAndPassword([]byte(userFromConfig.Password), []byte(userLoginData.Password))
	if err != nil {
		return "", err
	}

	userFromConfig.Lock()
	if userFromConfig.LoggedIn {
		return "", errors.New("this user is already logged in")
	}
	s.User = userFromConfig
	userFromConfig.LoggedIn = true
	userFromConfig.Unlock()

	return "logged in", nil
}

func (s *Session) CreateUser(data CommandData) (string, error) {
	if s.User.PermissionLevel != MaxUserPermission {
		return "", errors.New("you do not have permissions to perform that operation")
	}
	userData := &User{}
	err := json.Unmarshal([]byte(data.JsonData), userData)
	if err != nil {
		return "", err
	}

	s.MainDB.Config.Lock()
	err = CreateUser(s.MainDB.Config, userData)
	if err != nil {
		s.MainDB.Config.Unlock()
		return "", err
	}
	s.MainDB.Config.Unlock()

	return "user created", nil
}

func (s *Session) DeleteUser(data CommandData) (string, error) {
	if s.User.PermissionLevel != MaxUserPermission {
		return "", errors.New("you do not have permissions to perform that operation")
	}
	userData := &User{}
	err := json.Unmarshal([]byte(data.JsonData), userData)
	if err != nil {
		return "", err
	}

	s.MainDB.Config.Lock()
	err = DeleteUser(s.MainDB.Config, userData)
	if err != nil {
		s.MainDB.Config.Unlock()
		return "", err
	}
	s.MainDB.Config.Unlock()

	return "user deleted", nil
}

func (s *Session) GetUsers(data CommandData) (string, error) {
	if s.User.PermissionLevel != MaxUserPermission {
		return "you do not have permissions to perform that operation", nil
	}
	users, err := json.Marshal(s.MainDB.Config.Users)
	if err != nil {
		return "", err
	}
	var result bytes.Buffer
	json.Indent(&result, users, "", "\t")
	return result.String(), nil
}

func (s *Session) EndConnection() error {
	s.User.LoggedIn = false
	return nil
}
