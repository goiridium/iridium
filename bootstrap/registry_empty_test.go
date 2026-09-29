package bootstrap

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

// ResolveStaticView and ResolveContextFromRequest read the registry without
// creating it, so a call before anything was registered dereferenced a nil
// map holder and panicked instead of returning an error. The test runs itself
// in a fresh process, where nothing is registered yet.
func TestResolvingBeforeAnyRegistrationReturnsAnError(t *testing.T) {
	if os.Getenv("IRIDIUM_EMPTY_REGISTRY") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestResolvingBeforeAnyRegistrationReturnsAnError$", "-test.count=1")
		cmd.Env = append(os.Environ(), "IRIDIUM_EMPTY_REGISTRY=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("in a fresh process: %v\n%s", err, out)
		}
		return
	}

	if _, err := ResolveStaticView("unregistered"); err == nil {
		t.Error("ResolveStaticView returned no error for a view nobody registered")
	}
	request := httptest.NewRequest("GET", "/", nil)
	if _, err := ResolveContextFromRequest[*ResolvableType, *MockCtx]("unregistered", httptest.NewRecorder(), request, &ResolvableType{}); err == nil {
		t.Error("ResolveContextFromRequest returned no error for a factory nobody registered")
	}
}
