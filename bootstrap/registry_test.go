package bootstrap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	iridiumContext "github.com/goiridium/iridium/core/context"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/network/wrapper"
)

// --- Mocks & Stubs ---

// MockCtx satisfies the CustomContext constraint for testing
type MockCtx struct {
	context.Context // Embed standard context to satisfy likely interface reqs
	Number          int
}

func (m *MockCtx) GetAnonSession() string {
	return ""
}

func (m *MockCtx) GetWriter() http.ResponseWriter {
	return httptest.NewRecorder()
}

func (m *MockCtx) GetRequest() *http.Request {
	return httptest.NewRequest("GET", "/", nil)
}

func (m *MockCtx) GetPanelPath() string {
	return "/admin"
}

func (m *MockCtx) GetRouteValue(name string) string {
	return m.GetRequest().PathValue(name)
}

func (m *MockCtx) Param(name string) string {
	return m.GetRouteValue(name)
}

func (m *MockCtx) IntParam(name string, minValue, maxValue int) (int, error) {
	ctx := iridiumContext.NewContext(m.GetRequest(), m.GetWriter())
	return ctx.IntParam(name, minValue, maxValue)
}

func (m *MockCtx) User() (user.IUser, bool) {
	return &User{}, true
}

func (m *MockCtx) UserPtr() user.IUser {
	return &User{}
}

// MockTemplComponent implements templ.Component
type MockTemplComponent struct {
	Text string
}

func (m MockTemplComponent) Render(ctx context.Context, w io.Writer) error {
	_, err := w.Write([]byte(m.Text))
	return err
}

// MockMux implements wrapper.IMux
type MockMux struct {
	Handlers map[string]http.HandlerFunc
}

func (m *MockMux) Handle(pattern string, handler http.Handler) {}

func (m *MockMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	if m.Handlers == nil {
		m.Handlers = make(map[string]http.HandlerFunc)
	}
	m.Handlers[pattern] = handler
}

// --- Domain Types for Testing ---

type ResolvableType struct {
	Name         tools.Resolvable[*MockCtx, string]
	StaticNumber int
}

func NewResolvableType() *ResolvableType {
	return &ResolvableType{
		Name:         tools.Resolvable[*MockCtx, string]{IsStatic: true, StaticValue: "my-name"},
		StaticNumber: 1,
	}
}

type ConcreteType struct {
	Name string
}

// -- Helpers
func EmptyRequestAndWriter() (*http.Request, http.ResponseWriter) {
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	return r, w
}

// --- Tests ---

// enableAsserts turns internal asserts on for a test that expects a bad
// registration to panic, as it does in development.
func enableAsserts(t *testing.T) {
	t.Helper()
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = true
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })
}

func TestStaticViews(t *testing.T) {
	beforeEach()
	enableAsserts(t)

	t.Run("Register and Resolve", func(t *testing.T) {
		expectedText := "Static Content"
		RegisterStaticView("static-dashboard", MockTemplComponent{Text: expectedText})

		view, err := ResolveStaticView("static-dashboard")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Verify render
		buf := new(bytes.Buffer)
		view.Render(context.Background(), buf)
		if buf.String() != expectedText {
			t.Errorf("expected %q, got %q", expectedText, buf.String())
		}
	})

	t.Run("Resolve Missing", func(t *testing.T) {
		_, err := ResolveStaticView("non-existent")
		if err == nil {
			t.Error("expected error for missing view, got nil")
		}
	})

	t.Run("Error on nil templ component", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic, got none")
			}
		}()

		RegisterStaticView("static-dashboard", nil)
	})

	t.Run("Error on empty view name", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic, got none")
			}
		}()
		RegisterStaticView("", MockTemplComponent{})
	})
}

func TestTypedViews(t *testing.T) {
	ensureInitialized()
	enableAsserts(t)

	// Register the first view for a concrete type
	cardView := "user-card"
	RegisterNamedView(cardView, func(vm *ConcreteType) (templ.Component, error) {
		return MockTemplComponent{Text: "Card: " + vm.Name}, nil
	})

	// Register the second view for a concrete type
	textView := "user-text"
	RegisterNamedView(textView, func(vm *ConcreteType) (templ.Component, error) {
		return MockTemplComponent{Text: "Text: " + vm.Name}, nil
	})

	t.Run("ResolveTypedView Direct", func(t *testing.T) {
		payload := &ConcreteType{Name: "Alice"}

		// Test direct resolution (generic payload)
		comp, err := ResolveTypedView(cardView, payload)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		buf := new(bytes.Buffer)
		comp.Render(context.Background(), buf)
		if buf.String() != "Card: Alice" {
			t.Errorf("got %q", buf.String())
		}
	})

	t.Run("ResolveTypedView View for secondary registered view", func(t *testing.T) {
		payload := &ConcreteType{Name: "Alice"}

		// Test direct resolution (generic payload)
		comp, err := ResolveTypedView(textView, payload)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		buf := new(bytes.Buffer)
		comp.Render(context.Background(), buf)
		if buf.String() != "Text: Alice" {
			t.Errorf("got %q", buf.String())
		}
	})

	t.Run("Attempt resolution for a type that is not registered to a view", func(t *testing.T) {
		type test struct{}
		_, err := ResolveTypedView(cardView, &test{})
		if err == nil {
			t.Fatalf("Expected error when trying to resolve a concrete to a view that has no registered view")
		}
	})

	// Run at end
	t.Run("Override view", func(t *testing.T) {
		// override
		RegisterNamedView(cardView, func(vm *ConcreteType) (templ.Component, error) {
			return MockTemplComponent{Text: "Overridden Card: " + vm.Name}, nil
		})

		// execute
		payload := &ConcreteType{Name: "Alice"}
		comp, err := ResolveTypedView(cardView, payload)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		buf := new(bytes.Buffer)
		comp.Render(context.Background(), buf)
		if buf.String() != "Overridden Card: Alice" {
			t.Errorf("got %q", buf.String())
		}
	})
	t.Run("Error on nil templ component", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic, got none")
			}
		}()

		RegisterNamedView[*ConcreteType]("static-dashboard", nil)
	})

	t.Run("Error on empty view name", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic, got none")
			}
		}()
		RegisterNamedView[*ConcreteType]("", func(u *ConcreteType) (templ.Component, error) {
			return MockTemplComponent{Text: ""}, nil
		})
	})

	t.Run("Error when view returns nil templ component and nil error", func(t *testing.T) {
		RegisterNamedView[*ConcreteType](cardView, func(u *ConcreteType) (templ.Component, error) {
			return nil, nil
		})
		payload := &ConcreteType{Name: "Alice"}
		_, err := ResolveTypedView(cardView, payload)
		if err == nil {
			t.Error("expected error, got none")
		}
	})
	t.Run("Error when view returns error", func(t *testing.T) {
		RegisterNamedView[*ConcreteType](cardView, func(u *ConcreteType) (templ.Component, error) {
			return nil, errors.New("test error")
		})
		payload := &ConcreteType{Name: "Alice"}
		_, err := ResolveTypedView(cardView, payload)
		if err.Error() != "test error" {
			t.Error("expected error, got none")
		}
	})
	t.Run("Error when view is provided a nil concrete type", func(t *testing.T) {
		called := false
		RegisterNamedView[*ConcreteType](cardView, func(u *ConcreteType) (templ.Component, error) {
			called = true
			return MockTemplComponent{Text: u.Name}, nil
		})
		_, err := ResolveTypedView[*ConcreteType](cardView, nil)
		if err == nil {
			t.Error("expected error, got none. you can not provide a nil concrete to a view resolver")
		}
		if !strings.Contains(err.Error(), cardView) || !strings.Contains(err.Error(), "*bootstrap.ConcreteType") {
			t.Errorf("expected error to identify the view and concrete type, got %q", err)
		}
		if called {
			t.Error("expected nil concrete to be rejected before calling the view")
		}
	})

	t.Run("Test interface -> view resolution", func(t *testing.T) {
		RegisterNamedView[InterfaceA]("interface-a-view", func(u InterfaceA) (templ.Component, error) {
			return &MockTemplComponent{}, nil
		})
		_, err := ResolveTypedView[InterfaceA]("interface-a-view", &StructA{})
		if err != nil {
			t.Error("Expected interface to resolve to a specific view")
		}
	})

}

func TestRegisterContextResolver(t *testing.T) {
	beforeEach()

	t.Run("Register a basic resolver", func(t *testing.T) {
		resolverName := "test_resolver"
		RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx](resolverName, func(ctx *MockCtx, i *ResolvableType) (*ConcreteType, error) {
			concreteForm := &ConcreteType{
				Name: i.Name.Get(ctx),
			}
			return concreteForm, nil
		})
		fn, ok := namedReg.ctxResolvers.LoadByKey(resolverWithCtxKey{typ: reflect.TypeFor[*ResolvableType](), ctxTyp: reflect.TypeFor[*MockCtx](), name: resolverName})
		if !ok {
			t.Error("Expected resolver to be registered. Could not find it after registration")
		}
		if fn == nil {
			t.Error("Expected registered resolver to contain a non-nil method")
		}
	})
	t.Run("Registry is stored as pointers not concrete", func(t *testing.T) {
		resolverName := "test_resolver"
		RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx](resolverName, func(ctx *MockCtx, i *ResolvableType) (*ConcreteType, error) {
			concreteForm := &ConcreteType{
				Name: i.Name.Get(ctx),
			}
			return concreteForm, nil
		})
		_, ok := namedReg.ctxResolvers.LoadByKey(resolverWithCtxKey{typ: reflect.TypeFor[ResolvableType](), ctxTyp: reflect.TypeFor[*MockCtx](), name: resolverName})
		if ok {
			t.Error("The registry has loaded the resolvable type as a pointer to a struct not a concrete type. Not okay.")
		}
	})

	t.Run("Can store interfaces for your chosen types", func(t *testing.T) {
		resolverName := "interface_resolvers"
		type A any
		type B any
		RegisterContextResolver[A, B, *MockCtx](resolverName, func(ctx *MockCtx, i A) (B, error) {
			return nil, nil
		})
		_, ok := namedReg.ctxResolvers.LoadByKey(resolverWithCtxKey{typ: reflect.TypeFor[A](), ctxTyp: reflect.TypeFor[*MockCtx](), name: resolverName})
		if !ok {
			t.Error("The registry was not able t register a context resolver with interface binds")
		}
	})
}

func TestResolveConcreteWithContext(t *testing.T) {
	beforeEach()

	// Register a context resolver that will resolve resolvable -> concrete
	resolverName := "test_resolver"
	RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx](resolverName, func(ctx *MockCtx, i *ResolvableType) (*ConcreteType, error) {
		concreteForm := &ConcreteType{
			Name: i.Name.Get(ctx),
		}
		return concreteForm, nil
	})

	t.Run("Basic Resolver Test with static value", func(t *testing.T) {
		ctx := &MockCtx{Number: 1}
		resolvableType := &ResolvableType{
			Name: tools.Resolvable[*MockCtx, string]{IsStatic: true, StaticValue: "my-name"},
		}
		concrete, err := ResolveConcreteWithContext[*ResolvableType, *ConcreteType, *MockCtx](
			ctx, resolverName, resolvableType,
		)
		if err != nil {
			t.Error("Expected successful resolution, got an error instead")
		}
		if concrete.Name != "my-name" {
			t.Error("Expected my-name, got ", concrete.Name)
		}
	})

	t.Run("Basic resolver test with callback value", func(t *testing.T) {
		ctx := &MockCtx{Number: 1}
		resolvableType := &ResolvableType{
			Name: tools.Resolvable[*MockCtx, string]{IsStatic: false, Resolver: func(ctx *MockCtx) string {
				if ctx.Number == 1 {
					return "context-number-1"
				} else {
					return "context-number-n"
				}
			}},
		}

		// Resolve with certain conditional one time
		concrete, err := ResolveConcreteWithContext[*ResolvableType, *ConcreteType, *MockCtx](
			ctx, resolverName, resolvableType,
		)
		if err != nil {
			t.Error("Expected successful resolution, got an error instead")
		}
		if concrete.Name != "context-number-1" {
			t.Error("Expected context-number-1, got ", concrete.Name)
		}

		// Change context conditional and re-check to see conditional was executed
		ctx = &MockCtx{Number: 2}
		concrete, err = ResolveConcreteWithContext[*ResolvableType, *ConcreteType, *MockCtx](
			ctx, resolverName, resolvableType,
		)
		if err != nil {
			t.Error("Expected successful resolution, got an error instead")
		}
		if concrete.Name != "context-number-n" {
			t.Error("Expected context-number-1, got ", concrete.Name)
		}
	})

	t.Run("Resolve Context with nil context", func(t *testing.T) {
		// Trying to resolve with wrong context type or wrong types
		resolvable := NewResolvableType()
		_, err := ResolveConcreteWithContext[*ResolvableType, *ConcreteType, *MockCtx](
			nil, resolverName, resolvable,
		)
		if err == nil {
			t.Error("Expected a failure in resolution due to nil context")
		}
	})

	t.Run("Resolve Context with nil resolvable", func(t *testing.T) {
		// Trying to resolve with wrong context type or wrong types
		ctx := &MockCtx{Number: 1}
		_, err := ResolveConcreteWithContext[*ResolvableType, *ConcreteType, *MockCtx](
			ctx, resolverName, nil,
		)
		if err == nil {
			t.Error("Expected a failure in resolution due to nil resolvable")
		}
	})

	t.Run("Resolve Context with no resolverName", func(t *testing.T) {
		// Trying to resolve with wrong context type or wrong types
		ctx := &MockCtx{Number: 1}
		resolvable := NewResolvableType()
		_, err := ResolveConcreteWithContext[*ResolvableType, *ConcreteType, *MockCtx](
			ctx, "", resolvable,
		)
		if err == nil {
			t.Error("Expected a failure in resolution due to empty resolver name context")
		}
	})

	t.Run("Resolve Context with resolver name that is mismatched to types", func(t *testing.T) {
		type a struct{}
		ctx := &MockCtx{Number: 1}
		resolvable := NewResolvableType()
		_, err := ResolveConcreteWithContext[*ResolvableType, a, *MockCtx](
			ctx, resolverName, resolvable,
		)
		if err == nil {
			t.Error("Expected a failure in resolution due to a mismatch between provided types and the resolver name")
		}
	})

	t.Run("Error is propagated if resolver function returns an error", func(t *testing.T) {
		RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx]("error-resolver", func(ctx *MockCtx, i *ResolvableType) (*ConcreteType, error) {
			return nil, errors.New("test error")
		})
		ctx := &MockCtx{Number: 1}
		_, err := ResolveConcreteWithContext[*ResolvableType, *ConcreteType, *MockCtx](
			ctx, "error-resolver", &ResolvableType{},
		)
		if err.Error() != "test error" {
			t.Error("Expected test error, got ", err.Error())
		}
	})

	t.Run("Error if resolver returns a nil concrete but no error", func(t *testing.T) {
		RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx]("nil-resolver", func(ctx *MockCtx, i *ResolvableType) (*ConcreteType, error) {
			return nil, nil
		})
		ctx := &MockCtx{Number: 1}
		_, err := ResolveConcreteWithContext[*ResolvableType, *ConcreteType, *MockCtx](
			ctx, "nil-resolver", &ResolvableType{},
		)
		if err == nil {
			t.Error("Expected test error due to nil concrete type!")
		}
	})

	t.Run("Test resolving from an interface -> interface", func(t *testing.T) {
		RegisterContextResolver[InterfaceA, InterfaceB, *MockCtx]("interface-resolver", func(ctx *MockCtx, i InterfaceA) (InterfaceB, error) {
			return &StructB{}, nil
		})
		ctx := &MockCtx{Number: 1}
		_, err := ResolveConcreteWithContext[InterfaceA, InterfaceB, *MockCtx](
			ctx, "interface-resolver", &StructA{},
		)
		if err != nil {
			t.Error("Expected successful resolution via interfaces, got an error instead")
		}
	})
}

func TestRegisterContextFactory(t *testing.T) {
	beforeEach()

	ctxFactoryName := "factory_name"
	r, w := EmptyRequestAndWriter()
	t.Run("Basic context factory registry", func(t *testing.T) {
		RegisterContextFactory[*ResolvableType, *MockCtx](
			ctxFactoryName, func(w http.ResponseWriter, r *http.Request, v *ResolvableType) (*MockCtx, error) {
				return &MockCtx{Number: v.StaticNumber}, nil
			},
		)

		// Check context factory is stored
		tType := reflect.TypeFor[*ResolvableType]()
		cType := reflect.TypeFor[*MockCtx]()
		key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: ctxFactoryName}
		if _, found := namedReg.ctxFactories.LoadByKey(key); !found {
			t.Error("Expected a registered context factory to be loaded.")
		}

		ctx, err := ResolveContextFromRequest[*ResolvableType, *MockCtx](
			ctxFactoryName, w, r, &ResolvableType{StaticNumber: 1},
		)
		if err != nil {
			t.Error("Expected a successful resolution, got an error instead")
		}
		if ctx.Number != 1 {
			t.Error("Expected ctx number 1, got ", ctx.Number)
		}
	})

	t.Run("Resolve context with nils", func(t *testing.T) {
		RegisterContextFactory[*ResolvableType, *MockCtx](
			ctxFactoryName, func(w http.ResponseWriter, r *http.Request, v *ResolvableType) (*MockCtx, error) {
				return &MockCtx{Number: v.StaticNumber}, nil
			},
		)
		// Resolvable
		_, err := ResolveContextFromRequest[*ResolvableType, *MockCtx](
			ctxFactoryName, w, r, nil,
		)
		if err == nil {
			t.Error("Expected a failure in resolution due to nil resolvable")
		}
		// Request
		_, err = ResolveContextFromRequest[*ResolvableType, *MockCtx](
			ctxFactoryName, w, nil, &ResolvableType{StaticNumber: 1},
		)
		if err == nil {
			t.Error("Expected a failure in resolution due to nil request object")
		}
		// Empty factory name
		_, err = ResolveContextFromRequest[*ResolvableType, *MockCtx](
			"", w, r, &ResolvableType{StaticNumber: 1},
		)
		if err == nil {
			t.Error("Expected a failure in resolution due to empty factory name")
		}
	})

	t.Run("Error inside of context factory is propagated", func(t *testing.T) {
		RegisterContextFactory[*ResolvableType, *MockCtx](
			ctxFactoryName, func(w http.ResponseWriter, r *http.Request, v *ResolvableType) (*MockCtx, error) {
				return nil, errors.New("test error")
			},
		)
		_, err := ResolveContextFromRequest[*ResolvableType, *MockCtx](
			ctxFactoryName, w, r, &ResolvableType{},
		)
		if err.Error() != "test error" {
			t.Error("Expected a propagated error when context resolver failed")
		}
	})
	t.Run("Context factory returns nil context and nil error", func(t *testing.T) {
		RegisterContextFactory[*ResolvableType, *MockCtx](
			ctxFactoryName, func(w http.ResponseWriter, r *http.Request, v *ResolvableType) (*MockCtx, error) {
				return nil, nil
			},
		)
		_, err := ResolveContextFromRequest[*ResolvableType, *MockCtx](
			ctxFactoryName, w, r, &ResolvableType{},
		)
		if err == nil {
			t.Error("Expected an error if generated context was nil")
		}
	})
}

func TestRegisterActionOnlyAcceptsPost(t *testing.T) {
	beforeEach()
	RegisterActionContextFactoryAllRoutes[*ResolvableType, *MockCtx](
		func(http.ResponseWriter, *http.Request, *ResolvableType) (*MockCtx, error) {
			return &MockCtx{}, nil
		},
	)

	called := false
	mux := http.NewServeMux()
	RegisterAction(
		"/secured-action",
		func(*MockCtx) error {
			called = true
			return nil
		},
		&ResolvableType{},
		wrapper.NewGeneralMux(mux),
	)

	getResponse := httptest.NewRecorder()
	mux.ServeHTTP(getResponse, httptest.NewRequest(http.MethodGet, "/secured-action", nil))
	if getResponse.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected GET response %d, got %d", http.StatusMethodNotAllowed, getResponse.Code)
	}
	if called {
		t.Fatal("action callback ran for a GET request")
	}

	postResponse := httptest.NewRecorder()
	mux.ServeHTTP(postResponse, httptest.NewRequest(http.MethodPost, "/secured-action", nil))
	if postResponse.Code != http.StatusOK {
		t.Fatalf("expected POST response %d, got %d", http.StatusOK, postResponse.Code)
	}
	if !called {
		t.Fatal("action callback did not run for a POST request")
	}
}

func TestRegisterActionReturnsInternalServerErrorWhenCallbackFails(t *testing.T) {
	beforeEach()
	RegisterActionContextFactoryAllRoutes[*ResolvableType, *MockCtx](
		func(http.ResponseWriter, *http.Request, *ResolvableType) (*MockCtx, error) {
			return &MockCtx{}, nil
		},
	)

	mux := http.NewServeMux()
	RegisterAction(
		"/failing-action",
		func(*MockCtx) error {
			return errors.New("callback failed")
		},
		&ResolvableType{},
		wrapper.NewGeneralMux(mux),
	)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/failing-action", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected callback error response %d, got %d", http.StatusInternalServerError, response.Code)
	}
	if strings.Contains(response.Body.String(), "callback failed") {
		t.Fatal("action callback error leaked into the HTTP response")
	}
}

func TestResolveConcreteWithRequest(t *testing.T) {
	beforeEach()

	ctxFactoryName := "factory_name"
	r, w := EmptyRequestAndWriter()
	t.Run("Basic Resolver with Request test", func(t *testing.T) {
		RegisterContextFactory[*ResolvableType, *MockCtx](
			ctxFactoryName, func(w http.ResponseWriter, r *http.Request, v *ResolvableType) (*MockCtx, error) {
				return &MockCtx{}, nil
			},
		)
		RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx](
			ctxFactoryName, func(ctx *MockCtx, v *ResolvableType) (*ConcreteType, error) {
				return &ConcreteType{}, nil
			},
		)

		component, err := ResolveConcreteWithRequest[*ResolvableType, *ConcreteType, *MockCtx](
			w, r, ctxFactoryName, &ResolvableType{StaticNumber: 1},
		)
		if err != nil {
			t.Error("Expected a successful resolution, got an error instead")
		}
		if component == nil {
			t.Error("Expected a valid concrete type, got nil")
		}
	})
}

func TestResolveComponentFromResolvableWithContext(t *testing.T) {
	beforeEach()

	resolverName := "resolver_name"
	viewName := "view_name"
	RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx](
		resolverName, func(ctx *MockCtx, v *ResolvableType) (*ConcreteType, error) {
			return &ConcreteType{
				Name: "test",
			}, nil
		},
	)
	RegisterNamedView[*ConcreteType](
		viewName, func(u *ConcreteType) (templ.Component, error) {
			return MockTemplComponent{
				Text: u.Name,
			}, nil
		},
	)
	t.Run("Basic resolver -> concrete -> view test", func(t *testing.T) {
		viewComponent, err := ResolveComponentFromResolvableWithContext[*ResolvableType, *ConcreteType, *MockCtx](
			&MockCtx{}, resolverName, viewName, &ResolvableType{},
		)
		if err != nil {
			t.Error("Expected a successful resolution, got an error instead")
		}
		if viewComponent == nil {
			t.Error("Expected a valid concrete type, got nil")
		}
		buf := new(bytes.Buffer)
		viewComponent.Render(context.Background(), buf)
		if buf.String() != "test" {
			t.Errorf("got %q", buf.String())
		}
	})

}

func TestResolveComponentFromResolvableWithRequest(t *testing.T) {
	beforeEach()

	resolverName := "resolver_name"
	viewName := "view_name"
	r, w := EmptyRequestAndWriter()
	RegisterContextFactory[*ResolvableType, *MockCtx](
		resolverName, func(w http.ResponseWriter, r *http.Request, v *ResolvableType) (*MockCtx, error) {
			return &MockCtx{
				Number: 10,
			}, nil
		},
	)
	RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx](
		resolverName, func(ctx *MockCtx, v *ResolvableType) (*ConcreteType, error) {
			return &ConcreteType{
				Name: fmt.Sprintf("%d", ctx.Number+v.StaticNumber),
			}, nil
		},
	)
	RegisterNamedView[*ConcreteType](
		viewName, func(u *ConcreteType) (templ.Component, error) {
			return MockTemplComponent{
				Text: u.Name,
			}, nil
		},
	)
	t.Run("Basic resolver -> concrete -> view test", func(t *testing.T) {
		viewComponent, err := ResolveComponentFromResolvableWithRequest[*ResolvableType, *ConcreteType, *MockCtx](
			w, r, resolverName, viewName, &ResolvableType{StaticNumber: 10},
		)
		if err != nil {
			t.Error("Expected a successful resolution, got an error instead")
		}
		if viewComponent == nil {
			t.Error("Expected a valid concrete type, got nil")
		}
		buf := new(bytes.Buffer)
		viewComponent.Render(context.Background(), buf)
		if buf.String() != "20" {
			t.Errorf("got %q", buf.String())
		}
	})

}

func beforeEach() {
	initOnce = sync.Once{}
	ensureInitialized()
}
