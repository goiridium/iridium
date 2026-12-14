package callbackerr

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/a-h/templ"
)

// A request keeps the first error its callbacks return, and every part of
// it shares one record.
func TestTheFirstErrorFailsTheRequest(t *testing.T) {
	ctx := Track(context.Background())
	if Track(ctx) != ctx {
		t.Fatal("tracking a tracked context made a second record")
	}
	first, second := errors.New("first"), errors.New("second")
	if !Record(ctx, first) || !Record(ctx, second) {
		t.Fatal("a tracked context refused an error")
	}
	if err := Err(ctx); err != first {
		t.Fatalf("Err = %v, want the first error", err)
	}
	if Record(context.Background(), first) {
		t.Fatal("an untracked context took an error")
	}
}

// A component whose callbacks fail while it renders writes nothing.
func TestRenderWritesNothingAfterACallbackFails(t *testing.T) {
	ctx := Track(context.Background())
	failure := errors.New("LabelFn: database is down")
	comp := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, _ = io.WriteString(w, "<label>")
		Record(ctx, failure)
		return nil
	})
	var out bytes.Buffer
	if err := Render(ctx, &out, comp); err != failure {
		t.Fatalf("Render = %v, want the callback's error", err)
	}
	if out.Len() != 0 {
		t.Fatalf("Render wrote %q", out.String())
	}

	ok := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<label>")
		return err
	})
	out.Reset()
	if err := Render(Track(context.Background()), &out, ok); err != nil || out.String() != "<label>" {
		t.Fatalf("Render = %v, %q", err, out.String())
	}
}
