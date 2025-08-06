//go:generate go run github.com/asosick/iridium/cmd -type=LoginInfo login_2.go
package app

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/app/login_2_gen/form"
	"github.com/asosick/iridium/core/context"
	coreForm "github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page"
	"math/rand"
	"net/http"
)

type LoginPage struct {
	page.BasePage
	coreForm.ConcreteForm[LoginInfo]
}

type LoginInfo struct {
	Email    string
	Password string
}

func NewLoginPage() *LoginPage {
	form := form.Form("/login-form").SetFields(
		form.Input("Hello").SetLabel(func(ctx *context.FieldContext[LoginInfo]) string {
			return fmt.Sprintf("%d", rand.Int())
		}),
	)
	//	fields.NewFormInput[LoginInfo]("Email").SetRules(
	//		rules.Required[LoginInfo](),
	//		rules.Email[LoginInfo](),
	//		rules.In[LoginInfo]([]string{"joe@gmail.com"}),
	//	).SetLive(func(context *context.FieldContext[LoginInfo]) bool {
	//		return true
	//	}).SetDebounce("500"),
	//	fields.NewFormInput[LoginInfo]("Password").SetRules(
	//		rules.Required[LoginInfo](),
	//	).SetDefaultValue(func(ctx *context.FieldContext[LoginInfo]) string {
	//		return fmt.Sprintf("%v", ctx.Get("Email"))
	//	}),
	//	fields.NewFormInput[LoginInfo]("Remember Me"),
	//)
	//form.ActionCallback = func(ctx context.FormSubmitContext[LoginInfo], data map[string]string) {
	//	fmt.Println(data)
	//}

	return &LoginPage{
		BasePage: page.BasePage{
			Name: "Login Page",
			Slug: "/login",
			Icon: "notepad-text",
		},
		ConcreteForm: *form,
	}
}

func (lp *LoginPage) Component(writer http.ResponseWriter, req *http.Request) templ.Component {
	return Login(lp.ConcreteForm.Component(writer, req))
}
