package context

import "net/http"

type ActionContext struct {
	Context
}

func NewActionContext(request *http.Request, writer http.ResponseWriter) *ActionContext {
	return &ActionContext{
		Context: NewContext(request, writer),
	}
}

type RecordActionContext[T any] struct {
	Context
	Record *T
}

func (a *RecordActionContext[T]) GetRecord() *T {
	return a.Record
}

func NewRecordActionContext[T any](request *http.Request, writer http.ResponseWriter) *RecordActionContext[T] {
	var zero T
	return &RecordActionContext[T]{
		Context: NewContext(request, writer),
		Record:  &zero,
	}
}
