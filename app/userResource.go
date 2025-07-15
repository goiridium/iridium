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
			columns.NewTextColumn("ID"),
			columns.NewTextColumn("Name").SetSearchable(true).SetSearchQuery(func(query *gorm.DB, ctx core.ColumnSearchQueryContext) {
				query.Where("name LIKE ?", ctx.Value)
			}).SetSortable(true).SetSortQuery(func(query *gorm.DB, ctx core.ColumnSortQueryContext) {
				query.Order("name")
			}),
			columns.NewTextColumn("Email").SetSearchable(true),
			columns.NewBooleanColumn("Active"),
		).SetPaginationOptions(core.PaginationOptions{
			PerPage: 15,
		}).SetFilters(
			filters.NewFilter("email").SetQuery(func(query *gorm.DB, ctx core.FilterQueryContext) {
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
