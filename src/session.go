package src

import (
	"bytes"
	"context"
	"encoding/json"
	"ergodb/utils"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type SessionInterface interface {
	RequestHandler(clientRequest string) (string, error)
}

type Session struct {
	MainDB  *DB
	User    *User
	Context context.Context
}

var _ SessionInterface = (*Session)(nil)

type CommandData struct {
	JsonData    string
	ParamsArray []string
}

var commandMap = map[string]map[string]func(*Session, CommandData) (string, error){
	"delete": {
		"user":    (*Session).DeleteUser,
		"index":   (*Session).DeleteIndex,
		"entries": (*Session).DeleteEntries,
		"group":   (*Session).DeleteGroup,
	},
	"login": {
		"user": (*Session).Login,
	},
	"create": {
		"user":   (*Session).CreateUser,
		"group":  (*Session).CreateGroup,
		"index":  (*Session).CreateIndex,
		"backup": (*Session).CreateBackup,
	},
	"get": {
		"users":   (*Session).GetUsers,
		"groups":  (*Session).GetGroups,
		"entries": (*Session).GetEntries,
		"group":   (*Session).GetGroup,
		"entry":   (*Session).GetEntry,
	},
	"insert": {
		"entry":   (*Session).InsertEntry,
		"entries": (*Session).InsertEntries,
	},
	"update": {
		"entry": (*Session).UpdateEntry,
	},
}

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
		return "", errors.New("invalid syntax")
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
		return "", errors.New("invalid syntax")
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

//login method, locks the specific user that's been read from the config file
//so no other client can login as it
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
		userFromConfig.Unlock()
		return "", errors.New("this user is already logged in")
	}
	s.User = userFromConfig
	userFromConfig.LoggedIn = true
	userFromConfig.Unlock()

	return "logged in", nil
}

//method only for 'admin' level users
//reads whole config again, adds newly created user and saves it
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

//deletes user from config file and from config struct
//only for 'admin' level users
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

//returns all users together with their permission levels
//also only available for 'admin' level users
func (s *Session) GetUsers(data CommandData) (string, error) {
	if s.User.PermissionLevel != MaxUserPermission {
		return "you do not have permissions to perform that operation", nil
	}
	users, err := json.Marshal(s.MainDB.Config.Users)
	if err != nil {
		return "", err
	}
	var result bytes.Buffer
	err = json.Indent(&result, users, "", "\t")
	if err != nil {
		return "", err
	}
	return result.String(), nil
}

//in case the 'client' ended connection we want to make sure
//to release user object that's been so far occupied
func (s *Session) EndConnection() error {
	s.User.Lock()
	s.User.LoggedIn = false
	s.User.Unlock()
	return nil
}

//creates group and all main files, together with indexes directory
func (s *Session) CreateGroup(data CommandData) (string, error) {
	if s.User.PermissionLevel < MedUserPermission {
		return "you do not have permissions to perform that operation", nil
	}

	groupData := &Group{}

	err := json.Unmarshal([]byte(data.JsonData), groupData)
	if err != nil {
		return "", err
	}
	s.MainDB.Lock()
	defer s.MainDB.Unlock()
	err = s.MainDB.CreateGroup(groupData)
	if err != nil {
		return "", err
	}
	s.MainDB.Groups[groupData.Name] = groupData
	return "group created", nil

}

//returns all groups, their schemas and indexes
func (s *Session) GetGroups(data CommandData) (string, error) {
	groups, err := json.Marshal(s.MainDB.Groups)
	if err != nil {
		return "", err
	}

	var result bytes.Buffer
	err = json.Indent(&result, groups, "", "\t")
	if err != nil {
		return "", err
	}
	return result.String(), nil
}

//allows to insert single entry
//json data should look like this: {"group":"group_name","entry":{"field1":"value_of_field1","field2":...}}
func (s *Session) InsertEntry(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}
	groupStringified, err := utils.InterfaceToString(entry["group"])
	if err != nil {
		return "", err
	}
	if _, exists := s.MainDB.Groups[groupStringified]; !exists {
		return "group does not exist", nil
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	id, err := s.MainDB.Groups[entry["group"].(string)].InsertEntry(entry["entry"].(map[string]interface{}))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("entry added, id: %d", id), nil
}

//allows to insert multiple entries at once
//json data:{"group":"group_name","entries":[{"field1":"value_of_field1","field2":...},{"field1":"value_of_field1","field2":...}...]}
func (s *Session) InsertEntries(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}
	groupStringified, err := utils.InterfaceToString(entry["group"])
	if err != nil {
		return "", err
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	var additionalMessage string
	var schemaFailHappened bool
	var indexFailHappened bool
	for _, each := range entry["entries"].([]interface{}) {
		_, err = s.MainDB.Groups[entry["group"].(string)].InsertEntry(each.(map[string]interface{}))
		if err != nil {
			switch err {
			//it may be possible that only some out of many entries are corrupted
			//in this case app will insert all entries that are correct with the schema
			//but will inform the user that some of them were wrong and need to be checked
			case schemaCheckFailedError:
				if !schemaFailHappened {
					additionalMessage += " one or more entries failed schema check"
					schemaFailHappened = true
				}
			//if there was an error with updating indexes for newly created entries
			//app will inform user about it
			//then we can manually delete the index and create it again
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

//returns up to 100 entries(for now) after filtering chosen fields by given values
//json data: {"group":"group_name","filters":{"field1":"value1","field2":"value2"...}}
//for other comparators filters should look like that:
//{"field1":{"value":"some_value","sign":">="},"field2":{"value":"some_other_value","sign":"%=%"}...}
func (s *Session) GetEntries(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}

	timeStart := time.Now().UnixMilli()

	var entryByteArray [][]byte
	if _, exists := entry["filters"]; !exists {
		entryByteArray, err = s.MainDB.Groups[entry["group"].(string)].ReadAll(nil)
		if err != nil {
			return "", err
		}
	} else {
		entryByteArray, err = s.MainDB.Groups[entry["group"].(string)].ReadEntries(entry["filters"].(map[string]interface{}))
		if err != nil {
			return "", err
		}
	}
	timeEnd := time.Now().UnixMilli()
	fmt.Printf("time elapsed(in milliseconds): %d\n", timeEnd-timeStart)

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

//creates index fro a given group on a given field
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
	groupStringified, err := utils.InterfaceToString(command["group"])
	if err != nil {
		return "", err
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	err = s.MainDB.Groups[command["group"]].CreateIndex(command["field"])
	if err != nil {
		return "", err
	}
	return "index created", nil
}

//deletes index from indexes directory and from group struct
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
	groupStringified, err := utils.InterfaceToString(command["group"])
	if err != nil {
		return "", err
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	err = s.MainDB.Groups[command["group"]].DeleteIndex(command["field"])
	if err != nil {
		return "", err
	}
	return "index deleted", nil
}

func (s *Session) DeleteEntries(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}
	if _, exists := entry["filters"]; !exists {
		return "filters not specified", nil
	}

	groupStringified, err := utils.InterfaceToString(entry["group"])
	if err != nil {
		return "", err
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	num, err := s.MainDB.Groups[entry["group"].(string)].DeleteEntries(entry["filters"].(map[string]interface{}))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d entries deleted", num), err

}

func (s *Session) UpdateEntry(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}
	if _, exists := entry["entry"]; !exists {
		return "new entry not specified", nil
	}
	if _, exists := entry["id"]; !exists {
		return "id not specified", nil
	}

	groupStringified, err := utils.InterfaceToString(entry["group"])
	if err != nil {
		return "", err
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	err = s.MainDB.Groups[entry["group"].(string)].UpdateEntry(int64(entry["id"].(float64)), entry["entry"].(map[string]interface{}))
	if err != nil {
		return "", err
	}
	return "entry updated", err

}

//returns all groups, their schemas and indexes
func (s *Session) GetGroup(data CommandData) (string, error) {
	name := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &name)
	if err != nil {
		return "", err
	}
	if _, exists := name["name"]; !exists {
		return "group name is not specified", nil
	}

	nameStringigified, err := utils.InterfaceToString(name["name"])
	if err != nil {
		return "", err
	}
	if group, exists := s.MainDB.Groups[nameStringigified]; exists {
		groupBytes, err := json.Marshal(group)
		if err != nil {
			return "", err
		}

		var result bytes.Buffer
		err = json.Indent(&result, groupBytes, "", "\t")
		if err != nil {
			return "", err
		}
		return result.String(), nil
	}

	return "group not found", nil
}

func (s *Session) DeleteGroup(data CommandData) (string, error) {
	name := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &name)
	if err != nil {
		return "", err
	}
	if _, exists := name["name"]; !exists {
		return "group name is not specified", nil
	}

	nameStringigified, err := utils.InterfaceToString(name["name"])
	if err != nil {
		return "", err
	}
	if group, exists := s.MainDB.Groups[nameStringigified]; exists {
		s.MainDB.Lock()
		defer s.MainDB.Unlock()
		group.Lock()
		defer group.Unlock()
		err := group.DeleteItself()
		if err != nil {
			return "", err
		}
		return "group deleted", nil
	}

	return "group not found", nil
}

func (s *Session) GetEntry(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}
	if _, exists := entry["id"]; !exists {
		return "id is not specified", nil
	}

	timeStart := time.Now().UnixMicro()
	fmt.Println(timeStart)

	var entryByteArray []byte
	entryByteArray, err = s.MainDB.Groups[entry["group"].(string)].GetEntryByID(entry["id"].(float64))
	if err != nil {
		return "", err
	}

	timeEnd := time.Now().UnixMicro()
	fmt.Println(timeEnd)
	fmt.Printf("time elapsed(in microseconds): %d\n", timeEnd-timeStart)

	var result bytes.Buffer
	if err != nil {
		return "", err
	}
	err = json.Indent(&result, entryByteArray, "", "\t")
	if err != nil {
		return "", err
	}

	return result.String(), nil
}

func (s *Session) CreateBackup(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		err = s.MainDB.CreateBackup()
		if err != nil {
			return "", err
		}
		return "backups for all groups created", err
	}
	groupName, err := utils.InterfaceToString(entry["group"])
	if err != nil {
		return "", err
	}
	msg, err := s.MainDB.Groups[groupName].CreateBackup()
	if err != nil {
		return "", err
	}
	return msg, nil
}
