//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=IUser -source=./bootstrap/auth/user.go -driver=gorm
package example

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func UserLoginPage[T auth.IUser](d driver.IDriver[T]) page.IPage {
	// TODO - allow alias maker to accept interfaces
	panel.RegisterPageResolvers[T]()
	form.RegisterFormResolver[T]()
	batch.RegisterUserType[T]()

	p := panel.NewFormPage[T]("login", "/login", GetLoginForm[T](d)).
		View(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return NewLogin(f).Component(), nil
		})
	if config.Config.IsProduction() {
		limiter := NewDefaultIPRateLimiter()
		p.CustomMiddleware(func(handler http.Handler) http.Handler {
			return limiter.BasicIPRateLimiter(handler)
		})
	}
	return p
}

func GetLoginForm[T auth.IUser](d driver.IDriver[T]) *form.FormDefinitionResolvable[T] {
	return form.NewForm[T](d).
		Schema(
			components.NewInputResolvable[T, string]("Email").
				Live().
				AfterStateUpdated(func(state string, ctx *ctxForm.Field[T]) (string, error) {
					logger.Info("Email changed to %s", state)
					return state, nil
				}),
			components.NewInputResolvable[T, string]("Password").
				Password(),
		).
		Action(func(model *T, ctx *ctxForm.FormSubmit[T]) error {
			_, err := ctx.LoginUser(ctx.Data["Email"][0], ctx.Data["Password"][0])
			if err != nil {
				notification.New("Failed Login").
					Send(ctx)
				return nil
			}
			ctx.HardReloadTo("/admin/appointments")
			return nil
		})
}
