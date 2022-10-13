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
		var err error
		entryValueStringified := "null"
		value, exists := entry[k]
		if exists {
			entryValueStringified, err = InterfaceToString(value)
			if err != nil {
				return false
			}
		}

		if v != nil && reflect.TypeOf(v).Kind() == reflect.Map {
			var valuesSlice []interface{}
			var signsSlice []interface{}
			if reflect.TypeOf(v.(map[string]interface{})["value"]).Kind() == reflect.Slice {
				valuesSlice = v.(map[string]interface{})["value"].([]interface{})
				signsSlice = v.(map[string]interface{})["sign"].([]interface{})
			} else {
				valuesSlice = []interface{}{v.(map[string]interface{})["value"]}
				signsSlice = []interface{}{v.(map[string]interface{})["sign"]}
			}
			if len(valuesSlice) != len(signsSlice) {
				return false
			}

			//depending if the user uses 'OR' or 'AND' this counter keeps track how many times entry has been accepted
			//and after looop ends its decided based on it whether the entry should be returned
			keepCounter := 0
			for i := range valuesSlice {
				valueStringified, err := InterfaceToString(valuesSlice[i])
				if err != nil {
					return false
				}
				signStringified, err := InterfaceToString(signsSlice[i])
				if err != nil {
					return false
				}
				isToKeep, err := IsEntryToKeep(entryValueStringified, valueStringified, signStringified)
				if err != nil {
					return false
				}
				if isToKeep {
					keepCounter++
				}
			}
			if logic, exists := v.(map[string]interface{})["logic"]; exists {
				logicStringified, err := InterfaceToString(logic)
				if err != nil {
					return false
				}
				if strings.ToLower(logicStringified) == "or" {
					if keepCounter == 0 {
						return false
					}
					continue
				}
			}
			if keepCounter != len(valuesSlice) {
				return false
			}
			continue
		}
		if !exists {
			value = nil
		}
		if value != v {
			return false
		}
	}
	return true
}

//method used in richer filtering of indexed fields
func IsEntryToKeep(entryValue, value, sign string) (bool, error) {
	switch sign {
	case "=":
		return entryValue == value, nil
	case "!":
		return entryValue != value, nil
	case "<":
		return entryValue < value, nil
	case ">":
		return entryValue > value, nil
	case "<=":
		return entryValue <= value, nil
	case ">=":
		return entryValue >= value, nil
	case "%=":
		if len(entryValue) >= len(value) {
			return entryValue[len(entryValue)-len(value):] == value, nil
		} else {
			return false, nil
		}
	case "=%":
		if len(entryValue) >= len(value) {
			return entryValue[:len(value)] == value, nil
		} else {
			return false, nil
		}
	case "%=%":
		return strings.Contains(entryValue, value), nil
	default:
		return false, errors.New("wrong comparator")

	}
}

func InterfaceToSchema(v interface{}) string {
	switch reflect.TypeOf(v).Kind() {
	case reflect.String:
		return "string"
	case reflect.Float64:
		return "number"
	case reflect.Map:
		return "object"
	case reflect.Slice:
		return "array"
	case reflect.Bool:
		return "boolean"
	default:
		return "null"
	}
}

func IsInterfaceFloat(v interface{}) bool {
	return reflect.TypeOf(v).Kind() == reflect.Float64
}

func IsInterfaceString(v interface{}) bool {
	return reflect.TypeOf(v).Kind() == reflect.String
}

func IsInterfaceMap(v interface{}) bool {
	return reflect.TypeOf(v).Kind() == reflect.Map
}

func IsInterfaceArray(v interface{}) bool {
	return reflect.TypeOf(v).Kind() == reflect.Array
}
