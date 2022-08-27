package src

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"ergodb/utils"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/go-mmap/mmap"
)

const (
	EntriesBoundsEntrySize = 8  //in bytes
	EntryLeewaySize        = 50 //in bytes, thanks to that we can perform most update operations much quicker because we do not need to modify indexes or entry bounds, but of course we need to allocate more disk space
)

//typical errors to be able to recognize their type on a session layer

var schemaCheckFailedError error = errors.New("schema check failed")
var indexUpdateFailedError error = errors.New("index update failed")

type Group struct {
	Name          string                 `json:"name"`
	DB            *DB                    `json:"-"`
	Indexes       []string               `json:"indexes"`
	EntriesBounds *EntriesBoundsMMap     `json:"-"`
	RWMap         *mmap.File             `json:"-"` // mmap for main data file
	Schema        map[string]interface{} `json:"schema"`
	*sync.RWMutex
}

// each entry in this file has fixed size of 8 bytes
// object itself only needs to read first 8 bytes from the file where
// information about total number of entries is stored
type EntriesBoundsMMap struct {
	RWMap        *mmap.File
	EntriesCount int64
}

func (db *DB) CreateGroup(group *Group) error {
	_, err := os.Stat(filepath.Join(db.Path, group.Name))
	if !os.IsNotExist(err) {
		return errors.New("group already exists")
	}

	err = os.Mkdir(filepath.Join(db.Path, group.Name), 0777)
	if err != nil {
		log.Print(err)
		return err
	}

	err = os.Mkdir(filepath.Join(db.Path, group.Name, "indexes"), 0777)
	if err != nil {
		log.Print(err)
		return err
	}

	entriesFile, err := os.OpenFile(filepath.Join(db.Path, group.Name, "entries"), os.O_CREATE|os.O_APPEND|os.O_RDWR, 0777) // creates a file at current directory
	if err != nil {
		log.Print(err)
		return err
	}
	defer entriesFile.Close()
	if err := entriesFile.Truncate(100 * 1024 * 1024); err != nil {
		log.Print(err)
		return err
	}

	entriesBoundsFile, err := os.OpenFile(filepath.Join(db.Path, group.Name, "entries_bounds"), os.O_CREATE|os.O_APPEND|os.O_RDWR, 0777) // creates a file at current directory
	if err != nil {
		log.Print(err)
		return err
	}
	defer entriesBoundsFile.Close()
	if err := entriesBoundsFile.Truncate(1 * 1024 * 1024); err != nil {
		log.Print(err)
		return err
	}

	group.Indexes = make([]string, 0)

	rwBounds, err := mmap.OpenFile(filepath.Join(db.Path, group.Name, "entries_bounds"), mmap.Read|mmap.Write)
	if err != nil {
		log.Print(err)
		return nil
	}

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

	rwEntries, err := mmap.OpenFile(filepath.Join(db.Path, group.Name, "entries"), mmap.Read|mmap.Write)
	if err != nil {
		log.Print(err)
		return nil
	}

	group.RWMap = rwEntries
	group.DB = db

	return nil

}

func (e *EntriesBoundsMMap) InsertEntry(end int64) error {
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

func (g *Group) InsertEntry(entry map[string]interface{}) error {
	lastUsedByte := g.EntriesBounds.LastUsedByte()

	//if its the first entry to a group then a new schema is created based on it
	//otherwise entry is at the beginning checked if it fulfilles the schema
	if lastUsedByte == 0 {
		err := g.createSchema(entry)
		if err != nil {
			return err
		}
	} else {
		if !g.checkSchemaCorrectness(entry) {
			return schemaCheckFailedError
		}
	}

	entryByteArray, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	//first the size of an entry is being saved because in case of an error during
	//saving entry to main data file we will just loose X number of bytes instead of loosing
	//knowledge about actual entries size which would disable ability to read them properly
	entrySize, err := g.RWMap.WriteAt(entryByteArray, lastUsedByte)
	if err != nil {
		return err
	}

	err = g.EntriesBounds.InsertEntry(lastUsedByte + 1 + int64(entrySize) + EntryLeewaySize)
	if err != nil {
		return err
	}

	//if theres and error while updating indexes ergodb can inform user
	//so they can remove indexes and create them again
	err = g.UpdateIndexes(entry, g.EntriesBounds.EntriesCount)
	if err != nil {
		return indexUpdateFailedError
	}
	return nil
}

func (e *EntriesBoundsMMap) LastUsedByte() int64 {
	lastEntryStart := e.EntriesCount * 8
	fmt.Println(e.EntriesCount)
	if lastEntryStart < 0 {
		return 0
	}

	valueByteArray := make([]byte, 8)
	for i := 1; i < 9; i++ {
		boundsByte := e.RWMap.At(int(lastEntryStart) + i)
		valueByteArray[i-1] = boundsByte
	}

	lastUsedByte := binary.LittleEndian.Uint64(valueByteArray)

	fmt.Println(lastUsedByte)

	return int64(lastUsedByte)
}

func (g *Group) UpdateIndexes(entry map[string]interface{}, id int64) error {
	for k, v := range entry {
		for _, indexName := range g.Indexes {
			if k == indexName {
				valueStringified, err := utils.InterfaceToString(v)
				valueStringified = strings.ToLower(valueStringified)
				valueStringified = strings.Replace(valueStringified, " ", "_", -1)
				if err != nil {
					return err
				}
				f, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "indexes", k, valueStringified), os.O_CREATE|os.O_APPEND|os.O_RDWR, 0777)
				if err != nil {
					return err
				}
				defer f.Close()
				_, err = f.WriteString(fmt.Sprintf("%d;", id))
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (g *Group) LoadGroup() error {
	//main data file
	entriesMap, err := mmap.OpenFile(filepath.Join(g.DB.Path, g.Name, "entries"), mmap.Read|mmap.Write)
	if err != nil {
		return err
	}
	g.RWMap = entriesMap
	//entries bounds file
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

	//indexes (just field names)
	g.Indexes = make([]string, 0)
	files, err := os.ReadDir(filepath.Join(g.DB.Path, g.Name, "indexes"))
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.IsDir() {
			g.Indexes = append(g.Indexes, file.Name())
		}
	}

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

func (g *Group) ReadEntries(filters map[string]interface{}) ([][]byte, error) {
	notIndexedFields := make(map[string]interface{}, 0)
	finalIndexedList := make([]int, 0)
	for k, v := range filters {
		if g.doesIndexExist(k) {
			indexedList, err := g.getIndexedList(k, v)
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

		} else {
			notIndexedFields[k] = v
		}
	}
	if len(finalIndexedList) == 0 {
		return g.ReadByBatches(filters)
	}

	entries := make([][]byte, 0)

	for i := 0; i < len(finalIndexedList); i++ {
		start, end, err := g.EntriesBounds.GetEntry(int64(finalIndexedList[i]))
		if err != nil {
			return nil, err
		}
		entry, err := g.GetEntry(start, end)
		if err != nil {
			return nil, err
		}
		if len(notIndexedFields) > 0 {
			entryMap := make(map[string]interface{})
			err = json.Unmarshal(entry, &entryMap)
			if err != nil {
				return nil, err
			}

			if utils.FilterMap(entryMap, notIndexedFields) {
				entries = append(entries, entry)
			}
		} else {
			entries = append(entries, entry)
		}
	}

	return entries, nil
}

func (g *Group) doesIndexExist(key string) bool {
	for _, index := range g.Indexes {
		if key == index {
			return true
		}
	}
	return false
}

func (g *Group) getIndexedList(key string, value interface{}) ([]int, error) {
	valueStringified, err := utils.InterfaceToString(value)
	if err != nil {
		return nil, err
	}
	valueStringified = strings.ToLower(valueStringified)
	valueStringified = strings.Replace(valueStringified, " ", "_", -1)
	fileContent, err := os.ReadFile(filepath.Join(g.DB.Path, g.Name, "indexes", key, valueStringified))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	IDsStringified := strings.Split(string(fileContent), ";")
	IDs := make([]int, len(IDsStringified)-1)
	for i := 0; i < len(IDs); i++ {
		IDs[i], err = strconv.Atoi(IDsStringified[i])
		if err != nil {
			return nil, err
		}
	}
	return IDs, nil
}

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

func (g *Group) GetEntry(start, end int64) ([]byte, error) {
	entryByteArray := make([]byte, 0)
	leftBrackets := 0
	rightBrackets := 0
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

func (g *Group) createSchema(entry map[string]interface{}) error {
	schemaEntry := make(map[string]interface{}, 0)
	for k := range entry {
		schemaEntry[k] = nil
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

func (g *Group) checkSchemaCorrectness(entry map[string]interface{}) bool {
	checkMap := make(map[string]bool)
	for schemaKey := range g.Schema {
		checkMap[schemaKey] = false
	}
	for entryKey := range entry {
		if _, exists := checkMap[entryKey]; !exists {
			return false
		}
		checkMap[entryKey] = true
	}

	for _, checkValue := range checkMap {
		if !checkValue {
			return false
		}
	}
	return true
}

func (g *Group) ReadByBatches(filters map[string]interface{}) ([][]byte, error) {
	loopCounter := 0
	resultEntries := make([][]byte, 0)
	for {
		for i := 1; i < int(g.EntriesBounds.EntriesCount) && i < (loopCounter+1)*100+1; i++ {
			entryStart, entryEnd, err := g.EntriesBounds.GetEntry(int64(i))
			if err != nil {
				return nil, err
			}
			entry, err := g.GetEntry(entryStart, entryEnd)
			if err != nil {
				return nil, err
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
		loopCounter++
		if (loopCounter)*100 > int(g.EntriesBounds.EntriesCount) {
			break
		}
	}
	return resultEntries, nil
}

func (g *Group) CreateIndex(indexField string) error {
	for _, index := range g.Indexes {
		if index == indexField {
			return errors.New("index already exists")
		}
	}
	if _, exists := g.Schema[indexField]; !exists {
		return errors.New("field does not exist in the schema")
	}

	//check if field data type can be indexed
	entryStart, entryEnd, err := g.EntriesBounds.GetEntry(1)
	if err != nil {
		return err
	}
	firstEntry, err := g.GetEntry(entryStart, entryEnd)
	if err != nil {
		return err
	}
	entryMap := make(map[string]interface{}, 0)
	err = json.Unmarshal(firstEntry, &entryMap)
	if err != nil {
		return err
	}

	if _, err := utils.InterfaceToString(entryMap[indexField]); err != nil {
		return errors.New("field cannot be indexed because of it's type")
	}

	err = os.Mkdir(filepath.Join(g.DB.Path, g.Name, "indexes", indexField), 0777)
	if err != nil {
		return err
	}
	g.Indexes = append(g.Indexes, indexField)

	for i := 1; i <= int(g.EntriesBounds.EntriesCount); i++ {
		entryStart, entryEnd, err := g.EntriesBounds.GetEntry(int64(i))
		if err != nil {
			return err
		}
		firstEntry, err := g.GetEntry(entryStart, entryEnd)
		if err != nil {
			return err
		}
		entryMap := make(map[string]interface{}, 0)
		err = json.Unmarshal(firstEntry, &entryMap)
		if err != nil {
			return err
		}
		err = g.UpdateIndexes(entryMap, int64(i-1))
		if err != nil {
			return err
		}
	}

	return nil
}

func (g *Group) DeleteIndex(indexField string) error {
	indexI := -1
	for i, index := range g.Indexes {
		if index == indexField {
			indexI = i
			break
		}
	}
	fmt.Println(g.Indexes)
	fmt.Println(indexI)
	fmt.Println(g.Indexes[indexI])
	if indexI == -1 {
		return errors.New("index does not exist")
	}
	err := os.RemoveAll(filepath.Join(g.DB.Path, g.Name, "indexes", indexField))
	if err != nil {
		return err
	}
	g.Indexes = append(g.Indexes[:indexI], g.Indexes[indexI+1:]...)
	return nil
}
