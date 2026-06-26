package util

import "strings"

// checks the input string is blank or not
func IsBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}

// checks the input string has content or not
func IsNotBlank(s string) bool {
	return !IsBlank(s)
}
