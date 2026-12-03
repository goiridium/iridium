package ctxaction

import (
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
)

type Action struct {
	ctxbase.Context
}

func NewActionContext(request *http.Request, writer http.ResponseWriter) *Action {
	return &Action{
		Context: ctxbase.NewContext(request, writer),
	}
}

type RecordActionContext[T core.Model] struct {
	ctxbase.Context
	Record *T
}

func (a *RecordActionContext[T]) GetRecord() *T {
	return a.Record
}

func NewRecordActionContext[T core.Model](request *http.Request, writer http.ResponseWriter) *RecordActionContext[T] {
	return &RecordActionContext[T]{
		Context: ctxbase.NewContext(request, writer),
		Record:  nil,
	}
}
