package context

import "net/http"

type CustomContext interface {
	GetWriter() http.ResponseWriter
	GetRequest() *http.Request
	GetPanelPath() string
}
type TypedCustomContext[T any] interface {
	CustomContext
	GetModel() *T
}
