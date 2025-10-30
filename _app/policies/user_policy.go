package policies

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context"
)

type UserPolicy struct{}

func (p *UserPolicy) View(ctx *context.Context, model *models.User) bool {
	current := ctx.Auth().User()
	return current.Role == "admin" || current.Id == model.ID
}

func (p *UserPolicy) Edit(ctx *context.Context, model *models.User) bool {
	current := ctx.Auth().User()
	return current.Role == "admin"
}

func (p *UserPolicy) Delete(ctx *context.Context, model *models.User) bool {
	current := ctx.Auth().User()
	return current.Role == "admin"
}

func init() {
	auth.RegisterPolicy(&models.User{}, &UserPolicy{})
}
