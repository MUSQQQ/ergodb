package src

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// The plan is to have a main config file in mainDB folder
// if it doesnt exist then app should create their own one
// and fill it with some basic data + standard verification login/password
// for the root user

type User struct {
	Login           string `json:"login"`
	Password        string `json:"password"`
	PermissionLevel int    `json:"permission_level"`
	LoggedIn        bool   `json:"-"`
	sync.Mutex
}

const (
	MaxUserPermission = 2
	MedUserPermission = 1
	MinUserPermission = 0
)
const (
	GuestUserLogin = "guest"
)

func CreateUser(dbConfig *DBConfig, userData *User) error {
	if userData.Login == "" || userData.Password == "" || userData.PermissionLevel == 0 {
		return errors.New("insufficient user data provided")
	}
	if _, exists := dbConfig.Users[userData.Login]; exists {
		return errors.New("user already exists")
	}
	file, err := ioutil.ReadFile(filepath.Join(mainDBName, fmt.Sprintf("%s_config.json", mainDBName)))
	if err != nil {
		return err
	}

	dbConfigTmp := &DBConfig{}

	err = json.Unmarshal([]byte(file), dbConfigTmp)
	if err != nil {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userData.Password), 14)
	if err != nil {
		return err
	}
	userData.Password = string(hashedPassword)
	dbConfigTmp.Users[userData.Login] = userData
	file, err = json.MarshalIndent(dbConfigTmp, "", " ")
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(filepath.Join(mainDBName, fmt.Sprintf("%s_config.json", mainDBName)), file, os.ModePerm)
	if err != nil {
		return err
	}
	dbConfig.Users[userData.Login] = userData

	return nil
}

func DeleteUser(dbConfig *DBConfig, userData *User) error {
	if userData.Login == "" {
		return errors.New("insufficient user data provided")
	} else if userData.Login == GuestUserLogin {
		return errors.New("default guest profile cannot be deleted")
	}
	if _, exists := dbConfig.Users[userData.Login]; !exists {
		return errors.New("user does not exist")
	}

	if dbConfig.Users[userData.Login].LoggedIn {
		return errors.New("user is currently logged in and cannot be deleted")
	}
	file, err := ioutil.ReadFile(filepath.Join(mainDBName, fmt.Sprintf("%s_config.json", mainDBName)))
	if err != nil {
		return err
	}

	dbConfigTmp := &DBConfig{}

	err = json.Unmarshal([]byte(file), dbConfigTmp)
	if err != nil {
		return err
	}

	delete(dbConfigTmp.Users, userData.Login)
	file, err = json.MarshalIndent(dbConfigTmp, "", " ")
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(filepath.Join(mainDBName, fmt.Sprintf("%s_config.json", mainDBName)), file, os.ModePerm)
	if err != nil {
		return err
	}
	delete(dbConfig.Users, userData.Login)

	return nil
}
