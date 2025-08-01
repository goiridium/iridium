package app

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/view/components/fields"
	"net/http"
)

type LoginPage struct {
	page.BasePage
	form.ConcreteForm[models.User]
}

func NewLoginPage() *LoginPage {
	form := *form.NewConcreteForm[models.User](
		"/login-form",
		fields.NewFormInput[models.User]("Email").SetRules(
			rules.Required[models.User](),
			rules.Email[models.User](),
			rules.In[models.User]([]string{"joe@gmail.com"}),
		).SetLive(func(context *context.FieldContext[models.User]) bool {
			return true
		}).SetDebounce("500"),
		fields.NewFormInput[models.User]("Password").SetRules(
			rules.Required[models.User](),
		).SetDefaultValue(func(ctx *context.FieldContext[models.User]) string {
			return fmt.Sprintf("%v", ctx.Get("Email"))
		}),
	)
	form.ActionCallback = func(ctx context.FormSubmitContext[models.User], data map[string]string) {
		fmt.Println(data)
	}

	return &LoginPage{
		BasePage: page.BasePage{
			Name: "Login Page",
			Slug: "/login",
			Icon: "notepad-text",
		},
		ConcreteForm: form,
	}
}

func (lp *LoginPage) Component(writer http.ResponseWriter, req *http.Request) templ.Component {
	return Login(lp.ConcreteForm.Component(writer, req))
}
