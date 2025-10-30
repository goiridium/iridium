//go:generate go run github.com/iridiumgo/iridium/cmd/alias -templates=form,rule -type=User -source=./core/auth/user.go
package examples

import (
	"net/http"
	"net/url"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/auth"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	networkForm "github.com/iridiumgo/iridium/network/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type LoginPage struct {
	page.BasePage
	Form *form.FormResolvable[auth.User]
}

func NewLoginPage() *LoginPage {

	configedForm := form.NewConcreteForm[auth.User]("login").SetFormDefinition(*GetForm())

	return &LoginPage{
		BasePage: page.NewBasePage("Login", "/login"),
		Form:     configedForm,
	}
}

func GetForm() *form.FormDefinition[auth.User] {
	batch.RegisterUserType[auth.User]()
	driver := drivers.NewGormDriver[auth.User](database.DB)
	return form.NewForm[auth.User]("login").
		Driver(driver).
		Schema(
			FormInput("email").
				Live().
				Rules(RuleRequired(), RuleEmail()).
				Label("Email"),
			FormInput("password").
				Live().
				Password().
				Rules(RuleRequired(), RuleAlphaNumeric()).
				Label("Password"),
		).
		ActionCallback(func(ctx *context.FormSubmitContext[auth.User], data url.Values) error {
			logger.Info("Login form submitted!")
			return nil
		})

}

func (fp *LoginPage) RegisterRoutes(mux wrapper.IMux) {
	// action2.RegisterActionRoutes(mux, fp.HeaderActionsArr)
	networkForm.RegisterRoutes[auth.User](fp.Form, mux)
	// Register any stored actions
	//fp.Carrier.Execute(mux)
	mux.HandleFunc(
		fp.Slug, func(w http.ResponseWriter, r *http.Request) {
			comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[auth.User], *form.FormConcrete, *context.FormSubmitContext[auth.User]](
				w, r, resolvers.FormResolverFill, views.FormViewExternal, fp.Form,
			)
			if comp == nil {
				logger.Assert(err.Error())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			err = comp.Render(r.Context(), w)
			w.Header().Set("Content-Type", "text/html")
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		},
	)
}
