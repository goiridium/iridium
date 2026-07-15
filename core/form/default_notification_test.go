package form_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/network/sse"
)

func TestDefaultFormSuccessNotification(t *testing.T) {
	previousBroker := sse.GlobalBroker
	previousStore := auth.Store
	t.Cleanup(func() {
		form.SetDefaultFormSuccessNotification(nil)
		sse.GlobalBroker = previousBroker
		auth.Store = previousStore
	})

	auth.Store = sessions.NewCookieStore([]byte("test-secret"))
	defaults.RegisterDefaultViews()
	form.SetDefaultFormSuccessNotification(notification.New("Saved").Success())

	newContext := func() *ctxForm.FormSubmit[TestForm] {
		ctx := basicEmptyCtx()
		ctx.Request.AddCookie(&http.Cookie{Name: ctxkeys.AnonSessionID, Value: "form-action-session"})
		return ctx
	}

	t.Run("sends after an action without an AfterAction hook", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.NewForm[TestForm](driver).
			Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := newContext()
		manager := form.NewFormLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}

		if len(broker.Notifier) != 1 {
			t.Fatalf("expected one default form action notification, got %d", len(broker.Notifier))
		}
	})

	t.Run("sends the default after an explicit AfterAction", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.NewForm[TestForm](driver).
			Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error { return nil }).
			AfterAction(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error { return nil })
		ctx := newContext()
		manager := form.NewFormLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}

		if len(broker.Notifier) != 1 {
			t.Fatalf("expected the default notification after AfterAction, got %d", len(broker.Notifier))
		}
	})

	t.Run("does not send when AfterAction fails", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.NewForm[TestForm](driver).
			Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error { return nil }).
			AfterAction(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
				return errors.New("after action failed")
			})
		ctx := newContext()
		manager := form.NewFormLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err == nil {
			t.Fatal("expected AfterAction failure")
		}

		if len(broker.Notifier) != 0 {
			t.Fatal("did not expect a success notification after AfterAction failed")
		}
	})

	t.Run("form notification overrides the default", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.NewForm[TestForm](driver).
			Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error { return nil }).
			SuccessNotification(notification.New("Form saved").Success())
		ctx := newContext()
		manager := form.NewFormLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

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
		definition := form.NewForm[TestForm](driver).
			Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error { return nil }).
			DisableSuccessNotification()
		ctx := newContext()
		manager := form.NewFormLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}

		if len(broker.Notifier) != 0 {
			t.Fatal("did not expect an automatic notification when disabled")
		}
	})

	t.Run("disable leaves manually sent notifications alone", func(t *testing.T) {
		broker := sse.NewBroker()
		definition := form.NewForm[TestForm](driver).
			Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error { return nil }).
			AfterAction(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
				notification.New("Sent manually").Success().Send(ctx)
				return nil
			}).
			DisableSuccessNotification()
		ctx := newContext()
		manager := form.NewFormLifecycleManager(definition.Resolve(ctx), nil, ctx, options.NewIgnoreAllFieldValidation())

		if _, err := manager.RunActionLifecycle(); err != nil {
			t.Fatal(err)
		}

		if len(broker.Notifier) != 1 {
			t.Fatalf("expected only the manually sent notification, got %d", len(broker.Notifier))
		}
	})
}
