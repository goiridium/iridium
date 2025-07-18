package context

import "net/http"

type FieldContext[M any] struct {
	Set       func(target string, value interface{})
	Get       func() interface{}
	Request   *http.Request
	Model     M
	operation string
}

type TableFieldContext[M any] struct {
}
