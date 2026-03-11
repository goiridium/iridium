package helpers

import (
	"net/http"
	"strings"
)

func WrapFilterName(name string) string {
	return "filter[" + name + "]"
}

func UnWrapFilterName(name string) (string, bool) {
	if len(name) < len("filter[")+1 {
		return "", false
	}
	return name[len("filter[") : len(name)-1], true
}

func WrapSortName(name string) string {
	return "sort[" + name + "]"
}

func UnWrapSortName(name string) (string, bool) {
	if len(name) < len("sort[")+1 {
		return "", false
	}
	return name[len("sort[") : len(name)-1], true
}

// GetFirstSegment get the first segment of url to match the panel requested.
func GetFirstSegment(r *http.Request) string {
	segments := strings.Split(strings.Trim(r.Pattern, "/"), "/")
	if len(segments) > 0 {
		return segments[0]
	}
	return ""
}
