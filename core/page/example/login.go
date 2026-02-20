//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=IUser -source=./bootstrap/auth/user.go -driver=gorm
package example

import (
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	auth2 "github.com/iridiumgo/iridium/network/auth"
)

func UserLoginPage[T auth.IUser](d driver.IDriver[T]) page.IPage {
	panel.RegisterPageResolvers[T]()
	form.RegisterFormResolver[T]()
	batch.RegisterUserType[T]()
	return panel.NewFormPage[T]("login", "/login", GetLoginForm[T](d)).
		CustomMiddleware(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Println("Custom middleware")
				next.ServeHTTP(w, r)
			})
		}).
		View(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return NewLogin(f).Component(), nil
		})
}

func GetLoginForm[T auth.IUser](d driver.IDriver[T]) *form.FormDefinitionResolvable[T] {
	return form.NewForm[T](d).
		Schema(
			components.NewInputResolvable[T, string]("Email").
				Live().
				AfterStateUpdated(func(state string, ctx *ctxPage.Field[T]) (string, error) {
					logger.Info("Email changed to %s", state)
					return state, nil
				}),
			components.NewInputResolvable[T, string]("Password").
				Password(),
		).Action(func(model *T, ctx *ctxPage.FormSubmit[T]) error {
		_, _ = auth2.LoginUser(ctx.Writer, ctx.Request, ctx.Data["Email"][0], ctx.Data["Password"][0])
		//if err != nil {
		ctx.HardReloadTo("/admin/appointments")
		//}
		return nil
	}).AfterAction(func(model *T, ctx *ctxPage.FormSubmit[T]) error {
		return nil
	})
}
