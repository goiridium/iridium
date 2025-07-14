package app

import (
	"fmt"
	"gorm.io/gorm"
	"iridium/core"
	"iridium/view/components/columns"
	"iridium/view/components/fields"
	"iridium/view/components/filters"
)

type User struct {
	gorm.Model
	Name   string `json:"name"`
	Email  string `json:"email"`
	Active bool   `json:"active"`
}

func NewUserResource() core.Resource[User] {
	r := core.NewResource[User]("Users").
		SetIcon("users").
		SetTable(core.NewTable[User](
			columns.NewTextColumn("ID", "ID").Width("w-16"),
			columns.NewTextColumn("Name", "Name").Searchable(true),
			columns.NewTextColumn("Email", "Email").Searchable(true),
			columns.NewBooleanColumn("Active", "Status"),
		).SetPaginationOptions(core.PaginationOptions{
			PerPage: 15,
		}).SetFilters(
			filters.NewFilter("Email").SetQuery(func(query *gorm.DB, ctx core.FilterQueryContext) {
				query.Where("email LIKE ?", "%"+ctx.Value+"%")
			}),
			//filters.NewSelectFilter("HiThere!"),
		),
		).
		SetForm(core.NewForm[User](
			fields.NewInput("ID"),
			fields.NewInput("Name"),
			fields.NewInput("Email"),
			fields.NewSwitch("Active"),
		).SetHeaderActions(
			core.NewCoreAction[User]().SetHandler(func(ctx *core.RecordActionContext[User]) {
				fmt.Println(ctx.Request.URL.Path)
				ctx.HXRedirect("/admin/users")
			}),
		))
	return r
}
