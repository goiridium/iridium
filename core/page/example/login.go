//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=IUser -source=./bootstrap/auth/user.go -driver=gorm
package example

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	auth2 "github.com/iridiumgo/iridium/network/auth"
)

func UserLoginPage[T auth.IUser](d driver.IDriver[T]) page.IPanelPage {
	panel.RegisterPageResolvers[T]()
	form.RegisterFormResolver[T]()
	batch.RegisterUserType[T]()
	return panel.NewPanelFormPage[T]("login", "/login", GetLoginForm[T](d)).
		TitleFn(func(ctx *context.PanelPage) string {
			return "Your Settings"
		}).
		ContentSize(enum.PageSize12Xl).
		View(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return NewLogin(f).Component(), nil
		})
}

func GetLoginForm[T auth.IUser](d driver.IDriver[T]) *form.FormDefinitionResolvable[T] {
	return form.NewForm[T](d).
		Schema(
			components.NewInputResolvable[T]("Email").
				Live().
				AfterStateUpdated(func(state string, ctx *ctxPage.Field[T]) (string, error) {
					logger.Info("Email changed to %s", state)
					return state, nil
				}),
			components.NewInputResolvable[T]("Password").
				Password(),
		).Action(func(model *T, ctx *ctxPage.FormSubmit[T]) error {
		_, err := auth2.LoginUser(ctx.Writer, ctx.Request, ctx.Data["Email"][0], ctx.Data["Password"][0])
		if err != nil {
			ctx.HXRedirect("/admin/appointments")
		}
		return nil
	})
}
