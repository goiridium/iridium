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

func GetFormParams(w http.ResponseWriter, r *http.Request) map[string]string {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return make(map[string]string)
	}

	// Convert to map[string]string (take only first value)
	paramMap := make(map[string]string)
	for key, values := range r.PostForm {
		if len(values) > 0 {
			value := values[0]
			if value == "" || value == "null" {
				continue
			}
			paramMap[key] = value
			paramMap[key] = values[0]
		}
	}
	return paramMap
}
