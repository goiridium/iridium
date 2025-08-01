package context

import "net/http"

type FieldContext[M any] struct {
	Set       func(target string, value string)
	Get       func(path string) any
	Writer    http.ResponseWriter
	Request   *http.Request
	Model     M
	operation string
}
