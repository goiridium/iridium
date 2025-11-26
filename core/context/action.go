package context

import (
	"net/http"

	"github.com/iridiumgo/iridium/core"
)

type ActionContext struct {
	Context
}

func NewActionContext(request *http.Request, writer http.ResponseWriter) *ActionContext {
	return &ActionContext{
		Context: NewContext(request, writer),
	}
}

type RecordActionContext[T core.Model] struct {
	Context
	Record *T
}

func (a *RecordActionContext[T]) GetRecord() *T {
	return a.Record
}

func NewRecordActionContext[T core.Model](request *http.Request, writer http.ResponseWriter) *RecordActionContext[T] {
	var zero T
	return &RecordActionContext[T]{
		Context: NewContext(request, writer),
		Record:  &zero,
	}
}
