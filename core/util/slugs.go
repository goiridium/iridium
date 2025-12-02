package util

import "strings"

func AddForwardSlash(s string) string {
	if !strings.HasPrefix(s, "/") && s != "" {
		return "/" + s
	}
	return s
}
