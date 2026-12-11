package form_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/sse"
)

func TestDefaultFormSuccessNotification(t *testing.T) {
	defaults.RegisterDefaultViews()
	saved := notification.New("Saved").Success()

	// newContext is a submit in a request of an app whose broker is broker
	// and whose forms send saved by default.
	newContext := func(broker *sse.Broker) *ctxform.FormSubmit[TestForm] {
		return submitInApp(broker, saved)
	}

	t.Run("sends after an action without an AfterAction hook", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.New[TestForm](driver).
			Action(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil })
		ctx := newContext(broker)
		manager := newLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}

		if len(broker.Notifier) != 1 {
			t.Fatalf("expected one default form action notification, got %d", len(broker.Notifier))
		}
	})

	t.Run("sends the default after an explicit AfterAction", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.New[TestForm](driver).
			Action(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil }).
			AfterAction(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil })
		ctx := newContext(broker)
		manager := newLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}

		if len(broker.Notifier) != 1 {
			t.Fatalf("expected the default notification after AfterAction, got %d", len(broker.Notifier))
		}
	})

	t.Run("does not send when AfterAction fails", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.New[TestForm](driver).
			Action(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil }).
			AfterAction(func(ctx *ctxform.FormSubmit[TestForm]) error {
				return errors.New("after action failed")
			})
		ctx := newContext(broker)
		manager := newLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err == nil {
			t.Fatal("expected AfterAction failure")
		}

		if len(broker.Notifier) != 0 {
			t.Fatal("did not expect a success notification after AfterAction failed")
		}
	})

	t.Run("form notification overrides the default", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.New[TestForm](driver).
			Action(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil }).
			SuccessNotification(notification.New("Form saved").Success())
		ctx := newContext(broker)
		manager := newLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}

		if len(broker.Notifier) != 1 {
			t.Fatalf("expected one form success notification, got %d", len(broker.Notifier))
		}
		message := <-broker.Notifier
		if !strings.Contains(message.Content, "Form saved") || strings.Contains(message.Content, ">Saved<") {
			t.Fatalf("expected the form notification to replace the default, got %q", message.Content)
		}
	})

	t.Run("disable suppresses the automatic notification", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.New[TestForm](driver).
			Action(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil }).
			DisableSuccessNotification()
		ctx := newContext(broker)
		manager := newLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}

		if len(broker.Notifier) != 0 {
			t.Fatal("did not expect an automatic notification when disabled")
		}
	})

	t.Run("disable leaves manually sent notifications alone", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.New[TestForm](driver).
			Action(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil }).
			AfterAction(func(ctx *ctxform.FormSubmit[TestForm]) error {
				notification.New("Sent manually").Success().Send(ctx)
				return nil
			}).
			DisableSuccessNotification()
		ctx := newContext(broker)
		manager := newLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}

		if len(broker.Notifier) != 1 {
			t.Fatalf("expected only the manually sent notification, got %d", len(broker.Notifier))
		}
	})
}

// submitInApp is a submit in a request of an app whose broker is broker and
// whose forms send success by default (nil: none), as the app's requests
// carry them.
func submitInApp(broker *sse.Broker, success *notification.Notification) *ctxform.FormSubmit[TestForm] {
	ctx := basicEmptyCtx()
	ctx.Request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "form-action-session"})
	requestContext := sse.NewContext(ctx.Request.Context(), broker)
	ctx.Request = ctx.Request.WithContext(form.NewSuccessNotificationContext(requestContext, success))
	return ctx
}

// The default success notification was one package variable, which the app
// that set one last replaced. An app's requests carry its own.
func TestEachAppsFormsSendItsOwnSuccessNotification(t *testing.T) {
	defaults.RegisterDefaultViews()
	submit := func(success *notification.Notification) *sse.Broker {
		broker := sse.NewBroker()
		ctx := submitInApp(broker, success)
		definition := form.New[TestForm](driver).Action(func(*ctxform.FormSubmit[TestForm]) error { return nil })
		manager := newLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())
		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}
		return broker
	}

	north, south := notification.New("North saved").Success(), notification.New("South saved").Success()
	for _, app := range []struct {
		title   string
		success *notification.Notification
	}{{"North saved", north}, {"South saved", south}} {
		broker := submit(app.success)
		if len(broker.Notifier) != 1 {
			t.Fatalf("%s: %d notifications, want 1", app.title, len(broker.Notifier))
		}
		if message := <-broker.Notifier; !strings.Contains(message.Content, app.title) {
			t.Fatalf("an app whose default is %q sent %q", app.title, message.Content)
		}
	}
	if broker := submit(nil); len(broker.Notifier) != 0 {
		t.Fatal("an app without a default sent one")
	}
}
