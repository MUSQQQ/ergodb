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

var commandMap = map[string]map[string][]interface{}{
	"delete": {
		"user":    []interface{}{2, (*Session).DeleteUser},
		"index":   []interface{}{1, (*Session).DeleteIndex},
		"entries": []interface{}{1, (*Session).DeleteEntries}, //1
		"group":   []interface{}{1, (*Session).DeleteGroup},   //1
	},
	"login": {
		"user": []interface{}{0, (*Session).Login}, //0
	},
	"create": {
		"user":   []interface{}{2, (*Session).CreateUser},   //2
		"group":  []interface{}{1, (*Session).CreateGroup},  //1
		"index":  []interface{}{1, (*Session).CreateIndex},  //1
		"backup": []interface{}{2, (*Session).CreateBackup}, //2
	},
	"get": {
		"users":   []interface{}{2, (*Session).GetUsers},   //2
		"groups":  []interface{}{0, (*Session).GetGroups},  //0
		"entries": []interface{}{0, (*Session).GetEntries}, //0
		"group":   []interface{}{0, (*Session).GetGroup},   //0
		"entry":   []interface{}{0, (*Session).GetEntry},   //0
	},
	"insert": {
		"entry":   []interface{}{1, (*Session).InsertEntry},   //1
		"entries": []interface{}{1, (*Session).InsertEntries}, //1
	},
	"update": {
		"entry": []interface{}{1, (*Session).UpdateEntry}, //1
	},
	"hello": {
		"ergo": []interface{}{0, (*Session).Hello}, //0
	},
}

func buildStandardResponse(data map[string]any) (string, error) {
	resp, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	return string(resp), nil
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

	requestCommands := strings.Split(requestElements[0], " ")
	if len(requestCommands) < 2 {
		return "", errors.New("invalid syntax")
	}

	// command check
	if commandSetup, exists := commandMap[requestCommands[0]][requestCommands[1]]; exists {
		commandData := CommandData{
			ParamsArray: requestCommands[2:],
			JsonData:    requestElements[1],
		}

		response, err := s.CheckPermissionLevel(commandSetup[0].(int), commandData, commandSetup[1].(func(s *Session, data CommandData) (string, error)))
		if err != nil {
			return "", err
		}
		return response, nil
	}
	return "", errors.New("command not recognized")
}

// login method, locks the specific user that's been read from the config file
// so no other client can login as it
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

	return buildStandardResponse(map[string]any{
		"msg": "logged in",
	})
}

// method only for 'admin' level users
// reads whole config again, adds newly created user and saves it
func (s *Session) CreateUser(data CommandData) (string, error) {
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

// deletes user from config file and from config struct
// only for 'admin' level users
func (s *Session) DeleteUser(data CommandData) (string, error) {
	userData := &User{}
	err := json.Unmarshal([]byte(data.JsonData), userData)
	if err != nil {
		return "", err
	}

	s.MainDB.Config.Lock()
	defer s.MainDB.Config.Unlock()
	err = DeleteUser(s.MainDB.Config, userData)
	if err != nil {
		return "", err
	}

	return buildStandardResponse(map[string]any{
		"msg": "user deleted",
	})
}

// returns all users together with their permission levels
// also only available for 'admin' level users
func (s *Session) GetUsers(data CommandData) (string, error) {
	users, err := json.Marshal(s.MainDB.Config.Users)
	if err != nil {
		return "", err
	}
	return string(users), nil
}

// in case the 'client' ended connection we want to make sure
// to release user object that's been so far occupied
func (s *Session) EndConnection() error {
	s.User.Lock()
	s.User.LoggedIn = false
	s.User.Unlock()
	return nil
}

// creates group and all main files, together with indexes directory
func (s *Session) CreateGroup(data CommandData) (string, error) {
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
	return buildStandardResponse(map[string]any{
		"msg": "group created",
	})

}

// returns all groups, their schemas and indexes
func (s *Session) GetGroups(data CommandData) (string, error) {
	groups, err := json.Marshal(s.MainDB.Groups)
	if err != nil {
		return "", err
	}

	return string(groups), nil
}

// allows to insert single entry
// json data should look like this: {"group":"group_name","entry":{"field1":"value_of_field1","field2":...}}
func (s *Session) InsertEntry(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "group is not specified", nil
	}
	if _, exists := entry["entry"]; !exists {
		return "entry is not specified", nil
	}
	groupStringified, err := utils.InterfaceToString(entry["group"])
	if err != nil {
		return "", err
	}
	if _, exists := s.MainDB.Groups[groupStringified]; !exists {
		return "", errors.New("group does not exist")
	}

	if !utils.IsInterfaceString(entry["group"]) || !utils.IsInterfaceMap(entry["entry"]) {
		return "", errors.New("incorrect params")
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	id, err := s.MainDB.Groups[entry["group"].(string)].InsertEntry(entry["entry"].(map[string]interface{}))
	if err != nil {
		return "", err
	}
	return buildStandardResponse(map[string]any{
		"msg": "entry added",
		"id":  id,
	})
}

// allows to insert multiple entries at once
// json data:{"group":"group_name","entries":[{"field1":"value_of_field1","field2":...},{"field1":"value_of_field1","field2":...}...]}
func (s *Session) InsertEntries(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "", errors.New("group is not specified")
	}
	if _, exists := entry["entries"]; !exists {
		return "", errors.New("entries are not specified")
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
	var incorrectData bool
	var entriesInsertedNum int
	if !utils.IsInterfaceArray(entry["entries"]) || !utils.IsInterfaceString(entry["group"]) {
		return "", errors.New("incorrect params")
	}
	for _, each := range entry["entries"].([]interface{}) {
		if !utils.IsInterfaceMap(each) {
			incorrectData = true
			continue
		}
		_, err = s.MainDB.Groups[entry["group"].(string)].InsertEntry(each.(map[string]interface{}))
		if err != nil {
			switch err {
			//it may be possible that only some out of many entries are corrupted
			//in this case app will insert all entries that are correct with the schema
			//but will inform the user that some of them were wrong and need to be checked
			case schemaCheckFailedError:
				if !schemaFailHappened {
					additionalMessage += ", one or more entries failed schema check"
					schemaFailHappened = true
				}
			//if there was an error with updating indexes for newly created entries
			//app will inform user about it
			//then we can manually delete the index and create it again
			case indexUpdateFailedError:
				if !indexFailHappened {
					additionalMessage += ", failed to update indexes, consider triggering it manually"
					indexFailHappened = true
				}
			default:
				return "", err
			}
		}
		entriesInsertedNum++
	}
	if incorrectData {
		additionalMessage += ", some entries are invalid"
	}
	return buildStandardResponse(map[string]any{
		"msg":               "entries added",
		"addedEntriesCount": entriesInsertedNum,
		"additionalInfo":    additionalMessage,
	})
}

// returns entries after filtering chosen fields by given values
// json data: {"group":"group_name","filters":{"field1":"value1","field2":"value2"...}}
// for other comparators filters should look like that:
// {"field1":{"value":["some_value"],"sign":[">="]},"field2":{"value":["some_other_value"],"sign":["%=%"]}...}
func (s *Session) GetEntries(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "", errors.New("group is not specified")
	}
	if !utils.IsInterfaceString(entry["group"]) {
		return "", errors.New("incorrect params")
	}

	timeStart := time.Now().UnixMilli()
	var entryByteArray [][]byte
	if _, exists := entry["filters"]; !exists {
		entryByteArray, err = s.MainDB.Groups[entry["group"].(string)].ReadAll(nil)
		if err != nil {
			return "", err
		}
	} else {
		if !utils.IsInterfaceMap(entry["filters"]) {
			return "", errors.New("incorrect params")
		}
		entryByteArray, err = s.MainDB.Groups[entry["group"].(string)].ReadEntries(entry["filters"].(map[string]interface{}))
		if err != nil {
			return "", err
		}
	}

	//log used only for getting result for my bachelors thesis
	fmt.Printf("search took %d milliseconds\n", time.Now().UnixMilli()-timeStart)

	var result bytes.Buffer
	err = result.WriteByte(byte('['))
	if err != nil {
		return "", err
	}
	for i := 0; i < len(entryByteArray); i++ {
		_, err = result.Write(entryByteArray[i])
		if err != nil {
			return "", err
		}
		if i != len(entryByteArray)-1 {
			err = result.WriteByte(byte(','))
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

// creates index for a given group on a given field
func (s *Session) CreateIndex(data CommandData) (string, error) {
	command := make(map[string]string)
	err := json.Unmarshal([]byte(data.JsonData), &command)
	if err != nil {
		return "", err
	}
	if _, exists := command["group"]; !exists {
		return "", errors.New("group is not specified")
	}
	if _, exists := command["field"]; !exists {
		return "", errors.New("field is not specified")
	}
	groupStringified, err := utils.InterfaceToString(command["group"])
	if err != nil {
		return "", err
	}
	fieldStringified, err := utils.InterfaceToString(command["field"])
	if err != nil {
		return "", err
	}
	if _, exists := s.MainDB.Groups[groupStringified]; !exists {
		return "", errors.New("group does not exist")
	}
	timeNow := time.Now().UnixMilli()
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	err = s.MainDB.Groups[command["group"]].CreateIndex(fieldStringified)
	if err != nil {
		return "", err
	}

	fmt.Printf("index created, milliseconds elapsed: %d\n", time.Now().UnixMilli()-timeNow)
	return buildStandardResponse(map[string]any{
		"msg": "index created",
	})
}

// deletes index from indexes directory and from group struct
func (s *Session) DeleteIndex(data CommandData) (string, error) {
	command := make(map[string]string)
	err := json.Unmarshal([]byte(data.JsonData), &command)
	if err != nil {
		return "", err
	}
	if _, exists := command["group"]; !exists {
		return "", errors.New("group is not specified")
	}
	if _, exists := command["field"]; !exists {
		return "", errors.New("field is not specified")
	}
	groupStringified, err := utils.InterfaceToString(command["group"])
	if err != nil {
		return "", err
	}
	fieldStringified, err := utils.InterfaceToString(command["field"])
	if err != nil {
		return "", err
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	err = s.MainDB.Groups[command["group"]].DeleteIndex(fieldStringified)
	if err != nil {
		return "", err
	}
	return buildStandardResponse(map[string]any{
		"msg": "index deleted",
	})
}

func (s *Session) DeleteEntries(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "", errors.New("group is not specified")
	}
	if _, exists := entry["filters"]; !exists {
		return "", errors.New("filters not specified")
	}

	groupStringified, err := utils.InterfaceToString(entry["group"])
	if err != nil {
		return "", err
	}
	if !utils.IsInterfaceString(entry["group"]) || !utils.IsInterfaceMap(entry["filters"]) {
		return "", errors.New("incorrect params")
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	num, err := s.MainDB.Groups[entry["group"].(string)].DeleteEntries(entry["filters"].(map[string]interface{}))
	if err != nil {
		return "", err
	}
	return buildStandardResponse(map[string]any{
		"msg":                 "entries deleted",
		"entriesDeletedCount": num,
	})

}

func (s *Session) UpdateEntry(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "", errors.New("group is not specified")
	}
	if _, exists := entry["entry"]; !exists {
		return "", errors.New("new entry not specified")
	}
	if _, exists := entry["id"]; !exists {
		return "", errors.New("id not specified")
	}

	groupStringified, err := utils.InterfaceToString(entry["group"])
	if err != nil {
		return "", err
	}
	if !utils.IsInterfaceString(entry["group"]) || !utils.IsInterfaceMap(entry["entry"]) || !utils.IsInterfaceFloat(entry["id"]) {
		return "", errors.New("incorrect params")
	}
	s.MainDB.Groups[groupStringified].Lock()
	defer s.MainDB.Groups[groupStringified].Unlock()
	err = s.MainDB.Groups[entry["group"].(string)].UpdateEntry(int64(entry["id"].(float64)), entry["entry"].(map[string]interface{}))
	if err != nil {
		return "", err
	}
	return buildStandardResponse(map[string]any{
		"msg": "entry updated",
	})

}

// returns all groups, their schemas and indexes
func (s *Session) GetGroup(data CommandData) (string, error) {
	name := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &name)
	if err != nil {
		return "", err
	}
	if _, exists := name["name"]; !exists {
		return "", errors.New("group name is not specified")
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

		return string(groupBytes), nil
	}

	return "", errors.New("group not found")
}

func (s *Session) DeleteGroup(data CommandData) (string, error) {
	name := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &name)
	if err != nil {
		return "", err
	}
	if _, exists := name["name"]; !exists {
		return "", errors.New("group name not specified")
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
		return buildStandardResponse(map[string]any{
			"msg": "group deleted",
		})
	}

	return "", errors.New("group not found")
}

func (s *Session) GetEntry(data CommandData) (string, error) {
	entry := make(map[string]interface{})
	err := json.Unmarshal([]byte(data.JsonData), &entry)
	if err != nil {
		return "", err
	}
	if _, exists := entry["group"]; !exists {
		return "", errors.New("group not specified")
	}
	if _, exists := entry["id"]; !exists {
		return "", errors.New("id is not specified")
	}

	if !utils.IsInterfaceString(entry["group"]) || !utils.IsInterfaceFloat(entry["id"]) {
		return "", errors.New("incorrect params")
	}

	var entryByteArray []byte
	entryByteArray, err = s.MainDB.Groups[entry["group"].(string)].GetEntryByID(entry["id"].(float64))
	if err != nil {
		return "", err
	}

	return string(entryByteArray), nil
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
		return buildStandardResponse(map[string]any{
			"msg": "backups for all group screated",
		})
	}
	groupName, err := utils.InterfaceToString(entry["group"])
	if err != nil {
		return "", err
	}
	msg, err := s.MainDB.Groups[groupName].CreateBackup()
	if err != nil {
		return "", err
	}
	return buildStandardResponse(map[string]any{
		"msg": msg,
	})
}

func (s *Session) Hello(data CommandData) (string, error) {
	return buildStandardResponse(map[string]any{
		"msg": "Hello! ErgoDB is up and running.",
	})
}
