package context

import (
	"encoding/json"
	"net/http"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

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

func (a *Context) GetPanelPath() string {
	panelPrefix := a.Request.Context().Value(ctxkeys.PanelPath)
	if panelPrefix == nil {
		return ""
	}
	return panelPrefix.(string)
}

func (a *Context) HXRedirect(url string) {
	data := struct {
		Path   string `json:"path"`
		Target string `json:"target"`
		Swap   string `json:"swap"`
	}{
		Path:   url,
		Target: "#content",
		Swap:   "innerHTML",
	}
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		panic(err)
	}
	a.Writer.Header().Set("HX-Location", string(jsonData))
}
