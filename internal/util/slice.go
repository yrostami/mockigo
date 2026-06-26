package util

// Contains checks if a value exists in a slice.
// Returns true if found, false otherwise.
func Contains[T comparable](slice []T, target T) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}
