package util

import "strings"

func CleanSlug(s string) string {
	s = strings.ReplaceAll(s, " ", "")
	if !strings.HasPrefix(s, "/") && s != "" {
		return "/" + s
	}
	return s
}
