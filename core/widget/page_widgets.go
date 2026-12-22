package widget

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"

	"github.com/a-h/templ"
	"github.com/gorilla/sessions"

	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/logger"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
)

// ResolveForPage resolves a page's widgets for the request r, in their order
// on the page. One hidden from the request is left out before its content (a
// table's rows, a form's record) is loaded.
//
// A widget answers for its own failures. When a callback of its returns an
// error or panics, as it resolves or later as it renders, the error is
// reported as a failed request's is (config ErrorReporter), and the widget's
// place on the page shows the inline rendering error; the rest of the page is
// shown as ever. A widget is left out instead when showing that would tell a
// user about one they aren't meant to see: the callback that failed decides
// whether it is hidden, or its error declares 401 or 403.
//
// The error is that of a request which ended before its widgets were
// resolved: its client left, or its time ran out.
func ResolveForPage(w http.ResponseWriter, r *http.Request, widgets []IWidgetResolvable) ([]IWidgetConcrete, error) {
	resolved := make([]IWidgetConcrete, 0, len(widgets))
	// The widgets share the request's cookie sessions, and what the first to
	// read its body made of it, though each has its own copy of the request.
	sessions.GetRegistry(r)
	for _, wid := range widgets {
		if r.Context().Err() != nil {
			break
		}
		// A callback of the page itself failed it: its widgets won't be shown.
		if callbackerr.Failed(r.Context()) {
			return nil, nil
		}
		place := &pageWidget{widget: wid, page: r, request: callbackerr.Part(r)}
		if concrete := place.resolve(w); concrete != nil {
			resolved = append(resolved, concrete)
		}
		r.Form, r.PostForm, r.MultipartForm = place.request.Form, place.request.PostForm, place.request.MultipartForm
	}
	return resolved, r.Context().Err()
}

// pageWidget is a widget in its place on a page, for one request.
type pageWidget struct {
	widget IWidgetResolvable
	// page is the page's request, and request the widget's own, which records
	// its failures apart (callbackerr.Part).
	page, request *http.Request
}

// resolve returns the widget resolved, an unavailable one in its place when it
// failed, or nil to leave it out.
func (p *pageWidget) resolve(w http.ResponseWriter) IWidgetConcrete {
	var concrete IWidgetConcrete
	visible := false
	before := w.Header().Clone()
	err := p.attempt(func() error {
		if hideable, ok := p.widget.(hiddenForRequest); ok && hideable.HiddenFor(w, p.request) {
			return nil
		}
		visible = true
		concrete = p.widget.ResolveViaRequest(p.request, w)
		return nil
	})
	if err != nil {
		// What the widget asked of the browser (a redirect, a toast) goes with
		// it, as a failed page's does, and what was there before stays.
		header := w.Header()
		coreNet.DropHandlerHeaders(header)
		for key, values := range before {
			if _, kept := header[key]; !kept {
				header[key] = values
			}
		}
		p.report(err)
	}
	if !visible || forbidden(err) {
		return nil
	}
	if err != nil || isNil(concrete) {
		return p.unavailable(concrete)
	}
	if hidden, ok := concrete.(interface{ IsHidden() bool }); ok && hidden.IsHidden() {
		return nil
	}
	return &placedWidget{IWidgetConcrete: concrete, place: p}
}

// attempt runs fn, part of the widget's work, and returns what failed: the
// first error a callback returned, a panic, or fn's own error.
func (p *pageWidget) attempt(fn func() error) (err error) {
	defer func() {
		if value := recover(); value != nil {
			if value == http.ErrAbortHandler {
				panic(value)
			}
			// A callback's error leaves a zero value, which the code after it
			// may panic on: keep both.
			err = errors.Join(callbackerr.Err(p.request.Context()), &report.Panic{Value: value, Stack: debug.Stack()})
		}
	}()
	err = fn()
	if failed := callbackerr.Err(p.request.Context()); failed != nil {
		return failed
	}
	return err
}

// report reports err, which the widget failed with, unless it failed because
// the page's browser is gone.
func (p *pageWidget) report(err error) {
	what := fmt.Sprintf("widget %q", p.widget.GetSlug())
	if report.Cancelled(p.page) {
		logger.Debug("%s was cut short, as its page's request was cancelled: %v", what, err)
		return
	}
	report.Failed(p.page, what, err)
}

// forbidden reports whether err declares that the user may not see what
// failed with it.
func forbidden(err error) bool {
	if err == nil {
		return false
	}
	status := report.Status(err)
	return status == http.StatusUnauthorized || status == http.StatusForbidden
}

// placedWidget is a widget a page resolved, which also answers for what fails
// as it renders: a form field's LabelFn, say, is called then.
type placedWidget struct {
	IWidgetConcrete
	place *pageWidget
}

func (w *placedWidget) Component() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, out io.Writer) error {
		err := w.place.attempt(func() error {
			return callbackerr.Render(callbackerr.Within(ctx, w.place.request.Context()), out, w.IWidgetConcrete.Component())
		})
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		w.place.report(err)
		if forbidden(err) {
			return nil
		}
		return w.place.unavailable(w.IWidgetConcrete).Component().Render(ctx, out)
	})
}
