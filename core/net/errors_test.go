package net_test

import (
	"errors"
	"net/http"
	"testing"

	coreNet "github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/core/routes"
)

func TestErrorStatusMapsRouteParametersToNotFound(t *testing.T) {
	err := &routes.ParameterError{Name: "campus", Err: errors.New("value is missing")}
	if got := coreNet.ErrorStatus(err); got != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", got, http.StatusNotFound)
	}
	if got := coreNet.ErrorTranslationKey(err); got != "errors.not_found" {
		t.Fatalf("translation key = %q, want errors.not_found", got)
	}
}

func TestErrorStatusDefaultsToInternalServerError(t *testing.T) {
	err := errors.New("database unavailable")
	if got := coreNet.ErrorStatus(err); got != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", got, http.StatusInternalServerError)
	}
}
