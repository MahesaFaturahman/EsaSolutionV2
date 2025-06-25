package utils

import "strings"

// ToSnakeCase converts a string to snake_case.
func ToSnakeCase(s string) string {
	var result []string
	words := strings.Fields(s)
	for _, word := range words {
		result = append(result, strings.ToLower(word))
	}
	return strings.Join(result, "_")
}

// IsEmpty checks if a string is empty.
func IsEmpty(s string) bool {
	return len(strings.TrimSpace(s)) == 0
}

// Contains checks if a slice of strings contains a specific string.
func Contains(slice []string, item string) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}