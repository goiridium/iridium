package ctxAction

import (
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxBase"
)

type Action struct {
	ctxBase.Context
}

func NewActionContext(request *http.Request, writer http.ResponseWriter) *Action {
	return &Action{
		Context: ctxBase.NewContext(request, writer),
	}
}

type RecordActionContext[T core.Model] struct {
	ctxBase.Context
	Record *T
}

func (a *RecordActionContext[T]) GetRecord() *T {
	return a.Record
}

func NewRecordActionContext[T core.Model](request *http.Request, writer http.ResponseWriter) *RecordActionContext[T] {
	return &RecordActionContext[T]{
		Context: ctxBase.NewContext(request, writer),
		Record:  nil,
	}
}
