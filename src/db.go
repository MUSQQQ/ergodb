package src

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sync"
)

const mainDBName string = "db"

type DatabaseInterface interface {
	LoadGroups() error
	CreateBackup() error
	CreateGroup(group *Group) error
}

// main DB object, contains all groups inside it
type DB struct {
	Name   string
	Path   string            // path relative to the binary file
	Groups map[string]*Group // map of groups in database (keys are the names of thosse groups)
	Config *DBConfig         // Special config contained in a seprate file in main db directory (db_config.json)
	sync.Mutex
}

var _ DatabaseInterface = (*DB)(nil)

type DBConfig struct {
	Name                       string           `json:"name"`
	ConcurrentConnectionsLimit int              `json:"concurrent_connections_limit"`
	ConnectionTimeout          int64            `json:"connection_timeout"`
	Users                      map[string]*User `json:"users"`
	sync.Mutex
}

type configData struct {
	Name string
}

//TBD
func NewDefaultDBConfigFile() (*DBConfig, error) {
	//create a file with default configuration
	_, err := os.Stat(filepath.Join("", fmt.Sprintf("%s_config.json", mainDBName)))
	if !os.IsNotExist(err) {
		return nil, errors.New("config file already exists")
	}
	return &DBConfig{}, nil
}

//TBD
func (db *DB) UpdateDBConfigFile(configData configData) (*DBConfig, error) {
	// retrieve config from json to predefined struct
	// update desired struct fields
	// save into config file
	// !!! all collections should be locked for writing

	return &DBConfig{}, nil
}

func LoadDBConfigFile() (*DBConfig, error) {
	_, err := os.Stat(filepath.Join(mainDBName, fmt.Sprintf("%s_config.json", mainDBName)))
	if os.IsNotExist(err) {
		return nil, errors.New("config file does not exist")
	} else if err != nil {
		return nil, err
	}

	file, err := ioutil.ReadFile(filepath.Join(mainDBName, fmt.Sprintf("%s_config.json", mainDBName)))
	if err != nil {
		return nil, err
	}

	dbConfig := &DBConfig{}

	err = json.Unmarshal([]byte(file), dbConfig)
	if err != nil {
		return nil, err
	}

	// read file and update all fields
	return dbConfig, nil
}

// function used at the start of every boot of the program
// checks if there's already existing directory for data
// if no, it creates it
// if yes, it uses it to create main DB object
func LoadDB() (*DB, error) {
	_, err := os.Stat(filepath.Join("", mainDBName))
	if os.IsNotExist(err) {
		mainDB, err := NewDefaultDB()
		if err != nil {
			return nil, err
		}
		return mainDB, nil
	}
	dbConfig, err := LoadDBConfigFile()
	if err != nil {
		return nil, err
	}

	mainDB := &DB{
		Name:   mainDBName,
		Path:   filepath.Join("", mainDBName),
		Config: dbConfig,
		Groups: make(map[string]*Group),
	}
	err = mainDB.LoadGroups()
	if err != nil {
		return nil, err
	}
	return mainDB, nil
}

//TBD for a case when this is the first time running this program
func NewDefaultDB() (*DB, error) {
	err := os.Mkdir(filepath.Join("", mainDBName), os.ModePerm)
	if err != nil {
		log.Print(err)
		return nil, errors.New("unable to initialize database")
	}

	dbConfig, err := NewDefaultDBConfigFile()
	if err != nil {
		log.Print(err)
		return nil, errors.New("unable to create default config file")
	}

	// create a directory of a given name
	// create default subDBConfig file
	// update new SubDB path and other fields
	// return SubDB struct

	return &DB{
		Name:   mainDBName,
		Path:   filepath.Join("", mainDBName),
		Config: dbConfig,
	}, nil
}

//only reading names and for every group invoking separate load procedure
func (db *DB) LoadGroups() error {
	files, err := os.ReadDir(db.Path)
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.IsDir() {
			db.Groups[file.Name()] = &Group{
				Name: file.Name(),
				DB:   db,
			}
			err = db.Groups[file.Name()].LoadGroup()
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (db *DB) CreateBackup() error {
	files, err := os.ReadDir(db.Path)
	if err != nil {
		return err
	}
	for _, file := range files {
		if file.IsDir() {
			db.Groups[file.Name()].Lock()
			defer db.Groups[file.Name()].Unlock()
			_, err = db.Groups[file.Name()].CreateBackup()
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func CreateFakeDB() (*DB, error) {
	err := os.Mkdir("db", 0777)
	if err != nil {
		return nil, err
	}
	f1, err := os.OpenFile("db/db_config.json", os.O_CREATE|os.O_RDWR, 0777)
	if err != nil {
		return nil, err
	}
	defer f1.Close()
	f2, err := os.OpenFile("../utils/db_config.json", os.O_CREATE|os.O_RDWR, 0777)
	if err != nil {
		return nil, err
	}
	defer f2.Close()

	_, err = io.Copy(f1, f2)
	if err != nil {
		return nil, err
	}

	file, err := ioutil.ReadFile(filepath.Join("db", fmt.Sprintf("%s_config.json", mainDBName)))
	if err != nil {
		return nil, err
	}

	dbConfig := &DBConfig{}

	err = json.Unmarshal([]byte(file), dbConfig)
	if err != nil {
		return nil, err
	}

	mainDB := &DB{
		Name:   "db",
		Path:   filepath.Join("", "db"),
		Config: dbConfig,
		Groups: make(map[string]*Group),
	}
	err = mainDB.LoadGroups()
	if err != nil {
		return nil, err
	}
	return mainDB, nil
}
