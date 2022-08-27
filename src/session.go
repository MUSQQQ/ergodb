package src

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
		"index": (*Session).DeleteIndex,
	},
	"login": {
		"user": (*Session).Login,
	},
	"create": {
		"user":  (*Session).CreateUser,
		"group": (*Session).CreateGroup,
		"index": (*Session).CreateIndex,
	},
	"get": {
		"users":   (*Session).GetUsers,
		"groups":  (*Session).GetGroups,
		"entries": (*Session).GetEntries,
	},
	"insert": {
		"entry":   (*Session).InsertEntry,
		"entries": (*Session).InsertEntries,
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

func (s *Session) CreateGroup(data CommandData) (string, error) {
	if s.User.PermissionLevel < MedUserPermission {
		return "you do not have permissions to perform that operation", nil
	}

	groupData := &Group{}

	err := json.Unmarshal([]byte(data.JsonData), groupData)
	if err != nil {
		return "", err
	}
	err = s.MainDB.CreateGroup(groupData)
	if err != nil {
		return "", err
	}
	s.MainDB.Groups[groupData.Name] = groupData
	return "group created", nil

}

func (s *Session) GetGroups(data CommandData) (string, error) {
	groups, err := json.Marshal(s.MainDB.Groups)
	if err != nil {
		return "", err
	}

	var result bytes.Buffer
	json.Indent(&result, groups, "", "\t")
	return result.String(), nil
}

func (s *Session) InsertEntry(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}
	err = s.MainDB.Groups[entry["group"].(string)].InsertEntry(entry["entry"].(map[string]interface{}))
	if err != nil {
		return "", err
	}
	return "entry added", nil
}

func (s *Session) InsertEntries(data CommandData) (string, error) {
	fmt.Println(data.JsonData)
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}
	var additionalMessage string
	var schemaFailHappened bool
	var indexFailHappened bool
	for _, each := range entry["entries"].([]interface{}) {
		err = s.MainDB.Groups[entry["group"].(string)].InsertEntry(each.(map[string]interface{}))
		if err != nil {
			switch err {
			case schemaCheckFailedError:
				if !schemaFailHappened {
					additionalMessage += " one or more entries failed schema check"
					schemaFailHappened = true
				}
			case indexUpdateFailedError:
				if !indexFailHappened {
					additionalMessage += " failed to update indexes, consider triggering it manually"
					indexFailHappened = true
				}
			default:
				return "", err
			}
		}
	}
	return "entries added" + additionalMessage, nil
}

func (s *Session) GetEntries(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}

	var entryByteArray [][]byte
	if _, exists := entry["filters"]; !exists {
		entryByteArray, err = s.MainDB.Groups[entry["group"].(string)].ReadByBatches(nil)
		if err != nil {
			return "", err
		}
	} else {
		entryByteArray, err = s.MainDB.Groups[entry["group"].(string)].ReadEntries(entry["filters"].(map[string]interface{}))
		if err != nil {
			return "", err
		}
	}

	var result bytes.Buffer
	err = result.WriteByte(byte('['))
	if err != nil {
		return "", err
	}
	for i := 0; i < len(entryByteArray); i++ {
		err = json.Indent(&result, entryByteArray[i], "", "\t")
		if err != nil {
			return "", err
		}
		if i != len(entryByteArray)-1 {
			err = result.WriteByte(byte(','))
			if err != nil {
				return "", err
			}
			err = result.WriteByte(byte('\n'))
			if err != nil {
				return "", err
			}
		}
	}
	err = result.WriteByte(byte(']'))
	if err != nil {
		return "", err
	}

	return result.String(), nil
}

func (s *Session) CreateIndex(data CommandData) (string, error) {
	command := make(map[string]string)
	err := json.Unmarshal([]byte(data.JsonData), &command)
	if err != nil {
		return "", err
	}
	if _, exists := command["group"]; !exists {
		return "group is not specified", nil
	}
	if _, exists := command["field"]; !exists {
		return "field is not specified", nil
	}
	err = s.MainDB.Groups[command["group"]].CreateIndex(command["field"])
	if err != nil {
		return "", err
	}
	return "index created", nil
}

func (s *Session) DeleteIndex(data CommandData) (string, error) {
	command := make(map[string]string)
	err := json.Unmarshal([]byte(data.JsonData), &command)
	if err != nil {
		return "", err
	}
	if _, exists := command["group"]; !exists {
		return "group is not specified", nil
	}
	if _, exists := command["field"]; !exists {
		return "field is not specified", nil
	}
	err = s.MainDB.Groups[command["group"]].DeleteIndex(command["field"])
	if err != nil {
		return "", err
	}
	return "index deleted", nil
}
