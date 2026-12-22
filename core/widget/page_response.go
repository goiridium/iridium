package widget

import (
	"bytes"
	"net/http"
	"slices"
	"strings"

	"github.com/goiridium/iridium/core/context/ctxbase"
	coreNet "github.com/goiridium/iridium/core/net"
)

// widgetResponse is the response a widget writes to while its page resolves
// it. It starts with the page's headers so far and keeps what the widget's
// callbacks do (a toast, a cookie, a redirect) to itself, since a header map
// can't be written by two widgets at once, until it joins the page's response.
// From then on it is the page's, for the callbacks called as the page renders.
type widgetResponse struct {
	page http.ResponseWriter
	// before holds the headers it started with, and header those it has now.
	before, header http.Header
	status         int
	body           bytes.Buffer
	settled        bool
}

func newWidgetResponse(page http.ResponseWriter) *widgetResponse {
	return &widgetResponse{page: page, before: page.Header().Clone(), header: page.Header().Clone()}
}

func (w *widgetResponse) Header() http.Header {
	if w.settled {
		return w.page.Header()
	}
	return w.header
}

func (w *widgetResponse) WriteHeader(status int) {
	if w.settled {
		w.page.WriteHeader(status)
	} else if w.status == 0 {
		w.status = status
	}
}

func (w *widgetResponse) Write(data []byte) (int, error) {
	if w.settled {
		return w.page.Write(data)
	}
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(data)
}

// Unwrap gives an http.ResponseController the connection's response.
func (w *widgetResponse) Unwrap() http.ResponseWriter { return w.page }

// drop joins the page's response without what the widget, which failed, asked
// of the browser (a redirect, a client event): that goes with it, as it does
// with a request that failed.
func (w *widgetResponse) drop() {
	coreNet.DropHandlerHeaders(w.header)
	for name, values := range w.before {
		if _, kept := w.header[name]; !kept {
			w.header[name] = values
		}
	}
	w.status = 0
	w.join()
}

// join does to the page's response what the widget did to its own. Of two
// widgets that set the same header or cookie, the one later on the page wins;
// the client events of all of them are sent.
func (w *widgetResponse) join() {
	w.settled = true
	page := w.page.Header()
	for name, values := range w.header {
		before := w.before[name]
		switch {
		case slices.Equal(values, before):
		case name == "Set-Cookie":
			for _, cookie := range values {
				if !slices.Contains(before, cookie) {
					setCookie(page, cookie)
				}
			}
		case name == "Hx-Trigger":
			ctxbase.MergeTriggers(page, w.header)
		case len(before) > 0 && len(values) > len(before) && slices.Equal(values[:len(before)], before):
			page[name] = append(page[name], values[len(before):]...)
		default:
			page[name] = values
		}
	}
	for name := range w.before {
		if _, kept := w.header[name]; !kept {
			delete(page, name)
		}
	}
	if w.status != 0 {
		w.page.WriteHeader(w.status)
		_, _ = w.page.Write(w.body.Bytes())
	}
}

// setCookie adds cookie, a Set-Cookie line, to header in place of any for the
// same name: a browser sent two may keep either.
func setCookie(header http.Header, cookie string) {
	name, _, _ := strings.Cut(cookie, "=")
	header["Set-Cookie"] = append(slices.DeleteFunc(header["Set-Cookie"], func(line string) bool {
		return strings.HasPrefix(line, name+"=")
	}), cookie)
}
