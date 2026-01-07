// Package utils is for helpful types and functions
package utils

import "strings"

// String is for any useful string operations

func IsEmptyString(s string) bool {
	return strings.TrimSpace(s) == ""
}
