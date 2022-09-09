package utils

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
)

//returns a new array consisting only of values that were present in both original arrays
func GetArraysIntersection(a, b []int64) []int64 {
	hashTable := make(map[int64]bool, 0)
	for _, elem := range a {
		hashTable[elem] = true
	}

	result := make([]int64, 0)
	for _, elem := range b {
		if _, exists := hashTable[elem]; exists {
			result = append(result, elem)
		}
	}
	return result
}

//checks what is the type of a field in accepted json object
//for strings, ints and bools it's possible to index them so the method
//converts them to strings
//in case of a null value the app still has to be able to index it
//because other entries can have normal values in this field
func InterfaceToString(val interface{}) (string, error) {
	if val == nil {
		return "null", nil
	}
	valType := reflect.TypeOf(val)
	switch valType.Kind() {
	case reflect.Float64:
		return strconv.FormatFloat(val.(float64), 'f', 0, 64), nil
	case reflect.String:
		return val.(string), nil
	case reflect.Bool:
		return strconv.FormatBool(val.(bool)), nil
	default:
		return "", errors.New("cannot perform search with given value type")
	}
}

//checks if app should return specific entry, based on received filters
func FilterMap(entry, filters map[string]interface{}) bool {
	for k, v := range filters {
		value, exists := entry[k]
		if !exists {
			return false
		}
		if value != v {
			return false
		}
	}
	return true
}

//method used in richer filtering of indexed fields
func IsEntryToKeep(fileName, value, sign string) (bool, error) {
	switch sign {
	case "=":
		return fileName == value, nil
	case "!":
		return fileName != value, nil
	case "<":
		return fileName < value, nil
	case ">":
		return fileName > value, nil
	case "<=":
		return fileName <= value, nil
	case ">=":
		return fileName >= value, nil
	case "%=":
		if len(fileName) >= len(value) {
			return fileName[len(fileName)-len(value):] == value, nil
		} else {
			return false, nil
		}
	case "=%":
		if len(fileName) >= len(value) {
			return fileName[:len(value)] == value, nil
		} else {
			return false, nil
		}
	case "%=%":
		return strings.Contains(fileName, value), nil
	default:
		return false, errors.New("wrong comparator")

	}
}

func IsEntryOkWithFilters(entry, filters map[string]interface{}) bool {
	for filterKey, filterValue := range filters {
		if entry[filterKey] != filterValue {
			return false
		}
	}
	return true
}
