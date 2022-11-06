package src

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestCreateGroup(t *testing.T) {
	os.RemoveAll("db")
	defer os.RemoveAll("db")
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["dev"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name:           "success",
			modify:         func(session *Session) {},
			data:           "create group " + "`" + `{"name":"test"}` + "`",
			expectedResult: "group created",
			expectedError:  nil,
		},
		{
			name:           "group exists",
			modify:         func(session *Session) {},
			data:           "create group " + "`" + `{"name":"test"}` + "`",
			expectedResult: "failed to process request",
			expectedError:  errors.New("group already exists"),
		},
		{
			name: "insufficient permissions",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["guest"]
			},
			data:           "create group " + "`" + `{"name":"test"}` + "`",
			expectedResult: "you do not have permissions to perform that operation",
			expectedError:  nil,
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestLoginUser(t *testing.T) {
	os.RemoveAll("db")
	defer os.RemoveAll("db")
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name:           "success",
			modify:         func(session *Session) {},
			data:           "login user " + "`" + `{"login":"dev", "password":"dev"}` + "`",
			expectedResult: "logged in",
			expectedError:  nil,
		},
		{
			name:           "already logged in",
			modify:         func(session *Session) {},
			data:           "login user " + "`" + `{"login":"dev", "password":"dev"}` + "`",
			expectedResult: "failed to process request",
			expectedError:  errors.New("you are already logged in"),
		},
		{
			name: "wrong password",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["guest"]
			},
			data:           "login user " + "`" + `{"login":"dev", "password":"wrong"}` + "`",
			expectedResult: "failed to process request",
			expectedError:  errors.New("crypto/bcrypt: hashedPassword is not the hash of the given password"),
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestCreateUser(t *testing.T) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name: "success",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["admin"]
			},
			data:           "create user " + "`" + `{"login":"test_user", "password":"test_user", "permission_level":1}` + "`",
			expectedResult: "user created",
			expectedError:  nil,
		},
		{
			name: "insufficient permissions",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["guest"]
			},
			data:           "create user " + "`" + `{"login":"warae", "password":"deawawfv", "permission_level":0}` + "`",
			expectedResult: "failed to process request",
			expectedError:  errors.New("you do not have permissions to perform that operation"),
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestDeleteUser(t *testing.T) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name: "success",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["admin"]
			},
			data:           "delete user " + "`" + `{"login":"dev"}` + "`",
			expectedResult: "user deleted",
			expectedError:  nil,
		},
		{
			name:           "cannot delete guest profile",
			modify:         func(session *Session) {},
			data:           "delete user " + "`" + `{"login":"guest"}` + "`",
			expectedResult: "failed to process request",
			expectedError:  errors.New("default guest profile cannot be deleted"),
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestInsertEntry(t *testing.T) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name: "success",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["admin"]
				testGroup := &Group{
					Name: "test",
					DB:   testDB,
				}
				err := testDB.CreateGroup(testGroup)
				if err != nil {
					t.Error(err)
				}
				testDB.Groups["test"] = testGroup
			},
			data:           "insert entry " + "`" + `{"group":"test","entry":{"field1":1234,"field2":"plskd"}}` + "`",
			expectedResult: "entry added, id: 1",
			expectedError:  nil,
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestInsertEntries(t *testing.T) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name: "success",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["admin"]
				testGroup := &Group{
					Name: "test",
					DB:   testDB,
				}
				err := testDB.CreateGroup(testGroup)
				if err != nil {
					t.Error(err)
				}
				testDB.Groups["test"] = testGroup
			},
			data:           "insert entries " + "`" + `{"group":"test","entries":[{"field1":1234,"field2":"plskd"},{"field1":555,"field2":"asdfw"}]}` + "`",
			expectedResult: "entries added",
			expectedError:  nil,
		},
		{
			name:           "wrong schema",
			modify:         func(session *Session) {},
			data:           "insert entries " + "`" + `{"group":"test","entries":[{"field1":"aaa","field2":"plskd"},{"field9":555,"field2":"asdfw"}]}` + "`",
			expectedResult: "entries added one or more entries failed schema check",
			expectedError:  nil,
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestCreateIndex(t *testing.T) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name: "success",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["admin"]
				testGroup := &Group{
					Name: "test",
					DB:   testDB,
				}
				err := testDB.CreateGroup(testGroup)
				if err != nil {
					t.Error(err)
				}
				testDB.Groups["test"] = testGroup
				_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "value1", "field2": "value2"})
				if err != nil {
					t.Error(err)
				}
			},
			data:           "create index " + "`" + `{"group":"test","field":"field1"}` + "`",
			expectedResult: "index created",
			expectedError:  nil,
		},
		{
			name:           "index exists",
			modify:         func(session *Session) {},
			data:           "create index " + "`" + `{"group":"test","field":"field1"}` + "`",
			expectedResult: "failed to process request",
			expectedError:  errors.New("index already exists"),
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestDeleteIndex(t *testing.T) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name: "success",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["admin"]
				testGroup := &Group{
					Name: "test",
					DB:   testDB,
				}
				err := testDB.CreateGroup(testGroup)
				if err != nil {
					t.Error(err)
				}
				testDB.Groups["test"] = testGroup
				_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "value1", "field2": "value2"})
				if err != nil {
					t.Error(err)
				}
				err = testDB.Groups["test"].CreateIndex("field1")
				if err != nil {
					t.Error(err)
				}
			},
			data:           "delete index " + "`" + `{"group":"test","field":"field1"}` + "`",
			expectedResult: "index deleted",
			expectedError:  nil,
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestDeleteEntries(t *testing.T) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name: "success",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["admin"]
				testGroup := &Group{
					Name: "test",
					DB:   testDB,
				}
				err := testDB.CreateGroup(testGroup)
				if err != nil {
					t.Error(err)
				}
				testDB.Groups["test"] = testGroup
				_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "value1", "field2": "value2"})
				if err != nil {
					t.Error(err)
				}
				_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "value3", "field2": "value4"})
				if err != nil {
					t.Error(err)
				}
			},
			data:           "delete entries " + "`" + `{"group":"test","filters":{"field1":"value1"}}` + "`",
			expectedResult: "1 entries deleted",
			expectedError:  nil,
		},
		{
			name:           "success 0 entries",
			modify:         func(session *Session) {},
			data:           "delete entries " + "`" + `{"group":"test","filters":{"field1":"valueNotExistent"}}` + "`",
			expectedResult: "0 entries deleted",
			expectedError:  nil,
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestUpdateEntry(t *testing.T) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name: "success new entry not too big",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["admin"]
				testGroup := &Group{
					Name: "test",
					DB:   testDB,
				}
				err := testDB.CreateGroup(testGroup)
				if err != nil {
					t.Error(err)
				}
				testDB.Groups["test"] = testGroup
				_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "value1", "field2": "value2"})
				if err != nil {
					t.Error(err)
				}
				_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "value3", "field2": "value4"})
				if err != nil {
					t.Error(err)
				}
			},
			data:           "update entry " + "`" + `{"group":"test","id":1, "entry":{"field1":"new_value","field2":"whatever"}}` + "`",
			expectedResult: "entry updated",
			expectedError:  nil,
		},
		{
			name:           "success big new entry",
			modify:         func(session *Session) {},
			data:           "update entry " + "`" + `{"group":"test","id":2, "entry":{"field1":"new_valuesssssssssscxcadscxadacadcadascascsacascascsssssssssssssssssssssssssssssssssssssssssss","field2":"whateveaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaawwwwwwwwwwwwwwwfffffffffffffffffffffffffffffffffffr"}}` + "`",
			expectedResult: "entry updated",
			expectedError:  nil,
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}

func TestDeleteGroup(t *testing.T) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}
	session := &Session{
		MainDB:  testDB,
		User:    testDB.Config.Users["guest"],
		Context: context.Background(),
	}
	tests := []struct {
		name           string
		modify         func(session *Session)
		data           string
		expectedResult string
		expectedError  error
	}{
		{
			name: "success new entry not too big",
			modify: func(session *Session) {
				session.User = testDB.Config.Users["admin"]
				testGroup := &Group{
					Name: "test",
					DB:   testDB,
				}
				err := testDB.CreateGroup(testGroup)
				if err != nil {
					t.Error(err)
				}
				testDB.Groups["test"] = testGroup
			},
			data:           "delete group " + "`" + `{"name":"test"}` + "`",
			expectedResult: "group deleted",
			expectedError:  nil,
		},
	}

	for _, tt := range tests {
		tt.modify(session)
		got, err := session.RequestHandler(tt.data)
		if tt.expectedError != nil {
			if tt.expectedError.Error() != err.Error() {
				t.Errorf("expected %v, got %v", tt.expectedError.Error(), err.Error())
			}
		}
		if got != tt.expectedResult {
			t.Errorf("expected %v, got %v", tt.expectedResult, got)
		}
	}
}
