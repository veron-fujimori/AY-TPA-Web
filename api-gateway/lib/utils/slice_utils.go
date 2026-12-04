package utils

// StringInSlice checks if a string is present in a slice of strings
func StringInSlice(str string, list []string) bool {
	for _, v := range list {
		if v == str {
			return true
		}
	}
	return false
}
