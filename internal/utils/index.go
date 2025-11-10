package utils

import "strings"

func ValidateString(s string) bool {
	return len(strings.TrimSpace(s)) > 0
}
