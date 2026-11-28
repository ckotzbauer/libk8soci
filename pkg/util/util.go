package util

import "strings"

// Unescape removes backslashes and double-quotes from strings
func Unescape(s string) string {
	s = strings.ReplaceAll(s, "\\", "")
	s = strings.ReplaceAll(s, "\"", "")
	return s
}

// SanitizeImageRef lowercases an image reference unless it already contains a colon
func SanitizeImageRef(s string) string {
	if strings.Contains(s, ":") {
		return s
	}
	return strings.ToLower(s)
}
