package context

import "net/http"

type TableCellContext[M any] struct {
	request *http.Request
	writer  http.ResponseWriter
	Model   M
}
