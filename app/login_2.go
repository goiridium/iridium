//go:generate go run github.com/asosick/iridium/cmd/generate/form -type=LoginInfo login_2.go
package app

import (
	"fmt"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page"
	formNetwork "github.com/asosick/iridium/network/core/form"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/layout"
	"math/rand"
	"net/http"
	"net/url"
)

type LoginPage struct {
	page.BaseExternalPage
	form.ConcreteForm[LoginInfo]
}

type LoginInfo struct {
	Email    string
	Password string
}

func NewLoginPage() page.ExternalPage {
	form := Form("login").SetFields(
		Input("Hello").SetLabelFn(func(ctx *FormContext) string {
			return fmt.Sprintf("%d", rand.Int())
		}).Required().SetLive(true),
	)
	form.ActionCallback = func(ctx context.FormSubmitContext[LoginInfo], data url.Values) {
		fmt.Println("Hey There!")
	}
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
		BaseExternalPage: page.NewBaseExternalPage("login", "/login"),
		ConcreteForm:     *form,
	}
}

func (lp *LoginPage) RegisterRoutes(mux wrapper.Mux) {
	formNetwork.RegisterRoutes[LoginInfo](&lp.ConcreteForm, mux)
	mux.HandleFunc(lp.Slug, func(writer http.ResponseWriter, request *http.Request) {
		layout.ExternalRoot(Login(formNetwork.Component[LoginInfo](&lp.ConcreteForm, writer, request))).Render(request.Context(), writer)
	})
}

//func (lp *LoginPage) RegisterRoutes(mux *http.ServeMux) templ.Component {
//	mux.HandleFunc(lp.Route, func(w http.ResponseWriter, r *http.Request) {
//		Login(lp.ConcreteForm.Resolve(LoginInfo{}, w, r, map[string][]string{}))
//	})
//}
