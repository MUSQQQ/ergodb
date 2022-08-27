package utils

import (
	"errors"
	"reflect"
	"strconv"
)

func GetArraysIntersection(a, b []int) []int {
	hashTable := make(map[int]bool, 0)
	for _, elem := range a {
		hashTable[elem] = true
	}

	result := make([]int, 0)
	for _, elem := range b {
		if _, exists := hashTable[elem]; exists {
			result = append(result, elem)
		}
	}
	return result
}

func InterfaceToString(val interface{}) (string, error) {
	if val == nil {
		return "", nil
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
