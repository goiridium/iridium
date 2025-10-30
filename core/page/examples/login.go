//go:generate go run github.com/iridiumgo/iridium/cmd/alias -templates=form,rule -type=User -source=./core/auth/user.go
package examples

import (
	"net/http"
	"net/url"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/auth"
	"github.com/iridiumgo/iridium/core/context"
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
	return &LoginPage{
		BasePage: page.NewBasePage("Login", "/login"),
		Form: &form.FormResolvable[auth.User]{
			FormDefinition: *GetForm(),
			Operation:      "create",
			Route:          "/login/form",
			ResolveSlug: func(r *http.Request) (string, error) {
				return "/login/form", nil
			},
			LiveRoute:   "/login/live",
			ActionRoute: "/login/action",
		},
	}
}

func GetForm() *form.FormDefinition[auth.User] {
	return form.NewForm[auth.User]("login").
		Schema(
			FormInput("email").
				Rules(RuleRequired(), RuleEmail()).
				Label("Email"),
			FormInput("password").
				Rules(RuleRequired(), RuleAlphaNumeric()).
				Label("Password"),
		).
		AfterSave(
			func(data url.Values, ctx *context.FormSubmitContext[auth.User]) error {
				logger.Info("Form saved!")
				logger.Info("%v", data)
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
			logger.Info("Login page")
			component := bootstrap.MustResolveStaticView(views.PageLogin)
			component.Render(r.Context(), w)
			//comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*LoginPage, *FormPageInstance, *iridiumContext.PanelPageContext](
			//	w, r, resolvers.FormPageResolver, views.PagePanelForm, fp,
			//)
			//if err != nil {
			//	logger.Assert(err.Error())
			//	http.Error(w, "Could not view page", 500)
			//	return
			//}
			//err = comp.Render(r.Context(), w)
			//if err != nil {
			//	logger.Assert(err.Error())
			//	http.Error(w, "Could not view page", 500)
			//	return
			//}
		},
	)
}
