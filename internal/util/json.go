package util

import (
	"encoding/json"
	"reflect"
	"strings"
)

func MatchJson(jsonStr1, jsonStr2 string, matchExact bool) (bool, error) {
	var data1, data2 interface{}

	decoder1 := json.NewDecoder(strings.NewReader(jsonStr1))
	if matchExact {
		decoder1.UseNumber()
	}
	if err := decoder1.Decode(&data1); err != nil {
		return false, err
	}

	decoder2 := json.NewDecoder(strings.NewReader(jsonStr2))
	if matchExact {
		decoder2.UseNumber()
	}
	if err := decoder2.Decode(&data2); err != nil {
		return false, err
	}

	if matchExact {
		return reflect.DeepEqual(data1, data2), nil
	}
	return isSubset(data1, data2), nil
}

// isSubset recursively checks if a is a subset of b.
func isSubset(a, b interface{}) bool {
	// Same type and value? (handles nil, bool, number, string)
	if reflect.TypeOf(a) != reflect.TypeOf(b) {
		return false
	}

	switch aVal := a.(type) {
	case map[string]interface{}:
		bVal, ok := b.(map[string]interface{})
		if !ok {
			return false
		}
		// Every key in a must exist in b and values must be equal
		for key, aValue := range aVal {
			bValue, exists := bVal[key]
			if !exists || !isSubset(aValue, bValue) {
				return false
			}
		}
		return true

	case []interface{}:
		bVal, ok := b.([]interface{})
		if !ok || len(aVal) != len(bVal) {
			return false
		}
		for i := range aVal {
			if !isSubset(aVal[i], bVal[i]) {
				return false
			}
		}
		return true

	default:
		// Primitive types: int, float, string, bool, nil
		return reflect.DeepEqual(a, b)
	}
}

func IsValidJson(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	return json.Valid([]byte(s))
}
