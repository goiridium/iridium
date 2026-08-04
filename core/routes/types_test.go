package routes

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolveExpandsInheritedAndOverriddenParameters(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.SetPathValue("campus", "north")
	request.SetPathValue("building", "7")

	got, err := Resolve(
		"/campuses/{campus}/buildings/{building}/rooms/{room}/edit",
		request,
		Set("room", "A/B"),
	)
	if err != nil {
		t.Fatalf("resolve route: %v", err)
	}
	if want := "/campuses/north/buildings/7/rooms/A%2FB/edit"; got != want {
		t.Fatalf("route = %q, want %q", got, want)
	}
}

func TestResolveRejectsMissingParameters(t *testing.T) {
	_, err := Resolve("/campuses/{campus}/buildings/{building}", httptest.NewRequest(http.MethodGet, "/", nil))
	if err == nil {
		t.Fatal("expected a missing parameter error")
	}
	var parameterError *ParameterError
	if !errors.As(err, &parameterError) || parameterError.Name != "campus" {
		t.Fatalf("error = %v, want missing campus parameter", err)
	}
}

func TestResolvePartialLeavesOnlyUnavailableParameters(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.SetPathValue("campus", "north")

	got, err := ResolvePartial("/campuses/{campus}/rooms/{room}/fields/{field}", request, Set("field", "Name"))
	if err != nil {
		t.Fatalf("resolve partial route: %v", err)
	}
	if want := "/campuses/north/rooms/{room}/fields/Name"; got != want {
		t.Fatalf("route = %q, want %q", got, want)
	}
}

func TestIntParamValidatesBoundsWithoutExposingInput(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.SetPathValue("building", "42")

	_, err := IntParam(request, "building", 1, 12)
	if err == nil {
		t.Fatal("expected an out-of-range parameter error")
	}
	if got := err.Error(); got != `invalid route parameter "building": must be between 1 and 12` {
		t.Fatalf("error = %q", got)
	}
}

func TestJoinPreservesPatternsAndNormalizesSlashes(t *testing.T) {
	got := Join("/campuses/{campus}/", "/buildings/", "{building}/edit")
	if want := "/campuses/{campus}/buildings/{building}/edit"; got != want {
		t.Fatalf("route = %q, want %q", got, want)
	}
}
