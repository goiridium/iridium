package widget

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"
	"slices"
	"sync"

	"github.com/a-h/templ"
	"github.com/gorilla/sessions"

	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/view/utils"
)

// widgetsAtOnce is how many of a page's widgets resolve at the same time: all
// of a usual dashboard's, without a long page taking the app's whole pool of
// database connections.
const widgetsAtOnce = 8

// ResolveForPage resolves the widgets of a page, those in its header and those
// in its footer, for the request r, and returns them in their order on the
// page. One hidden from the request is left out before its content (a table's
// rows, a form's record) is loaded.
//
// The widgets resolve at the same time, so a page takes as long as its slowest
// widget, not as all of them. Each has a request of its own, whose cookie
// sessions are its own too, and a response of its own, which joins the page's
// in the widgets' order once all have resolved. What else a request carries, a
// database transaction in its context say, their callbacks share: with
// oneAtATime they resolve in turn, each seeing what the one before it did to
// the request and the response. So do the widgets of a request with a body,
// which can be read only once.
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
func ResolveForPage(w http.ResponseWriter, r *http.Request, oneAtATime bool, header, footer []IWidgetResolvable) (headerWidgets, footerWidgets []IWidgetConcrete, err error) {
	// A callback of the page itself failed it: its widgets won't be shown.
	if callbackerr.Failed(r.Context()) {
		return nil, nil, nil
	}
	widgets := slices.Concat(header, footer)
	var places []*pageWidget
	if oneAtATime || len(widgets) < 2 || hasBody(r) {
		places = resolveInTurn(w, r, widgets)
	} else {
		places = resolveTogether(w, r, widgets)
	}
	if err := r.Context().Err(); err != nil {
		return nil, nil, err
	}
	for i, place := range places {
		if place.placed == nil {
			continue
		}
		if i < len(header) {
			headerWidgets = append(headerWidgets, place.placed)
		} else {
			footerWidgets = append(footerWidgets, place.placed)
		}
	}
	return headerWidgets, footerWidgets, nil
}

// resolveInTurn resolves widgets one after another, until r ends.
func resolveInTurn(w http.ResponseWriter, r *http.Request, widgets []IWidgetResolvable) []*pageWidget {
	places := make([]*pageWidget, 0, len(widgets))
	// They share the request's cookie sessions, and what the first to read its
	// body made of it, though each has its own copy of the request.
	sessions.GetRegistry(r)
	for _, wid := range widgets {
		if r.Context().Err() != nil {
			break
		}
		place := newPageWidget(w, r, r, wid)
		place.resolve()
		place.settle()
		r.Form, r.PostForm, r.MultipartForm = place.request.Form, place.request.PostForm, place.request.MultipartForm
		places = append(places, place)
	}
	return places
}

// resolveTogether resolves widgets at the same time, up to widgetsAtOnce of
// them, until r ends. It returns once every one it began is done: none may use
// the request after the page has answered it.
func resolveTogether(w http.ResponseWriter, r *http.Request, widgets []IWidgetResolvable) []*pageWidget {
	own := ctxbase.OwnRequests(w, r)
	places := make([]*pageWidget, len(widgets))
	for i, wid := range widgets {
		places[i] = newPageWidget(w, r, own(), wid)
	}
	begun := 0
	slots := make(chan struct{}, widgetsAtOnce)
	var running sync.WaitGroup
	for _, place := range places {
		slots <- struct{}{}
		if r.Context().Err() != nil {
			break
		}
		begun++
		running.Go(func() {
			defer func() { <-slots }()
			place.resolve()
		})
	}
	running.Wait()
	for _, place := range places[:begun] {
		place.settle()
	}
	return places[:begun]
}

func hasBody(r *http.Request) bool { return r.Body != nil && r.Body != http.NoBody }

// pageWidget is a widget in its place on a page, for one request.
type pageWidget struct {
	widget IWidgetResolvable
	// page is the page's request, and request the widget's own, which records
	// its failures apart (callbackerr.Part).
	page, request *http.Request
	response      *widgetResponse

	// What resolve left for settle: the widget, unless it is hidden, and what
	// failed.
	concrete IWidgetConcrete
	hidden   bool
	err      error
	// aborted is set by a callback that aborted the response, with
	// panic(http.ErrAbortHandler).
	aborted bool
	// placed is what the page shows, nil for nothing.
	placed IWidgetConcrete
}

func newPageWidget(w http.ResponseWriter, page, request *http.Request, wid IWidgetResolvable) *pageWidget {
	return &pageWidget{widget: wid, page: page, request: callbackerr.Part(request), response: newWidgetResponse(w)}
}

// resolve resolves the widget. It may run beside the page's other widgets, on
// a goroutine of its own, where a panic would end the process: everything it
// does is inside attempt, and the rest is settle's.
func (p *pageWidget) resolve() {
	// Until its HiddenFn has said otherwise.
	p.hidden = true
	// Unless attempt returns: a callback may end the goroutine it runs on
	// (runtime.Goexit), as a test's FailNow does.
	p.err = errGoroutineEnded
	p.err = p.attempt(func() error {
		if hideable, ok := p.widget.(hiddenForRequest); ok && hideable.HiddenFor(p.response, p.request) {
			return nil
		}
		p.hidden = false
		p.concrete = p.widget.ResolveViaRequest(p.request, p.response)
		return nil
	})
}

// settle puts the resolved widget on the page, on the page's own goroutine:
// its response joins the page's, a failure is reported, and placed is set to
// the widget, to an unavailable one in the place of one that failed, or to nil
// to leave it out.
func (p *pageWidget) settle() {
	if p.aborted {
		panic(http.ErrAbortHandler)
	}
	if p.err != nil {
		p.response.drop()
		p.report(p.err)
	} else {
		p.response.join()
	}
	if p.hidden || forbidden(p.err) {
		return
	}
	if p.err != nil || isNil(p.concrete) {
		p.placed = p.unavailable(p.concrete)
		return
	}
	if hidden, ok := p.concrete.(interface{ IsHidden() bool }); ok && hidden.IsHidden() {
		return
	}
	p.placed = &placedWidget{IWidgetConcrete: p.concrete, place: p}
}

var errGoroutineEnded = errors.New("a callback ended its goroutine")

// attempt runs fn, part of the widget's work, and returns what failed: the
// first error a callback returned, a panic, or fn's own error.
func (p *pageWidget) attempt(fn func() error) (err error) {
	defer func() {
		switch value := recover(); value {
		case nil:
		case http.ErrAbortHandler:
			p.aborted, err = true, http.ErrAbortHandler
		default:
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

// frame puts what the widget's place shows in the element that ctx.RefreshWidget
// renders again.
func (p *pageWidget) frame(content templ.Component) templ.Component {
	slug := p.widget.GetSlug()
	url, err := routes.Resolve(slug+refreshRoute, p.page)
	if err != nil {
		// A page that renders a widget its route has no values for.
		logger.Error("widget %q can't be refreshed on its own: %v", slug, err)
		return content
	}
	return templ.ComponentFunc(func(ctx context.Context, out io.Writer) error {
		panelPath, _ := ctx.Value(ctxkeys.PanelPath).(string)
		return utils.WidgetPlace(slug, panelPath+url).Render(templ.WithChildren(ctx, content), out)
	})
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
			return callbackerr.Render(callbackerr.Within(ctx, w.place.request.Context()), out, w.place.frame(w.IWidgetConcrete.Component()))
		})
		if err == nil {
			return nil
		}
		if w.place.aborted {
			panic(http.ErrAbortHandler)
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
