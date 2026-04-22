package helpers

import (
	"net/http"
	"strings"
)

func WrapFilterName(name string) string {
	return "filter[" + name + "]"
}

func UnWrapFilterName(name string) (string, bool) {
	const prefix = "filter["
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, "]") {
		return "", false
	}
	return name[len(prefix) : len(name)-1], true
}

func WrapSortName(name string) string {
	return "sort[" + name + "]"
}

func UnWrapSortName(name string) (string, bool) {
	const prefix = "sort["
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, "]") {
		return "", false
	}
	return name[len(prefix) : len(name)-1], true
}

// GetFirstSegment get the first segment of url to match the panel requested.
func GetFirstSegment(r *http.Request) string {
	segments := strings.Split(strings.Trim(r.Pattern, "/"), "/")
	if len(segments) > 0 {
		return segments[0]
	}
	return ""
}
