package context

import "net/http"

type ActionContext struct {
	Request *http.Request
	Writer  http.ResponseWriter
	// Session *SessionData
}

func NewActionContext(request *http.Request, writer http.ResponseWriter) *ActionContext {
	return &ActionContext{
		Request: request,
		Writer:  writer,
	}
}

func (ac *ActionContext) Resolve() T {
	return *ac
}

func (a *ActionContext) GetRequest() *http.Request {
	return a.Request
}

func (a *ActionContext) GetWriter() http.ResponseWriter {
	return a.Writer
}

func (a *ActionContext) HXRedirect(url string) {
	a.Writer.Header().Set("HX-Redirect", url)
}

type RecordActionContext[T any] struct {
	ActionContext
	Record *T
}

func (a *RecordActionContext[T]) GetRecord() *T {
	return a.Record
}

func NewRecordActionContext[T any](request *http.Request, writer http.ResponseWriter) *RecordActionContext[T] {
	var zero T
	return &RecordActionContext[T]{
		ActionContext: *NewActionContext(request, writer),
		Record:        &zero,
	}
}
