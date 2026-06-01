package src

import (
	"bytes"
	"encoding/binary"
	"encoding/json"

	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"ergodb/utils"

	"github.com/go-mmap/mmap"
)

const (
	EntriesBoundsEntrySize = 8  //in bytes
	EntryLeewaySize        = 50 //in bytes, thanks to that we can perform most update operations much quicker because we do not need to modify indexes or entry bounds, but of course we need to allocate more disk space
)

//typical errors to be able to recognize their type on a session layer

var schemaCheckFailedError error = errors.New("schema check failed")
var indexUpdateFailedError error = errors.New("index update failed")

type GroupInterface interface {
	InsertEntry(entry map[string]interface{}) (int64, error)
	UpdateIndexes(entry map[string]interface{}, id int64) error
	UpdateIndex(key, value string, id int64) error
	LoadGroup() error
	ReadEntries(filters map[string]interface{}) ([][]byte, error)
	doesIndexExist(key string) bool
	GetEntry(start, end int64) ([]byte, error)
	createSchema(entry map[string]interface{}) error
	checkSchemaCorrectness(entry map[string]interface{}) bool
	ReadAll(filters map[string]interface{}) ([][]byte, error)
	CreateIndex(indexField string) error
	DeleteIndex(indexField string) error
	DeleteEntries(filters map[string]interface{}) (int, error)
	UpdateEntry(id int64, updatedEntry map[string]interface{}) error
	DeleteEntryByID(id int64) error
	DeleteItself() error
	GetEntryByID(id float64) ([]byte, error)
	CreateBackup() (string, error)
	NewIndexFile(fieldName string) (*IndexFile, error)
	LoadIndexFile(fieldName string) (*IndexFile, error)
}

// main struct representing single group in db
type Group struct {
	Name          string                 `json:"name"`
	DB            *DB                    `json:"-"`
	Indexes       map[string]*IndexFile  `json:"indexes"` // map of index files
	EntriesBounds *EntriesBoundsMMap     `json:"-"`       // object for reading from entries_bounds file
	RWMap         *mmap.File             `json:"-"`       // mmap for main data file
	Schema        map[string]interface{} `json:"schema"`  // read from the schema file, if it's not empty then the group already has some data in it
	sync.RWMutex
}

var _ GroupInterface = (*Group)(nil)

// each entry in this file has fixed size of 8 bytes
// object itself only needs to read first 8 bytes from the file where
// information about total number of entries is stored
type EntriesBoundsMMap struct {
	RWMap        *mmap.File
	EntriesCount int64
}

// creates group and all neccessary basic files
func (db *DB) CreateGroup(group *Group) error {
	if group.Name == "" {
		return errors.New("invalid group name")
	}

	_, err := os.Stat(filepath.Join(db.Path, group.Name))
	if !os.IsNotExist(err) {
		return errors.New("group already exists")
	}

	//main group directory
	err = os.Mkdir(filepath.Join(db.Path, group.Name), 0777)
	if err != nil {
		log.Print(err)
		return err
	}

	//directory for indexes
	err = os.Mkdir(filepath.Join(db.Path, group.Name, "indexes"), 0777)
	if err != nil {
		log.Print(err)
		return err
	}

	//main file for data
	entriesFile, err := os.OpenFile(filepath.Join(db.Path, group.Name, "entries"), os.O_CREATE|os.O_APPEND|os.O_RDWR, 0777) // creates a file at current directory
	if err != nil {
		log.Print(err)
		return err
	}
	defer entriesFile.Close()
	//app enlarges it to 100MB
	if err := entriesFile.Truncate(100 * 1024 * 1024); err != nil {
		log.Print(err)
		return err
	}

	//file for entries bounds (end of an entry in bytes from the beginning of the main file)
	entriesBoundsFile, err := os.OpenFile(filepath.Join(db.Path, group.Name, "entries_bounds"), os.O_CREATE|os.O_APPEND|os.O_RDWR, 0777) // creates a file at current directory
	if err != nil {
		log.Print(err)
		return err
	}
	defer entriesBoundsFile.Close()
	//enlarges it to 1MB
	if err := entriesBoundsFile.Truncate(5 * 1024 * 1024); err != nil {
		log.Print(err)
		return err
	}

	//empty indexes array
	group.Indexes = make(map[string]*IndexFile, 0)

	//open mmap for entries_bounds
	rwBounds, err := mmap.OpenFile(filepath.Join(db.Path, group.Name, "entries_bounds"), mmap.Read|mmap.Write)
	if err != nil {
		log.Print(err)
		return nil
	}

	//write info about initial number of entries - 0
	buff := new(bytes.Buffer)
	err = binary.Write(buff, binary.LittleEndian, uint64(0))
	if err != nil {
		log.Print(err)
		return err
	}

	intByteArray := buff.Bytes()
	_, err = rwBounds.WriteAt(intByteArray, 0)
	if err != nil {
		log.Print(err)
		return err
	}

	group.EntriesBounds = &EntriesBoundsMMap{
		RWMap:        rwBounds,
		EntriesCount: 0,
	}

	//open mmap for entries
	rwEntries, err := mmap.OpenFile(filepath.Join(db.Path, group.Name, "entries"), mmap.Read|mmap.Write)
	if err != nil {
		log.Print(err)
		return nil
	}

	group.RWMap = rwEntries
	group.DB = db

	return nil

}

// inserts info about entry to entries_bounds file
func (e *EntriesBoundsMMap) InsertEntry(end int64) error {
	//save new entry and new end_byte_number
	buff := new(bytes.Buffer)
	err := binary.Write(buff, binary.LittleEndian, uint64(end))
	if err != nil {
		log.Print(err)
		return err
	}

	intByteArray := buff.Bytes()
	_, err = e.RWMap.WriteAt(intByteArray, e.EntriesCount*8+9)
	if err != nil {
		log.Print(err)
		return err
	}

	//increment number of entries
	e.EntriesCount++
	buff = new(bytes.Buffer)
	err = binary.Write(buff, binary.LittleEndian, uint64(e.EntriesCount))
	if err != nil {
		log.Print(err)
		return err
	}

	intByteArray = buff.Bytes()
	_, err = e.RWMap.WriteAt(intByteArray, 0)
	return err
}

// inserts entry to main data file and corresponding data to other files
func (g *Group) InsertEntry(entry map[string]interface{}) (int64, error) {
	//checks last used space in main data file
	lastUsedByte := g.EntriesBounds.LastUsedByte()

	//if its the first entry to a group then a new schema is created based on it
	//otherwise entry is first beginning checked if it fulfilles the schema
	if lastUsedByte == 0 {
		err := g.createSchema(entry)
		if err != nil {
			return 0, err
		}
	} else {
		if !g.checkSchemaCorrectness(entry) {
			return 0, schemaCheckFailedError
		}
	}

	entryByteArray, err := json.Marshal(entry)
	if err != nil {
		return 0, err
	}

	lastEntryByte := int64(0)
	if g.EntriesBounds.EntriesCount > 0 {
		_, lastEntryByte, err = g.EntriesBounds.GetEntry(g.EntriesBounds.EntriesCount)
		if err != nil {
			return 0, err
		}
	}

	if int64(g.RWMap.Len())-lastEntryByte < 1*1024*1024 {
		f, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "entries"), os.O_WRONLY, 0777)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		err = f.Truncate(int64(g.RWMap.Len()) + 100*1024*1024)
		if err != nil {
			return 0, err
		}

		err = g.RWMap.Close()
		if err != nil {
			return 0, err
		}

		newRWMap, err := mmap.OpenFile(filepath.Join(g.DB.Path, g.Name, "entries"), mmap.Read|mmap.Write)
		if err != nil {
			return 0, err
		}
		g.RWMap = newRWMap
	}

	//first the size of an entry is being saved because in case of an error during
	//saving entry to main data file we will just loose X number of bytes instead of loosing
	//knowledge about actual entries size which would disable ability to read them properly
	entrySize, err := g.RWMap.WriteAt(entryByteArray, lastUsedByte)
	if err != nil {
		return 0, err
	}

	//check if theres a need to truncate entries_bounds file

	if int64(g.EntriesBounds.RWMap.Len())-g.EntriesBounds.EntriesCount*8 < 128 {
		f, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "entries_bounds"), os.O_WRONLY, 0777)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		err = f.Truncate(int64(g.EntriesBounds.RWMap.Len()) + 5*1024*1024)
		if err != nil {
			return 0, err
		}

		err = g.EntriesBounds.RWMap.Close()
		if err != nil {
			return 0, err
		}

		newRWMap, err := mmap.OpenFile(filepath.Join(g.DB.Path, g.Name, "entries_bounds"), mmap.Read|mmap.Write)
		if err != nil {
			return 0, err
		}
		g.EntriesBounds.RWMap = newRWMap
	}

	//inserts data to entries_bounds
	err = g.EntriesBounds.InsertEntry(lastUsedByte + 1 + int64(entrySize) + EntryLeewaySize)
	if err != nil {
		return 0, err
	}

	//if theres and error while updating indexes ergodb can inform user
	//so they can remove indexes and create them again
	err = g.UpdateIndexes(entry, g.EntriesBounds.EntriesCount)
	if err != nil {
		return 0, indexUpdateFailedError
	}
	return g.EntriesBounds.EntriesCount, nil
}

// reads last used byte number from the main data file (entries)
func (e *EntriesBoundsMMap) LastUsedByte() int64 {
	lastEntryStart := e.EntriesCount * 8
	if lastEntryStart < 0 {
		return 0
	}

	valueByteArray := make([]byte, 8)
	for i := 1; i < 9; i++ {
		boundsByte := e.RWMap.At(int(lastEntryStart) + i)
		valueByteArray[i-1] = boundsByte
	}

	lastUsedByte := binary.LittleEndian.Uint64(valueByteArray)

	return int64(lastUsedByte)
}

// updates indexes with entries ID
// if value already been present in other entries, then the ID
// is jsut added at the end of the index file
// otherwise, a new index file is created
func (g *Group) UpdateIndexes(entry map[string]interface{}, id int64) error {
	for k, v := range entry {
		for _, indexFile := range g.Indexes {
			if k == indexFile.Name {
				valueStringified, err := utils.InterfaceToString(v)
				if err != nil {
					return err
				}
				err = indexFile.InsertID(valueStringified, id)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// method used while creating a new index
func (g *Group) UpdateIndex(key, value string, id int64) error {
	value = strings.ToLower(value)
	value = strings.Replace(value, " ", "_", -1)
	f, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "indexes", key, value), os.O_CREATE|os.O_APPEND|os.O_RDWR, 0777)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(fmt.Sprintf("%d;", id))
	if err != nil {
		return err
	}

	return nil
}

// loads data about a group: name, schema, indexes array, number of entries
// opens mmaps for entries and entries_bounds files
func (g *Group) LoadGroup() error {
	//reading main data file
	entriesMap, err := mmap.OpenFile(filepath.Join(g.DB.Path, g.Name, "entries"), mmap.Read|mmap.Write)
	if err != nil {
		return err
	}
	g.RWMap = entriesMap
	//reading entries bounds file
	entriesBoundsMMap, err := mmap.OpenFile(filepath.Join(g.DB.Path, g.Name, "entries_bounds"), mmap.Read|mmap.Write)
	if err != nil {
		return err
	}

	entriesCountByteArray := make([]byte, 0)
	for i := 0; i < 8; i++ {
		entriesCountByteArray = append(entriesCountByteArray, entriesBoundsMMap.At(i))
	}

	g.EntriesBounds = &EntriesBoundsMMap{
		EntriesCount: int64(binary.LittleEndian.Uint64(entriesCountByteArray)),
		RWMap:        entriesBoundsMMap,
	}

	//reading indexFiles
	g.Indexes = make(map[string]*IndexFile, 0)
	files, err := os.ReadDir(filepath.Join(g.DB.Path, g.Name, "indexes"))
	if err != nil {
		return err
	}

	for _, file := range files {
		indexFile, err := g.LoadIndexFile(file.Name())
		if err != nil {
			return err
		}
		g.Indexes[file.Name()] = indexFile
	}

	//reading schema
	_, err = os.Stat(filepath.Join(g.DB.Path, g.Name, "schema"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	schema := make(map[string]interface{})

	schemaBytes, err := os.ReadFile(filepath.Join(g.DB.Path, g.Name, "schema"))
	if err != nil {
		return err
	}

	err = json.Unmarshal(schemaBytes, &schema)
	if err != nil {
		return err
	}

	g.Schema = schema
	return nil
}

// reads all entries based on given filters
func (g *Group) ReadEntries(filters map[string]interface{}) ([][]byte, error) {
	finalIndexedList := make([]int64, 0)
	indexUsed := false
	//first checks if indexes exist, if so method reads them and filters with other
	//previously read indexes
	for k, v := range filters {
		if g.doesIndexExist(k) && (v == nil || reflect.TypeOf(v).Kind() != reflect.Map) {
			valueStringified, err := utils.InterfaceToString(v)
			if err != nil {
				return nil, err
			}
			indexedList, err := g.Indexes[k].ReadIDs(valueStringified)
			if err != nil {
				return nil, err
			}
			if len(indexedList) == 0 {
				return nil, nil
			}
			if len(finalIndexedList) == 0 {
				finalIndexedList = indexedList
			} else {
				finalIndexedList = utils.GetArraysIntersection(indexedList, finalIndexedList)
			}
			indexUsed = true

		}
	}
	//if there werent indexes app can already start readingby batches using normal fields
	if !indexUsed {
		return g.ReadAll(filters)
	}
	//if there were indexes but we already filtered out all possibilities app can return empty array
	if len(finalIndexedList) == 0 {
		return nil, nil
	}

	entries := make([][]byte, 0)

	//iterating over indexed entries and if case there are other filters
	//we check if just read entry is ok with those other filters
	for i := 0; i < len(finalIndexedList); i++ {
		start, end, err := g.EntriesBounds.GetEntry(int64(finalIndexedList[i]))
		if err != nil {
			return nil, err
		}
		entry, err := g.GetEntry(start, end)
		if err != nil {
			return nil, err
		}
		//check for deleted entry
		if entry == nil {
			continue
		}
		entryMap := make(map[string]interface{})
		err = json.Unmarshal(entry, &entryMap)
		if err != nil {
			return nil, err
		}

		if utils.FilterMap(entryMap, filters) {
			entries = append(entries, entry)
		}
	}

	return entries, nil
}

// method for iterating over indexes array
func (g *Group) doesIndexExist(key string) bool {
	for _, indexFile := range g.Indexes {
		if key == indexFile.Name {
			return true
		}
	}
	return false
}

// Reads entries bounds from entries_bounds file
// reads current entries end byte and previous entries end byte
func (e *EntriesBoundsMMap) GetEntry(index int64) (int64, int64, error) {
	start := make([]byte, 8)
	end := make([]byte, 8)

	for i := 1; i < 9; i++ {
		boundsByte := e.RWMap.At(int(index)*8 + i)
		end[i-1] = boundsByte
	}

	endInt := binary.LittleEndian.Uint64(end)

	if index == 1 {
		return 0, int64(endInt), nil
	}
	for i := 1; i < 9; i++ {
		boundsByte := e.RWMap.At(int(index-1)*8 + i)
		start[i-1] = boundsByte
	}

	startInt := binary.LittleEndian.Uint64(start)
	return int64(startInt), int64(endInt), nil
}

// reads entry json entry from main data file based on it's
// start and end bytes (bounds)
func (g *Group) GetEntry(start, end int64) ([]byte, error) {
	entryByteArray := make([]byte, 0)
	leftBrackets := 0
	rightBrackets := 0
	//check if the entry has been deleted
	if g.RWMap.At(int(start)) == byte(1) {
		return nil, nil
	}
	for i := start; i < end; i++ {
		byteChar := g.RWMap.At(int(i))
		if byteChar == byte('{') {
			leftBrackets++
		} else if byteChar == byte('}') {
			rightBrackets++
		}
		entryByteArray = append(entryByteArray, byteChar)
		if leftBrackets == rightBrackets {
			return entryByteArray, nil
		}
	}
	return nil, errors.New("corrupted entry")
}

// creates text file with json object that has all top level fields
// from the first entry to the group and fills them with nulls
func (g *Group) createSchema(entry map[string]interface{}) error {
	schemaEntry := make(map[string]interface{}, 0)
	for k, v := range entry {
		schemaEntry[k] = utils.InterfaceToSchema(v)
	}

	f, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "schema"), os.O_CREATE|os.O_WRONLY, 0777)
	if err != nil {
		return err
	}
	schemaEntryBytes, err := json.Marshal(&schemaEntry)
	if err != nil {
		return err
	}
	_, err = f.Write(schemaEntryBytes)
	if err != nil {
		return err
	}

	g.Schema = schemaEntry
	return nil
}

// checks if entry has all fields from schema present
// they can be null but the have to be explicitly defined
func (g *Group) checkSchemaCorrectness(entry map[string]interface{}) bool {
	for entryKey, entryValue := range entry {
		schemaValue, exists := g.Schema[entryKey]
		if !exists {
			err := g.addFieldToSchema(entryKey, entryValue)
			if err != nil {
				return false
			}
			continue
		}
		if entryValue != nil && schemaValue != nil && utils.InterfaceToSchema(entryValue) != schemaValue.(string) {
			return false
		}
	}
	return true
}

// in case the new entry has some new fields that werent so far present in the schema
// this func adds them so that indexes will be possible to create on them
func (g *Group) addFieldToSchema(k string, v interface{}) error {
	g.Schema[k] = utils.InterfaceToSchema(v)
	f, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "schema"), os.O_WRONLY, 0777)
	if err != nil {
		delete(g.Schema, k)
		return err
	}
	defer f.Close()
	schemaBytes, err := json.Marshal(g.Schema)
	if err != nil {
		delete(g.Schema, k)
		return err
	}
	_, err = f.WriteAt(schemaBytes, 0)
	if err != nil {
		delete(g.Schema, k)
		return err
	}
	return nil
}

// reads from main data file and filters entries if any filters have been passed
// doesnt use indexes
func (g *Group) ReadAll(filters map[string]interface{}) ([][]byte, error) {
	resultEntries := make([][]byte, 0)
	for i := 1; i <= int(g.EntriesBounds.EntriesCount); i++ {
		entryStart, entryEnd, err := g.EntriesBounds.GetEntry(int64(i))
		if err != nil {
			return nil, err
		}
		entry, err := g.GetEntry(entryStart, entryEnd)
		if err != nil {
			return nil, err
		}
		//check for deleted entry
		if entry == nil {
			continue
		}
		if filters == nil {
			resultEntries = append(resultEntries, entry)
		} else {
			entryMap := make(map[string]interface{})
			err = json.Unmarshal(entry, &entryMap)
			if err != nil {
				return nil, err
			}
			if utils.FilterMap(entryMap, filters) {
				resultEntries = append(resultEntries, entry)
			}
		}
	}

	return resultEntries, nil
}

// creates new index directory, reads all entries one by one
// and creates corresponding index value files
func (g *Group) CreateIndex(indexField string) error {
	for _, indexFile := range g.Indexes {
		if indexFile.Name == indexField {
			return errors.New("index already exists")
		}
	}
	if _, exists := g.Schema[indexField]; !exists {
		return errors.New("field does not exist in the schema")
	}

	//check if field data type can be indexed
	//we have to do it in a loop cause first N entries could be deleted
	var firstEntry []byte
	for i := 1; i <= int(g.EntriesBounds.EntriesCount); i++ {
		entryStart, entryEnd, err := g.EntriesBounds.GetEntry(int64(i))
		if err != nil {
			return err
		}
		firstEntry, err = g.GetEntry(entryStart, entryEnd)
		if err != nil {
			return err
		}
		if firstEntry == nil {
			continue
		}
		break
	}

	entryMap := make(map[string]interface{}, 0)
	err := json.Unmarshal(firstEntry, &entryMap)
	if err != nil {
		return err
	}

	if fieldToIndex, exists := entryMap[indexField]; exists {
		if _, err := utils.InterfaceToString(fieldToIndex); err != nil {
			return errors.New("field cannot be indexed because of it's type")
		}
	}

	//create indexFile
	indexFile, err := g.NewIndexFile(indexField)
	if err != nil {
		return err
	}
	g.Indexes[indexField] = indexFile

	//iterate over all entries and save indexes
	for i := 1; i <= int(g.EntriesBounds.EntriesCount); i++ {
		entryStart, entryEnd, err := g.EntriesBounds.GetEntry(int64(i))
		if err != nil {
			return err
		}
		entry, err := g.GetEntry(entryStart, entryEnd)
		if err != nil {
			return err
		}
		if entry == nil {
			continue
		}
		entryMap := make(map[string]interface{}, 0)
		err = json.Unmarshal(entry, &entryMap)
		if err != nil {
			return err
		}

		valueStringified := "null"
		fieldToIndex, exists := entryMap[indexField]
		if exists {
			valueStringified, err = utils.InterfaceToString(fieldToIndex)
			if err != nil {
				return err
			}
		}
		err = g.Indexes[indexField].InsertID(valueStringified, int64(i))
		if err != nil {
			return err
		}
	}

	return nil
}

// removes index field directory and removes index field name from indexes array
func (g *Group) DeleteIndex(indexField string) error {
	delete(g.Indexes, indexField)
	err := os.Remove(filepath.Join(g.DB.Path, g.Name, "indexes", indexField))
	if err != nil {
		return err
	}
	return nil
}

// if an entry is goin to be deleted, it's space in entries file will be filled with empty bytes
// except the first byte of an entry which will be holding a sign of an empty entry
// after that, the entry info is going to be removed from index files
func (g *Group) DeleteEntries(filters map[string]interface{}) (int, error) {
	entriesDeletedNum := 0

	//iterate over all entries
	for i := 1; i <= int(g.EntriesBounds.EntriesCount); i++ {
		entryStart, entryEnd, err := g.EntriesBounds.GetEntry(int64(i))
		if err != nil {
			return 0, err
		}
		entry, err := g.GetEntry(entryStart, entryEnd)
		if err != nil {
			return 0, err
		}
		if entry == nil {
			continue
		}
		entryMap := make(map[string]interface{})
		err = json.Unmarshal(entry, &entryMap)
		if err != nil {
			return 0, err
		}
		if !utils.FilterMap(entryMap, filters) {
			continue
		}
		//fill first byte of an entry with an empty entry mark and fill the rest with nothingness
		emptyEntry := make([]byte, entryEnd-entryStart)
		emptyEntry[0] = byte(1)
		_, err = g.RWMap.WriteAt(emptyEntry, entryStart)
		if err != nil {
			return 0, err
		}
		entriesDeletedNum++

		//delete any index data
		for _, indexFile := range g.Indexes {
			vStringified, err := utils.InterfaceToString(entryMap[indexFile.Name])
			if err != nil {
				return 0, err
			}
			err = indexFile.DeleteID(vStringified, int64(i)-1)
			if err != nil {
				return 0, err
			}
		}
	}
	return entriesDeletedNum, nil
}

// method for updating an entry. If the size of the chosen entry is smaller then the size of an udpated entry
// then the original one is deleted and the updated version is inserted at the end
func (g *Group) UpdateEntry(id int64, updatedEntry map[string]interface{}) error {
	id--
	if id < 0 || id > g.EntriesBounds.EntriesCount {
		return errors.New("incorrect ID")
	}

	if !g.checkSchemaCorrectness(updatedEntry) {
		return errors.New("new entry is invalid")
	}

	entryStart, entryEnd, err := g.EntriesBounds.GetEntry(int64(id) + 1)
	if err != nil {
		return err
	}
	entryBytes, err := g.GetEntry(entryStart, entryEnd)
	if err != nil {
		return err
	}

	if entryBytes == nil {
		return errors.New("original entry deleted")
	}

	updatedEntryBytes, err := json.Marshal(updatedEntry)
	if err != nil {
		return err
	}

	if int(entryEnd-entryStart) < len(updatedEntryBytes) {
		_, err = g.InsertEntry(updatedEntry)
		if err != nil {
			return err
		}
		err = g.DeleteEntryByID(id)
		if err != nil {
			return err
		}
		return nil
	}

	originalEntryLength := len(updatedEntryBytes)
	for i := originalEntryLength; i < int(entryEnd-entryStart); i++ {
		updatedEntryBytes = append(updatedEntryBytes, byte(0))
	}

	_, err = g.RWMap.WriteAt(updatedEntryBytes, entryStart)
	if err != nil {
		return err
	}
	if len(g.Indexes) > 0 {
		originalEntryMap := make(map[string]interface{})
		err = json.Unmarshal(entryBytes, &originalEntryMap)
		if err != nil {
			return err
		}
		for k, v := range updatedEntry {
			if _, exists := g.Indexes[k]; exists {
				newValueStringified, err := utils.InterfaceToString(v)
				if err != nil {
					return err
				}
				oldValueStringified := "null"
				if oldField, exists := originalEntryMap[k]; exists {
					oldValueStringified, err = utils.InterfaceToString(oldField)
					if err != nil {
						return err
					}
				}

				err = g.Indexes[k].DeleteID(oldValueStringified, id+1)
				if err != nil {
					return err
				}
				err = g.Indexes[k].InsertID(newValueStringified, id+1)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (g *Group) DeleteEntryByID(id int64) error {
	entryStart, entryEnd, err := g.EntriesBounds.GetEntry(int64(id) + 1)
	if err != nil {
		return err
	}
	entry, err := g.GetEntry(entryStart, entryEnd)
	if err != nil {
		return err
	}
	entryMap := make(map[string]interface{})
	err = json.Unmarshal(entry, &entryMap)
	if err != nil {
		return err
	}
	emptyEntry := make([]byte, entryEnd-entryStart)
	emptyEntry[0] = byte(1)
	_, err = g.RWMap.WriteAt(emptyEntry, entryStart)
	if err != nil {
		return err
	}

	//delete any index data
	for _, indexFile := range g.Indexes {
		vStringified, err := utils.InterfaceToString(entryMap[indexFile.Name])
		if err != nil {
			return err
		}
		err = indexFile.DeleteID(vStringified, int64(id)-1)
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *Group) DeleteItself() error {
	err := os.RemoveAll(filepath.Join(g.DB.Path, g.Name))
	if err != nil {
		return err
	}

	delete(g.DB.Groups, g.Name)
	return nil
}

func (g *Group) GetEntryByID(id float64) ([]byte, error) {
	if int64(id) < 1 || int64(id) > g.EntriesBounds.EntriesCount {
		return nil, errors.New("wrong id")
	}
	entryStart, entryEnd, err := g.EntriesBounds.GetEntry(int64(id))
	if err != nil {
		return nil, err
	}
	entry, err := g.GetEntry(entryStart, entryEnd)
	if err != nil {
		return nil, err
	}
	return entry, nil
}

func (g *Group) CreateBackup() (string, error) {
	timeNow := time.Now().Unix()
	err := os.MkdirAll(filepath.Join("backups", g.Name, fmt.Sprintf("%d", timeNow)), 0777)
	if err != nil {
		return "", err
	}

	entriesFile, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "entries"), os.O_RDONLY, 0777)
	if err != nil {
		return "", err
	}
	defer entriesFile.Close()

	entriesBoundsFile, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "entries_bounds"), os.O_RDONLY, 0777)
	if err != nil {
		return "", err
	}
	defer entriesBoundsFile.Close()

	schemaFile, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "schema"), os.O_RDONLY, 0777)
	if err != nil {
		return "", err
	}
	defer schemaFile.Close()

	newEntriesFile, err := os.OpenFile(filepath.Join("backups", g.Name, fmt.Sprintf("%d", timeNow), "entries"), os.O_CREATE|os.O_RDWR, 0777)
	if err != nil {
		return "", err
	}
	defer newEntriesFile.Close()

	newEntriesBoundsFile, err := os.OpenFile(filepath.Join("backups", g.Name, fmt.Sprintf("%d", timeNow), "entries_bounds"), os.O_CREATE|os.O_RDWR, 0777)
	if err != nil {
		return "", err
	}
	defer newEntriesBoundsFile.Close()

	newSchemaFile, err := os.OpenFile(filepath.Join("backups", g.Name, fmt.Sprintf("%d", timeNow), "schema"), os.O_CREATE|os.O_RDWR, 0777)
	if err != nil {
		return "", err
	}
	defer newSchemaFile.Close()

	_, err = io.Copy(newEntriesFile, entriesFile)
	if err != nil {
		return "", err
	}

	_, err = io.Copy(newEntriesBoundsFile, entriesBoundsFile)
	if err != nil {
		return "", err
	}

	_, err = io.Copy(newSchemaFile, schemaFile)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("backup created: %s", filepath.Join("backups", g.Name, fmt.Sprintf("%d", timeNow))), nil
}
