package callbackerr

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type halt struct{}

func (halt) Error() string { return "closed" }
func (halt) Halts() bool   { return true }

// A part of a page records its callbacks' errors apart: they don't fail the
// page, nor another part, and the code showing the part finds them.
func TestAPartOfAPageFailsAlone(t *testing.T) {
	down := errors.New("down")
	page := Request(httptest.NewRequest(http.MethodGet, "/", nil))
	first, second := Part(page), Part(page)

	Fail(first.Context(), down)
	if err := Err(first.Context()); !errors.Is(err, down) {
		t.Errorf("the part's error is %v, want the callback's", err)
	}
	if Failed(page.Context()) || Failed(second.Context()) {
		t.Error("a part's failure failed the page or another part")
	}

	// What renders the part has a context made from the page's.
	rendering := Within(context.WithValue(page.Context(), struct{}{}, "nonce"), second.Context())
	Fail(rendering, down)
	if !Failed(second.Context()) || Failed(page.Context()) {
		t.Error("a callback that failed as the part rendered wasn't recorded for the part")
	}
}

// FailPart is for a failure that is only logged elsewhere: it records it for
// a part, and leaves it to the caller for a page, or when it is a halt.
func TestFailPartIsForPartsOnly(t *testing.T) {
	page := Request(httptest.NewRequest(http.MethodGet, "/", nil))
	if FailPart(page.Context(), errors.New("down")) || Failed(page.Context()) {
		t.Error("FailPart failed a page")
	}
	if FailPart(context.Background(), errors.New("down")) {
		t.Error("FailPart took an error outside a request")
	}
	part := Part(page)
	if FailPart(part.Context(), halt{}) || Failed(part.Context()) {
		t.Error("FailPart took a halt for a failure")
	}
	if !FailPart(part.Context(), errors.New("down")) || !Failed(part.Context()) {
		t.Error("FailPart didn't record a part's failure")
	}
}
