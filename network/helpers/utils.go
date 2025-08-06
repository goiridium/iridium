package helpers

import (
	"net/http"
	"strings"
)

func WrapFilterName(name string) string {
	return "filter[" + name + "]"
}

func UnWrapFilterName(name string) string {
	return name[len("filter[") : len(name)-1]
}

func WrapSortName(name string) string {
	return "sort[" + name + "]"
}

func UnWrapSortName(name string) string {
	return name[len("sort[") : len(name)-1]
}

// GetFirstSegment Get the first segment of url to match the panel requested.
func GetFirstSegment(r *http.Request) string {
	segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(segments) > 0 {
		return segments[0]
	}
	return ""
}
