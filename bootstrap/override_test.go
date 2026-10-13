package bootstrap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/a-h/templ"
)

type overrideCard struct{ Title string }

func renderedText(t *testing.T, component templ.Component) string {
	t.Helper()
	var out bytes.Buffer
	if err := component.Render(context.Background(), &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	return out.String()
}

// An app's view or resolver registered before Iridium's own (in an init, or
// before the first field of a type is built, when Iridium registers that
// type's resolver) was replaced, as the later registration wins. An override
// wins whenever it is made.
func TestAnOverrideWinsWheneverItIsMade(t *testing.T) {
	const view = "test::override:card"
	OverrideView(view, func(c *overrideCard) (templ.Component, error) {
		return MockTemplComponent{Text: "app " + c.Title}, nil
	})
	RegisterNamedView(view, func(c *overrideCard) (templ.Component, error) {
		return MockTemplComponent{Text: "iridium " + c.Title}, nil
	})
	component, err := ResolveTypedView(view, &overrideCard{Title: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if got := renderedText(t, component); got != "app a" {
		t.Errorf("view rendered %q, want the app's", got)
	}

	const hook = "test::override:hook"
	OverrideStaticView(hook, MockTemplComponent{Text: "app hook"})
	RegisterStaticView(hook, MockTemplComponent{Text: "iridium hook"})
	static, err := ResolveStaticView(hook)
	if err != nil {
		t.Fatal(err)
	}
	if got := renderedText(t, static); got != "app hook" {
		t.Errorf("static view rendered %q, want the app's", got)
	}

	const resolver = "test::override:resolver"
	OverrideResolver[*ResolvableType, *ConcreteType, *MockCtx](resolver, func(ctx *MockCtx, v *ResolvableType) (*ConcreteType, error) {
		return &ConcreteType{Name: "app"}, nil
	})
	RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx](resolver, func(ctx *MockCtx, v *ResolvableType) (*ConcreteType, error) {
		return &ConcreteType{Name: "iridium"}, nil
	})
	concrete, err := ResolveConcreteWithContext[*ResolvableType, *ConcreteType, *MockCtx](&MockCtx{Context: context.Background()}, resolver, NewResolvableType())
	if err != nil {
		t.Fatal(err)
	}
	if concrete.Name != "app" {
		t.Errorf("resolver gave %q, want the app's", concrete.Name)
	}
}

// There was no way to reach the view being replaced, so an override couldn't
// wrap Iridium's: ViewFor, StaticViewFor and ResolverFor return it.
func TestAnOverrideWrapsWhatItReplaces(t *testing.T) {
	const view = "test::override:wrapped"
	OverrideView(view, func(c *overrideCard) (templ.Component, error) {
		base, ok := ViewFor[*overrideCard](view)
		if !ok {
			return nil, errors.New("no view to wrap")
		}
		inner, err := base(c)
		if err != nil {
			return nil, err
		}
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if _, err := io.WriteString(w, "<section>"); err != nil {
				return err
			}
			if err := inner.Render(ctx, w); err != nil {
				return err
			}
			_, err := io.WriteString(w, "</section>")
			return err
		}), nil
	})
	RegisterNamedView(view, func(c *overrideCard) (templ.Component, error) {
		return MockTemplComponent{Text: "card " + c.Title}, nil
	})
	component, err := ResolveTypedView(view, &overrideCard{Title: "b"})
	if err != nil {
		t.Fatal(err)
	}
	if got := renderedText(t, component); got != "<section>card b</section>" {
		t.Errorf("rendered %q, want the registered view inside the override's", got)
	}

	const hook = "test::override:hook-wrapped"
	OverrideStaticView(hook, MockTemplComponent{Text: "app"})
	RegisterStaticView(hook, MockTemplComponent{Text: "iridium"})
	if registered, ok := StaticViewFor(hook); !ok || renderedText(t, registered) != "iridium" {
		t.Error("StaticViewFor should return the registered view, not the override")
	}

	const resolver = "test::override:resolver-wrapped"
	OverrideResolver[*ResolvableType, *ConcreteType, *MockCtx](resolver, func(ctx *MockCtx, v *ResolvableType) (*ConcreteType, error) {
		return &ConcreteType{Name: "app"}, nil
	})
	RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx](resolver, func(ctx *MockCtx, v *ResolvableType) (*ConcreteType, error) {
		return &ConcreteType{Name: "iridium"}, nil
	})
	registered, ok := ResolverFor[*ResolvableType, *ConcreteType, *MockCtx](resolver)
	if !ok {
		t.Fatal("ResolverFor found no registered resolver")
	}
	if concrete, err := registered(&MockCtx{Context: context.Background()}, NewResolvableType()); err != nil || concrete.Name != "iridium" {
		t.Errorf("ResolverFor gave %v, %v; want the registered resolver", concrete, err)
	}
}
