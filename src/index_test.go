// that's jsut a benchmark file
package src

import (
	"log"
	"math/rand"
	"os"
	"strings"
	"testing"
	"time"
)

func BenchmarkIndexSearch100kEntries(t *testing.B) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}

	testGroup := &Group{
		Name: "test",
		DB:   testDB,
	}
	err = testDB.CreateGroup(testGroup)
	if err != nil {
		t.Error(err)
	}
	testDB.Groups["test"] = testGroup
	_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "some_value", "field2": 1})
	if err != nil {
		t.Error(err)
	}
	err = testDB.Groups["test"].CreateIndex("field1")
	if err != nil {
		t.Error(err)
	}
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < 100000; i++ {
		testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": strings.Repeat("some_value", rand.Intn(20)+1), "field2": rand.Intn(5)}) //nolint
	}

	timeStart := time.Now().UnixMilli()
	t.ResetTimer()
	t.Run("100kEntries", func(t *testing.B) {
		_, err = testDB.Groups["test"].ReadEntries(map[string]interface{}{"field1": "some_valuesome_valuesome_value"})
		if err != nil {
			t.Error(err)
		}
	})
	log.Printf("BenchmarkIndexSearch100kEntries total time: %dms\n\n", time.Now().UnixMilli()-timeStart)
}

func BenchmarkNonIndexSearch100kEntries(t *testing.B) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}

	testGroup := &Group{
		Name: "test",
		DB:   testDB,
	}
	err = testDB.CreateGroup(testGroup)
	if err != nil {
		t.Error(err)
	}
	testDB.Groups["test"] = testGroup
	_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "some_value", "field2": 1})
	if err != nil {
		t.Error(err)
	}
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < 100000; i++ {
		testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": strings.Repeat("some_value", rand.Intn(20)+1), "field2": rand.Intn(5)}) //nolint
	}

	timeStart := time.Now().UnixMilli()
	t.ResetTimer()
	t.Run("100kEntries", func(t *testing.B) {
		_, err = testDB.Groups["test"].ReadEntries(map[string]interface{}{"field1": "some_valuesome_valuesome_value"})
		if err != nil {
			t.Error(err)
		}
	})
	log.Printf("BenchmarkNonIndexSearch100kEntries total time: %dms\n\n", time.Now().UnixMilli()-timeStart)
}

func BenchmarkIndexSearch200kEntries(t *testing.B) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}

	testGroup := &Group{
		Name: "test",
		DB:   testDB,
	}
	err = testDB.CreateGroup(testGroup)
	if err != nil {
		t.Error(err)
	}
	testDB.Groups["test"] = testGroup
	_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "some_value", "field2": 1})
	if err != nil {
		t.Error(err)
	}
	err = testDB.Groups["test"].CreateIndex("field1")
	if err != nil {
		t.Error(err)
	}
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < 200000; i++ {
		testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": strings.Repeat("some_value", rand.Intn(40)+1), "field2": rand.Intn(5)}) //nolint
	}

	timeStart := time.Now().UnixMilli()
	t.ResetTimer()
	t.Run("200kEntries", func(t *testing.B) {
		_, err = testDB.Groups["test"].ReadEntries(map[string]interface{}{"field1": "some_valuesome_valuesome_value"})
		if err != nil {
			t.Error(err)
		}
	})
	log.Printf("BenchmarkIndexSearch200kEntries total time: %dms\n\n", time.Now().UnixMilli()-timeStart)
}

func BenchmarkNonIndexSearch200kEntries(t *testing.B) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}

	testGroup := &Group{
		Name: "test",
		DB:   testDB,
	}
	err = testDB.CreateGroup(testGroup)
	if err != nil {
		t.Error(err)
	}
	testDB.Groups["test"] = testGroup
	_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "some_value", "field2": 1})
	if err != nil {
		t.Error(err)
	}
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < 200000; i++ {
		testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": strings.Repeat("some_value", rand.Intn(40)+1), "field2": rand.Intn(5)}) //nolint
	}

	timeStart := time.Now().UnixMilli()
	t.ResetTimer()
	t.Run("200kEntries", func(t *testing.B) {
		_, err = testDB.Groups["test"].ReadEntries(map[string]interface{}{"field1": "some_valuesome_valuesome_value"})
		if err != nil {
			t.Error(err)
		}
	})
	log.Printf("BenchmarkNonIndexSearch200kEntries total time: %dms\n\n", time.Now().UnixMilli()-timeStart)
}

func BenchmarkIndexSearch500kEntries(t *testing.B) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}

	testGroup := &Group{
		Name: "test",
		DB:   testDB,
	}
	err = testDB.CreateGroup(testGroup)
	if err != nil {
		t.Error(err)
	}
	testDB.Groups["test"] = testGroup
	_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "some_value", "field2": 1})
	if err != nil {
		t.Error(err)
	}
	err = testDB.Groups["test"].CreateIndex("field1")
	if err != nil {
		t.Error(err)
	}
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < 500000; i++ {
		testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": strings.Repeat("some_value", rand.Intn(100)+1), "field2": rand.Intn(5)}) //nolint
	}

	timeStart := time.Now().UnixMilli()
	t.ResetTimer()
	t.Run("500kEntries", func(t *testing.B) {
		_, err = testDB.Groups["test"].ReadEntries(map[string]interface{}{"field1": "some_valuesome_valuesome_value"})
		if err != nil {
			t.Error(err)
		}
	})
	log.Printf("BenchmarkIndexSearch500kEntries total time: %dms\n\n", time.Now().UnixMilli()-timeStart)
}

func BenchmarkNonIndexSearch500kEntries(t *testing.B) {
	os.RemoveAll(mainDBName)
	defer os.RemoveAll(mainDBName)
	//create fake db
	testDB, err := CreateFakeDB()
	if err != nil {
		panic(err)
	}

	testGroup := &Group{
		Name: "test",
		DB:   testDB,
	}
	err = testDB.CreateGroup(testGroup)
	if err != nil {
		t.Error(err)
	}
	testDB.Groups["test"] = testGroup
	_, err = testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": "some_value", "field2": 1})
	if err != nil {
		t.Error(err)
	}
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < 500000; i++ {
		testDB.Groups["test"].InsertEntry(map[string]interface{}{"field1": strings.Repeat("some_value", rand.Intn(10)+1), "field2": rand.Intn(5)}) //nolint
	}

	timeStart := time.Now().UnixMilli()
	t.ResetTimer()
	t.Run("500kEntries", func(t *testing.B) {
		_, err = testDB.Groups["test"].ReadEntries(map[string]interface{}{"field1": "some_valuesome_valuesome_value"})
		if err != nil {
			t.Error(err)
		}
	})
	log.Printf("BenchmarkNonIndexSearch500kEntries total time: %dms\n\n", time.Now().UnixMilli()-timeStart)
}
