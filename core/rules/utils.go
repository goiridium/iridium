package rules

import (
	"strconv"
	"strings"
)

// GetDecimalPlaces returns the number of digits after the decimal point.
func GetDecimalPlaces(f float64) int {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	i := strings.Index(s, ".")
	if i == -1 {
		return 0
	}
	return len(s) - i - 1
}

func w(x string) []string {
	return []string{x}
}
