package gate

import (
	stdcontext "context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/gorilla/sessions"
)

type gateTestUser struct{ ID string }

func (u *gateTestUser) GetID() string           { return u.ID }
func (u *gateTestUser) GetIdentifier() string   { return "" }
func (u *gateTestUser) GetPasswordHash() string { return "" }
func (u *gateTestUser) GetByID(string) (user.IUser, error) {
	return nil, errors.New("not found")
}
func (u *gateTestUser) GetByIdentifier(string) (user.IUser, error) {
	return nil, errors.New("not found")
}

// A typed gate evaluated for a request with no authenticated user used to hit
// logger.Assert ("User type mismatch"), which panics outside production; it
// must simply deny. DefineSimpleTypedGate was built on DefineTypedGate and so
// asserted "Target not provided" whenever it was checked, as intended, with
// no target.
func TestTypedGatesDenyAnonymousUsersAndSimpleGatesNeedNoTarget(t *testing.T) {
	previousAsserts, previousStore, previousFactory := config.Config.EnableInternalAsserts, auth.Store, user.UserFactory
	config.Config.EnableInternalAsserts = true
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))
	user.RegisterType[*gateTestUser]()
	t.Cleanup(func() {
		config.Config.EnableInternalAsserts, auth.Store, user.UserFactory = previousAsserts, previousStore, previousFactory
		gatesMu.Lock()
		delete(gates, "gate-test-edit")
		delete(gates, "gate-test-admin")
		gatesMu.Unlock()
	})

	DefineTypedGate("gate-test-edit", func(_ ctxbase.CustomContext, u *gateTestUser, target string) bool {
		return u.ID == "7" && target == "record"
	})
	DefineSimpleTypedGate("gate-test-admin", func(_ ctxbase.CustomContext, u *gateTestUser) bool {
		return u.ID == "7"
	})

	anonymous := ctxbase.NewContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())
	if Can(&anonymous, "gate-test-edit", "record") || Can(&anonymous, "gate-test-admin") {
		t.Fatal("an anonymous request must be denied")
	}

	request := httptest.NewRequest("GET", "/", nil)
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.User, &gateTestUser{ID: "7"}))
	signedIn := ctxbase.NewContext(request, httptest.NewRecorder())
	if !Can(&signedIn, "gate-test-edit", "record") {
		t.Fatal("typed gate should allow the matching user")
	}
	if !Can(&signedIn, "gate-test-admin") {
		t.Fatal("simple typed gate should allow the matching user without a target")
	}
}

// An app that reaches a gate check must keep Go's dead-code elimination of
// unused exported methods. Policies used to be called by name through
// reflect.Value.MethodByName; a reachable MethodByName whose name is only known
// at run time makes the linker keep every exported method of every type, which
// grew real apps by tens of megabytes.
func TestGateChecksKeepMethodDeadCodeElimination(t *testing.T) {
	if testing.Short() {
		t.Skip("builds two programs")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("the go tool is not on PATH")
	}
	for _, program := range []string{"gatecheck", "policy"} {
		t.Run(program, func(t *testing.T) {
			binary := filepath.Join(t.TempDir(), program)
			if out, err := exec.Command(goTool, "build", "-o", binary, "./testdata/deadcode/"+program).CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, out)
			}
			symbols, err := exec.Command(goTool, "tool", "nm", binary).CombinedOutput()
			if err != nil {
				t.Fatalf("go tool nm: %v\n%s", err, symbols)
			}
			for _, kept := range []string{"UnusedProbeMethod", "UnusedUnregisteredMethod", "reflect.Value.MethodByName"} {
				if strings.Contains(string(symbols), kept) {
					t.Errorf("the binary keeps %s, so method dead-code elimination is off", kept)
				}
			}
		})
	}
}

// A policy check that panics denies the ability, but a gate callback that
// panicked failed the whole request. A panicking gate denies too.
func TestAGateThatPanicsDenies(t *testing.T) {
	DefineGate("export-panics", func(ctxbase.CustomContext, ...any) bool { panic("nil map") })
	t.Cleanup(func() {
		gatesMu.Lock()
		delete(gates, "export-panics")
		gatesMu.Unlock()
	})
	ctx := ctxbase.NewContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())

	var allowed bool
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("checking the gate panicked: %v", r)
			}
		}()
		allowed = Can(&ctx, "export-panics")
	}()
	if allowed {
		t.Fatal("a panicking gate allowed the ability")
	}
	if response := Inspect(&ctx, "export-panics"); !strings.Contains(response.Message, "panicked") {
		t.Errorf("the denial doesn't say the gate panicked: %q", response.Message)
	}
}

type gateErrorRecorder struct {
	mu     sync.Mutex
	errors []string
}

func (r *gateErrorRecorder) Debug(string, ...any) {}
func (r *gateErrorRecorder) Info(string, ...any)  {}
func (r *gateErrorRecorder) Warn(string, ...any)  {}
func (r *gateErrorRecorder) Error(msg string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.errors = append(r.errors, fmt.Sprintf(msg, args...))
}

// A gate that panicked denied with no log, so a typed gate's type check (which
// panics in development) failed silently. The panic is logged now.
func TestAGateThatPanicsIsLogged(t *testing.T) {
	recorder := &gateErrorRecorder{}
	previousLogger, previousEnabled, previousLevel := logger.Log, logger.Enabled(), logger.GetLevel()
	logger.SetLogger(recorder)
	logger.SetEnabled(true)
	logger.SetLevel(config.LogLevelError)
	DefineGate("gate-test-panic-log", func(ctxbase.CustomContext, ...any) bool { panic("context type mismatch") })
	t.Cleanup(func() {
		logger.SetLogger(previousLogger)
		logger.SetEnabled(previousEnabled)
		logger.SetLevel(previousLevel)
		gatesMu.Lock()
		delete(gates, "gate-test-panic-log")
		gatesMu.Unlock()
	})
	ctx := ctxbase.NewContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())

	if Can(&ctx, "gate-test-panic-log") {
		t.Fatal("a panicking gate allowed the ability")
	}
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	if logged := strings.Join(recorder.errors, "\n"); !strings.Contains(logged, "gate-test-panic-log") || !strings.Contains(logged, "context type mismatch") {
		t.Fatalf("the panicking gate wasn't logged: %q", logged)
	}
}

type mapGateUser map[string]string

func (u mapGateUser) GetID() string           { return user.FormatID(7) }
func (u mapGateUser) GetIdentifier() string   { return "" }
func (u mapGateUser) GetPasswordHash() string { return "" }
func (u mapGateUser) GetByID(string) (user.IUser, error) {
	return nil, errors.New("not found")
}
func (u mapGateUser) GetByIdentifier(string) (user.IUser, error) {
	return nil, errors.New("not found")
}

// A typed gate decided "no user" with a helper of its own that saw only a nil
// pointer, so a typed nil of another kind (a user type that is a map) reached
// the gate's callback as a signed-in user. It shares user.IsNil now.
func TestATypedGateTreatsEveryTypedNilUserAsNoUser(t *testing.T) {
	previousStore, previousFactory := auth.Store, user.UserFactory
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))
	user.RegisterType[mapGateUser]()
	called := false
	DefineSimpleTypedGate("gate-test-nil-map-user", func(_ ctxbase.CustomContext, u mapGateUser) bool {
		called = true
		return true
	})
	t.Cleanup(func() {
		auth.Store, user.UserFactory = previousStore, previousFactory
		gatesMu.Lock()
		delete(gates, "gate-test-nil-map-user")
		gatesMu.Unlock()
	})

	request := httptest.NewRequest("GET", "/", nil)
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.User, mapGateUser(nil)))
	ctx := ctxbase.NewContext(request, httptest.NewRecorder())
	if Can(&ctx, "gate-test-nil-map-user") || called {
		t.Fatalf("a typed nil user reached the gate as a user (callback ran: %v)", called)
	}
}

// A second DefineGate for a name only asserted, and asserts are off before
// NewApp, so a gate defined twice in init functions silently replaced the
// first. It panics, and the first gate stays.
func TestDefiningAGateTwicePanics(t *testing.T) {
	t.Cleanup(func() {
		gatesMu.Lock()
		delete(gates, "gate-test-twice")
		gatesMu.Unlock()
	})
	DefineGate("gate-test-twice", func(ctxbase.CustomContext, ...any) bool { return true })
	func() {
		defer func() {
			if recover() == nil {
				t.Error("defining the gate a second time did not panic")
			}
		}()
		DefineGate("gate-test-twice", func(ctxbase.CustomContext, ...any) bool { return false })
	}()
	gatesMu.RLock()
	first := gates["gate-test-twice"]
	gatesMu.RUnlock()
	if first == nil || !first(nil) {
		t.Error("the second definition replaced the first")
	}
}
