package util

import "strings"

// Unescape removes backslashes and double-quotes from strings
func Unescape(s string) string {
	s = strings.ReplaceAll(s, "\\", "")
	s = strings.ReplaceAll(s, "\"", "")
	return s
}

// NormalizeImage trims whitespace and lowercases the tag part of a container image reference.
func NormalizeImage(s string) string {
	s = strings.TrimSpace(s)

	// Only consider the segment after the last "/" so registry ports (host:port) are untouched.
	last := s
	if i := strings.LastIndex(s, "/"); i != -1 {
		last = s[i:]
	}

	if j := strings.LastIndex(last, ":"); j != -1 {
		idx := len(s) - len(last) + j
		s = s[:idx] + strings.ToLower(s[idx:])
	}

	return s
}
