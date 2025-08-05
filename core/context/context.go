package context

import "net/http"

type Context struct {
	Request *http.Request
	Writer  http.ResponseWriter
}

func NewContext(request *http.Request, writer http.ResponseWriter) Context {
	return Context{
		Request: request,
		Writer:  writer,
	}
}

func (a *Context) GetRequest() *http.Request {
	return a.Request
}

func (a *Context) GetWriter() http.ResponseWriter {
	return a.Writer
}

func (a *Context) HXRedirect(url string) {
	a.Writer.Header().Set("HX-Redirect", url)
}
