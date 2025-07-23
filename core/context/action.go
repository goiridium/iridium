package context

import "net/http"

type ActionContext struct {
	Request *http.Request
	Writer  http.ResponseWriter
	// Session *SessionData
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
