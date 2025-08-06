package app

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/view/components/fields"
	"net/http"
)

type LoginPage struct {
	page.BasePage
	form.ConcreteForm[LoginInfo]
}

type LoginInfo struct {
	Email    string
	Password string
}

func NewLoginPage() *LoginPage {
	form := *form.NewConcreteForm[LoginInfo](
		"/login/form",
		fields.NewFormInput[LoginInfo]("Email").SetRules(
			rules.Required[LoginInfo](),
			rules.Email[LoginInfo](),
			rules.In[LoginInfo]([]string{"joe@gmail.com"}),
		).SetLive(func(context *context.FieldContext[LoginInfo]) bool {
			return true
		}).SetDebounce("500"),
		fields.NewFormInput[LoginInfo]("Password").SetRules(
			rules.Required[LoginInfo](),
		).SetDefaultValue(func(ctx *context.FieldContext[LoginInfo]) string {
			return fmt.Sprintf("%v", ctx.Get("Email"))
		}),
		fields.NewFormInput[LoginInfo]("Remember Me"),
	)
	form.ActionCallback = func(ctx context.FormSubmitContext[LoginInfo], data map[string]string) {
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
