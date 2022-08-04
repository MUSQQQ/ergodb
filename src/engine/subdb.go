package engine

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

const mainSubDBName string = "db"

// SubDB object represents a directory which is a specific part of it's parent DB or SubDB
type SubDB struct {
	Name   string
	Path   string // path relative to the binary file
	SubDBs []*SubDB
	Groups []*Group     // Array of potential JSOn files that could be found in this directory
	config *subDBConfig // Special config contained in a seprate file in every SubDB directory
	Parent *SubDB       // In case user wants to go back, just like in any shell
}

type subDBConfig struct {
	fileName string
}

type configData struct {
	Name string
}

func InitialSubDBConfigFile() (*subDBConfig, error) {
	_, err := os.Stat(filepath.Join("", mainSubDBName, "config.json"))
	if !os.IsNotExist(err) {
		return nil, errors.New("config file already exists")
	}
	return &subDBConfig{}, nil
}

func (sdb *SubDB) NewDefaultSubDBConfigFile(name string) (*subDBConfig, error) {
	//create a file with default configuration
	_, err := os.Stat(filepath.Join(sdb.Path, fmt.Sprintf("%s.json", name)))
	if !os.IsNotExist(err) {
		return nil, errors.New("config file already exists")
	}
	return &subDBConfig{}, nil
}

func (sdb *SubDB) NewCustomSubDBConfigFile(configData configData) (*subDBConfig, error) {
	_, err := os.Stat(filepath.Join(sdb.Path, fmt.Sprintf("%s.json", configData.Name)))
	if !os.IsNotExist(err) {
		return nil, errors.New("config file already exists")
	}

	return &subDBConfig{}, nil
}

func (sdb *SubDB) LoadSubDBConfigFile(name string) (*subDBConfig, error) {
	_, err := os.Stat(filepath.Join(sdb.Path, fmt.Sprintf("%s.json", name)))
	if os.IsNotExist(err) {
		return nil, errors.New("config file does not exist")
	}
	// read file and update all fields
	return &subDBConfig{}, nil
}

// function used at the start of everyboot of the program
// checks if there's already existing directory for data
// if no, it creates it
// if yes, it uses it to create top level subDB
func InitialSubDB() (*SubDB, error) {
	_, err := os.Stat(filepath.Join("", mainSubDBName))
	if os.IsNotExist(err) {
		err := os.Mkdir(mainSubDBName, os.ModePerm)
		if err != nil {
			log.Print(err)
			return nil, errors.New("unable to initialize database")
		}
	}

	mainSubDB := &SubDB{
		Name: mainSubDBName,
		Path: filepath.Join("", mainSubDBName),
	}

	return mainSubDB, nil
}

// method for creating a new SubDB. If parent SubDB is empty (pointer received)
// then it means we are at the top of the DB in main directory
// It can happen when DB is new or we want to create new high level SubDB
func (sdb *SubDB) NewDefaultSubDB(name string) (*SubDB, error) {
	_, err := os.Stat(filepath.Join(sdb.Path, name))
	if err != nil && !os.IsNotExist(err) {
		log.Print(err)
		return nil, errors.New("subDB already exists")
	}

	err = os.Mkdir(filepath.Join(sdb.Path, name), os.ModePerm)
	if err != nil {
		log.Print(err)
		return nil, errors.New("unable to initialize database")
	}

	// create a directory of a given name
	// create default subDBConfig file
	// update new SubDB path and other fields
	// return SubDB struct

	return &SubDB{
		Name:   name,
		Path:   filepath.Join(sdb.Path, name),
		Parent: sdb,
	}, nil
}

func (sdb *SubDB) LoadSubDB(name string) (*SubDB, error) {
	_, err := os.Stat(filepath.Join(sdb.Path, name))
	if os.IsNotExist(err) {
		return nil, errors.New("subDB does not exist")
	}

	return &SubDB{
		Name:   name,
		Path:   filepath.Join(sdb.Path, name),
		Parent: sdb,
	}, nil
}
