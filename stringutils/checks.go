package stringutils

import "strings"

func IsEmpty(s string) bool {
	return s == Empty
}

func IsNotEmpty(s string) bool {
	return !IsEmpty(s)
}

func IsBlank(s string) bool {
	return IsEmpty(strings.TrimSpace(s))
}

func IsNotBlank(s string) bool {
	return !IsBlank(s)
}
