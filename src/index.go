package src

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/go-mmap/mmap"
)

const BucketSize = 688

type IndexFileInterface interface {
	ReadIDs(value string) ([]int64, error)
	InsertID(value string, id int64) error
	AddNewBucket(bucketAddress uint64) error
	DeleteID(value string, id int64) error
}

//structure of a file:
//first 8 bytes store number of non-main buckets created
//then 4000 main buckets(each 8+40*(1+8+8) bytes in size)
//then other buckets created on the go
type IndexFile struct {
	Name                string     `json:"name"`
	NonMainBucketsCount int64      `json:"-"`
	File                *os.File   `json:"-"`
	RWMap               *mmap.File `json:"-"`
	Group               *Group     `json:"-"`
}

var _ IndexFileInterface = (*IndexFile)(nil)

//creates a file and mmaps it
func (g *Group) NewIndexFile(fieldName string) (*IndexFile, error) {
	indexFile, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "indexes", fieldName), os.O_CREATE|os.O_RDWR, 0777) // creates a file at current directory
	if err != nil {
		return nil, err
	}
	defer indexFile.Close()
	//enlarges it to 1MB
	if err := indexFile.Truncate(50 * 1024 * 1024); err != nil {
		return nil, err
	}

	rwIndexFile, err := mmap.OpenFile(filepath.Join(g.DB.Path, g.Name, "indexes", fieldName), mmap.Read|mmap.Write)
	if err != nil {
		return nil, err
	}
	//write info about initial number of non main buckets - 0
	buff := new(bytes.Buffer)
	err = binary.Write(buff, binary.LittleEndian, uint64(0))
	if err != nil {
		return nil, err
	}

	intByteArray := buff.Bytes()
	_, err = rwIndexFile.WriteAt(intByteArray, 0)
	if err != nil {
		return nil, err
	}

	fmt.Println("returning index file")
	return &IndexFile{
		Name:                fieldName,
		NonMainBucketsCount: 0,
		File:                indexFile,
		RWMap:               rwIndexFile,
		Group:               g,
	}, nil
}

//creates a file and mmaps it
func (g *Group) LoadIndexFile(fieldName string) (*IndexFile, error) {
	indexFile, err := os.OpenFile(filepath.Join(g.DB.Path, g.Name, "indexes", fieldName), os.O_RDWR, 0777) // creates a file at current directory
	if err != nil {
		return nil, err
	}
	defer indexFile.Close()

	rwIndexFile, err := mmap.OpenFile(filepath.Join(g.DB.Path, g.Name, "indexes", fieldName), mmap.Read|mmap.Write)
	if err != nil {
		return nil, err
	}

	//read number of created non main buckets
	intByteArray := make([]byte, 8)
	_, err = rwIndexFile.ReadAt(intByteArray, 0)
	if err != nil {
		return nil, err
	}

	return &IndexFile{
		Name:                fieldName,
		NonMainBucketsCount: int64(binary.LittleEndian.Uint64(intByteArray)),
		File:                indexFile,
		RWMap:               rwIndexFile,
		Group:               g,
	}, nil
}

//method for hashing indexed fields values
func sdbmHash(data []byte) uint64 {
	var hash uint64

	for _, b := range data {
		hash = uint64(b) + (hash << 6) + (hash << 16) - hash
	}

	//zero value of hash is used for checking if reading reached the end of all stored values in indexFile
	if hash == 0 {
		return 1
	}

	return hash
}

//reads first 4 digits from a sdbm hash
//they will indicate main index hash bucket
func firstFourDigits(hash uint64) (uint64, error) {
	buff := new(bytes.Buffer)
	_ = binary.Write(buff, binary.LittleEndian, hash)
	byteResult := make([]byte, 8)
	var err error
	byteResult[0], err = buff.ReadByte()
	if err != nil {
		return 0, err
	}
	byteResult[1], err = buff.ReadByte()
	if err != nil {
		return 0, err
	}
	result := binary.LittleEndian.Uint64(byteResult)
	//check if in the range of 10000:65535
	if result > 9999 {
		result /= 10
	}
	return result, nil
}

func (indf *IndexFile) ReadIDs(value string) ([]int64, error) {
	valueHash := sdbmHash([]byte(value))
	mainBucketNumber, err := firstFourDigits(valueHash)
	if err != nil {
		return nil, err
	}
	bucketAddress := 8 + mainBucketNumber*BucketSize
	IDsList := make([]int64, 0)
	for {
		for i := 0; i < 40; i++ {
			keyBytes := make([]byte, 8)
			_, err := indf.RWMap.ReadAt(keyBytes, int64(bucketAddress)+int64(9+(1+16)*i))
			if err != nil {
				return nil, err
			}
			//reached the end of entries
			if binary.LittleEndian.Uint64(keyBytes) == 0 {
				return IDsList, nil
			}

			presenceByte := indf.RWMap.At(int(bucketAddress) + 8)
			if presenceByte == byte(0) {
				continue
			}

			if binary.LittleEndian.Uint64(keyBytes) == valueHash {
				IDBytes := make([]byte, 8)
				_, err := indf.RWMap.ReadAt(IDBytes, int64(bucketAddress)+int64(17+(1+16)*i))
				if err != nil {
					return nil, err
				}
				IDsList = append(IDsList, int64(binary.LittleEndian.Uint64(IDBytes)))
			}
		}
		//checking for a new bucket
		newBucketAddressBytes := make([]byte, 8)
		_, err := indf.RWMap.ReadAt(newBucketAddressBytes, int64(bucketAddress))
		if err != nil {
			return nil, err
		}
		if binary.LittleEndian.Uint64(newBucketAddressBytes) == 0 {
			break
		}
		bucketAddress = binary.LittleEndian.Uint64(newBucketAddressBytes)
	}

	return IDsList, nil
}

func (indf *IndexFile) InsertID(value string, id int64) error {
	valueHash := sdbmHash([]byte(value))
	mainBucketNumber, err := firstFourDigits(valueHash)
	if err != nil {
		return err
	}
	bucketAddress := 8 + mainBucketNumber*BucketSize
	for {
		newBucketAddressBytes := make([]byte, 8)
		_, err := indf.RWMap.ReadAt(newBucketAddressBytes, int64(bucketAddress))
		if err != nil {
			return err
		}
		if binary.LittleEndian.Uint64(newBucketAddressBytes) == 0 {
			break
		}
		bucketAddress = binary.LittleEndian.Uint64(newBucketAddressBytes)
	}

	for i := 0; i < 40; i++ {
		keyBytes := make([]byte, 8)
		_, err := indf.RWMap.ReadAt(keyBytes, int64(bucketAddress)+int64(9+(1+16)*i))
		if err != nil {
			return err
		}
		//reached the end of entries
		if binary.LittleEndian.Uint64(keyBytes) == 0 {
			//save key
			buff := new(bytes.Buffer)
			err = binary.Write(buff, binary.LittleEndian, valueHash)
			if err != nil {
				return err
			}

			intByteArray := buff.Bytes()
			_, err = indf.RWMap.WriteAt(intByteArray, int64(bucketAddress)+int64(9+(1+16)*i))
			if err != nil {
				return err
			}

			//save ID
			buff = new(bytes.Buffer)
			err = binary.Write(buff, binary.LittleEndian, uint64(id))
			if err != nil {
				return err
			}

			intByteArray = buff.Bytes()
			_, err = indf.RWMap.WriteAt(intByteArray, int64(bucketAddress)+int64(17+(1+16)*i))
			if err != nil {
				return err
			}

			presenceByteArray := []byte{byte(1)}
			_, err = indf.RWMap.WriteAt(presenceByteArray, int64(bucketAddress)+int64(8+(16+1)*i))
			if err != nil {
				return err
			}
			if i == 39 {
				err = indf.AddNewBucket(bucketAddress)
				if err != nil {
					return err
				}
			}
			break
		}
	}
	return nil
}

func (indf *IndexFile) AddNewBucket(bucketAddress uint64) error {
	//check for possible truncation of index file
	if int64(indf.RWMap.Len())-((indf.NonMainBucketsCount+4000)*688+8) < 1*1024*1024 {
		log.Printf("%s/%s index file truncation started\n", indf.Group.Name, indf.Name)
		f, err := os.OpenFile(filepath.Join(indf.Group.DB.Path, indf.Group.Name, "indexes", indf.Name), os.O_WRONLY, 0777)
		if err != nil {
			return err
		}
		defer f.Close()
		err = f.Truncate(int64(indf.RWMap.Len()) + 50*1024*1024)
		if err != nil {
			return err
		}

		err = indf.RWMap.Close()
		if err != nil {
			return err
		}

		newRWMap, err := mmap.OpenFile(filepath.Join(indf.Group.DB.Path, indf.Group.Name, "indexes", indf.Name), mmap.Read|mmap.Write)
		if err != nil {
			return err
		}
		indf.RWMap = newRWMap
	}

	indf.NonMainBucketsCount++
	buff := new(bytes.Buffer)
	err := binary.Write(buff, binary.LittleEndian, uint64(indf.NonMainBucketsCount))
	if err != nil {
		return err
	}

	intByteArray := buff.Bytes()
	_, err = indf.RWMap.WriteAt(intByteArray, 0)
	if err != nil {
		return err
	}

	newBucketAddress := 8 + indf.NonMainBucketsCount*BucketSize + 9999*BucketSize
	buff = new(bytes.Buffer)
	err = binary.Write(buff, binary.LittleEndian, uint64(newBucketAddress))
	if err != nil {
		return err
	}

	intByteArray = buff.Bytes()
	_, err = indf.RWMap.WriteAt(intByteArray, int64(bucketAddress))
	if err != nil {
		return err
	}

	return nil
}

func (indf *IndexFile) DeleteID(value string, id int64) error {
	valueHash := sdbmHash([]byte(value))
	mainBucketNumber, err := firstFourDigits(valueHash)
	if err != nil {
		return err
	}
	bucketAddress := 8 + mainBucketNumber*BucketSize
	for {
		for i := 0; i < 40; i++ {
			keyBytes := make([]byte, 8)
			_, err := indf.RWMap.ReadAt(keyBytes, int64(bucketAddress)+int64(9+(1+16)*i))
			if err != nil {
				return err
			}
			//reached the end of entries
			if binary.LittleEndian.Uint64(keyBytes) == 0 {
				return errors.New("index not found")
			}

			presenceByte := indf.RWMap.At(int(bucketAddress) + 8)
			if presenceByte == byte(0) {
				continue
			}

			if binary.LittleEndian.Uint64(keyBytes) == valueHash {
				deleteFlagByte := []byte{byte(0)}
				_, err := indf.RWMap.WriteAt(deleteFlagByte, int64(bucketAddress)+8)
				if err != nil {
					return err
				}
				return nil
			}
		}
		//checking for a new bucket
		newBucketAddressBytes := make([]byte, 8)
		_, err := indf.RWMap.ReadAt(newBucketAddressBytes, int64(bucketAddress))
		if err != nil {
			return err
		}
		if binary.LittleEndian.Uint64(newBucketAddressBytes) == 0 {
			break
		}
		bucketAddress = binary.LittleEndian.Uint64(newBucketAddressBytes)
	}
	return errors.New("index not found")
}
