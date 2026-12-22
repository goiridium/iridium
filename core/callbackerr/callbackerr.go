// Package callbackerr fails the request in which a builder callback returns
// an error: a field's LabelFn, a form's SubmitLabelFn, the callback of any
// XFn setter. A callback that fails leaves no value to show or act on. The
// code that resolved it records the error here and goes on with the value's
// zero, the callbacks after it are skipped, and the request's handler checks
// Err before it validates, acts or writes the response, and answers with the
// error instead: the generic error toast for an htmx request, the error page
// for a page load. A part of a page that answers for itself, as each of its
// widgets does, records its failures apart from the request's (Part), and the
// rest of the page is shown.
package callbackerr

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/a-h/templ"
)

type contextKey struct{}

// failure holds the first error a callback returned during a request, and
// whether code answering the request has taken it (Err).
type failure struct {
	// part is set in the record of a part of a page (Part).
	part  bool
	mu    sync.Mutex
	err   error
	taken bool
}

// Track returns ctx recording the errors of the callbacks resolved for it,
// or ctx itself when it records them already, so every part of a request
// shares one record.
func Track(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Value(contextKey{}).(*failure); ok {
		return ctx
	}
	return context.WithValue(ctx, contextKey{}, &failure{})
}

// Request returns r with its context recording callback errors (Track). An
// app's requests record them already (IridiumApp.Middleware); a handler that
// answers for its callbacks calls it too, for a request served another way.
func Request(r *http.Request) *http.Request {
	ctx := Track(r.Context())
	if ctx == r.Context() {
		return r
	}
	return r.WithContext(ctx)
}

// Part returns r for a part of a page that answers for its own failures, such
// as a widget: the callbacks resolved for it record their errors in a record
// of the part's own, so one that fails doesn't fail the page. The code
// showing the part checks Err for the returned request, and renders the part
// for its record (Within).
func Part(r *http.Request) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), contextKey{}, &failure{part: true}))
}

// Within returns ctx, which a part of a page is rendered with, recording
// callback errors where part does, the context of the request Part gave it.
func Within(ctx, part context.Context) context.Context {
	return context.WithValue(ctx, contextKey{}, from(part))
}

// FailPart records err as what fails the part of a page ctx belongs to
// (Part), as Record does for a callback's error. It reports whether it did,
// so that the caller handles the error itself when ctx belongs to no such
// part, or the error is a Halter.
func FailPart(ctx context.Context, err error) bool {
	f := from(ctx)
	if f == nil || !f.part || !Record(ctx, err) {
		return false
	}
	return Failed(ctx)
}

// Halter is implemented by an error that stops a request's work on purpose
// and has the request answered for it, such as the error a form's ctx.Halt
// returns. Record leaves such an error to the code that raised it.
type Halter interface {
	error
	Halts() bool
}

// Record keeps err as the error that fails ctx's request; the first a
// request records is the one it fails with. It reports whether err is taken
// care of: recorded, or a Halter. Without a request that records callback
// errors (Track) it is not, and the caller must not go on with the value the
// callback left: Fail panics then.
func Record(ctx context.Context, err error) bool {
	if err == nil {
		return true
	}
	var halter Halter
	if errors.As(err, &halter) && halter.Halts() {
		return true
	}
	f := from(ctx)
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err == nil {
		f.err = err
	}
	return true
}

// Fail records err (Record), and panics when nothing records it: with no
// request to fail, the zero value the callback left would be shown or acted
// on. Recovery answers the panic with a server error.
func Fail(ctx context.Context, err error) {
	if !Record(ctx, err) {
		panic(fmt.Errorf("a callback failed with no request recording callback errors (callbackerr.Track): %w", err))
	}
}

// Failed reports whether a callback has failed ctx's request, so the code
// resolving callbacks can skip the rest: nothing they return would be shown
// or acted on.
func Failed(ctx context.Context) bool {
	f := from(ctx)
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.err != nil
}

// Err returns the error that fails ctx's request, or nil. The code that
// answers the request calls it before it validates, acts or writes the
// response, and answers with the error instead when there is one.
func Err(ctx context.Context) error {
	f := from(ctx)
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		f.taken = true
	}
	return f.err
}

// Unanswered returns the error that fails ctx's request when nothing took it
// with Err: the request was answered as though no callback had failed, with
// the zero value a callback left. It is returned once, for a log.
func Unanswered(ctx context.Context) error {
	f := from(ctx)
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err == nil || f.taken {
		return nil
	}
	f.taken = true
	return f.err
}

func from(ctx context.Context) *failure {
	if ctx == nil {
		return nil
	}
	f, _ := ctx.Value(contextKey{}).(*failure)
	return f
}

// Render renders comp to w unless a callback fails the request first. comp
// renders into a buffer, so a callback that fails while it renders sends
// nothing: w gets the buffer only when no callback failed. It returns the
// callback's error, or comp's own.
func Render(ctx context.Context, w io.Writer, comp templ.Component) error {
	if err := Err(ctx); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := comp.Render(ctx, &buf); err != nil {
		return err
	}
	if err := Err(ctx); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}
