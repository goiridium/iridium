package context

import "net/http"

type FieldContext struct {
	Set       func(target string, value interface{})
	Get       func() interface{}
	Request   *http.Request
	Model     interface{}
	operation string
}
