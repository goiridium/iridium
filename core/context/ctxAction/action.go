package ctxAction

import (
	"net/http"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type Action struct {
	context.Context
}

func NewActionContext(request *http.Request, writer http.ResponseWriter) *Action {
	return &Action{
		Context: context.NewContext(request, writer),
	}
}

type RecordActionContext[T core.Model] struct {
	context.Context
	Record *T
}

func (a *RecordActionContext[T]) GetRecord() *T {
	return a.Record
}

func NewRecordActionContext[T core.Model](request *http.Request, writer http.ResponseWriter) *RecordActionContext[T] {
	return &RecordActionContext[T]{
		Context: context.NewContext(request, writer),
		Record:  nil,
	}
}
